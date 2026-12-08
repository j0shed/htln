# Hotline 2.0: Plugin system spec

Part of Hotline 2.0. Every new thing built on top of the Hotline
protocol is Hotline 2.0 work, and every change is recorded here in
this shape: clear, concise, and fitting the spec.

## What it is

A two-tier plugin system for htln (the Mobius fork, renamed).
Tier 1 is built-in modules we made, compiled into htln and toggled
by config. Tier 2 is an API that lets anyone write and import their
own add-on as a separate process, without rebuilding htln.
Both tiers are managed from the server control panel at
https://hl.htln.fyi/usermgr/.

This exists because Mobius has no plugin system. The only Hotline
2.0 code in the fork so far is the broadcast endpoint (POST
/api/v1/broadcast, 34 lines in internal/mobius/api.go, Dec 7 2026),
patched directly into the core because there was nowhere else to
put it. That is the problem this spec fixes. No further Hotline
2.0 feature goes into the core. It goes into a module or an
external add-on.

## Tier 1: built-in modules

- A module is a Go package compiled into htln. It registers itself
  in a module registry at startup: name, version, description,
  what it provides (protocol, tracker, server control, etc.).
- Modules are enabled or disabled in the htln config file. A
  disabled module is not loaded. Changing the list needs a server
  restart, same as accounts.
- The server control panel lists every built-in module, shows
  whether it is loaded, and lets an admin enable or disable it.
  The panel edits the config and restarts htln, then reports the
  loaded module list.
- Official modules, shipped with htln:
  - `hotline`: the Hotline 1.x protocol itself (always on).
  - `hotline2`: the Hotline 2.0 proprietary protocol.
  - `tracker-hotline`: HTRK v1/v2/v3 listing and v1/v3
    registration, plus the BigRedH JSON source. Makes htln a
    Hotline tracker. The tracker runs on the same host as the
    server (TCP 5498 for listing, UDP 5499 for registration),
    so it is reachable at the server's address and at any
    other domain or subdomain pointed at that host. It has its
    own settings page, including "List my server on my
    tracker".
  - `tracker-kdx`: the new KDX tracker protocol client.
  - `tracker-carracho`: Classic Carracho tracker support, once
    its wire format is documented.
  - `server-control`: broadcast, and other server control
    functions. The broadcast endpoint moves here from api.go
    as the first migration.
  - `web`: the web capability package. A relay plus the web
    client, in one module. The relay carries the classic TRTP
    wire byte for byte over WebSocket, so a browser can talk to
    the server; the module also serves our own web client files
    over HTTP from htln itself. Enable the module and the server
    is web-capable with a built-in web client. No separate relay
    container, no separate web host. The relay is our own Go
    implementation, written from studying the wire protocol,
    not a copy of hlrelay: hxd-ng has no license at its repo
    root, so its code cannot be copied. The web client is our
    own code and ships in the module.
- A module never patches the core to add itself. It hooks into
  htln through the registry: it declares the transactions it
  handles, the API routes it adds, and the events it listens to.
  The core calls the module; the module does not edit the core.

## Tier 2: external add-ons via API

- An external add-on is a separate process (any language) or a
  script. It talks to htln over a local HTTP API, the Add-on API,
  on 127.0.0.1:5702. It does not run inside htln and does not need
  htln to be rebuilt.
- Auth: each add-on gets an API key, stored in a file the panel
  manages. The key is sent as a header. An add-on with no key or
  a wrong key gets nothing.
- What an add-on can do:
  - Subscribe to events: user joins, user leaves, chat message,
    file upload, file download, news post, board post. Events are
    delivered as JSON over HTTP POST to the add-on's callback URL,
    or over a long-lived connection the add-on opens.
  - Call server functions: broadcast a chat message, send a
    server message, kick a user, list online users, list files.
    Each function is a POST to the Add-on API.
  - Register a command: the add-on can add a chat command (for
    example `/stats`) that htln routes to it.
- What an add-on cannot do: it cannot read passwords or password
  hashes, cannot read other add-ons' keys, cannot touch the core
  config, and cannot load code into htln. It is a separate
  process; if it crashes, htln keeps running.
- The panel lists external add-ons: name, status (running,
  stopped, unreachable), the events it subscribes to, and its key.
  An admin can add an add-on (name, callback URL, events), remove
  one, or revoke its key. Removing an add-on stops its events and
  its commands.
- This follows the blueprint's Listener API Protocol (LAP) idea,
  plugins on a local port. It is the same pattern as the user
  manager and tracker proxy, which are separate processes talking
  to the server over its API.

## Server control panel

- The panel gains a Plugins section below Server Control, on the
  same page, same Near session, no second login.
- It shows two lists: built-in modules (name, version, loaded or
  not, description) and external add-ons (name, status, events).
- Enabling or disabling a built-in module edits the htln config
  and restarts htln, then shows the loaded list. Adding or
  removing an external add-on takes effect without a restart.
- The panel never shows an API key after creation. A key is shown
  once, when the add-on is created, and then only as a hint of
  its last few characters.

## Plugin settings pages

- Every plugin gets its own settings page, reached from the
  Plugins section. The page shows only that plugin's settings.
- A plugin declares its settings in the module registry: each
  setting has a name, a type (checkbox, text, number, list), a
  default, and a short description. The panel renders the page
  from that declaration. A plugin never writes its own panel
  HTML.
- Changing a plugin's settings saves them to the htln config
  and restarts htln if the plugin needs a restart to apply
  them, or applies them live if it does not. The plugin says
  which in its declaration.
- Tracker plugin settings include "List my server on my
  tracker", a checkbox. When checked, the server registers
  itself with its own built-in tracker automatically. There is
  no need to add your own tracker address to the trackers list
  in config. When unchecked, the server does not list itself
  on its own tracker, and listing it takes a manual entry in
  the trackers list like any other tracker.

## Rules

- No Hotline 2.0 feature goes into the core. It goes into a
  module or an external add-on. The broadcast endpoint is the
  last direct patch; it moves to the server-control module.
- A module or add-on that fails to load must not stop htln from
  starting. htln logs the failure and starts without it.
- External add-ons are rate limited: at most one event delivery
  per second per add-on by default, and at most ten server
  function calls per second. An add-on that exceeds this gets
  its events paused and the admin is told.
- An add-on must never be able to read another add-on's key, a
  password hash, or the core config. The Add-on API returns only
  what the add-on is allowed to see.
- The Add-on API listens on localhost only (127.0.0.1:5702). It
  is never exposed to the internet. Caddy does not proxy it.
- A module's name is unique. Two modules with the same name
  cannot both load; the second is refused and logged.

## Files

- Spec: this file, `workspace/hotline-2.0/PLUGIN_SYSTEM_SPEC.md`.
- htln fork: `j0shed/htln` (renamed from `j0shed/mobius`,
  rename pending). Module registry and built-in modules live
  in the fork, under `internal/htln/modules/`.
- Panel: the server control panel at `hl_usermgr_page.py`
  gains the Plugins section. Source in
  `workspace/hotline-2.0/tools/hl_usermgr_page.py`.
- Add-on API: a small service in htln, or a sidecar, on
  127.0.0.1:5702. Decided at build time; the panel and the
  add-ons only need the HTTP API, not the implementation.
- Add-on keys: a file on the box, mode 0600, managed by the
  panel. Never in this spec and never in the repo.

## History

- 2026-12-07: architecture decided. Compiled-in modules for
  official add-ons, plus an external API so users can write and
  import their own add-ons. Spec written, awaiting Joshua's
  review before any code.
