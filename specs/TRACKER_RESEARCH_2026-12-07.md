# Universal Tracker Research: Hotline, KDX, Carracho

Research date: 2026-12-07 / 2026-12-08 (UTC). Research and planning only. Nothing built, deployed, or coded.

## Core architectural constraint (Joshua, 2026-12-07)

Each piece of Hotline 2.0 compatibility is built as a library that is an optional add-on for each user, not baked into the core. Carracho tracker support is its own add-on. This follows the same pattern as other devs who built libraries that tie into their Hotline implementations.

So the universal tracker is modular: Hotline tracker support, KDX tracker support, and Carracho tracker support are separate optional add-on libraries, and the tracker-of-trackers aggregates across them. A user picks which add-ons they want. No monolith.

---

## 1. Verified current state

### 1a. Hotline trackers and the HTRK protocol

**Protocol (verified from source and spec).** The listing query is a TCP connection, not UDP. This corrects the earlier working assumption:

- Listing: TCP port **5498**. Client sends `HTRK` + version (6 bytes). Tracker replies with `HTRK` + version, then ServerInfoHeader batches (MsgType 1, MsgDataSize, SrvCount, BatchSize), then ServerRecords (IP 4, Port 2, NumUsers 2, TLSPort-or-unused 2, NameSize 1, Name, DescriptionSize 1, Description).
- Registration: UDP port **5499**. Server sends magic 0x0001, port, user count, TLS port, PassID, name, description, password.
- Versions: v1 (no auth), v2 (adds login/password fields in the handshake), v3 (see below).
- Sources: Mobius `hotline/tracker.go` (GetListing, TrackerRegistration); mierau/hotline wiki "Hotline Tracker Protocol"; jhalter/hotline-wireshark-dissector README (HTRK TCP 5498, registration UDP 5498-5499); HLWiki `hlwiki.com/hl-protocol/`.

**The four classic trackers (tested 2026-12-08 from this sandbox):**

| Tracker | DNS today | TCP 5498 HTRK v1 | UDP 5499 |
|---|---|---|---|
| hltracker.com | 198.18.14.172 | connect OK, no reply in 8 s | blocked in sandbox (not a result) |
| tracker.preterhuman.net | 198.18.14.173 | connect OK, no reply in 8 s | blocked in sandbox |
| saddle.dyndns.org | 198.18.14.174 | connect OK, no reply in 8 s | blocked in sandbox |
| hotline.kicks-ass.net | 198.18.14.175 | connect OK, no reply in 8 s | blocked in sandbox |
| tracker.bigredh.com | 198.18.14.176 | connect OK, no reply in 8 s | blocked in sandbox |

Notes:
- TCP connects succeed instantly on 5498 but the trackers do not answer the HTRK v1 listing query. This matches the 2026-12-07 finding (no listing replies from sandbox or Oracle box). It does NOT prove the trackers are dead; it proves they do not answer a v1 listing query from here. Possibilities: they require v2/v3, they only answer registered/known clients, or a front-end accepts TCP and the back-end tracker is down.
- DNS changed since 2026-12-07: the five trackers then resolved to 198.18.214.42-44; today they resolve to 198.18.14.172-176 (CGNAT range, five consecutive addresses). That looks like a shared front-end/proxy in front of the trackers, not the tracker hosts themselves.
- UDP is blocked in this sandbox (`Operation not permitted`), so the UDP result above is not a test of the trackers. A re-test from the Oracle box (real network, UDP allowed) is still needed, including a v2 and v3 handshake attempt.

**BigRedH (tracker.bigredh.com) is the working source today.** Verified live 2026-12-08:
- It does NOT run a tracker of its own. Every hour it asks the four trackers above for their lists, merges them, and checks that each server answers. Decorative entries (welcome lines, dividers) are left out.
- Current counts from its front page: **70 servers listed, 66 answering**; 1,671,204 files and 87,819 folders indexed. Per-tracker counts: hltracker.com "not answering", hotline.kicks-ass.net 64 listed, saddle.dyndns.org 64 listed, tracker.preterhuman.net 69 listed.
- HTTP JSON works: `https://tracker.bigredh.com/data/servers.json` (keyed by `host:port`, with name, host, port, description, first_seen, last_seen, listed_by, previous_addresses) and `https://tracker.bigredh.com/data/live.json` (checked_at, servers with listed/online/users). Verified by direct fetch today. Hotline 2.0 (129.146.246.38:5500) is listed, online, 2 users.
- It also runs a file index (logs in as guest `TrackerCheck`, one folder at a time, max one per second, re-index about every 60 days, honors a `noindex` folder and a GitHub opt-out form) and a Population page (every 6 hours, logs into servers with users as `TrackerCheck`, reads the user list, keeps names 30 days on the site only).
- Data is saved to GitHub as JSON (server list daily, files monthly). The About page links to GitHub for the indexing form, removal requests, and data, but the repo URL was not resolved by the text fetch; the GitHub org/repo still needs confirming.
- BigRedH is currently a single point of failure for Hotline listings in practice. If it goes down, the only fallback is the (currently unanswering) HTRK endpoints.

