# ET:Legacy Match Server

This Docker image will download the required ET:Legacy maps as specified in the
`MAPS` environment variable (from `REDIRECTURL`) and then spawn an ET:Legacy
server with latest snapshot, with configuration as defined in the environment variables or
their defaults (refer below).

If you want to avoid downloading maps over HTTP(s), you can mount a volume of
maps to `/maps/`.
By default all `.pk3` files found in `/maps/` are automatically copied into
the server — no need to list them in `MAPS`. Set `MAPS_AUTO=false` to disable
auto-scanning and rely on explicit `MAPS` entries only.

All logs are written to STDOUT so can be viewed from `docker logs` or run
without the `-d` Docker run switch.

A container using this image will always try and download the latest changes
from whatever `SETTINGSURL` is set to.
By default this is [legacy-configs](https://github.com/Oksii/legacy-configs)

### Notes
- Based on [msh100's rtcwpro repository](https://github.com/msh100/rtcw) with significant changes
- Tag `stable` is recommended for competitive play and actively maintained. 
- Automatic builds triggered by [ET:Legacy snapshot](https://www.etlegacy.com/workflow-files) releases
- Available tags listed on [Docker Hub](https://hub.docker.com/r/oksii/etlegacy)
- Can record matches as ETLTV demos on demand, and optionally relay them to spectators (see [ETLTV recording](#etltv-recording)).
- Includes a built-in `autorestart` daemon that periodically checks player count and sends a restart signal when the server is empty (or below the configured threshold). Enabled by default, runs every 2 hours. Can also be invoked as a one-shot command (e.g. via Watchtower lifecycle hook).
# Usage
## docker-compose (Recommended)
```yaml
services:
  etl-server:
    container_name: etl-server
    image: oksii/etlegacy:stable
    environment:
      - 'SERVER_HOSTNAME=ET Legacy Docker' 
      - 'MAPS=adlernest:braundorf_b4:supply:sw_goldrush_te'
      - 'PASSWORD=etlserver'
    volumes:
      - ./maps:/maps
    ports:
      - '27960:27960/udp'
    stdin_open: true
    tty: true
    restart: unless-stopped
```
## docker cli 
```bash
docker run -d \
  -p "27960:27960/udp" \
  -e "MAPS=adlernest:te_escape2:frostbite" \
  -e "PASSWORD=war" \
  -e "REFEREEPASSWORD=pass123" \
  oksii/etlegacy:stable
```

## guided install script 
[docker-install-script.sh](https://github.com/Oksii/etlegacy/blob/main/example/docker-install-script.sh) script will install the required packages and docker, and guide you through a set of configuration options (see [Configuration](https://github.com/Oksii/etlegacy/edit/main/README.md#configuration)). 

Also features the optional setup of:
 * watchtower
 * a minimalistic webserver for REDIRECTURL and wwwDownloads
 * automatic restarts to avoid performance degradation, via the built-in autorestart daemon (see ``AUTORESTART``, ``AUTORESTART_INTERVAL`` and ``AUTORESTART_PLAYERS``)
 * a helper utility that interacts with the server and docker for easy manage ([``etl-server``](https://github.com/Oksii/etlegacy/edit/main/README.md#etl-server-helper-script))

Allows for single or multiple instances configuration. 

Install script uses the docker-compose method and will output to a directory of your choice, configuration can easily be edited by modifying ``settings.env`` post-install.

```bash
cd ~ && \
    curl -sSL https://raw.githubusercontent.com/Oksii/etlegacy/main/example/docker-install-script.sh \
        -o docker-install-script.sh && \
    chmod +x docker-install-script.sh && \
    sudo ./docker-install-script.sh
```

# Configuration
Available environment variables: 

Environment Variable  | Description                    | Defaults
--------------------- | ------------------------------ | ------------------------
REDIRECTURL           | URL of HTTP downloads          | ``https://dl.etl.lol/maps/et``
MAP_PORT              | Container port (internal)      | ``27960``
MAP_IP                | Override the server's public IP reported to stats APIs. Auto-detected via ipify if unset. | ``None``
MAXCLIENTS            | Maximum number of players      | ``24``
AUTO_UPDATE           | Update configurations on restart? | ``true``
SVTRACKER             | Set sv_tracker endpoint, defaults to ``et.trackbase.net:4444`` via ETL defaults, if none is set. | ``None``
ADVERT                | `sv_advert`: `0`=none, `1`=master server, `2`=tracker. Auto-set to `2` when `SVTRACKER` is set, otherwise `0`. | ``auto``
ASSETS                | Download optional assets to ``./legacy`` dir. e.g ``zzz_levelshots.pk3``. | ``false`` 
ASSETS_URL            | Provide direct link URL to download assets.pk3 | ``None`` 
SETTINGSURL           | The git URL (must be HTTP public) for the ETL settings repository. | ``https://github.com/Oksii/legacy-configs.git``
SETTINGSPAT           | Github PAT token for private repos | ``None``
SETTINGSBRANCH        | The git branch for the ETL settings repository. | ``main``
ETLDED_REPO           | Replace the ``etlded`` binary on startup from this GitHub repo's release assets, e.g. ``mittermichal/etlegacy``. Picks the asset matching the image architecture. Note that ``etlegacy/etlegacy`` publishes no GitHub releases, so this only works against forks that attach server binaries to a release. Unset leaves the binary shipped in the image. | ``None``
ETLDED_TAG            | Release tag to install when ``ETLDED_REPO`` is set. Not a tag name in two cases: ``latest`` means the newest published release (pre-releases included), and a trailing ``*`` means the newest release whose tag has that prefix, e.g. ``v2.85.0-client-ip-change*`` to follow one branch's builds in a fork that publishes several. | ``latest``
ETLDED_URL            | Direct URL to an ``etlded`` binary or a zip containing one. Takes precedence over ``ETLDED_REPO``. | ``None``
ADDITIONAL_CLI_ARGS   | Provide list of args to pass, ie: +set sv_tracker "et.trackbase.com:4444" +set sv_autodemo 2  | ``None``
OMNIBOT               | Enable Omnibot AI. `0` = disabled, `1` = enabled | ``0``
MAPS_AUTO             | Auto-copy all `.pk3` files from the `/maps` volume without requiring `MAPS=` | ``true``
MAPS_FORCE_COPY       | Always re-copy maps from `/maps` volume, even if they already exist in etmain. Useful when updating pk3 files in the volume. | ``false``
AUTORESTART           | Enable the built-in autorestart daemon | ``true``
AUTORESTART_INTERVAL  | How often (in minutes) the daemon checks whether to restart. Set to `0` to disable the daemon | ``120``
AUTORESTART_PLAYERS   | Maximum number of active players that still allows a restart. `0` = only restart when completely empty | ``0``

## Configuration parameters for the default `SETTINGSURL`
Environment Variable  | Description                    | Defaults
--------------------- | ------------------------------ | ------------------------
MAPS                  | List of maps seperated by ':'. | Default 6 maps
STARTMAP              | Map server starts on.          | ``radar``
PASSWORD              | Server password.               | ``None``
RCONPASSWORD          | RCON password.                 | ``None``
REFPASSWORD           | Referee password.              | ``None``
SCPASSWORD            | Shoutcaster password.          | ``None``
SERVER_HOSTNAME       | Server hostname.               | ``ETL Docker Server``
HOSTNAME              | Legacy alias for `SERVER_HOSTNAME`, used when that is unset. Some runtimes (containerd/nerdctl) override `HOSTNAME`, so prefer `SERVER_HOSTNAME`. | ``None``
CONF_MOTD             | MOTD line on connect. Use `\n` to indicate a new line or change in ``server_motd[%]`` | ``None``
SVAUTODEMO            | Enable/Disable autodemo record. 0 (off), 1 (on), 2 (only active with players) | ``0``
SVETLTVMAXSLAVES      | Maximum allowed ETLTV Server slaves. The built-in recorder uses one (see [ETLTV recording](#etltv-recording)) | ``2``
SVETLTVPASSWORD       | Password used by ETLTV slaves to connect | ```3tltv```
SERVERCONF            | Server config to load on startup | ``legacy6``

## Configuration parameters for `stats.lua`
Environment Variable  | Description                    | Defaults
--------------------- | ------------------------------ | ------------------------
STATS_SUBMIT            | Enable stats collection and submission at round end | ``false``
STATS_API_TOKEN         | API bearer token for submission requests | ``None``
STATS_API_URL_SUBMIT    | Endpoint to POST the match report JSON to | ``None``
STATS_API_URL_MATCHID   | Endpoint to fetch match ID from (`<base>/<server_ip>/<port>`) | ``None``
STATS_API_URL_VERSION   | Endpoint for stats module version checks | ``None``
STATS_API_PATH          | Shared output dir for `game_stats.log` and local JSON dumps. Auto-detected (`<fs_homepath>/legacy/`) when empty. | ``None``
STATS_API_LOG           | Enable stats log file | ``false``
STATS_API_LOG_LEVEL     | Log verbosity: `info` or `debug` | ``info``
STATS_API_DUMPJSON      | Write indented JSON to `STATS_API_PATH` at round end | ``false``
STATS_API_GAMELOG       | Collect in-round event timeline (kills, damage, objectives, etc.) | ``true``
STATS_API_OBJSTATS      | Collect objective stats per player | ``true``
STATS_API_SHOVESTATS    | Collect shove events | ``true``
STATS_API_MOVEMENTSTATS | Collect movement distance stats | ``true``
STATS_API_STANCESTATS   | Collect stance time stats (prone, crouch, sprint, etc.) | ``true``
STATS_API_VEHICLESTATS  | Track escort vehicles (tank/truck) via entity state: per-player escort time/distance and vehicle timeline events (started/stopped/damaged/repaired) | ``true``
STATS_API_VEHICLE_TELEMETRY | Sample vehicle and objective-carrier positions every second for route replay (higher event volume) | ``true``
STATS_API_VEHICLE_DAMAGE | Per-player damage/repair tracking for damageable objectives: tanks plus constructibles (command posts, destroyable walls). Trucks are not damageable and never emit these | ``true``
STATS_API_WEAPON_FIRE   | Which weapon shots to record. ``false`` off, ``true`` every weapon (very high volume, not recommended), ``spam`` non-hitscan only (panzer/bazooka/mortars/arty/airstrike/grenades/flamer — a few hundred events per round), ``hitscan``, ``utility`` (syringe/satchel/covert smoke), ``support`` (ammo/medkit/pliers/binocs/adrenaline). Also takes explicit ids or names and negation, e.g. ``spam,-flamethrower``. Unknown tokens are dropped with a warning. Set ``false`` to opt out | ``spam,utility,support,-pliers``
STATS_GATHER_FEATURES        | (Gather only) Enable all gather features at once (rename, sort, start, map, config, scores). Overrides individual flags when ``true`` | ``false``
STATS_AUTO_RENAME            | (Gather only) Enforce team roster player names from gather API | ``false``
STATS_AUTO_SORT              | (Gather only) Auto-assign players to their gather teams on connect | ``false``
STATS_AUTO_START             | (Gather only) Automatically ready-up all players when gather teams are full | ``false``
STATS_AUTO_MAP               | (Gather only) Switch to next map in rotation after round 2 intermission | ``false``
STATS_AUTO_CONFIG            | (Gather only) Apply server config based on roster player count at match start | ``false``
STATS_AUTO_SCORES            | (Gather only) Track match scores across a best-of-3 series; embeds score state into each stats submission | ``false``
STATS_AUTO_START_WAIT_INITIAL | (Gather only) Seconds before force-start on map 1 round 1 (simple mode only) | ``420``
STATS_AUTO_START_WAIT        | (Gather only) Seconds before force-start on all subsequent rounds | ``180``
STATS_AUTO_START_MODE        | (Gather only) `simple` = single window using `WAIT_INITIAL`/`WAIT`. `phased` splits the first start into a connect phase (bans for not connecting) followed by a ready phase (force-starts). Subsequent rounds still use the simple short timer. | ``simple``
STATS_AUTO_START_CONNECT_WAIT | (Gather only, phased mode) Seconds for the connect phase — players must be connected to the server by `T-0` or get banned | ``180``
STATS_AUTO_START_READY_WAIT  | (Gather only, phased mode) Seconds for the ready phase that follows connect — force-starts the match at `T-0` | ``120``
STATS_AUTO_CONFIG_2          | (Gather only) Server config applied for ≤2-player matches (e.g. `legacy1`) | ``legacy1``
STATS_AUTO_CONFIG_4          | (Gather only) Server config applied for ≤4-player matches | ``legacy3``
STATS_AUTO_CONFIG_6          | (Gather only) Server config applied for ≤6-player matches | ``legacy3``
STATS_AUTO_CONFIG_10         | (Gather only) Server config applied for ≤10-player matches | ``legacy5``
STATS_AUTO_CONFIG_12         | (Gather only) Server config applied for ≤12-player matches | ``legacy6``
STATS_API_VERSION_CHECK      | Check for gamestats module updates on round start | ``true``

## Configuration parameters for `combinedfixes.lua`
Environment Variable      | Description                    | Defaults
------------------------- | ------------------------------ | ------------------------
CF_DEFAULT_CLASS          | Force players to Medic on team join if no class is selected (effectively bans Soldier SMG) | ``true``
CF_GUID_BLOCKER           | Enable the GUID blocker — moves matching players to spectator during warmup | ``true``
CF_GUID_BLOCKER_TARGETS   | Comma-separated list of GUIDs to block during warmup (merged with any hardcoded in source) | ``F2ECF20F3ED6A5A93F2C49EF239F4488``
CF_TECH_PAUSE             | Enable the `techpause` / `tp` and `techunpause` / `tup` commands | ``true``
CF_TECH_PAUSE_LENGTH      | Timeout (seconds) for a tech pause | ``600``
CF_TECH_PAUSE_COUNT       | Number of tech pauses allowed per team per half | ``1``
CF_PAUSE_LENGTH           | Timeout (seconds) for a regular pause | ``120``
CF_TEAM_LOCK              | Lock teams on round start in stopwatch; re-locks after unpause | ``true``
CF_COMMAND_LOGGING        | Log `callvote`, `vote`, and `ref` commands to the log file | ``true``
CF_COMMAND_LOG_VOTES      | Log `callvote` / `vote` commands (requires `CF_COMMAND_LOGGING=true`) | ``true``
CF_COMMAND_LOG_REF        | Log `ref` commands (requires `CF_COMMAND_LOGGING=true`) | ``true``
CF_SPAWN_INVUL_SECONDS    | Spawn shield duration in seconds (only active for configs containing `1on1`) | ``1``
CF_BAN_REASON             | Rejection message shown to banned players | ``Banned.``
CF_LOG_FILEPATH           | Override the log file path. Auto-detected (`<fs_homepath>/legacy/combinedfixes.log`) when empty | ``None``
CF_BANNED_GUIDS           | Comma-separated list of GUIDs rejected at connect (e.g. `AABBCC...,DDEEFF...`) | ``None``
CF_BANNED_IPS             | Comma-separated list of IPs or prefixes rejected at connect (e.g. `1.2.3.4,10.0.0.`) | ``None``
CF_VOTE_BANNED_GUIDS      | Comma-separated list of GUIDs blocked from calling votes | ``None``

Extra configuration can be prepended to the `etl_server.cfg` by mounting a
configuration at `/legacy/server/extra.cfg`.
This is generally not recommended, try to use the variables above where
possible or create a custom `SETTINGSURL`.

# ETLTV recording
The server can record matches as ETLTV demos (`.tv_84`). The ET: Legacy client plays these natively with
`/tv demo <name>` (put the file in `legacy/tvdemos/`; `/tv ff <seconds>` skips ahead).
A second `etlded` joins the server as an ETLTV slave and records one demo per map, from the warmup countdown. Both stopwatch rounds
of a map, and the warmup between them, end up in the same file. A map that never leaves warmup records nothing.
The demo ends when the map changes, or when the server restarts into warmup after a stopwatch map's second round, so the last map
of a match is saved even while players stay on. A match played again on the same map records a demo of its own.

Recording is armed on demand. It stays armed across restarts, until it is disarmed:

Command | Effect
------- | ------
``docker exec <container> ./etlutil tv start [tag]`` | Arm recording. The optional tag (``A-Z a-z 0-9 . _ -``, e.g. a match ID) prefixes the demo names
``docker exec <container> ./etlutil tv stop`` | Disarm, and save the demo being recorded
``docker exec <container> ./etlutil tv status`` | Show whether recording is armed and what is being recorded
``docker exec <container> ./etlutil tv reset`` | Forget start/stop and go back to ``ETLTV_AUTOSTART``

The settings repository can also expose these commands over rcon (``rcon etltv start [tag]``, etc.). To do that, the `combinedfixes.lua` handles
`etltv` console command by running `/legacy/server/etlutil tv ...` and printing the result.

While armed, the slave joins when the first client connects. It leaves again after ``ETLTV_IDLE_DETACH`` seconds with nobody on the server.
If the server drops it (a kick, a failed map change), it reconnects with a back-off.
It does not count as a player for the autorestart daemon or the Watchtower hook.

Finished demos are named ``[tag_]YYYY-MM-DD_HHMMSS_<map>.tv_84``. They land in ``ETLTV_DEMO_DIR`` next to a `.json` file describing them.
Bind-mount that directory to keep the demos on the host:
```yaml
    volumes:
      - ./tvdemos:/legacy/homepath/tvdemos
```

Environment Variable  | Description                    | Defaults
--------------------- | ------------------------------ | ------------------------
ETLTV_AUTOSTART       | Arm recording on boot when ``etlutil tv start``/``stop`` has not been used (or after ``reset``) | ``false``
ETLTV_IDLE_DETACH     | Seconds with no clients before the relay leaves. ``0`` = never | ``120``
ETLTV_DEMO_DIR        | Where finished demos are stored | ``/legacy/homepath/tvdemos``
ETLTV_UPLOAD_URL      | Upload each finished demo to this URL | ``None``
ETLTV_UPLOAD_TOKEN    | Bearer token sent with uploads | ``None``
ETLTV_LIVE_URL        | Send each recording to this URL while it is being written, so the match can be watched live. ``false`` turns it off | gibhub.gg
ETLTV_NAME            | Name the relay uses on the server | ``ETLTV``
ETLTV_PUBLIC          | Let clients connect to the relay to spectate | ``false``
ETLTV_PORT            | Port of the slave. The default leaves room for up to ten servers numbered from 27960 | ``MAP_PORT`` + 10
ETLTV_MAXCLIENTS      | Spectator slots on the relay | ``10``
ETLTV_VIEWERPASSWORD  | Password spectators need to join the relay | ``None``
ETLTV_DELAY           | Delay the relay's feed by this many seconds (``sv_etltv_delay``). This delays the recording too | ``0``
ETLTV_AUTOACTION      | The relay's ``tvg_autoAction``: ``1`` records from the warmup countdown, ``2`` sends stats to spectators; add them up | ``3``
ETLTV_AUTORECORD      | The relay's ``sv_etltv_autorecord``: ``1`` records from map load, warmup included | ``0``

### Uploads
When ``ETLTV_UPLOAD_URL`` is set, each demo is uploaded once it is complete, never while it is still being written.
The upload is a `multipart/form-data` POST:
- field `file`, the demo
- fields `filename`, `map`, `tag`, `started_at`, `ended_at`, `end_reason`, `server_ip`, `server_port` and `hostname`
- header ``Authorization: Bearer <ETLTV_UPLOAD_TOKEN>``

`end_reason` is one of the following:
- `map_change`
- `match_end` (the server restarted into warmup after a stopwatch map's second round)
- `stop` (``etltv stop``)
- `idle` (server empty)
- `quit` (the server quit, e.g. `rcon quit`)
- `shutdown` (the container was stopped)
- `disconnect` (the server dropped the slave)
- `interrupted` (left over from an unclean exit; it keeps its tag and map)

Any 2xx response marks the demo as uploaded, and `<demo>.uploaded` is written beside it. The local copy is kept.
Failed uploads are retried with a back-off, and one that keeps failing does not hold up the demos after it.
A demo refused with 400, 413, 415 or 422 is not retried: `<demo>.rejected` is written beside it with the response.
Uploads never hold up a restart: one cut off by a restart is retried after the next boot.

### Live recordings
Each recording is also sent to gibhub.gg while it is being written, so the match can be watched there as it is played.
``ETLTV_LIVE_URL=false`` turns that off, another URL sends it elsewhere. It has no switch per match: ``etltv stop``
ends it with the recording.

Request | Body | Answer
------- | ---- | ------
``POST <url>`` | JSON: `map`, `tag`, `started_at`, `server_ip`, `server_port`, `hostname` | `{"id", "length"}`. The same recording again gets the same id, and how much of it is there
``PATCH <url>/<id>`` with ``Upload-Offset: <n>`` | the bytes from there on, up to 1 MB | 2xx, or 409 with ``Upload-Offset: <length>`` when `n` is not the length
``POST <url>/<id>/end`` | JSON: `reason`, an `end_reason` as above | 2xx

All carry a bearer token: the public stats token for gibhub.gg, ``ETLTV_UPLOAD_TOKEN`` for another URL. Any other 4xx (except 408 and 429) ends the stream; after an
outage it goes on where it was. It never holds up the server, the recording or the finished demo's upload.

### ETLTV relay
With ``ETLTV_PUBLIC=true``, clients can connect to the relay on ``ETLTV_PORT`` to spectate. Publish that port, e.g.
``'27970:27970/udp'`` for a server on 27960. Spectators see both teams, the same as a shoutcaster. 

### Notes
- The slave takes one of the top ``SVETLTVMAXSLAVES`` client slots. If players fill those slots, it waits for one to free up.
- The slave joins with ``PASSWORD``. If `g_password` is changed at runtime, the slave can't join.
- An attached slave uses about 12% of a CPU core, whether or not anyone is playing: etlded runs a TV server at a fixed
  125 Hz and busy-polls the end of each frame. It runs 10 nice levels below the server, so the server always gets the
  core first, and it only runs while recording is armed and someone is on the server.
- ``SVETLTVPASSWORD`` defaults to the publicly known ``3tltv``. Anyone who knows it can attach their own ETLTV slave.
- To own the slave, the container's entrypoint stays PID 1 and runs `etlded` as its child. 

# Further examples: 
## watchtower integration
Automatic updates and restarts, ensuring servers are only restarted when no players are present.
By using watchtower's ``--enable-lifecycle-hooks`` and adding the following labels to your ET:L service.
The `autorestart` binary runs in one-shot mode when invoked as a lifecycle hook: it exits `0` (proceed with update) only if the player count is at or below `AUTORESTART_PLAYERS`, otherwise exits `1` (abort).

````yaml
  labels:
    - "com.centurylinklabs.watchtower.enable=true"
    - "com.centurylinklabs.watchtower.lifecycle.pre-update=/legacy/server/autorestart"

  watchtower:
    container_name: watchtower
    image: containrrr/watchtower
    command: --enable-lifecycle-hooks
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
    labels:
      - "com.centurylinklabs.watchtower.enable=false"
      - "com.watchtower=watchtower"
````

## ETL-Server Helper Script

The `etl-server` helper script provides a convenient way to manage your ET:Legacy server instances through simple commands. This utility is automatically installed when using the guided install script.

## Usage

```bash
etl-server [start|stop|restart|status|logs|rcon|update] [instance_number] [command]
```

### Available Commands
Command     | Description           | Example
----------- | --------------------- | --------------------------------------------------
``start`` 	| Start servers 	      | ``etl-server start`` or ``etl-server start 2``
``stop`` 	  | Stop servers 	        | ``etl-server stop`` or ``etl-server stop 1``
``restart`` | Restart servers 	    | ``etl-server restart`` ``or etl-server restart 2``
``status`` 	| Show server status 	  | ``etl-server status`` or ``etl-server status 1``
``logs`` 	  | Show live logs 	      | ``etl-server logs 2``
``rcon`` 	  | Execute RCON commands | ``etl-server rcon 2 map supply``
``update``  |	Update Docker images 	| ``etl-server update`` or ``etl-server update 2``

### Status  Information
The status command displays detailed information about your servers:
  * Container status and uptime
  * Server name and current map
  * Active players
  * Port configuration
  * Password settings

### Update Safety Features
The update command includes safety checks:
  * Checks for active players before updating
  * Warns if servers have players connected
  * Provides --force option for urgent updates
  * Shows detailed server state before update

### Examples
```bash
etl-server start            # Start all server instances
etl-server stop 2           # Stop specific instance
etl-server status           # View status of all servers
etl-server update 2         # Update specific instance (checks for players first)
etl-server update 2 --force # Force update even with active players
etl-server rcon 1 map radar # Execute RCON command on instance 1
etl-server logs 2           # View live logs for instance 2
```

### Notes
  * The script requires Docker and docker-compose to be installed
  * Multiple instance support is configured during initial setup
  * All commands respect the configuration in your settings.env file
  * Updates check for active players by default to prevent disruption