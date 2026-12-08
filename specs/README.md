# htln specs

Public specs for htln, the Hotline server, and for Hotline 2.0. This folder is the public copy of every spec and research report that is meant to be published. Publication status is marked per file: some are already live at https://hl.htln.fyi/specs/ and in the htln GitHub repo, the rest are public copies waiting for their publish.

Proprietary Hotline 2.0 specs (the blueprint, the identity server, icon persistence, and the user manager) are not published here. They live in the private Hotline 2.0 workspace.

Anything not in Hotline 1.9.1 or the OpenLine spec is a Hotline 2.0 extension. The umbrella registry is HOTLINE_2_0_EXTENSIONS.md.

## Registry and API reference

- `HOTLINE_2_0_EXTENSIONS.md` - The umbrella registry: every Hotline 2.0 extension, its transactions, capability bits, fields, status, and spec. Start here. Published 2026-12-08.
- `API_REFERENCE.md` - Every HTTP API surface in one place: the Mobius API server, the HTTP relay, the tracker proxy, and the user manager page server, with links to the OpenAPI files. Published 2026-12-08.

## Core and plugins

- `PLUGIN_SYSTEM_SPEC.md` - The two-tier plugin system: built-in modules we made, plus an external API so anyone can write and import their own add-ons. Published.
- `WEB_MODULE_SPEC.md` - The `web` module: a relay plus the web client in one package, so any htln server is web-capable. Published.
- `HLRELAY_SPEC.md` - The WebSocket relay: how a browser reaches a classic Hotline server, and how it runs here. Published.
- `RELAY_PROXY_SPEC.md` - The relay proxy: a proxy mode for the relay, so the web client can log into servers that run no relay of their own. Off by default. Published.
- `HTTP_RELAY_MODULE_SPEC.md` - The HTTP relay module: REST plus long-poll for agents behind HTTP-only proxies, including session, chat, private messages, files, and the broadcast policy. Not yet published.
- `WEB_CLIENT_SPEC.md` - The web client: Hotline in the browser, chat-first. Published.

## Chat extensions

- `CHAT_HISTORY_SPEC.md` - Chat history, tran 700 with cursor paging and a persistent SQLite log, using the community transaction numbers. Published 2026-12-08.
- `CHAT_REACTIONS_SPEC.md` - Emoji reactions, trans 710/711/712, with a server-side opt-in plain-text fallback for classic clients. Published 2026-12-08.
- `CHAT_IMAGE_ATTACHMENTS_SPEC.md` - Inline images in chat, trans 750/751, opaque server-issued handles, server validation and re-encode. Published 2026-12-08.
- `CHAT_FEATURES_PRIOR_ART_2026-12-08.md` - The research behind the three chat specs: how the Hotline ecosystem, Matrix, XMPP, Discord, Slack, and IRC already built history, reactions, and images, and what we adopted. Published 2026-12-08.

## Tracker

- `TRACKER_RESEARCH_2026-12-07.md` - Tracker research: Hotline, KDX, and Carracho trackers, HTRK v1/v2/v3, federation, and the plan for a tracker that supports them all. Published.
- `TRACKER_MODULE_RESEARCH_2026-12-08.md` - Tracker module research: BigRedH, Magnetron, Argus, HTFD, and the case for a standalone tracker service. Not yet published.
- `TRACKER_SERVICE_SPEC.md` - The tracker service (htln-trk): standalone aggregator, HTRK v1, liveness probing, HTTP API, search page. Not yet published.
- `TRACKER_CANDIDATES_2026-12-08.md` - Twenty further tracker and directory candidates, ranked, with adapter shapes. Not yet published.

## Service modules

- `CARRACHO_MODULE_SPEC.md` - The Carracho service module: Carracho clients log into the Hotline server, TCP 6700, tracker listing. Not yet published.
- `KDX_MODULE_SPEC.md` - The KDX service module: KDX clients log into the Hotline server, TCP 10700 with TLS 1.3, self-directory. Not yet published.
- `OSCAR_MODULE_SPEC.md` - The OSCAR module: AIM and ICQ clients, TCP 5190, with the identity split. Spec only, parked by Joshua's decision. Not yet published.
- `VIDEOCHAT_SPEC.md` - Videochat over Trystero, invite link in chat, tentative future pipeline. Not yet published, do not publish without Joshua's approval.

## Research reports

- `BBS_MODULE_RESEARCH_2026-12-08.md` - BBS support and tracker modules: Telnet, ANSI, JAM, BinkP, and the board lists. Not yet published.
- `DEAD_SERVER_MODULE_RESEARCH_2026-12-08.md` - Dead-server modules: OSCAR, GameSpy, Palace, ranked by build readiness. Not yet published.
- `INTERNAL_TESTING_2026-12-08.md` - Internal testing report: live Hotline checks, tracker bugs, protocol findings, ranked next steps. Not yet published.

## Other

- `DISCORD_POST.md` - Draft announcement post for the Discord specs channel, not a spec.

## Credits

These specs record code used and inspected, per the standing rule.
See each spec for its credits, and the Credits panel on
https://hl.htln.fyi/ for the full list.

## Publish rule

Every public code publish ships its spec updates, API documentation, and a news note in the same publish. No API update ships without its endpoints published. See PUBLISH_CHECKLIST.md in the Hotline 2.0 workspace.
