# Hotline 2.0: Web module spec

Part of Hotline 2.0. Every new thing built on top of the Hotline
protocol is Hotline 2.0 work, and every change is recorded here in
this shape: clear, concise, and fitting the spec.

## What it is

The `web` module for htln. One module that makes any htln server
web-capable: a relay plus the web client, in a single package.
Enable the module and the server serves browsers directly. No
separate relay container, no separate web host.

It replaces the current setup on hl.htln.fyi: the `hlrelay` Docker
container (image `ghcr.io/mishan/hxd-ng:latest`) and the web client
served by Caddy from `/srv/hl-web/chat/`. Both move into htln.

## The relay

A WebSocket front for the classic Hotline server, in Go, built
into htln. A browser cannot open a TCP connection, so the relay
carries WebSockets to the server: a client opens `/trtp` and speaks
the classic protocol inside it, byte for byte, and opens `/htxf`
for each file transfer. The server sees an ordinary client.
Nothing about the server changes.

This is our own implementation, written from the relay protocol
as documented. It is not a copy of hlrelay. The reference is
hxd-ng `docs/relay.md` and `hotline-ng-auth.md` §10.2, plus the
running relay spec in `HLRELAY_SPEC.md`. hxd-ng is GPL-2.0-or-
later, so its code (crates/hlrelay, about 1,300 lines of Rust)
is reference only for htln, which is MIT. The relay is a byte-
for-byte proxy: it never parses TRTP, it forwards bytes verbatim
and connects only to the server it fronts. That behavior is the
spec; the Go code is written from it.

Behavior, from the reference docs:

- Listens on loopback (127.0.0.1:5700 by default). A page served
  over https may only open wss://, so a reverse proxy in front
  holds the certificate and forwards WebSocket upgrades.
- `/trtp`: WebSocket upgrade, then each binary frame carries a
  classic byte stream. One socket is one upstream TCP connection
  to the server's classic port (5500).
- `/htxf`: WebSocket upgrade per file transfer, carried to the
  server's transfer port (5501). A transfer leaves from the same
  address as its control connection, which is the address the
  server binds the transfer reference to.
- `/.well-known/hotline`: discovery document, JSON. Returns the
  server name, the `ng` paths (`/htxf`, `/trtp`), and that
  identity is disabled. No `ng.ws`: this relay offers only the
  classic protocol.
- Limits: 512 sockets at once, 128 pending, 16 per address.
  Past the connection cap an upgrade is a 503. A client past
  its address limit is refused. Behind a trusted proxy, the
  forwarded header gives the real client address.
- Every relayed client arrives from the relay's address. The
  server's per-address connection limits count them all
  together, so the server must exempt the relay's address from
  its one-new-connection-per-2-seconds rule, or web users share
  one allowance. That exemption is a module config, not a
  core change.
- The relay never authenticates. The legacy server's own login
  is the only gate, exactly as on the classic ports.

## The web client

The module serves our own web client files over HTTP from htln
itself: the HTML, `app.js`, CSS, the icon archive, the embedded
Geneva 9 font, and the About banner. The client is our own code
(source in `workspace/hotline-2.0/web-client/`), so there is no
license question.

- The client is served at `/chat/`, the same path it lives at
  now, so existing links keep working.
- The client connects to the module's own `/trtp` endpoint on
  the same host. No separate relay address to configure.
- The Directory view still reads the public tracker listing,
  which the tracker module serves (see the tracker plan).

## Config

Module config, in the htln config file:

- `web.enabled`: on or off. Default on for a new install.
- `web.listen`: where the module listens, default
  `127.0.0.1:5700`. The reverse proxy (Caddy) reaches it here.
- `web.name`: the server name in discovery. A relay cannot ask
  the server its name, so it must be set. Defaults to the
  server's configured name.
- `web.max_connections`: 512. `web.max_pending`: 128.
  `web.max_per_address`: 16.
- `web.trusted_proxy`: addresses of proxies whose forwarded
  header is believed. Default 127.0.0.1 (Caddy on the host).

## Proxy mode

The relay also has a proxy mode, so the web client can log into
servers that run no relay of their own. The client tries a
server's own relay first, and if that fails it falls back to
our proxy relay, which dials that server's classic port for it.
See `RELAY_PROXY_SPEC.md` for the full design: the URL format
(`/proxy/trtp` and `/proxy/htxf` with a `host` and `port` query),
the port 5500 and public-host-only restrictions, and the limits.

- Config: `web.proxy_enabled`, default off. It appears as a
  toggle on the web module's settings page in the server control
  panel.
- Until the web module ships, a standalone service
  (`hl-proxy-relay`, in `tools/hl-proxy-relay/`, listening on
  127.0.0.1:5703) provides the proxy, with its own config file
  and `enabled` key. When the web module ships, the standalone
  service is retired and the module's relay gains the proxy
  paths and the setting. The client fallback does not change.

## Panel

The server control panel shows the web module in the Plugins
section: whether it is loaded, its listen address, its
connection counts, and a toggle. Disabling it stops serving
the client and the relay; the classic ports keep working.

## Migration from the current setup

1. Build htln with the web module. Deploy the binary to the
   Oracle box, replacing the Mobius binary.
2. Stop and remove the `hlrelay` Docker container.
3. Caddy keeps proxying `/trtp`, `/htxf`, and
   `/.well-known/hotline` to 127.0.0.1:5700, which is now htln
   itself instead of the container. No Caddy change.
4. Caddy stops serving `/chat/*` from `/srv/hl-web/chat/`.
   htln serves it. The files stay on disk as a rollback until
   the module is verified live.
5. Verify: discovery document, a WebSocket hello over
   wss://hl.htln.fyi/trtp, guest login, and the client loading
   at https://hl.htln.fyi/chat/.

## Rules

- The relay never parses TRTP. Bytes in, bytes out, verbatim.
- The module never touches the core's connection throttle
  except through the relay-address exemption in its own config.
- A web module failure must not stop htln from starting. htln
  logs it and starts without web capability.
- The web client files are served read-only. The module never
  writes to them.
- Credit: the relay design follows hxd-ng `docs/relay.md` and
  `hotline-ng-auth.md` §10.2 by Misha Nasledov, GPL-2.0-or-
  later, studied as a reference. The Go implementation is our
  own. Add this credit to the hl.htln.fyi Credits panel when
  the module ships.

## History

- 2026-12-07: spec written, after studying hxd-ng
  `docs/relay.md` and the hlrelay crate (crates/hlrelay).
  Awaiting Joshua's review before any code.
- 2026-12-08: proxy mode specified in `RELAY_PROXY_SPEC.md`.
  A standalone proxy service (`hl-proxy-relay`) is the interim
  implementation, to be folded into this module's relay.