**Tracker v3 (fogWraith spec, the modern Hotline tracker protocol).** Specified by fogWraith in `Docs/Protocol/Tracker/` (fogWraith/Hotline repo), last updated 2026-10-01. Implemented by Argus (tracker), Janus and hxd-ng (registration), GtkHx (listing), and Hotline Navigator v0.3.0. Key facts, read from the spec files:
- Same ports as v1: TCP 5498 listing (TLS 1.3 recommended), UDP 5499 registration (DTLS or HMAC-signed plaintext).
- Listing handshake is 8 bytes: `HTRK` + version 3 + feature-flag word. The answer is a request/response exchange of typed records with TLV metadata, UTF-8 strings, IPv6 and hostname addresses, search, paging, optional client authentication.
- Registration is the v1 datagram with version 3 and a TLV block after magic `H3`, optional HMAC-SHA256 signing, tracker acknowledgment, heartbeat, explicit deregistration.
- A v3 tracker serves v1 and v2 clients and accepts v1/v2 registrations on the same ports. A v3 client SHOULD try TLS first on 5498 and fall back to plaintext v1 if that fails.
- Warning in the GtkHx protocol doc: pre-spec v1 trackers do not tolerate the v3 handshake; they compare all six bytes of `HTRK 00 01` and either close or go silent. So a v3 probe must be tried carefully and fall back.
- Companion specs: Tracker Federation (HTFD) and Tracker HTTP API (see 1d and 1e).
- Mobius does NOT speak v3. It extends v1 by putting the server TLS port in the reserved field (since late 2025). So Hotline 2.0's own server registers via v1.

### 1b. KDX tracker

**Original Haxial KDX (2001-2005, Australian company Haxial Software).** A non-compatible Hotline clone. The tracker protocol is UDP and encrypted. What is publicly documented (HLWiki `hlwiki.com/kdx-protocol/`, author Schala, still reverse-engineering):
- Tracker packets use an LCG-based XOR encryption with constants: initial value `0xA5A16C4A`, multiplier `0x41D28485`, addend `12843`.
- The packet structure for registration/listing is NOT fully documented publicly. The HLWiki page documents the crypto primitives, not the tracker message format.
- Original binaries, manuals, themes, and fonts are in `ProfDrLuigi/Haxial-KDX` on GitHub. No source code. License not verified; treat as reference only.
- KDX features relevant to a tracker: server categories, accounts on the tracker, voice chat, multiple chat rooms, IRC bridging, custom user icons. The KDX Connect window has Type: Server / Client / Tracker / Auto-Detect.

**New KDX rebuild (iamkhayyam/kdx-hotline, active).** A from-scratch Rust rebuild: custom binary protocol over TLS 1.3, 20-byte framed packets, server daemon `kdxd` defaults to `0.0.0.0:10700`. Created 2026-07-06, last pushed 2026-11-05.
- Its tracker protocol is clean and documented in code (`crates/kdx-protocol/src/messages/tracker.rs`, read directly):
  - `TrackerServer { name, host, port, users, max_users, description }`
  - `TrackerListRequest { filter: String }` (client to server, case-insensitive name substring, empty = all)
  - `TrackerListResponse { servers: Vec<TrackerServer> }` (server to client, sorted by name)
  - The client has a Tracker window that calls a `list_servers` command; picking a server pre-fills the Connect window.
- The README at one commit said the tracker "exists in kdx-server-core but has no client-facing wire protocol yet"; a later commit (A5, "Tracker window, self-registration + client-facing directory") added it. So the new KDX tracker protocol exists and is the one to target, not the original Haxial UDP protocol.
- **License: none.** GitHub API reports no license for iamkhayyam/kdx-hotline, and there is no LICENSE file in the repo root. Do not copy its code. Implement from the protocol behavior/spec, or ask the author.
- **Live endpoint:** `50.65.99.228:10700` TCP is still open (verified 2026-12-08, connects instantly). No banner is sent (it speaks TLS, so no plaintext banner is expected). It is very likely running this kdx-hotline server (or an original KDX server) on the default KDX port. Which one, and whether it answers the new tracker protocol, is unverified and needs a TLS probe with the new KDX handshake.

