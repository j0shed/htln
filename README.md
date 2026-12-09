# htln

htln is a Hotline server in Go: the Hotline core plus built-in service modules, in one binary. It runs a classic Hotline server on the standard ports, and the same process can also serve Carracho and KDX clients, answer as a Gemini bot in public chat, and expose the server over plain HTTP for clients that cannot speak the Hotline wire protocol.

htln is a fork of [Mobius](https://github.com/jhalter/mobius) by jhalter, MIT licensed. The Hotline core is Mobius, kept close to upstream. Everything new in htln lives in modules, not in the core. The binary is still named `mobius-hotline-server`.

htln is the server at the center of [Hotline 2.0](https://hotline2.com), the community effort to keep Hotline alive. The live server runs at `hl.htln.fyi`.

## How htln differs from Mobius

- **Service modules.** Carracho, KDX, Gemini, the HTTP relay, and server control are built-in modules with their own listeners, settings, and API routes. They are toggled in `config.yaml` and never patch the core. See [Modules](#modules).
- **Banner version gate.** The server banner (tran 122) is sent only to clients reporting version 151 or later (Hotline 1.5.1). Older clients and clients that report no version get no banner, as the protocol requires.
- **Private chat lifecycle.** Joining a chat that does not exist returns an error instead of failing the connection. A chat is destroyed when its last member leaves, and disconnecting removes a client from every chat it joined.
- **Service accounts and presence.** A module can declare a service account, which the core provisions and announces in the user list like an ordinary login, so bots are seen. The Gemini bot uses this: it appears in the user list with the bot icon.
- **Broadcast policy.** The admin chooses where server broadcasts appear: in the bell/tasks list, as lines in chat, or both. The policy is read live from `config.yaml`, so a save takes effect without a restart.

Everything else in the Hotline core, file handling, news, and the admin API behaves as in Mobius, except where this guide says otherwise.

## Modules

htln has a two-tier plugin system. Tier 1 is built-in modules: Go packages compiled into htln and toggled by config. Tier 2 is an external add-on API for add-ons written as separate processes; it is designed in `specs/PLUGIN_SYSTEM_SPEC.md` and not built yet. A module that fails to load is logged and skipped, and htln starts without it.

| Module | Version | Provides | What it does |
| --- | --- | --- | --- |
| `server-control` | 1.0.0 | server control | Broadcast, broadcast policy, and the loaded module list over the HTTP API |
| `carracho` | 0.1.0 | carracho | Carracho server for classic Carracho clients, bridged into Hotline public chat |
| `kdx` | 0.1.0 | protocol | KDX server for new-generation KDX clients, bridged to Hotline chat and presence |
| `gemini` | 0.1.0 | gemini | Gemini bot that answers `@Gemini` and `@G` mentions in public chat |
| `http-relay` | 0.1.0 | http-relay | HTTP/REST bridge to the Hotline server for clients that cannot speak WebSocket or raw TCP |

Modules are enabled by default. To disable one, add a `Modules` map to `config.yaml`:

```yaml
Modules:
  gemini: false
```

A module absent from the map is enabled. Changing the module list needs a server restart. `GET /api/v1/modules` lists every registered module, its version, and whether it is loaded.

### server-control

Server control functions over the HTTP API. It adds `POST /api/v1/broadcast` (send a server message to all connected clients), `GET /api/v1/broadcast-policy` (read the broadcast policy), and `GET /api/v1/modules` (list modules). The broadcast policy itself lives in `config.yaml` as `BroadcastShowInBell` and `BroadcastShowInChat`, both default true, and is read live, so no restart is needed to change it.

### carracho

Runs a Carracho server on TCP 6700 (default) for classic Carracho clients. A Carracho client logs in with a Hotline account, joins the Public channel, and chats with Hotline clients in the same public chat. The Carracho wire format was written clean-room from the reconstructed classic protocol; see the credits at the end of this guide.

Config section `Carracho`:

```yaml
Carracho:
  ListenAddr: ":6700"
  AdvertisedHost: "carracho.example.com:6700"
  CredentialFile: "carracho-credentials.json"
  MOTD: ""
  MaxConnections: 1024
  MaxPerIP: 8
  ListOnTracker: false
  TrackerHost: "carracho.istation.pw:6702"
  TrackerName: ""
  TrackerDescription: ""
  TrackerUseOverall: true
```

`CredentialFile` is the Carracho credential store (JSON, mode 0600). When `ListOnTracker` is true, the server lists itself on the Carracho tracker at `TrackerHost`. `TrackerName` and `TrackerDescription` override the overall server name and description on the tracker; when `TrackerUseOverall` is true (the default), the overall name and description are used. API: `GET /api/v1/carracho/status`, `GET /api/v1/carracho/credentials`, `POST /api/v1/carracho/credentials`, `DELETE /api/v1/carracho/credentials/{login}`.

### kdx

Runs a KDX server on TCP 10700 (default) for new-generation KDX clients (protocol v2, TLS 1.3, SCRAM login). KDX clients log in and see the same server, the same users, and the same public chat as Hotline clients on the same server. KDX has no central tracker: when `ListOnTracker` is true and a public host is set, the server answers directory requests listing itself as the single entry.

Config section `KDX`:

```yaml
KDX:
  ListenAddr: ":10700"
  AdvertisedHost: "kdx.example.com:10700"
  CertFile: ""
  KeyFile: ""
  CredentialFile: "kdx-credentials.json"
  AdminUser: ""
  AdminPassword: ""
  GuestLogin: false
  MOTD: ""
  MaxConnections: 1024
  MaxPerIP: 8
  ListOnTracker: false
  TrackerName: ""
  TrackerDescription: ""
  TrackerUseOverall: true
```

When `CertFile` and `KeyFile` are empty, the module generates a self-signed development certificate. `AdminUser` and `AdminPassword` bootstrap an admin account once, on an empty credential file; the module refuses all logins until an admin exists. Guest login is off by default. API: `GET /api/v1/kdx/status`.

### gemini

A Gemini bot in public chat. It answers one chat line when it mentions `@Gemini` or `@G`. It appears in the user list as `Gemini` with the bot icon (168) through a core-provisioned service account, so it is seen like any other user. It has no login and no password; the core generates a fresh password for the account on every module start and never writes it to disk.

Config section `Gemini`:

```yaml
Gemini:
  ApiKey: ""
  OAuthClientId: ""
  OAuthClientSecret: ""
  OAuthTokenFile: ""
  Model: "gemini-3.8-flash"
```

Set `ApiKey` from Google AI Studio for the API key path, or fill in the OAuth fields for Log in with Google. The API key path needs no Google Cloud project. API: `GET /api/v1/gemini/status`, `POST /api/v1/gemini/oauth/exchange`.

Cost note: free tier available, paid from $0.10/$0.40 per 1M tokens. See [Gemini API pricing](https://ai.google.dev/gemini-api/docs/pricing).

### http-relay

An HTTP/REST bridge to the Hotline server for clients that cannot speak WebSocket or raw TCP, such as agents and scripts. It listens on `127.0.0.1:5704` by default and dials the Hotline server on `127.0.0.1:5500`. Sessions expire after 300 seconds idle. Guest login is `guest` with an empty password.

Config section `HttpRelay`:

```yaml
HttpRelay:
  ListenAddr: "127.0.0.1:5704"
  HotlineAddr: "127.0.0.1:5500"
  SessionTimeout: 300
  MaxSessions: 128
  MaxSessionsPerIP: 8
  MaxUploadBytes: 536870912
```

Its API is separate from the Mobius API and is documented in `api-relay.yaml`: create and delete sessions, list users, send and poll chat, send and read private messages, list files, upload, and download with resume. The web client and other HTTP clients use this bridge.

## Installation

htln publishes no prebuilt binary, Docker image, or Homebrew tap yet. Build from source.

1. Install [Go](https://go.dev) 1.27.3 or later.
2. Clone this repository and build:

```bash
git clone https://github.com/j0shed/htln.git
cd htln
make server
```

This produces `mobius-hotline-server` in the repository root. Run the tests with `go test ./...`.

## Server configuration

### Configuration directory

htln stores its configuration and server state in a directory tree:

```
config
├── Agreement.txt
├── Files
│   └── About This Area.txt
├── MessageBoard.txt
├── ThreadedNews.yaml
├── Users
│   ├── admin.yaml
│   └── guest.yaml
├── banner.jpg
└── config.yaml
```

Generate it with `-init`:

```bash
./mobius-hotline-server -init -config config
```

The default configuration is embedded in the binary. Point the server at the directory with `-config` on later runs.

Within the directory, some files are meant to be edited and others are not.

- Edit: `Agreement.txt` (the server agreement sent to users after they join), `Files` (the file library), `banner.jpg` (the server banner), `config.yaml` (server name, description, modules, tracker registration).
- Do not edit by hand outside special circumstances: `MessageBoard.txt` (the flat message board), `ThreadedNews.yaml` (threaded news), `Users` (account files).

### config.yaml

The keys that matter most:

| Key | What it does |
| --- | --- |
| `Name`, `Description` | Server name and description, used for tracker registration. Required. |
| `TrackerName`, `TrackerDescription`, `TrackerUseOverall` | Name and description listed on trackers. Stored for the future Hotline module; the live Hotline tracker registration still uses `Name` and `Description`. Empty means use the overall values. |
| `BroadcastShowInBell`, `BroadcastShowInChat` | Where server broadcasts appear. Both default true. Read live, no restart needed. |
| `BannerFile`, `BannerDirectory` | Server banner image, or a directory of banners with one chosen per session. See [Server banners](#server-banners). |
| `FileRoot` | Path to the file library. Required. |
| `EnableTrackerRegistration`, `Trackers` | Register with Hotline trackers. `Trackers` is a list of `hostname:port` entries, with an optional `:password`. |
| `NewsDelimiter`, `NewsDateFormat` | Flat news post formatting. |
| `MaxDownloads`, `MaxDownloadsPerClient`, `MaxConnectionsPerIP` | Present in the default config but currently unimplemented. Setting them has no effect. |
| `PreserveResourceForks` | Preserve file info and resource forks in sidecar files for files uploaded by Macintosh clients. |
| `IgnoreFiles` | Regular expressions filtering files out of the file list. |
| `EnableBonjour` | Announce the server on the local network with Bonjour. |
| `Encoding` | `macintosh` (default) or `utf8`. Encoding for filesystem names and server-generated feed news. |
| `NewsFeeds` | RSS or Atom feeds imported into threaded news categories. See [Feed-backed threaded news](#feed-backed-threaded-news). |
| `Modules` | Per-module enable switches. A module absent from the map is enabled. |
| `KDX`, `Carracho`, `HttpRelay`, `Gemini` | Per-module settings. See [Modules](#modules). |

### User accounts

The default installation includes two users:

- `guest` (no password)
- `admin` (default password `admin`)

Change the admin password before opening the server to anyone. Manage accounts from a Hotline client; avoid editing the files under `Users` by hand.

The `FileRoot` field in an account YAML file is the exception: it assigns that account a separate file library. An empty value inherits the global `FileRoot`. With the default `os` file store, a relative value is resolved from the config directory and an absolute value is used as-is. Restart the server after changing this field manually.

### Server banners

`BannerFile` serves one banner. To choose a random banner for each client session, add `BannerDirectory`:

```yaml
BannerFile: "banner.jpg"
BannerDirectory: "banners"
```

Create the directory and place JPEG or GIF banners inside it. Absolute paths are also accepted. The server loads readable, nonempty `.jpg`, `.jpeg`, and `.gif` files from that directory's immediate contents. Hidden files, subdirectories, and symlinks are skipped. Keep each image within the 262,140-byte client limit; the standard banner size is 468 x 60 pixels.

When `BannerDirectory` is set, it takes precedence over `BannerFile`. Each session gets an equally likely choice and keeps that image for repeat downloads. If the directory is missing, unreadable, or contains no usable images, the server logs a warning and uses `BannerFile`. After adding, removing, or replacing images, send SIGHUP or use `POST /api/v1/reload`. Restart after changing `BannerDirectory` or `BannerFile` in `config.yaml`.

The banner is sent only to clients reporting version 151 or later. Older clients get no banner.

### Feed-backed threaded news

A `NewsFeeds` configuration imports RSS or Atom entries into an existing ordinary news category, including Sparkle appcasts and GitHub release feeds:

```yaml
NewsFeeds:
  - CategoryPath: ["Software Updates", "Afterglow"]
    URL: "https://morphing.cloud/afterglow/appcast.xml"
```

The full target path must already exist as an ordinary category. Whenever a client opens it, htln checks the source and saves new entries as ordinary root articles in `ThreadedNews.yaml`. Existing entries are never rewritten, and deleted imports stay deleted. Feed failures are logged while the current local articles remain available. See [Feed-backed threaded news](docs/feed-backed-news.md) for the full administrator guide. Changes to `NewsFeeds` require restarting the server.

## Run the server

By default the server listens on ports 5500/5501 of all interfaces, with TLS on 5600/5601, and info level logging to STDOUT. Use `-h` for the full option list:

```
$ mobius-hotline-server -h
Usage of mobius-hotline-server:
  -api-addr string
    	Enable HTTP API endpoint on address and port
  -api-key string
    	API key required for HTTP API authentication
  -bind int
    	Base Hotline server port.  File transfer port is base port + 1. (default 5500)
  -config string
    	Path to config root (default "config")
  -file-store string
    	File library storage backend: os (default), memory, or r2 (Cloudflare R2, configured via R2_* env vars) (default "os")
  -init
    	Populate the config dir with default configuration
  -interface string
    	IP addr of interface to listen on.  Defaults to all interfaces.
  -log-file string
    	Path to log file
  -log-level string
    	Log level (default "info")
  -redis-addr string
    	Redis server address for API features
  -redis-db int
    	Redis DB number, defaults to 0
  -redis-password string
    	Redis password, if required
  -tls-cert string
    	Path to TLS certificate file
  -tls-key string
    	Path to TLS key file
  -tls-port int
    	Base TLS port. TLS file transfer port is base + 1. (default 5600)
  -version
    	Print version and exit
```

To run as a systemd service, refer to the sample unit file: [mobius-hotline-server.service](https://github.com/j0shed/htln/blob/master/cmd/mobius-hotline-server/mobius-hotline-server.service)

Connection logs carry `remote_addr` (IP and source port) so events for one connection can be correlated. Each connection ends with a `Connection closed` summary containing its last stage, whether the handshake and authentication completed, how many requests were received and handled, how long it lasted, and why it closed. After login, each request is logged with its operation name, transaction id, and transaction type. Payloads and passwords are never included in these diagnostics.

## File storage

By default the file library is stored on the server's local disk. The `-file-store` flag selects an alternate backend:

- `os` (default), local filesystem
- `memory`, in-memory, non-persistent (for testing)
- `r2`, [Cloudflare R2](docs/r2-file-store.md) object storage

See [docs/r2-file-store.md](docs/r2-file-store.md) for R2 setup instructions.

## HTTP API

The server includes an optional HTTP API for server administration and user management, plus the routes each module adds. The full reference is in the [OpenAPI specification](api.yaml) and in `specs/API_REFERENCE.md`.

To enable it, use `--api-addr` with an IP and port:

```bash
mobius-hotline-server --api-addr=127.0.0.1:5603
```

To require authentication, set `--api-key` and send it in the `X-API-Key` header:

```bash
curl -H "X-API-Key: your-secret-key" localhost:5603/api/v1/stats
```

Endpoints:

- User management: `GET /api/v1/online`, `POST /api/v1/ban`, `POST /api/v1/unban`, `GET /api/v1/banned/ips`, `GET /api/v1/banned/usernames`, `GET /api/v1/banned/nicknames`
- Server administration: `GET /api/v1/stats`, `POST /api/v1/reload`, `POST /api/v1/shutdown`
- Server control (module): `POST /api/v1/broadcast`, `GET /api/v1/broadcast-policy`, `GET /api/v1/modules`
- Carracho (module): `GET /api/v1/carracho/status`, `GET /api/v1/carracho/credentials`, `POST /api/v1/carracho/credentials`, `DELETE /api/v1/carracho/credentials/{login}`
- KDX (module): `GET /api/v1/kdx/status`
- Gemini (module): `GET /api/v1/gemini/status`, `POST /api/v1/gemini/oauth/exchange`

The HTTP relay module runs its own API on its own port, documented in `api-relay.yaml`: sessions, users, chat, private messages, and files.

## Writing a module

The modules API is open. Anyone can build a module for htln. The path that exists today is Tier 1: write a Go package under `internal/htln/modules/`, register it with the registry, and compile it into htln. A module declares its name, version, description, settings, and routes; it never patches the core; if it fails to load, htln starts without it. Tier 2, external add-ons as separate processes over an add-on API, is designed in `specs/PLUGIN_SYSTEM_SPEC.md` and not built yet. That spec is the whole interface a module author needs.

## Specs and related projects

The specs in this repository live in `specs/`: the plugin system, the web module, the WebSocket relay, tracker research, and the web client. The full published spec index, including the module specs and the API reference, is at [https://hl.htln.fyi/specs/](https://hl.htln.fyi/specs/).

Related Hotline 2.0 projects, each its own repository:

- [htln-clnt](https://github.com/j0shed/htln-clnt), the web client and the one home for all htln client ports and platforms. Static files; it reaches Hotline servers through a relay.
- [htln-trk](https://github.com/j0shed/htln-trk), the standalone tracker service. Built, not deployed yet. Running a tracker is separate from running htln: service modules list themselves on a tracker, but htln does not run one.
- The proxy relay is a standalone `hl-proxy-relay` service, off by default, that lets the web client log into Hotline servers without their own relay. See `RELAY_PROXY_SPEC.md` in the published specs.

## Credits

htln is a fork of [Mobius](https://github.com/jhalter/mobius) by jhalter, MIT licensed. The Hotline core, the file stores, the admin API, the banner system, and feed-backed news are Mobius work, kept and built on here.

The Carracho wire protocol was studied from the reconstructed classic protocol in [ProfDrLuigi/Carracho](https://github.com/ProfDrLuigi/Carracho) and the HLWiki Carracho protocol page. The implementation here is clean-room Go; no code was copied. The KDX protocol was studied from the from-scratch Rust rebuild [iamkhayyam/kdx-hotline](https://github.com/iamkhayyam/kdx-hotline). The full record of code used and inspected, per spec, is in the specs linked above and in the Credits panel at [https://hl.htln.fyi/](https://hl.htln.fyi/).
