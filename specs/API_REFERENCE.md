# htln API Reference

Every HTTP API surface in Hotline 2.0, in one place. This is the publish-ready index: no API update ships without its endpoints listed here and in the matching OpenAPI file.

Rule, standing, Joshua 2026-12-08: every public code publish ships its spec updates, API documentation, and a news note in the same publish. No API update ships without its endpoints published. See PUBLISH_CHECKLIST.md and HOTLINE_2_0_EXTENSIONS.md.

## The four surfaces

| Surface | Listens on | Public at | Auth | OpenAPI |
| --- | --- | --- | --- | --- |
| Mobius API server | 127.0.0.1:5603 | Not public | X-API-Key header | mobius-fork/api.yaml |
| HTTP relay | 127.0.0.1:5704 | https://hl.htln.fyi/api/v1/ | Bearer session token | mobius-fork/api-relay.yaml |
| Tracker proxy | 127.0.0.1:5701 | https://hl.htln.fyi/api/trackers | None, public | Below |
| User manager page server | 127.0.0.1:8090 | https://hl.htln.fyi/usermgr/ | Bearer token or Sign in with Near | Below |

Why two OpenAPI files: api.yaml documents the Mobius API server, and api-relay.yaml documents the relay. They are different servers with different auth (API key versus session token), so one file would lie about where each route lives. The tracker proxy and the user manager page server are small enough that this document is their API reference; they have no OpenAPI file yet.

All relay responses use the `{"data": ..., "error": ...}` envelope, except file download, which returns raw bytes. All Mobius API responses are plain JSON objects.

## 1. Mobius API server (127.0.0.1:5603, X-API-Key)

Upstream Mobius admin endpoints, plus the htln module routes mounted on the same server by MountModules. Full OpenAPI: mobius-fork/api.yaml.

### Admin (upstream Mobius)

| Method | Route | Description |
| --- | --- | --- |
| GET | /api/v1/online | Online users with login, nickname, IP |
| POST | /api/v1/ban | Ban by username, nickname, or IP |
| POST | /api/v1/unban | Unban by username, nickname, or IP |
| GET | /api/v1/banned/ips | Banned IP addresses |
| GET | /api/v1/banned/usernames | Banned usernames |
| GET | /api/v1/banned/nicknames | Banned nicknames |
| POST | /api/v1/reload | Reload server configuration |
| POST | /api/v1/shutdown | Graceful shutdown with a message |
| GET | /api/v1/stats | Server statistics |

### Server control module

| Method | Route | Description |
| --- | --- | --- |
| POST | /api/v1/broadcast | Send a server message to all connected clients. Body: `{"message": "..."}` |
| GET | /api/v1/broadcast-policy | Broadcast display policy: `{"show_in_bell": true, "show_in_chat": true}`, read live from config.yaml |
| GET | /api/v1/modules | Registered modules with enabled state, cost note, and pricing URL |

### Carracho module

| Method | Route | Description |
| --- | --- | --- |
| GET | /api/v1/carracho/status | Listener, sessions, channels, credential logins, tracker registration state |
| GET | /api/v1/carracho/credentials | Sorted logins with a stored Carracho credential |
| POST | /api/v1/carracho/credentials | Store a credential. Body: `{"login": "...", "password": "..."}`. The login must already be a Hotline account |
| DELETE | /api/v1/carracho/credentials/{login} | Delete a stored credential |

### KDX module

| Method | Route | Description |
| --- | --- | --- |
| GET | /api/v1/kdx/status | Listener, sessions, tracker listing state, directory entry count |

### Gemini module

| Method | Route | Description |
| --- | --- | --- |
| GET | /api/v1/gemini/status | Running, auth paths configured and active, model, service account, OAuth connected, last error |
| POST | /api/v1/gemini/oauth/exchange | Exchange a Google authorization code for tokens. Body: `{"code": "...", "redirect_uri": "..."}` |

## 2. HTTP relay (127.0.0.1:5704, Bearer session token)

REST plus long-poll for reaching a Hotline server over plain HTTPS. Public at https://hl.htln.fyi/api/v1/. Full OpenAPI: mobius-fork/api-relay.yaml. Module spec: HTTP_RELAY_MODULE_SPEC.md.

| Method | Route | Auth | Description |
| --- | --- | --- | --- |
| POST | /api/v1/session | None | Log in, returns a session token. Guest uses login "guest" |
| DELETE | /api/v1/session | Bearer | Log out, closes the TRTP session |
| GET | /api/v1/users | Bearer | Online users in the lobby |
| POST | /api/v1/chat | Bearer | Send one lobby chat message, max 32 KiB |
| GET | /api/v1/chat | Bearer | Long-poll for lobby chat. `?since=&wait=`. Events are type "chat" or "sys" |
| POST | /api/v1/pm | Bearer | Send a private message by user ID, max 4096 runes. `{"sent": true}` means accepted, not that the target is online |
| GET | /api/v1/pm | Bearer | Long-poll for private messages. Events are type "pm" or "pm_refused" |
| GET | /api/v1/broadcast-policy | None | Broadcast display policy, public |
| GET | /api/v1/files | Bearer | List files in a folder. `?path=` |
| POST | /api/v1/files/upload | Bearer | Upload one file, raw body. `?name=&path=`. Max 512 MiB. Reply carries SHA-256 |
| GET | /api/v1/files/download | Bearer | Download one file, raw bytes, X-SHA256 header. Range header resumes |