### 1c. Carracho tracker

**Original Carracho (1998-2004, Jorn and Mirko Hartmann).** A non-compatible Hotline clone, Mac-centric, big-endian. What is documented (HLWiki `hlwiki.com/carracho-protocol/`):
- Handshake: client sends ASCII `TCPCARRACHO` over TCP (optionally + 16-bit 1); server replies `TCPCARRACHO` + 16-bit 2.
- Passwords: modulo/XOR (0x88/0x44/0x12 by position mod 3) then MD5, instead of Hotline's 255-XOR.
- The tracker wire format (registration and listing message structure) is NOT documented on HLWiki. The page covers passwords and handshake only.
- How it worked in practice (from period docs and the Carracho site): servers register with trackers from the server admin ("Register server with Carracho Trackers", with a description and a speed/modem setting). Clients download server lists from the tracker window (refresh button). There was a dedicated Carracho Tracker X daemon (a directory service for Carracho servers, Mac OS X).
- **Tracker-Tracker (tracker-tracker.com)** was the original tracker-of-trackers: it listed working Hotline and Carracho trackers and servers, with web search. Verified today: the domain now serves an unrelated web-hosting SEO blog ("Tracker Tracker Digital Services"). The original service is gone and the name is taken. Do not use that name.

**New Carracho rebuild (ProfDrLuigi, announced 2026-09-27).** A modern native macOS client/server platform:
- Repos (found via GitHub API): `ProfDrLuigi/Carracho` (Swift client, created 2026-09-17, pushed 2026-12-02, actively developed) and `ProfDrLuigi/Carracho-Server` (created 2026-10-08, pushed 2026-10-14; root contains only CHANGELOG.md and README.md so far).
- Modern transport: AES-256-GCM with ephemeral X25519 key agreement. Swift/AppKit client for macOS 10.15+, a matching server/tracker/bot, plus a native headless C server and tracker for Linux. Admin web interface.
- Compatibility is a bridge, not the definition: the new client can connect to many original/Classic Carracho servers; the modern server accepts original clients in legacyCompatible mode; "Classic trackers, files, chat, user administration and other reconstructed protocol areas remain available."
- **License: none on either repo** (GitHub API reports no license for both). This matches the standing rule: Carracho has no verified license, reference and interop only, do not copy code.
- The new Carracho tracker protocol (modern) is not yet public in a form I could read; the server repo is thin. The Classic Carracho tracker wire format is the gap: it will need packet capture against a live Classic tracker/server or RE work, and that is the biggest unknown in this plan.

### 1d. Tracker federation (tracker-of-trackers, the HTFD spec)

fogWraith's Tracker Federation spec (`Docs/Protocol/Tracker/Tracker-Federation.md`, read in full) is exactly the tracker-of-trackers protocol:
- Federation connections use TCP 5498, distinguished by the 4-byte magic `HTFD` (version 1) + feature flags.
- Trackers exchange full server lists (message type 0x0100), then delta updates (`DELTA_ADD` 0x0010, `DELTA_REMOVE` 0x0011, `DELTA_UPDATE` 0x0012) over persistent connections.
- TLV field ranges: 0x0100-0x01FF address/network, 0x0200-0x02FF descriptive, 0x0300-0x03FF capabilities, 0x0400-0x04FF content index, 0x0500-0x05FF privacy/visibility, 0x0600-0x06FF tracker-injected (MUST NOT be federated), 0x0700-0x07FF federation-internal.
- Identity: each tracker has a 32-byte TRACKER_ID (Ed25519 public key), name, description, contact, policy URL, and Ed25519 signatures on exchanges. Pre-shared keys or public-key verification.
- Propagation rules: promoted entries never federate; private listings never federate; category-based policy (a tracker MAY drop `LISTING_CATEGORY` 4 / warez at the boundary); hop limit max 2; origin tracking via TRACKER_ID; federated records expire like local ones.
- Rate limit: 1 federation connection per minute per peer.
- This is the spec to implement for peering with Argus and any other v3 tracker. It is optional in v3; a tracker can be v3 without federation.

