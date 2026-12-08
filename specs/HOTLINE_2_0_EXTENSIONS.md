# Hotline 2.0 Extensions Registry

The umbrella registry for every Hotline 2.0 extension. One table, one line per extension, with its transactions, capability bits, fields, status, and a link to its full spec. Anything not in Hotline 1.9.1 or the OpenLine spec is a Hotline 2.0 extension and lives here. Classic 1.9.1 clients see nothing new from any row marked live: every extension is negotiated by capability bit or ignored as an unknown field.

Status meanings:

- **Live**: built, tested, deployed on hl.htln.fyi, and verified there.
- **Local only**: built and tested locally, not deployed and not pushed to GitHub. Needs a separate deploy approval.
- **Spec only**: the spec is written. No code.
- **Research only**: a research report exists. No spec, no code.
- **Parked**: spec written, work stopped by Joshua's decision. Do not build without a new go.

Updated 2026-12-08.

## Protocol extensions (TRTP)

| Name | Transactions | Capability bits | Fields | Status | Spec |
| --- | --- | --- | --- | --- | --- |
| Chat history | 700, reserved 701-704 | 4 | 0x0F01-0x0F08 | Spec only | CHAT_HISTORY_SPEC.md |
| Structured Chat | 106 carries 0x0F33 | 17 | 0x0F33 | Spec only | CHAT_HISTORY_SPEC.md |
| Emoji reactions | 710, 711, 712 | 19 | 0x0F24-0x0F31 | Spec only | CHAT_REACTIONS_SPEC.md |
| Inline media (images in chat) | 750, 751 | 3 | 0x0201-0x021F | Spec only | CHAT_IMAGE_ATTACHMENTS_SPEC.md |
| Attachments (arbitrary files) | Not assigned | Not assigned | Not assigned | Future, no spec yet | Noted in CHAT_IMAGE_ATTACHMENTS_SPEC.md |
| Server emoji | 713-716 | 20 | 0x0F38-0x0F42 | Future, ecosystem draft only | CHAT_REACTIONS_SPEC.md (deferred) |
| Replies | Ecosystem draft | 18 | See Replies draft | Future, ecosystem draft only | CHAT_REACTIONS_SPEC.md (referenced) |
| Multi-room chat (rooms) | Not assigned | Not assigned | Not assigned | Research only | MULTI_ROOM_CHAT_RESEARCH_2026-12-08.md |
| OSCAR module | TCP 5190, FLAP/SNAC | N/A | N/A | Spec only, parked | OSCAR_MODULE_SPEC.md |
| Carracho service | TCP 6700, TCPCARRACHO | N/A | N/A | Live | CARRACHO_MODULE_SPEC.md |
| KDX service | TCP 10700, TLS 1.3 | N/A | N/A | Live | KDX_MODULE_SPEC.md |
| GameSpy tracker | UDP 27900, TCP 28900 | N/A | N/A | Research only | DEAD_SERVER_MODULE_RESEARCH_2026-12-08.md |
| Palace server | TCP 9998 | N/A | N/A | Research only | DEAD_SERVER_MODULE_RESEARCH_2026-12-08.md |
| BBS support and tracker | Telnet 2323, SSH 2222 | N/A | N/A | Research only | BBS_MODULE_RESEARCH_2026-12-08.md |

Notes:

- Chat history, reactions, and inline media use the community transaction numbers adopted 2026-12-08 from the fogWraith capability drafts and the hxd-ng implementation. See CHAT_FEATURES_PRIOR_ART_2026-12-08.md. Our first drafts used 360/361, 362/363, and a field 118 reference; those numbers are retired and must not be used.
- The message ID is one space, everywhere: the server-assigned uint64 history ID. It is the history cursor, the reaction target, and the reply target. No feature invents a second ID space.
- The plain-text reaction fallback line (`Name <emoji> "quoted original"`) is a server-side opt-in setting, off by default, defined in CHAT_REACTIONS_SPEC.md. The ecosystem forbids it by default; Joshua chose opt-in.
- KDX is live as a listener and directory, but has no admin account and uses a self-signed dev certificate, so no real KDX client can log in yet.

## Modules and HTTP APIs

| Name | HTTP surface | Status | Spec |
| --- | --- | --- | --- |
| Plugin registry and server control | POST /api/v1/broadcast (Mobius API) | Live | PLUGIN_SYSTEM_SPEC.md |
| Modules API with cost notes | GET /api/v1/modules (Mobius API) | Local only | GEMINI_MODULE_BUILD_NOTE_2026-12-08.md |
| Broadcast policy | GET /api/v1/broadcast-policy (Mobius API and relay) | Local only | HTTP_RELAY_MODULE_SPEC.md |
| Broadcast policy settings | usermgr Server Control, api/server/broadcast-policy | Local only | HTTP_RELAY_MODULE_SPEC.md |
| Tracker listing, Carracho | GET /api/v1/carracho/status (Mobius API) | Live | CARRACHO_MODULE_SPEC.md |
| Tracker listing, KDX | GET /api/v1/kdx/status (Mobius API) | Live | KDX_MODULE_SPEC.md |
| Carracho credentials | GET/POST /api/v1/carracho/credentials, DELETE /api/v1/carracho/credentials/{login} | Live | CARRACHO_MODULE_SPEC.md |
| Gemini bot module | GET /api/v1/gemini/status, POST /api/v1/gemini/oauth/exchange (Mobius API) | Local only | GEMINI_MODULE_BUILD_NOTE_2026-12-08.md |
| Service accounts (core) | Declared in module registration, provisioned by core | Local only | MODULE_SERVICE_ACCOUNTS_SPEC.md |
| HTTP relay | /api/v1/session, /api/v1/users, /api/v1/chat, /api/v1/files (relay) | Live | HTTP_RELAY_MODULE_SPEC.md |
| HTTP relay PM endpoints | POST /api/v1/pm, GET /api/v1/pm (relay) | Local only | HTTP_RELAY_MODULE_SPEC.md |
| WebSocket relay (hlrelay) | wss /trtp, /htxf | Live | HLRELAY_SPEC.md |
| Relay proxy | wss /proxy/trtp, /proxy/htxf | Live, OFF by default | RELAY_PROXY_SPEC.md |
| Tracker proxy | GET /api/trackers | Live | TRACKER_RESEARCH_2026-12-07.md |
| Tracker service (htln-trk) | GET /api/v1/servers and friends | Built, on GitHub, not deployed | TRACKER_SERVICE_SPEC.md |
| Web module (relay plus web client in one module) | /trtp, /htxf, /chat/ | Spec only | WEB_MODULE_SPEC.md |
| Identity server (Omni Registry) | ident.htln.fyi | Spec only, not approved | IDENTITY_SERVER_SPEC.md |
| Icon persistence | N/A | Spec only, gated by review | ICON_PERSISTENCE_SPEC.md |
| Videochat (Trystero) | Invite link over tran 105 | Spec only, tentative | VIDEOCHAT_SPEC.md |

