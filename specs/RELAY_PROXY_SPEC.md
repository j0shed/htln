# Hotline 2.0: Relay proxy spec

Part of Hotline 2.0. Every new thing built on top of the Hotline
protocol is Hotline 2.0 work, and every change is recorded here in
this shape: clear, concise, and fitting the spec.

## What it is

A proxy mode for the Hotline web relay. A browser cannot open a
raw TCP connection, so the web client can only reach Hotline
servers that run a web relay of their own. Most servers do not.
The proxy relay lets the web client log into those servers anyway:
the client connects to our relay, names the server it wants, and
the relay opens a TCP connection to that server and forwards the
Hotline bytes both ways.

It is an option the server host can turn on and off. Off by
default. When off, the proxy endpoints refuse every connection
and the client behaves exactly as it did before: it tries the
server's own relay, and if that fails it says the server has no
web relay to connect through.

## The problem

The web client connects to a server through a WebSocket relay.
Our server has one (hlrelay at wss://hl.htln.fyi/trtp). Other
servers are tried at wss://<address>/hub/, which only works if
that server runs a relay. Almost none do. The Directory lists
over a hundred servers, and from the browser nearly all of them
are unreachable. The protocol is the same everywhere, so the
only missing piece is a TCP connection, and the browser cannot
make one. The relay can.

## Design

The proxy relay is a WebSocket-to-TCP proxy. It accepts a target
host and port in the WebSocket URL, opens a TCP connection to
that target, and forwards bytes in both directions, verbatim.
It never parses TRTP. It never authenticates. The target
server's own login is the only gate, exactly as on the classic
ports.

- `/proxy/trtp`: WebSocket upgrade, then each binary frame
  carries a classic byte stream. One socket is one upstream TCP
  connection to the target's classic port.
- `/proxy/htxf`: WebSocket upgrade per transfer, carried to the
  target's transfer port (classic port plus 1). A transfer leaves
  from the same address as its control connection, which is the
  address the server binds the transfer reference to.
- The `port` query parameter is always the server's classic
  port. For `/proxy/trtp` the proxy dials host:port. For
  `/proxy/htxf` it dials host:(port plus 1). The client passes
  the same port in both cases.

URL format, query form:

- Control: `wss://hl.htln.fyi/proxy/trtp?host=<host>&port=<port>`
- Transfer: `wss://hl.htln.fyi/proxy/htxf?host=<host>&port=<port>`

The query form was chosen over a path form because the target
is a parameter of the proxy, not a resource on this host, and
because the client already builds the transfer URL from the
control URL by replacing the path, which works the same way
with a query attached.

## The on/off option

The proxy is a setting, not a permanent service. A host of the
server (or of the plugin, once this lives in the web module)
turns it on and off.

- Standalone service config key: `enabled`, in
  `/home/ubuntu/hl-proxy-relay.json`. Default `false` (off).
- The toggle lives in the user manager page (the server control
  panel) at https://hl.htln.fyi/usermgr/, in the Server Control
  area, under Proxy Relay. It shows the current state (on or off,
  and the connection count) and a checkbox to enable or disable
  it. This is a plugin setting, the interim form of the toggle
  until plugin Phase 2 builds the proper Plugins section. Do
  not edit the config file by hand to turn it on; use the page.
  Saving the toggle backs up the config, writes the new state,
  restarts the proxy relay service, and checks the health
  endpoint before reporting the result.
- Web module config key (future): `web.proxy_enabled`, in the
  htln config file. Default `false` (off). It appears as a
  toggle on the web module's settings page in the server control
  panel.
- When off, the proxy endpoints refuse every connection before
  the WebSocket upgrade, with HTTP 503 and a short body saying
  the proxy is disabled. The client sees a failed socket and
  falls back to the old behavior.
- Turning it on or off takes a service restart (standalone) or
  a module reload (web module). The client needs no change; it
  tries the proxy and the proxy either accepts or refuses.

## Security

A relay that proxies to any host and port is an open proxy, and
open proxies get abused for port scanning and for reaching
services that should not be public. So the proxy is locked to
Hotline only, and the limits are enforced in code, not just in
this spec.

- Port: the `port` parameter must be 5500, the classic Hotline
  port. Anything else is refused with HTTP 400. The transfer
  port is then 5501 by construction. There is no way to ask the
  proxy to dial any other port.
- Host: the `host` parameter must be a public hostname or IP.
  The proxy resolves it and rejects the request if it is
  empty, if it is `localhost` or ends in `.localhost`, if it is
  a loopback address (127.0.0.0/8, ::1), a private RFC1918
  address (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, fc00::/7),
  a link-local address (169.254.0.0/16, fe80::/10), a multicast
  address, or an unspecified address (0.0.0.0, ::). If a hostname
  resolves to several addresses and any one of them is denied,
  the whole request is refused. This blocks DNS rebinding, where
  one record is public and another points inside.
- Limits: 128 proxied sockets at once, 8 per client address.
  Past the cap an upgrade is a 503. Dial timeout 10 seconds.
  Idle timeout 10 minutes with no traffic in either direction.
  Behind a trusted proxy, the forwarded header gives the real
  client address. The proxy logs every connect, disconnect,
  and refusal with the reason.
- Every proxied client arrives at the target from the relay's
  address. The target server's per-address connection limits
  count them all together, so all web users on one target share
  that server's one-new-connection-per-2-seconds allowance. That
  is a real ceiling at scale, and it is the same ceiling the
  single-server relay already has.

## Web client fallback

The client tries the server's own relay first, exactly as it
does now, and only falls back to the proxy when that fails.

1. Non-default server: try `wss://<address>/hub/` first.
2. If the socket closes before login completes (the same
   watchdog that already shows the relay notice), try the proxy:
   `wss://hl.htln.fyi/proxy/trtp?host=<address>&port=<port>`.
3. If the proxy connection also closes before login completes,
   show the existing notice: the server has no web relay to
   connect through, naming both URLs tried.
4. The default server (hl.htln.fyi) is unchanged. It uses
   `wss://hl.htln.fyi/trtp` directly and never goes through
   the proxy.
5. The banner download (`/htxf`) follows the control
   connection: if the control went through the proxy, the data
   connection uses the proxy `/htxf` URL with the same target.
   The banner still loads over the Hotline protocol, never
   over HTTP.
6. The proxy attempt is per connection, not saved. The server
   entry in the Servers list keeps its own relay URL, so a
   server that later gains a relay is tried directly first
   again.

## Current implementation

A standalone service, `hl-proxy-relay`, in Go, clean-room from
the documented TRTP and WebSocket behavior. It listens on
loopback (127.0.0.1:5703). Caddy proxies `/proxy/trtp` and
`/proxy/htxf` to it. It is the interim implementation until the
proxy mode is folded into the web module relay.

## Future home

The proxy mode becomes part of the web module relay in htln.
When the web module ships, the standalone service is retired:
the web module's relay gains the `/proxy/trtp` and
`/proxy/htxf` paths, the `web.proxy_enabled` setting, and the
same host and port restrictions. The client fallback does not
change. The standalone service exists so relay-less servers are
reachable from the web client now, without waiting for the web
module.

## Rules

- The proxy never parses TRTP. Bytes in, bytes out, verbatim.
- The proxy never writes to the web client files and never
  touches the core server.
- The proxy is off by default, in the standalone service and
  in the web module.
- A proxy failure must not stop the web client or the server
  from working. The client falls back to the old notice.
- Credit: the relay design follows hxd-ng `docs/relay.md` and
  `hotline-ng-auth.md` section 10.2 by Misha Nasledov,
  GPL-2.0-or-later, studied as a reference. The Go
  implementation is our own. The proxy mode is our own design
  on top of that relay behavior.

## History

- 2026-12-07: spec written, standalone service built and
  deployed off by default, web client fallback shipped.
  Awaiting Joshua turning the proxy on.
- 2026-12-08: proxy toggle added to the user manager page
  (Server Control, Proxy Relay). The config file edit is no
  longer the way to turn it on; the page is. The toggle is
  left off.