Prior art for tracker-of-trackers (not a spec, but working systems):
- **BigRedH**: aggregates 4 Hotline trackers hourly (see 1a). It is an aggregator, not a tracker itself.
- **HLTracker (Codebox, 2004, open source VB6 on GitHub)**: accepts server registrations, provides listings, and has a "mirror" feature: add listings from other trackers into your own, automatically every 5-90 minutes, with rule-based filtering and HTML reports. This is the earliest tracker-of-trackers implementation found.
- **Tracker-Tracker**: defunct (see 1c).

### 1e. Tracker HTTP API and the Info Port (fogWraith specs)

Tracker HTTP API (`Docs/Protocol/Tracker/Tracker-HTTP-API.md`, read in full). Optional, on a configurable port (example 8080). API key auth (`X-API-Key`, scopes `read` / `admin`), except `/api/v1/health`. JSON envelope `{data, error}`. Endpoints:
- `GET /api/v1/servers?q=&page=&limit=` (search is a case-insensitive substring over name, description, hostname, published address; default 100/page, max 1000). Each server: address, port, users, name, description, version, hostname, federated, last_seen, metadata (country_code, server_software, supports_hope, ...).
- `GET /api/v1/servers/{addr}`, `GET /api/v1/servers/{addr}/info` (cached Info Port descriptor, not a live probe), `GET /api/v1/tracker/info` (version, protocol_versions, federation_enabled, federation_id), `GET /api/v1/tracker/stats` (local_servers, federated_servers, total_servers, bans, uptime_seconds).
- Admin: bans, accounts, force-remove server, federation peers/identity.
- This is the shape to copy for htln.fyi's own HTTP API, because Navigator/GtkHx-style tooling already understands it.

Hotline Info Port (`Docs/Protocol/Hotline-Info-Port.md`, fogWraith): an optional out-of-band TCP listener on **port-1** (5499 for a 5500 server) that lets a client discover what a server supports before opening a session. Fixed 8-byte header + JSON body. Descriptor includes software name/version, server name/description, dataPort, tlsPort, transport (hope/tls/plaintext with supported/required/accepted), capabilities (largeFiles, voice, ...), limits (maxClients), users (connected). It is advisory only and explicitly "not a substitute for a tracker." For the universal tracker, the Info Port is the way to enrich a v1-registered server with capability metadata (e.g., does it support TLS, HOPE, large files) without logging in. Note the port collision: TCP 5499 is the Info Port, UDP 5499 is tracker registration; they are different transports on the same port number.

### 1f. Client support (who can use which tracker)

| Client | Tracker support | Notes |
|---|---|---|
| Hotline Navigator v0.3.0+ (Sept 5, 2026; v0.3.1 Oct 28, 2026) | v1, v2, v3, incl. authenticated listings and optional certificate-validated TLS | "Modern trackers and server discovery." Tracker v3 handles UTF-8, IPv4, IPv6, hostname records. v3 currently requests complete listings; server-side search/pagination not exposed. Has an experimental "Search Trackers" button (queries all configured trackers for a server name after reconnect fails) and Mnemosyne search integration. Pre-loaded with trackers and bookmarks. |
| GtkHx (mishan/gtkhx, GPLv2, Rust rewrite) | v3 (listing), plus v1/v2 | Has a full `tracker-protocol.md` doc. Tracker window (Ctrl+T) lists online servers, searchable by name. |
| mierau/hotline (MIT, Apple-only) | v1/v2 (TCP 5498) | HotlineTrackerClient (Swift). Default tracker hltracker.com. Tracker view with expandable tracker/server hierarchy, bookmarks, .hlbm import/export. |
| Pitbull Pro | unverified | Closed source. Known to have an account manager and reconnect. Tracker support not verified in this research. |
| New KDX client (iamkhayyam/kdx-hotline) | new KDX tracker protocol only | Tracker window, `list_servers`, filter. No Hotline tracker support. |
| New Carracho client (ProfDrLuigi/Carracho) | Classic trackers + modern (per announcement) | Tracker discovery is a listed feature. Protocol details not public yet. |
| Hotline 2.0 web client (ours) | HTTP JSON via /api/trackers | Directory view fetches the proxy JSON. Does not speak HTRK. |
| Classic Hotline 1.x / 1.8 clients | v1 only | The default tracker is hltracker.com. Tracker window with refresh and search. |

Related discovery service: **Mnemosyne** is a Hotline file-search engine that Navigator integrates (purple search icon in bookmarks, proxied through a Rust `mnemosyne_fetch` command). It is a search service, not a tracker, but it shows the pattern of a web-searchable Hotline index. Out of scope for the tracker itself, but relevant to the htln.fyi search page.