Full endpoint documentation: specs/API_REFERENCE.md, with OpenAPI in mobius-fork/api.yaml (Mobius API server) and mobius-fork/api-relay.yaml (HTTP relay server).

## Web client features

| Name | Status | Spec |
| --- | --- | --- |
| Chat, user list, guest and account login, agreement, keepalive | Live | WEB_CLIENT_SPEC.md |
| Multi-server: bookmarks, recents, directory | Live | WEB_CLIENT_SPEC.md |
| File directory with upload, download, resume, preview | Live | WEB_CLIENT_SPEC.md |
| Server banner over the protocol | Live | WEB_CLIENT_SPEC.md |
| Skins and windowed mode | Live | WEB_CLIENT_SPEC.md |
| Icon picker, 6,520 icons, Geneva 9.1 names | Live | WEB_CLIENT_SPEC.md |
| Private message window (tran 108/104) | Local only | WEB_CLIENT_SPEC.md (PM window added locally, spec update pending) |
| Join/leave notices in chat and bell, with toggles | Local only | WEB_CLIENT_SPEC.md (toggles added locally, spec update pending) |
| Broadcast styling and server broadcast policy | Local only | WEB_CLIENT_SPEC.md (policy added locally, spec update pending) |
| News, Board, private messages in the sidebar | Not built | WEB_CLIENT_SPEC.md |
| Chat history display (tran 700) | Spec only | CHAT_HISTORY_SPEC.md |
| Reactions display (tran 710/711/712) | Spec only | CHAT_REACTIONS_SPEC.md |
| Inline images in chat (tran 750/751) | Spec only | CHAT_IMAGE_ATTACHMENTS_SPEC.md |

## User manager

| Name | Status | Spec |
| --- | --- | --- |
| Accounts, Sign in with Near | Live | USER_MANAGER_SPEC.md |
| Server Control: start, stop, restart, broadcast, reload, statistics, log, options | Live | USER_MANAGER_SPEC.md |
| Proxy relay toggle | Live | RELAY_PROXY_SPEC.md |
| Tracker settings (Hotline, Carracho, KDX) | Live | CARRACHO_MODULE_SPEC.md, KDX_MODULE_SPEC.md |
| Banner uploader | Live | USER_MANAGER_SPEC.md |
| Broadcast display settings | Local only | HTTP_RELAY_MODULE_SPEC.md |
| Modules section with cost notes | Local only | GEMINI_MODULE_BUILD_NOTE_2026-12-08.md |
| Gemini settings (key box plus Log in with Google) | Local only | GEMINI_MODULE_BUILD_NOTE_2026-12-08.md |

## Publish rule (standing, Joshua 2026-12-08)

Every public code publish (GitHub push or live deploy) ships its spec updates, API documentation, and a news note in the same publish. No API update ships without its endpoints published. Anything not in Hotline 1.9.1 or the OpenLine spec is a Hotline 2.0 extension and is documented as such, in this registry and in its own spec. The publish checklist is PUBLISH_CHECKLIST.md. The rule is also recorded in ~/AGENTS.md.

## How to add an extension

1. Write the spec first, in hotline-2.0/, with a public copy in specs/. State plainly that it is a Hotline 2.0 extension, not 1.9.1 or OpenLine. Use the ecosystem transaction numbers where the community has decided them; never invent a number that collides with a live implementation.
2. Add one row to this registry, with its status.
3. If it adds HTTP endpoints, document them in specs/API_REFERENCE.md and in the matching OpenAPI file (api.yaml for the Mobius API server, api-relay.yaml for the relay) before the code ships.
4. When the code publishes, ship the spec, the API docs, and the news note in the same publish, per the publish rule.

## Credits

- Hotline Protocol 1.9 document and OpenLine: the 1.9.1 baseline everything here extends.
- fogWraith/Hotline capability drafts (draft, no LICENSE file at the repo root, https://github.com/fogWraith/Hotline) and hxd-ng, Misha Nasledov, GPL-2.0-or-later (https://github.com/mishan/hxd-ng): the community transaction numbers for chat history, reactions, and inline media. Studied, not copied; no code reused.
- CHAT_FEATURES_PRIOR_ART_2026-12-08.md: the comparison behind the adopted numbers.
- Mobius (MIT, github.com/jhalter/mobius, forked as github.com/j0shed/htln): the TRTP server.
