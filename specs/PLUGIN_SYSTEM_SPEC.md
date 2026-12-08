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

This exists because Mobius has no plugin system. The broadcast
endpoint was the first Hotline 2.0 feature in the fork, and it
started as a direct patch into the core because there was nowhere
else to put it. That is the problem this spec fixes. The broadcast
endpoint has since moved into the server-control module. No
further Hotline 2.0 feature goes into the core. It goes into a
module or an external add-on.

## Open: build your own module

The modules API is open. Anyone can build a module for htln, and
any htln server host can install one. There are two paths:

- Tier 1: write a Go module, a package under
  internal/htln/modules/, register it with the registry, and
  compile it into htln. This is the path the official modules
  use. It is the only path that exists today.
- Tier 2: write an external add-on as a separate process in any
  language, talking to htln over the Add-on API on
  127.0.0.1:5702. No rebuild of htln, no Go needed. This path is
  designed in this spec and is the coming path for writing a
  module without compiling htln. It is not built yet.

A module you write follows the same rules as the official ones:
it declares its manifest, its settings, and its routes; it never
patches the core; if it fails to load, htln starts without it.
The manifest fields, the settings declarations, the modules API,
and the service accounts are all documented in this spec, and the
HTTP endpoints are documented in API_REFERENCE.md and in
mobius-fork/api.yaml. That is the whole interface a module author
needs.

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
- Official modules, shipped with htln. Status for each is in
  HOTLINE_2_0_EXTENSIONS.md:
  - `server-control`: broadcast and other server control
    functions. The broadcast endpoint lives here. Version 1.0.0.
  - `http-relay`: HTTP/REST bridge to the Hotline server for
    clients that cannot speak WebSocket or raw TCP. Version
    0.1.0. See HTTP_RELAY_MODULE_SPEC.md.
  - `carracho`: Carracho clients log into the Hotline server,
    TCP 6700, bridged into public chat, with tracker listing.
    Version 0.1.0. See CARRACHO_MODULE_SPEC.md.
  - `kdx`: KDX clients log into the Hotline server, TCP 10700
    with TLS 1.3, bridged into public chat, with its own
    directory. Version 0.1.0. See KDX_MODULE_SPEC.md.
  - `gemini`: Gemini bot, answers @Gemini and @G mentions in the
    lobby through the Gemini API, with a core-provisioned
    service account. Version 0.1.0. See
    MODULE_SERVICE_ACCOUNTS_SPEC.md.
  - `hotline`: the Hotline 1.x protocol itself (always on). It
    is still part of the core today; the long-term direction is
    to rewrite it as its own module, unless there is a real
    reason it must stay in core.
  - `hotline2`: the Hotline 2.0 protocol. Not built yet.
  - `web`: the web capability package. Spec written
    (WEB_MODULE_SPEC.md), not built yet. A relay plus the web
    client in one module. The relay is our own Go
    implementation, written from studying the wire protocol,
    not a copy of hlrelay: hxd-ng has no license at its repo
    root, so its code cannot be copied. The web client is our
    own code and ships in the module.
  - Tracker modules (`tracker-hotline`, `tracker-kdx`,
    `tracker-carracho`) were in the first draft of this spec.
    They are superseded: running a tracker is a separate
    product, the standalone tracker service htln-trk, not a
    module inside htln. Service modules know how to list
    themselves on a tracker; they do not run one. See
    TRACKER_SERVICE_SPEC.md.
- A module never patches the core to add itself. It hooks into
  htln through the registry: it declares the transactions it
  handles, the API routes it adds, and the events it listens to.
  The core calls the module; the module does not edit the core.

## The module manifest

A module declares itself in code, in its init function, by
registering a Module value with the registry
(internal/htln/modules/registry.go). The manifest is data, and
the panel renders from it. The fields:

- Name: unique. Two modules with the same name cannot both load;
  the second is refused and logged.
- Version: for example "0.1.0".
- Description: one line, shown in the panel.
- Provides: what the module provides, for example
  "server-control", "protocol", "gemini", "http-relay".
- CostNote: one short line shown next to the install and
  uninstall button in the user manager, for example "Free tier
  available, paid from $0.10/$0.40 per 1M tokens." Empty when
  the module has no cost to note. The note is data in the
  manifest, never hardcoded in the panel.
- PricingURL: the provider pricing page the cost note links to.
  Empty when CostNote is empty.
- ServiceAccount: the account the module needs to act in the
  lobby, or nil. See the service accounts section below.
- Settings: the module's declared settings. See the settings
  pages section below.
- Routes: a function returning the HTTP API routes the module
  adds. The core mounts them on the Mobius API server
  (127.0.0.1:5603, X-API-Key auth). A module that serves its own
  listener, like the HTTP relay on 127.0.0.1:5704, declares its
  routes for its own server instead.
- Init: runs when the module is loaded. An error refuses the
  load, and htln logs it and starts without the module.

Example: the Gemini module registers Name "gemini", Version
"0.1.0", Provides "gemini", CostNote "Free tier available, paid
from $0.10/$0.40 per 1M tokens.", PricingURL
https://ai.google.dev/gemini-api/docs/pricing, a ServiceAccount
named Gemini with ReadChat and SendChat, settings for the API key
and Google OAuth, and an Init that starts the bot.