---

## 2. What is already built here, and its gaps

**Built and live:** the tracker proxy (`~/workspace/hotline-2.0/tools/hl_tracker_proxy.py`, service `hl-tracker-proxy.service`, Caddy proxies `/api/trackers` to 127.0.0.1:5701).
- Primary source: BigRedH HTTP JSON (servers.json + live.json). Secondary: best-effort UDP HTRK queries to the five trackers (which do not answer).
- Serves `GET /api/trackers` -> `{"updated": ISO-8601, "servers": [{name, address, port, description, users, online, tracker}]}`. 5-minute cache. Verified live 2026-12-08 (returns servers; the first probe today timed out on a cold cache, the retry worked).
- The web client Directory view consumes it: name, address, port, user count, online status, description, filter box, last-updated time; clicking a server adds it and switches to it.

**Gaps vs. the goal:**
1. Hotline only, and only via BigRedH's HTTP JSON. No HTRK listing (the trackers don't answer), no v3, no registration acceptance. It is an aggregator of one source, not a tracker.
2. No KDX and no Carracho. No protocol field on servers, no per-protocol handling.
3. No tracker registry. It does not list the trackers themselves, their status, or which protocol each speaks. The `tracker` field is just a string naming which tracker listed a server.
4. No search API. The web client filters locally; there is no server-side `q`, no paging, no protocol filter.
5. No liveness probing of its own. It trusts BigRedH's `live.json` for online/users. If BigRedH is stale or down, the proxy has nothing.
6. No persistence. It is a cache over BigRedH, not a store. It cannot remember servers, track first_seen/last_seen, or serve a tracker list when upstream is down.
7. No registration endpoint. Hotline servers cannot register with htln.fyi; Mobius registers with the four classic trackers (one-way UDP, no confirmation of acceptance).
8. No federation. It does not speak HTFD and cannot peer with Argus or another v3 tracker.
9. The response shape is custom (`{"updated", "servers"}`), not the v3 HTTP API shape (`{"data": {"servers", "total", "page", "limit"}}`). Any client written against the v3 HTTP API will not understand it.

---

## 3. Proposed plan (modular, add-on libraries)

### 3a. Architecture

A small aggregator core plus one add-on library per protocol. The core never speaks a wire protocol itself; it loads add-ons. A user (or a deployment) picks which add-ons to enable.

```
                          +-------------------+
                          |  htln.fyi tracker |
                          |  (aggregator core)  |
                          |  SQLite store       |
                          +---------+---------+
                                    |
              +----------+----------+----------+
              |          |          |          |
     Hotline add-on  KDX add-on  Carracho add-on
     (v1/v2/v3)    (new KDX    (Classic +
                   tracker)     modern TBD)
              |          |          |
        HTRK 5498   TLS 10700   TCPCARRACHO
        UDP 5499    tracker     tracker
```

**Core (aggregator).** Owns: the normalized server record; dedupe by (protocol, host, port); liveness state; first_seen/last_seen; the tracker registry (the list of known trackers, their protocol, address, status, server count, last successful fetch); the HTTP API; the v3 tracker endpoint (if the Hotline add-on is loaded); and the search page data. It does not parse HTRK, KDX, or Carracho wire bytes.

**Normalized server record** (one shape for all protocols):
`protocol` (hotline/kdx/carracho), `name`, `host`, `port`, `users`, `max_users`, `description`, `online`, `tls` (bool), `software` (string, when known), `capabilities` (set, when known via Info Port or v3 TLV), `first_seen`, `last_seen`, `sources` (which trackers list it), `federated` (bool).

**Add-on 1: Hotline tracker library.** Implements HTRK v1/v2/v3 listing (TCP 5498, TLS-first with plaintext fallback) and v1/v3 registration acceptance (UDP 5499, HMAC optional). This makes htln.fyi a real Hotline tracker, not just an aggregator: Mobius and other servers can register with it directly. It also fetches BigRedH HTTP JSON as a source (that is just another input to the same library, not a separate path). It speaks HTFD federation as a later step (see phases).
**Add-on 2: KDX tracker library.** Implements the new kdx-hotline tracker protocol (TrackerListRequest/TrackerListResponse over the KDX TLS wire, port 10700) as a client: it queries known KDX trackers/servers for their directory. Original Haxial UDP tracker support is a research item, not phase 1, because the packet format is not fully public.
**Add-on 3: Carracho tracker library.** Implements Classic Carracho tracker listing/registration. This is the least-defined add-on because the wire format is not public. Phase 1 is a research spike (packet capture against a live Classic tracker or the new Carracho server) to document the format; the add-on is built once the format is known. The modern Carracho tracker protocol is tracked as a second step once ProfDrLuigi's server publishes it.

