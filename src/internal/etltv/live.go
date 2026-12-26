package etltv

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	liveInterval = time.Second
	liveChunk    = 1 << 20
	liveTimeout  = 30 * time.Second
	liveBackoff  = 30 * time.Second // the longest wait between tries
	// How long a finished recording's last bytes are tried for. The finished
	// demo is uploaded on its own, so nothing is lost with them.
	liveLinger = 5 * time.Minute

	offsetHeader = "Upload-Offset"
)

// Streamer sends each recording to LiveURL while it is still being written.
// It only reads the file, on goroutines of its own: whatever goes wrong here,
// the recording and its upload go on.
type Streamer struct {
	url, token string
	client     *http.Client
	logf       func(format string, args ...any)
	interval   time.Duration
}

func NewStreamer(cfg Config, logf func(string, ...any)) *Streamer {
	if cfg.LiveURL == "" {
		return nil
	}
	return &Streamer{
		url:      strings.TrimRight(cfg.LiveURL, "/"),
		token:    cfg.LiveToken,
		client:   &http.Client{Timeout: liveTimeout, Transport: ipv4Only()},
		logf:     logf,
		interval: liveInterval,
	}
}

// ipv4Only is a transport for a site that checks that a stream comes from the
// address its server is played on, which is an IPv4 one.
func ipv4Only() http.RoundTripper {
	t := http.DefaultTransport.(*http.Transport).Clone()
	dialer := &net.Dialer{Timeout: liveTimeout}
	t.DialContext = func(ctx context.Context, _, addr string) (net.Conn, error) {
		return dialer.DialContext(ctx, "tcp4", addr)
	}
	return t
}

type liveStart struct {
	Map        string    `json:"map"`
	Tag        string    `json:"tag,omitempty"`
	StartedAt  time.Time `json:"started_at"`
	ServerIP   string    `json:"server_ip,omitempty"`
	ServerPort string    `json:"server_port"`
	Hostname   string    `json:"hostname"`
}

type liveStream struct {
	s     *Streamer
	start func() liveStart // may look the server's address up
	path  func() string    // "" while there is no file yet
	ended chan string      // gets the end reason once

	id     string
	file   *os.File
	offset int64
}

// Begin follows a recording until end is called with its end reason.
func (s *Streamer) Begin(start func() liveStart, path func() string) (end func(reason string)) {
	st := &liveStream{s: s, start: start, path: path, ended: make(chan string, 1)}
	go st.run()
	return func(reason string) { st.ended <- reason }
}

func (st *liveStream) run() {
	defer func() {
		if st.file != nil {
			st.file.Close()
		}
	}()

	var reason string
	var giveUp time.Time
	ended := st.ended
	wait, failures := time.Duration(0), 0
	for {
		select {
		case reason = <-ended:
			ended = nil
			giveUp = time.Now().Add(liveLinger)
			wait = 0
			continue // to send at once
		case <-time.After(wait):
		}

		err := st.send()
		if err == nil && ended == nil {
			err = st.finish(reason)
			if err == nil {
				return
			}
		}
		var refused refusedError
		if errors.As(err, &refused) {
			st.s.logf("live stream given up: %v", refused)
			return
		}
		if ended == nil && st.file == nil {
			return // moved away before it was opened; its name may be the next one's by now
		}
		if err != nil && ended == nil && time.Now().After(giveUp) {
			st.s.logf("live stream's end not sent: %v", err)
			return
		}
		wait = st.s.interval
		if err == nil {
			failures = 0
			continue
		}
		failures++
		if failures == 1 {
			st.s.logf("live stream interrupted, trying again: %v", err)
		}
		wait = min(st.s.interval<<min(failures, 10), liveBackoff)
	}
}

// send sends what the file has beyond the offset.
func (st *liveStream) send() error {
	if st.file == nil {
		// Held open from here on: the finished demo is moved away.
		f, err := os.Open(st.path())
		if err != nil {
			return fmt.Errorf("open the recording: %w", err)
		}
		st.file = f
	}
	if st.id == "" {
		if err := st.open(); err != nil {
			return err
		}
	}

	buf := make([]byte, liveChunk)
	for {
		n, err := st.file.ReadAt(buf, st.offset)
		if err != nil && err != io.EOF {
			return err
		}
		if n == 0 {
			return nil
		}
		if err := st.append(buf[:n]); err != nil {
			return err
		}
	}
}

// open starts the stream, or finds the one a try before this had started.
func (st *liveStream) open() error {
	body, err := json.Marshal(st.start())
	if err != nil {
		return err
	}
	resp, err := st.do(http.MethodPost, "", "application/json", body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return statusError(resp)
	}
	var got struct {
		ID     string `json:"id"`
		Length int64  `json:"length"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&got); err != nil {
		return err
	}
	if got.ID == "" || sanitize(got.ID) != got.ID {
		return fmt.Errorf("unusable stream id %q", got.ID)
	}
	st.id, st.offset = got.ID, got.Length
	return nil
}

func (st *liveStream) append(chunk []byte) error {
	resp, err := st.do(http.MethodPatch, "/"+st.id, "application/octet-stream", chunk)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode/100 == 2:
		st.offset += int64(len(chunk))
		return nil
	case resp.StatusCode == http.StatusConflict:
		// An answer got lost: go on from what is there.
		length, err := strconv.ParseInt(resp.Header.Get(offsetHeader), 10, 64)
		if err != nil || length < 0 {
			return fmt.Errorf("%s without a usable %s", resp.Status, offsetHeader)
		}
		if length == st.offset {
			return statusError(resp)
		}
		st.offset = length
		return nil
	}
	return statusError(resp)
}

func (st *liveStream) finish(reason string) error {
	body, _ := json.Marshal(map[string]string{"reason": reason})
	resp, err := st.do(http.MethodPost, "/"+st.id+"/end", "application/json", body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return statusError(resp)
	}
	return nil
}

func (st *liveStream) do(method, path, contentType string, body []byte) (*http.Response, error) {
	req, err := http.NewRequest(method, st.s.url+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	if st.s.token != "" {
		req.Header.Set("Authorization", "Bearer "+st.s.token)
	}
	if method == http.MethodPatch {
		req.Header.Set(offsetHeader, strconv.FormatInt(st.offset, 10))
	}
	return st.s.client.Do(req)
}

type refusedError struct{ error }

// A refusal stands; an overload, an outage or a deploy passes. A refusal says why in
// JSON: without that it is the proxy's, which answers 404 while gibhub restarts.
func statusError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	err := fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(body)))
	switch resp.StatusCode {
	case http.StatusRequestTimeout, http.StatusConflict, http.StatusTooManyRequests:
		return err
	}
	var refusal struct {
		Error string `json:"error"`
	}
	if resp.StatusCode/100 == 4 && json.Unmarshal(body, &refusal) == nil && refusal.Error != "" {
		return refusedError{err}
	}
	return err
}
