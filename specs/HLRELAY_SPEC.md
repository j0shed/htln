# Hotline 2.0: Web relay spec

Part of Hotline 2.0. Follows `hxd-ng` `docs/relay.md` and
`docs/hotline-ng-auth.md` §5, §7.3, §7.4, §10.2. The reference
implementation is used as-is; this spec records how it runs here.

## What it is

`hlrelay` is a WebSocket front for the classic Hotline server. A
browser cannot open a TCP connection, so the relay carries WebSockets
to Mobius: a client opens `/trtp` and speaks the classic protocol
inside it, byte for byte, and opens `/htxf` for each file transfer.
Mobius sees an ordinary client. Nothing about Mobius changes.

Result: `https://hl.htln.fyi/` is a web-accessible Hotline server
as well as a classic one.

## How it runs

- Container `hlrelay`, image `ghcr.io/mishan/hxd-ng:latest`
  (digest `sha256:e434bbe0...`, pulled 2026-12-07).
  `--network host`, `--restart unless-stopped`.
- Upstream `127.0.0.1:5500`, transfers `127.0.0.1:5501`.
  Listens on `127.0.0.1:5700` only.
- Name in discovery: `Hotline 2.0`. A relay cannot ask the
  server its name, so it must be set.
- Trusted proxy `127.0.0.1` (Caddy on the host), so per-address
  limits count real clients, not Caddy.
- Limits: 512 sockets at once, 128 pending, 16 per address.
- No volume. The relay holds no state and no account table.

## Discovery

`GET /.well-known/hotline` returns:

```json
{"identity":{"enabled":false},"name":"Hotline 2.0",
 "ng":{"htxf":"/htxf","trtp":"/trtp"},
 "registrar":null,"server_key":null,"v":1}
```

No `ng.ws`: this relay offers only the classic protocol, which
is complete per §10.2. `identity.enabled` is false and
`association` is `none`: the relay does not authenticate. The
legacy server's own login is the only gate, exactly as on the
classic ports.

## Caddy

In the `hl.htln.fyi` block, before the catch-all:

```
handle /.well-known/hotline { reverse_proxy 127.0.0.1:5700 }
handle /trtp                 { reverse_proxy 127.0.0.1:5700 }
handle /htxf                 { reverse_proxy 127.0.0.1:5700 }
handle /                    { root * /srv/hl-web; file_server }
handle /logo.png            { root * /srv/hl-web; file_server }
handle /favicon.ico         { root * /srv/hl-web; file_server }
```

`handle`, not `handle_path`: the path must reach the relay
unstripped. Caddy terminates TLS and forwards WebSocket upgrades.

## Landing page

`/` serves a short landing page, not the catch-all 404: the
server name, how to connect (hl.htln.fyi port 5500, Hotline
Navigator link, relay discovery link), and that guest login is
open. Source: `workspace/hotline-2.0/site-hl/index.html`, served
from `/srv/hl-web/index.html` on the box. Footer follows the
house format: Shear LLC, Terms and Policies, StruK Media.
Redesigned 2026-12-07 to match the user manager page: the same
classic Hotline server window (grey and beige, blue gradient
title bar, blue H globe logo at /logo.png, favicon at
/favicon.ico). The logo links home. Outbound links open in a new
tab. Backup of the previous page:
`/srv/hl-web/index.html.bak-20261207`. Both the server and the
manager are listed on Projekt (Stager jobs 2026-12-07).

## Rules and limits, verified

- Every relayed client arrives from the relay's address. Mobius
  allows one new connection per 2 seconds per IP, so ALL web
  users share that one allowance. Two people connecting in the
  same 2 seconds: the second one's upstream dial is refused and
  the WebSocket fails. The client should retry. Each `/htxf`
  transfer is also a new upstream connection under the same
  throttle. Mobius has no config knob to exempt the relay; that
  would take a code change to Mobius itself.
- One socket is one upstream connection. A transfer leaves from
  the same relay address as its control connection, which is the
  address Mobius binds the transfer reference to.
- The relay never parses TRTP. It forwards bytes verbatim and
  connects only to the server it fronts.
- Docker on the box: the `ubuntu` user cannot reach the daemon
  socket. Run Docker commands with `sudo`.

## Test

2026-12-07, from the box over `wss://hl.htln.fyi/trtp`: upgrade
101, TRTP hello answered err 0, guest login answered type 0 err 0
with server name `Hotline 2.0`, then access (354) and agreement
(109). PASS. A test from the Muse sandbox fails at the TLS
handshake because the sandbox egress intercepts the address;
the public path is proven by the box test and by the discovery
document fetched over the public internet.