**Tracker-of-trackers.** The core IS the tracker-of-trackers: it aggregates the three protocol add-ons plus the BigRedH HTTP feed, and it also maintains and publishes the tracker registry. It serves two things:
- A server directory (all protocols, searchable).
- A tracker directory (all known trackers, their protocol, address, status, server count, last fetch). This is the "tracks all the trackers" part. It is a first-class endpoint, not a footnote.

### 3b. Data sources (in priority order)

1. **Direct HTRK v1/v2/v3 listing** from the four classic Hotline trackers + any v3 tracker (e.g., an Argus instance, if one is public). This is the authoritative source if it answers. Re-test from the Oracle box first (see open questions).
2. **BigRedH HTTP JSON** (servers.json + live.json) as the Hotline fallback and cross-check. It is public, no auth, and already the working source.
3. **KDX tracker protocol** queries to known KDX trackers/servers (starting with 50.65.99.228:10700, once the handshake is verified).
4. **Carracho Classic tracker** queries (once the wire format is documented).
5. **Direct registration.** Servers register with htln.fyi (Hotline v1/v3 UDP 5499). These are first-class entries, marked as locally registered.
6. **Federation (HTFD)** with peer v3 trackers, phase 2.

### 3c. Where it runs

The Oracle box (Always Free VM.Standard.E2.1.Micro, 129.146.246.38). No bigger server is needed.
- The aggregator is a small service (Python stdlib, like the current proxy, or Go). It replaces and extends `hl-tracker-proxy.service` on 127.0.0.1:5701. Same Caddy route `/api/trackers` keeps working (back-compat), plus new routes.
- Storage: SQLite, one file (server records, tracker registry, fetch log). At ~70 Hotline servers + a handful of KDX/Carracho servers, the database is kilobytes. No external database.
- Liveness: the core probes each listed server's data port (TCP connect to host:port, short timeout) on its own schedule (hourly, like BigRedH), plus trusts BigRedH live.json between probes. One connection at a time, polite, no login (a TCP connect is enough to confirm it answers; a full guest login is only needed for Info Port enrichment, and that is opt-in per server).
- Resource note: the box already runs Mobius, Radio420, Caddy, the tracker proxy, the listener, and the user manager. The aggregator is the same size as the current proxy (a few MB RAM, negligible CPU). The only new cost is the SQLite file and the hourly probe connections. No upgrade needed.
- Ports: the aggregator needs to listen on TCP 5498 (HTRK listing) and UDP 5499 (registration) if it accepts Hotline registrations. Those ports are currently unused on the box (Mobius uses 5500/5501, TLS 5600/5601, API 5603; the proxy is 127.0.0.1:5701). Opening 5498/5499 in the Oracle firewall/security list is a config change, not a bigger server. Note: TCP 5499 is also the Info Port default; the aggregator should not also run an Info Port listener on 5499 (different transport, same port number is fine for TCP vs UDP, but keep them distinct in docs).

### 3d. htln.fyi search page

A server-side rendered page (or a small static page + the JSON API) at `htln.fyi`, reusing the existing landing page style. It needs:
- A search box (server-side `q`, substring over name, description, hostname, address; same scope as the v3 HTTP API so behavior matches).
- Protocol filter (All / Hotline / KDX / Carracho) and an online-only toggle.
- A server table: name, protocol badge, address:port, users, description, first seen, last seen, source tracker(s). Clicking a server offers "Open in web client" (deep link to `https://hl.htln.fyi/chat/` with the server prefilled) and a `hotline://` link for desktop clients.
- A tracker section: the tracker registry. Each known tracker with name, protocol, address, status (up/down/last fetch), server count, and what it is (e.g., "BigRedH aggregator", "hltracker.com classic", "KDX tracker"). This is the tracker-of-trackers view.
- The green tracker/directory icon (logo-tracker.png, already assigned, currently unused) is the natural mark for this page and the Directory button.
- The page is public, no login. It reads from the aggregator's HTTP API, same as the web client.

### 3e. Web client Directory changes