## The modules HTTP API

The panel and any admin tool read the module list from the
server, not from a hardcoded list. Two endpoints serve it:

- GET /api/v1/modules, on the Mobius API server (127.0.0.1:5603,
  X-API-Key). Returns {"modules": [...]} in registration order.
  Each entry carries name, version, description, provides,
  enabled (from config), and cost_note and pricing_url when the
  module declares them. This is the modules API. It is open and
  documented in API_REFERENCE.md and mobius-fork/api.yaml.
- GET /api/server/modules and POST /api/server/modules, on the
  user manager page server (127.0.0.1:8090, Bearer token or Sign
  in with Near). The panel reads the list from GET and enables
  or disables a module with POST {"module": "...", "enabled":
  true}. Changing a module restarts htln, then the panel
  reports the loaded list.

A module's own routes are documented in its spec and in
API_REFERENCE.md. No API update ships without its endpoints
published: see PUBLISH_CHECKLIST.md.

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
  not, description, cost note next to the enable and disable
  button) and external add-ons (name, status, events).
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
  setting has a name, a type (checkbox, text, number, list,
  password), a default, and a short description. The panel
  renders the page from that declaration. A plugin never writes
  its own panel HTML.
- Changing a plugin's settings saves them to the htln config
  and restarts htln if the plugin needs a restart to apply
  them, or applies them live if it does not. The plugin says
  which in its declaration, per setting, with the Restart flag.
- A module's settings declaration is data in the manifest, in
  the same shape as the rest of it. The Gemini module, for
  example, declares ApiKey (password), OAuthClientId (text),
  OAuthClientSecret (password), OAuthTokenFile (text), and Model
  (text, default gemini-3.8-flash), all with Restart false. The
  panel renders those five fields; secrets are never shown back.
- Tracker settings live in the Tracker section of Server
  Control, not in a tracker plugin page: enable, name,
  description, and "Use overall name and description" for
  Hotline, Carracho, and KDX, plus the Carracho tracker host.
  Saving them never restarts htln.

## Service accounts

A module that acts in the lobby, like a bot, needs a Hotline
account. The host used to create that account by hand and enter
its password into the module's settings in a different place.
Service accounts remove that: the module declares the account
it needs in its manifest, and the core provisions it. Full spec:
MODULE_SERVICE_ACCOUNTS_SPEC.md.

- Declaration: name, nickname, icon, description, and the exact
  permissions (for example ReadChat, SendChat). At most one
  service account per module in v1.
- Provisioning: on module enable, the core creates the account
  if missing, keeps it if it is owned by that module, and
  refuses to start the module if a user account already has the
  name. The core generates a fresh 32-byte random password on
  every module start, stores only its bcrypt hash of the
  obfuscated password, and hands the plaintext to the module in
  memory only. The password is never written to disk in
  plaintext, never shown in the panel, never logged.
- The module logs in with those credentials, or sends through
  the internal path with the account's permissions checked. The
  Gemini module sends through the internal SendAll path in v1,
  so the bot does not appear in the user list yet.
- Implementation differences from the draft, as built
  2026-12-08: no account-disable flag in core yet (the account
  is inert anyway once the module stops, since nothing holds a
  current password); no server-local login restriction in v1
  (password rotation is the mitigation); the user manager does
  not yet show service accounts as a distinct type (the YAML
  file carries ServiceOwner: <module>).
- The host cannot see or edit the service account password or
  its permissions. Permissions come from the module's
  declaration.

## Rules

- No Hotline 2.0 feature goes into the core. It goes into a
  module or an external add-on. The broadcast endpoint is the
  last direct patch; it moved to the server-control module.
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
- A module's manifest, settings, cost note, and routes are data
  the panel and the API read from the module, never text
  hardcoded in the panel.
- No API update ships without its endpoints published, in
  API_REFERENCE.md and in the matching OpenAPI file. See
  PUBLISH_CHECKLIST.md.

## Files

- Spec: this file, `workspace/hotline-2.0/PLUGIN_SYSTEM_SPEC.md`.
- htln fork: `j0shed/htln`. Module registry and built-in modules
  live in the fork, under `internal/htln/modules/`. Registry:
  `internal/htln/modules/registry.go`.
- Panel: the server control panel at `hl_usermgr_page.py`
  gains the Plugins section. Source in
  `workspace/hotline-2.0/tools/hl_usermgr_page.py`.
- Modules API: GET /api/v1/modules is in
  `internal/htln/modules/servercontrol/servercontrol.go`.
  Documented in `specs/API_REFERENCE.md` and
  `mobius-fork/api.yaml`.
- Service accounts: `MODULE_SERVICE_ACCOUNTS_SPEC.md`.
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
- 2026-12-07: module registry and server-control module built,
  tested, and pushed to GitHub.
- 2026-12-08: modules HTTP API (GET /api/v1/modules), cost
  notes and pricing links in the manifest, service accounts in
  core, and the Gemini module built locally. Spec updated to
  cover the manifest fields, the modules API, the settings
  declarations, and service accounts as implemented.
- 2026-12-08: spec published to hl.htln.fyi/specs/ and to
  GitHub j0shed/htln specs/, with the modules API documented
  for anyone building a module.