The chat poll and the PM poll share one event sequence. A client polling both with the same `since` value sees every event exactly once across the two, in sequence order. The `wait` parameter defaults to 10 seconds and is clamped to 25.

## 3. Tracker proxy (127.0.0.1:5701, public, no auth)

| Method | Route | Description |
| --- | --- | --- |
| GET | /api/trackers | Server directory from BigRedH JSON, cached 5 minutes. `{"updated": ISO-8601, "servers": [...]}` |

This proxy is replaced by the tracker service (htln-trk) when that deploys. The tracker service API is documented in TRACKER_SERVICE_SPEC.md: `GET /api/v1/servers`, `GET /api/v1/servers/{addr}`, `GET /api/v1/trackers`, `GET /api/v1/tracker/info`, `GET /api/v1/tracker/stats`, `GET /api/v1/health`, plus the `/api/trackers` back-compat alias. That service is built and on GitHub, not deployed.

## 4. User manager page server (127.0.0.1:8090, Bearer token or Near)

The panel backend behind https://hl.htln.fyi/usermgr/. Admin only, allowlisted by Near email. Bearer token fallback still works. This is the panel's own API, not a public API for other clients, but it is documented here because it is built and live.

| Method | Route | Description |
| --- | --- | --- |
| GET | /api/status | Page server status |
| GET | /api/server/stats | Server statistics |
| GET | /api/server/log | Server log |
| GET | /api/server/options | Server name and description |
| POST | /api/server/options | Set server name and description |
| GET | /api/server/banners | Banner history |
| POST | /api/server/banner | Upload a banner (multipart) |
| POST | /api/server/banner/restore | Restore a banner from history |
| POST | /api/server/banner/remove | Remove a banner from history |
| POST | /api/server/banner/remove-all | Remove all banners from history |
| GET | /api/server/proxy | Proxy relay state |
| POST | /api/server/proxy | Set proxy relay on or off |
| GET | /api/server/tracker | Tracker settings |
| POST | /api/server/tracker | Save tracker settings |
| GET | /api/server/broadcast-policy | Broadcast display settings |
| POST | /api/server/broadcast-policy | Save broadcast display settings |
| GET | /api/server/modules | Module list with cost notes |
| POST | /api/server/modules | Enable or disable a module. Body: `{"module": "...", "enabled": true}` |
| GET | /api/server/gemini | Gemini module settings (secrets never shown back) |
| POST | /api/server/gemini | Save Gemini settings. Blank secret leaves the current value |
| POST | /api/server/broadcast | Send a broadcast message |
| POST | /api/server/reload | Reload server configuration |
| POST | /api/server/start | Start the Mobius service |
| POST | /api/server/stop | Stop the Mobius service |
| POST | /api/server/restart | Restart the Mobius service |
| POST | /api/server/quit | Shut down the server with a message |
| GET | /api/users | List user accounts |
| POST | /api/users | Create a user account. Body: `{"login": "...", "name": "...", "password": "...", "admin": false}`. Restarts Mobius and verifies the login |
| POST | /api/users/{login}/password | Set a user password. Body: `{"password": "..."}`. Restarts Mobius and verifies the login |
| DELETE | /api/users/{login} | Delete a user account. Restarts Mobius |
| GET | /auth/near/login | Start Sign in with Near |
| GET | /callback | Near OAuth callback |
| GET | /auth/gemini/login | Start Log in with Google for the Gemini module |
| GET | /gemini/oauth/callback | Google OAuth callback, forwards the code to the module exchange route |

POST routes that change server state (start, stop, restart) are also served here; see USER_MANAGER_SPEC.md for the full panel behavior.

## What is not documented here

- The TRTP wire protocol itself (Hotline 1.9.1) is documented in the Hotline Protocol 1.9 document, not here. Hotline 2.0 protocol extensions are documented in their own specs and indexed in HOTLINE_2_0_EXTENSIONS.md.
- The web client talks TRTP over WebSocket through the relay, not this HTTP API, except where it fetches the broadcast policy. See WEB_CLIENT_SPEC.md.
- The plugin Tier 2 external add-on API does not exist yet. When it does, it gets its own section here.

## Credits

- Mobius (MIT, github.com/jhalter/mobius, forked as github.com/j0shed/htln): the admin API this extends.
- The htln module authors: server control, Carracho, KDX, Gemini, and HTTP relay routes documented here.