The web client (`~/workspace/hotline-2.0/web-client/app.js`) already has a Directory view fed by `/api/trackers`. Changes:
- Consume the new API shape (v3 HTTP API: `GET /api/v1/servers?q=&page=&limit=`, with `protocol` filter). Keep `/api/trackers` as a back-compat alias returning the old shape so existing clients do not break.
- Add a protocol badge per server (Hotline / KDX / Carracho) and a protocol filter in the Directory view. KDX and Carracho servers are shown but marked as not connectable from the Hotline web client (it only speaks Hotline); clicking one shows its address and offers to copy it, rather than pretending to connect. (Connecting to a KDX/Carracho server from the Hotline web client is out of scope; that would need a KDX/Carracho client add-on.)
- Add a "Trackers" section in the Directory view listing the known trackers (from `/api/v1/trackers`), with status and server count, so the client also shows the tracker-of-trackers.
- Use the green tracker icon for the Directory button.
- Server-side search (the `q` parameter) replaces the current client-side filter once the list grows past a few hundred servers.

### 3f. Phases

**Phase 0 (research spike, before any build).** Re-test HTRK from the Oracle box (UDP allowed): v1, v2, and v3 handshakes to the four classic trackers + a v3 probe. Confirm whether they answer anything at all. Probe 50.65.99.228:10700 with the new KDX TLS handshake and a TrackerListRequest. Census: how many live KDX and Carracho servers exist (from the new KDX tracker, the Carracho community, and BigRedH). Confirm the BigRedH GitHub repo URL for its data/code. This decides whether the Hotline add-on can rely on direct HTRK or must lean on BigRedH, and whether KDX/Carracho add-ons have enough live servers to be worth building first.

**Phase 1 (Hotline add-on + aggregator core + search page + web client).** Build the core (SQLite store, normalized records, tracker registry, HTTP API in the v3 shape, back-compat `/api/trackers`), the Hotline add-on (BigRedH JSON source + HTRK v1/v2/v3 listing + v1 registration acceptance on UDP 5499), the htln.fyi search page, and the web client Directory update. This is the usable product. It makes htln.fyi a real Hotline tracker and a searchable directory.

**Phase 2 (KDX add-on).** Implement the new KDX tracker protocol client, add KDX servers to the directory with protocol badges, and probe the KDX census. Original Haxial UDP tracker only if the packet format is documented or a live Haxial tracker is found.

**Phase 3 (Carracho add-on).** Research spike first (document the Classic tracker wire format via capture/RE or the new Carracho server), then build the add-on. Track the modern Carracho tracker protocol as ProfDrLuigi publishes it.

**Phase 4 (federation + enrichment).** Speak HTFD to peer with Argus/other v3 trackers. Add Info Port probing to enrich server records with capabilities (TLS, HOPE, large files). These are optional and do not block phases 1-3.

---

## 4. Open questions and risks

1. **Do the classic Hotline trackers answer HTRK at all?** They accept TCP 5498 but do not reply to a v1 listing query from this sandbox. A re-test from the Oracle box (UDP allowed, real network) with v1, v2, and v3 handshakes is the single most important unanswered question. If they never answer, the Hotline add-on depends entirely on BigRedH's HTTP JSON.
2. **BigRedH is a single point of failure.** It is the only working Hotline listing source today. It is run by the HLWiki team, publishes data to GitHub, and is reliable so far, but if it goes down the aggregator has no Hotline servers until direct HTRK works. Mitigation: keep the HTRK direct path, and cache the last good BigRedH list in SQLite so the directory still serves stale data instead of nothing.
3. **Carracho Classic tracker wire format is undocumented.** HLWiki documents only the handshake and passwords. Implementing it needs packet capture or RE. This is the biggest unknown and the reason the Carracho add-on is phase 3, after a research spike.
4. **Original KDX UDP tracker format is only partially documented.** The crypto constants are public; the message structure is not. The new kdx-hotline tracker protocol is the practical target instead.
5. **Licenses: no license on the newest code.** iamkhayyam/kdx-hotline, ProfDrLuigi/Carracho, and ProfDrLuigi/Carracho-Server all report no license on GitHub. ProfDrLuigi/Haxial-KDX license is unverified. Treat all of these as reference and interop only. Do not copy code. Implement from protocol specs and observed behavior. The fogWraith v3 specs are documentation; implementing a protocol from a spec is the normal path, but confirm the fogWraith/Hotline repo license before quoting its spec text verbatim in our own docs.
6. **Mobius does not speak tracker v3.** Hotline 2.0's own server registers via v1. The tracker must accept v1 registrations and enrich them (e.g., Info Port probe) to get v3-style metadata. If Joshua wants Mobius to speak v3 registration, that is a separate change to the Mobius fork.
7. **How many live KDX/Carracho servers exist?** The value of those add-ons depends on the census. If there are only one or two KDX servers and no reachable Carracho trackers, phases 2-3 are low priority and phase 1 (Hotline) carries the product.
8. **Tracker spam and fake servers.** Open registration can be abused (fake servers, decorative entries, which BigRedH already filters out). Mitigations: liveness check before listing, rate limiting, HMAC-signed v3 registration, and a ban list (the v3 HTTP API already defines ban endpoints). Do not list a server that has never answered a probe.
9. **Privacy if enrichment is added later.** If htln.fyi ever adds BigRedH-style file indexing or a Population page, it must honor the `noindex` folder and offer opt-out, and keep names only on the site (30 days, like BigRedH). File indexing and population are explicitly OUT of scope for this plan; do not add them without a separate decision.
10. **The name "Tracker-Tracker" is taken.** tracker-tracker.com is now an unrelated web-hosting blog. Do not name the service that. The service is the htln.fyi tracker / directory.
11. **Port 5498/5499 on the Oracle box.** Accepting Hotline registrations needs UDP 5499 and TCP 5498 open in the Oracle firewall/security list. That is a config change to request, not a bigger server. Confirm the ports are free on the box before phase 1.
12. **The green tracker icon is assigned but unused.** logo-tracker.png is the mark for the search page and Directory button. Use it there; do not invent a new mark.

