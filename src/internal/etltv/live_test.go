package etltv

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// liveServer keeps one stream as gibhub does.
type liveServer struct {
	mu     sync.Mutex
	start  liveStart
	starts int
	data   []byte
	reason string
	auth   string
	fail   func(r *http.Request) int // a status to answer instead, 0 for none
	after  func(r *http.Request) int // the same, once the request has been taken
}

func (l *liveServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.auth = r.Header.Get("Authorization")
	if l.fail != nil {
		if status := l.fail(r); status != 0 {
			w.WriteHeader(status)
			if status == http.StatusGone { // gibhub's own refusals say why
				w.Write([]byte(`{"error":"this recording is over"}`))
			}
			return
		}
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/live":
		l.starts++
		json.NewDecoder(r.Body).Decode(&l.start)
		json.NewEncoder(w).Encode(map[string]any{"id": "abc", "length": len(l.data)})
	case r.Method == http.MethodPatch && r.URL.Path == "/live/abc":
		if r.Header.Get(offsetHeader) != strconv.Itoa(len(l.data)) {
			w.Header().Set(offsetHeader, strconv.Itoa(len(l.data)))
			w.WriteHeader(http.StatusConflict)
			return
		}
		body, _ := io.ReadAll(r.Body)
		l.data = append(l.data, body...)
		if l.after != nil {
			if status := l.after(r); status != 0 {
				w.WriteHeader(status)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost && r.URL.Path == "/live/abc/end":
		var body struct{ Reason string }
		json.NewDecoder(r.Body).Decode(&body)
		l.reason = body.Reason
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (l *liveServer) has(data, reason string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return string(l.data) == data && l.reason == reason
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s", what)
		}
	}
}

func appendTo(t *testing.T, path, data string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(data); err != nil {
		t.Fatal(err)
	}
}

func testStreamer(t *testing.T, l *liveServer) *Streamer {
	t.Helper()
	srv := httptest.NewServer(l)
	t.Cleanup(srv.Close)
	s := NewStreamer(Config{LiveURL: srv.URL + "/live/", LiveToken: "secret"}, t.Logf)
	s.interval = 5 * time.Millisecond
	return s
}

func begin(s *Streamer, path string) func(string) {
	return s.Begin(func() liveStart { return liveStart{Map: "supply", Tag: "42", ServerPort: "27960"} }, func() string { return path })
}

func TestStreamFollowsTheRecording(t *testing.T) {
	l := &liveServer{}
	path := filepath.Join(t.TempDir(), "demo0000.tv_84")
	end := begin(testStreamer(t, l), path) // the slave says it records before the file is there
	time.Sleep(20 * time.Millisecond)

	appendTo(t, path, "one ")
	eventually(t, "the first bytes", func() bool { return l.has("one ", "") })
	appendTo(t, path, "two ")
	eventually(t, "the next bytes", func() bool { return l.has("one two ", "") })

	appendTo(t, path, "end")
	end(reasonMatchEnd)
	os.Rename(path, path+".moved") // the finished demo goes elsewhere at once
	eventually(t, "the last bytes and the reason", func() bool { return l.has("one two end", reasonMatchEnd) })
	if l.start.Map != "supply" || l.start.Tag != "42" || l.auth != "Bearer secret" {
		t.Errorf("started with %+v, Authorization %q", l.start, l.auth)
	}
}

func TestStreamResumesAfterAnOutage(t *testing.T) {
	calls := 0
	l := &liveServer{
		fail: func(*http.Request) int {
			if calls++; calls > 3 && calls < 7 {
				return http.StatusBadGateway
			}
			return 0
		},
	}
	path := filepath.Join(t.TempDir(), "demo0000.tv_84")
	appendTo(t, path, "one ")
	end := begin(testStreamer(t, l), path)
	eventually(t, "the first bytes", func() bool { return l.has("one ", "") })
	// The bytes arrive, their answer does not: they must not be there twice.
	lost := false
	l.mu.Lock()
	l.after = func(*http.Request) int {
		if !lost {
			lost = true
			return http.StatusBadGateway
		}
		return 0
	}
	l.mu.Unlock()
	appendTo(t, path, "two ")
	eventually(t, "the bytes after the outage", func() bool { return l.has("one two ", "") })
	appendTo(t, path, "three")
	end(reasonMapChange)
	eventually(t, "the end", func() bool { return l.has("one two three", reasonMapChange) })
}

// While gibhub restarts its proxy answers 404, and the new one may have lost the file.
func TestStreamStartsOverAfterADeploy(t *testing.T) {
	down := 0
	l := &liveServer{fail: func(*http.Request) int {
		if down > 0 {
			down--
			return http.StatusNotFound
		}
		return 0
	}}
	path := filepath.Join(t.TempDir(), "demo0000.tv_84")
	appendTo(t, path, "one ")
	begin(testStreamer(t, l), path)
	eventually(t, "the first bytes", func() bool { return l.has("one ", "") })
	l.mu.Lock()
	down, l.data = 3, nil
	l.mu.Unlock()
	appendTo(t, path, "two")
	eventually(t, "all of it again", func() bool { return l.has("one two", "") })
}

func TestStreamGivesUpWhenRefused(t *testing.T) {
	calls := 0
	l := &liveServer{fail: func(r *http.Request) int {
		calls++
		if r.Method == http.MethodPatch {
			return http.StatusGone
		}
		return 0
	}}
	path := filepath.Join(t.TempDir(), "demo0000.tv_84")
	appendTo(t, path, "one ")
	end := begin(testStreamer(t, l), path)
	eventually(t, "the refusal", func() bool { l.mu.Lock(); defer l.mu.Unlock(); return calls == 2 })
	appendTo(t, path, "two")
	end(reasonStop) // returns although nobody listens any more
	time.Sleep(50 * time.Millisecond)
	l.mu.Lock()
	defer l.mu.Unlock()
	if calls != 2 {
		t.Errorf("asked %d times, want 2", calls)
	}
}

func TestManagerStreamsItsRecordings(t *testing.T) {
	l := &liveServer{}
	srv := httptest.NewServer(l)
	defer srv.Close()
	state := t.TempDir()
	m := NewManager(Config{StateDir: state, DemoDir: filepath.Join(state, "demos"), MasterPort: "27960",
		ServerIP: "1.2.3.4", LiveURL: srv.URL + "/live"}, nil, nil, t.Logf, nil)
	m.streamer.interval = 5 * time.Millisecond

	raw := filepath.Join(state, "home", "legacy", "tvdemos", "demo0000.tv_84")
	os.MkdirAll(filepath.Dir(raw), 0755)
	run := &slaveRun{}
	m.handleLine(run, "----- Server Initialization -----")
	m.handleLine(run, "Server: supply")
	m.handleLine(run, "Recording to tvdemos/demo0000.tv_84.")
	appendTo(t, raw, "the match")
	eventually(t, "the recording", func() bool { return l.has("the match", "") })
	m.handleLine(run, "Stopped demo.")
	m.handleLine(run, "----- Server Initialization -----")
	eventually(t, "the end", func() bool { return l.has("the match", reasonMapChange) })
	if l.start.ServerIP != "1.2.3.4" || l.start.Map != "supply" {
		t.Errorf("started with %+v", l.start)
	}
	if demos, _ := filepath.Glob(filepath.Join(state, "demos", "*supply.tv_84")); len(demos) != 1 {
		t.Errorf("finished demos = %s", strings.Join(demos, " "))
	}
}