---

## 5. Sources

- Mobius tracker code: `~/workspace/hotline-2.0/mobius-fork/hotline/tracker.go`
- Current proxy: `~/workspace/hotline-2.0/tools/hl_tracker_proxy.py`; live at `https://hl.htln.fyi/api/trackers`
- Tracker v3 spec: fogWraith/Hotline `Docs/Protocol/Tracker/Tracker-Protocol-v3.md` (2026-10-01), `Tracker-Federation.md` (HTFD), `Tracker-HTTP-API.md`, `Docs/Protocol/Hotline-Info-Port.md`
- Tracker v2 spec: fogWraith/Hotline `Docs/Protocol/Tracker/Tracker-Protocol-v2.md`
- GtkHx protocol doc: mishan/gtkhx `docs/hotline-protocol.md` (tracker v3 summary, ports, fallback warning)
- Hotline tracker protocol: mierau/hotline wiki; jhalter/hotline-wireshark-dissector README
- BigRedH: `https://tracker.bigredh.com/` (front page, 70 listed / 66 answering), `https://tracker.bigredh.com/about.php`, `https://tracker.bigredh.com/data/servers.json`, `https://tracker.bigredh.com/data/live.json`
- KDX protocol: HLWiki `https://hlwiki.com/kdx-protocol/`; new KDX rebuild iamkhayyam/kdx-hotline (`crates/kdx-protocol/src/messages/tracker.rs`, README); original binaries ProfDrLuigi/Haxial-KDX
- Carracho protocol: HLWiki `https://hlwiki.com/carracho-protocol/`; new rebuild ProfDrLuigi/Carracho and ProfDrLuigi/Carracho-Server; announcement `https://forum.vcfed.org/index.php?threads/new-era-of-bbs-style-carracho.1259126/` (2026-09-27); Carracho links `https://www.carracho.com/links/index.html`
- HLTracker (Codebox, mirror feature): `https://codebox.net/pages/hltracker`
- Navigator v0.3.0 tracker support: `https://www.vivahx.com/software/hotline-navigator.html`
- Live tests run 2026-12-08 from this sandbox: TCP 5498 HTRK v1 to five trackers (connect OK, no reply); TCP connect to 50.65.99.228:10700 (open, no banner); BigRedH JSON fetch; `/api/trackers` fetch; DNS for the five trackers; tracker-tracker.com fetch (now an unrelated blog); GitHub API license checks (kdx-hotline: none; ProfDrLuigi/Carracho: none; ProfDrLuigi/Carracho-Server: none).
- Prior tests (2026-12-07, from sandbox and Oracle box): UDP 5499 HTRK no reply; TCP 5499 timeout/refused; HTTP 80 returned 200 for preterhuman and bigredh. Those tests used the wrong port for listing (5499 instead of TCP 5498); the 2026-12-08 test corrects that and still got no reply.
