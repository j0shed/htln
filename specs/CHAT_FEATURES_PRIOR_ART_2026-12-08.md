# Chat Features Prior Art: History, Reactions, Images

Research report, 2026-12-08. Research only, no code changed.

## Scope

Joshua asked for an analysis of existing implementations of three chat ideas, looking for anything outside the Hotline 1.9.1 spec: (1) server-side chat history and catch-up on login, (2) emoji reactions on chat messages with a plain-text fallback for old clients, (3) inline image attachments in chat. This report grounds the analysis in our three draft specs (CHAT_HISTORY_SPEC.md, CHAT_REACTIONS_SPEC.md, CHAT_IMAGE_ATTACHMENTS_SPEC.md, all version 0.1.0) and compares them against what other developers already built, in the Hotline ecosystem and outside it.

## Headline finding

All three features already exist in the Hotline ecosystem, outside the 1.9.1 spec, in the fogWraith capability drafts and in Misha Nasledov's hxd-ng server, with GtkHx and Hotline Navigator as clients. Our three draft specs reinvent all three with different transaction numbers, different field numbers, and different design choices. The ecosystem numbers are tran 700 for history, trans 710/711/712 for reactions, and trans 750/751 for inline media. Ours are 360/361, 362/363, and a field 118 reference. If interop with hxd-ng, Janus, GtkHx, and Navigator matters, and it should, since those are the live implementations, our specs should adopt the ecosystem numbers and shapes. The details and the recommended changes are in each section below.

A second headline: nobody else does the plain-text reaction fallback line our reactions spec proposes. The fogWraith reactions draft explicitly forbids synthesizing a reaction line for non-capable clients. Matrix and XMPP reactions are also invisible to old clients. Our fallback idea is original, but it conflicts with the ecosystem and would spam classic clients. The report recommends dropping it as the default and keeping it as an opt-in question.

A third headline: nobody puts image bytes, file paths, or SHA-256 hashes in a chat transaction. Images are uploaded through a dedicated transaction or HTTP endpoint, and chat carries an opaque server-issued handle. The hash idea exists in the ecosystem only on the server-emoji catalog, not on chat images. Our field 118 design (Files-area path plus SHA-256) should be replaced by the handle model for images, and kept for arbitrary files under the separate attachments model, where it belongs.

## 1. Chat history

### 1.1 What others did

#### Hotline ecosystem: fogWraith Capabilities-Chat-History

Source: fogWraith/Hotline, Docs/Protocol/Capabilities-Chat-History.md, last updated November 11, 2026. The repo describes itself as a draft work in progress. No LICENSE file was found at the repo root.

- Capability bit 4, mask 0x0010, negotiated in field 0x01F0 (DATA_CAPABILITIES) at login. Access bit 56 (AccessReadChatHistory), falling back to access bit 9 (ACCESS_READ_CHAT) where bit 56 has no meaning.
- Tran 700 Get Chat History, client to server. Reserved: 701 Get Chat History Info, 702 Channel Management, 703 Delete (tombstone), 704 Edit, 705-709 unassigned.
- Fields 0x0F01-0x0F08: 0x0F01 channel ID (u32, 0 is public chat), 0x0F02 BEFORE (u64 cursor), 0x0F03 AFTER (u64 cursor), 0x0F04 LIMIT (u16, default 50), 0x0F05 ENTRY (repeated packed binary), 0x0F06 HAS_MORE (u8), 0x0F07 MAX_MSGS and 0x0F08 MAX_DAYS (u32, login reply only, informational, 0 means unlimited).
- Message IDs are server-assigned uint64, opaque, monotonically increasing only. Clients must not interpret values, only compare them for order and pass them back as cursors.
- Entry layout: u64 id, i64 Unix seconds, u16 flags, u16 icon, u16 nick length, nick, u16 message length, message, then optional mini-TLV sub-fields (u16 type, u16 length, bytes; unknown types skipped). Flags: bit 0 action (/me), bit 1 server message, bit 2 deleted (tombstone: id and timestamp kept, nick and text may be empty). Bit 3 ephemeral is proposed by Structured Chat for live lines only, never in a 700 entry.
- Paging: BEFORE and AFTER are exclusive cursors. Neither means the newest up to limit. BEFORE only means older. AFTER only means catch-up since the last seen id. Both mean the exclusive range between them. Replies are always oldest first. HAS_MORE means more exists in the direction of the query. The server may clamp the limit; the example max is 200. Suggested rate limit is 10 requests per second per client.
- Retention is operator policy, advertised in the login reply, not prescribed. The example is 10,000 messages or 30 days. Storage backend is not prescribed: SQLite, JSONL, flat files, or a ring buffer are all acceptable, as long as IDs are monotonic, cursors work, and retention is enforced off the request path.
- Private chats: servers MUST NOT persist them. Named channels 1 and up are reserved for the future; channel 0 is the only required channel.
- Legacy broadcast: a server MAY send recent lines as ordinary tran 106 to clients without bit 4. Count, timing, and format are implementation-defined; the common default is 30. Servers SHOULD NOT do this to bit 4 clients.
- Media in history: sub-fields 0x0010 media handle, 0x0011 MIME type, 0x0012 width, 0x0013 height, 0x0014 byte size. A recipient without inline media gets `[image]` substituted for an otherwise empty body.

#### Hotline ecosystem: hxd-ng implementation

Source: hxd-ng (Misha Nasledov), GPL-2.0-or-later, docs/chat-history.md in the hxd-ng repo, and the local reference copy in this workspace.

- SQLite `chat_line` table in the same file as the private-message inbox. The id is an AUTOINCREMENT rowid, so ids are never reused, even across deletes. Default retention is 10,000 lines and 0 days (unlimited), pruned by an hourly sweeper, never on the request path. Max page is 200, rate limit 10 requests per second.
- A line is appended and given its id before it is fanned out, under one lock, so history order is live order. That is what lets a client dedupe a live line against a catch-up page by id alone.
- Tombstoned rows keep id and timestamp with nick and body emptied, so a client paging past a redacted line does not skip or repeat.
- The login reply advertises retention (0x0F07/0x0F08) when non-zero. Bit 4 is echoed to every client when history is configured, whatever the account's bits say; a client without the access bit gets a readable task error.
- Legacy replay is OFF by default. Optional `[history] replay = N` pushes lines as plain 106s after USER_GETLIST, formatted as `\r[HH:MM] name:  text`, never to a bit 4 session. The doc notes a 1.5 client has no way to tell replay from live chat, which is why it defaults off.
- Structured Chat (capability bit 17, field 0x0F33 DATA_CHAT_LINE) sends every live 106 with its history entry attached, so a capable client learns a line's id live instead of only from 700. A kept line carries its history id. A line nobody keeps (private chat, or a public line on a server without history) carries an ephemeral id from a per-chat counter starting at a random value below 2^62, with the ephemeral flag set. A line sent to one session alone is numbered 0 and cannot be named.
- The ng wire has a `history` request with `before`, `after`, `limit` (1-200, default 50), or `ids` (1-50 ids), and a `chat` event carrying `id` and `at`. Resync after a dropped connection is `sync`, then `inbox`, then `history` with `after` set to the last rendered line id, looping on `has_more`.

#### Hotline ecosystem: other servers and clients

- Janus (fogWraith server): implements chat history and inline media, per the GtkHx protocol doc. No separate Janus doc was fetched for reactions; the reaction implementation named in the docs is hxd-ng.
- Lemoniscate (independent server): version 0.1.7 added persistent chat history with JSONL storage and optional ChaCha20-Poly1305 encryption at rest for message bodies, with plaintext metadata.
- GtkHx client (Misha Nasledov): parses DATA_HISTORY_ENTRY, fetches an initial batch of 50 after USER_GETLIST, has a manual "Load older" row that fires BEFORE set to the oldest id and shows only while the last reply said has_more, and uses AFTER set to the last id for reconnect catch-up. Known gap, noted in the hxd-ng doc: on reconnect GtkHx asks AFTER with no limit and does not loop on has_more, so a gap over 50 lines is only partly caught up.
- Hotline Navigator (bourbonicfisky/Hotline-Navigator): no server-side history. It stores chat history locally in an encrypted vault, single device only. It has a heuristic for labelling legacy-replayed lines. License not verified in this research.
- OpenLine (scottanderson/openline, the Hotsprings 1.9 GPL source): the 1.9.1 baseline. No evidence of any of the three features.
- mhxd: no public doc evidence of history, reactions, or inline media.
- Frogblast and Pitbull Pro: period clients. No evidence of any of the three features.

#### Matrix

- Every message is an event with a server-assigned opaque `event_id` starting with `$`. Room v3 and later use a base64 SHA-256 reference hash. Clients treat IDs as opaque strings.
- Catch-up is `GET /_matrix/client/v3/sync` with a `since` cursor, long-polled, then paging with `GET /rooms/{roomId}/messages?from=<prev_batch>&dir=b&limit=N`. If too much happened, the timeline has `limited: true` and the client backfills the hole. Default limit is 10.
- History visibility is a state event (`m.room.history_visibility`): `world_readable`, `shared` (default, members see all history including before they joined), `invited`, `joined`. It is set at send time and not retroactive.
- No history expiry in the spec. Retention is operator policy.

#### XMPP

- XEP-0313 Message Archive Management (MAM), namespace `urn:xmpp:mam:2`. The server archives messages per user and per room. A stored item has a timestamp, remote JID, archive UID, and the original stanza.
- Catch-up is a client query, not an automatic push. Recommended pair is XEP-0280 Message Carbons for live multi-device sync plus MAM for catch-up. Known race: enable Carbons first, then run the MAM query, then dedupe, or messages can be missed or duplicated.
- Paging is XEP-0059 Result Set Management (RSM): `max` for page size, `before` (empty means newest page) or `after` with the previous page's first or last UID. MAM `before-id` and `after-id` form fields are the cursor form.
- Retention: the spec allows a server limit, but any deletion must remove only the oldest messages, must not create holes, and must never reuse a UID. The exact limit is deployment policy.
- Message IDs are split three ways, and the XEP warns not to conflate them: the stanza `id` attribute (sender-set, unique within a stream only), XEP-0359 `origin-id` (client UUID), and XEP-0359 `stanza-id` (server or room UUID, unique only within its `by` scope). The MAM archive UID is server-assigned and unpredictable.

#### Discord, Slack, IRC, and others

- Discord: server-stored history. `GET /channels/{id}/messages`, limit 1-100, default 50. `before`, `after`, and `around` are mutually exclusive snowflake cursors. No published time-based retention cap; history remains until the message or channel is deleted.
- Slack: `conversations.history`, limit default 100, max 1000, `oldest`/`latest` timestamps plus an opaque cursor and `has_more`. Retention is plan based: free workspaces see and search only the last 90 days.
- IRC: no history in base IRC. Three layers: local client scrollback, bouncers (ZNC playback buffer, Soju persistent buffers with read markers), and server-side IRCv3 `chathistory` (CHATHISTORY LATEST/BEFORE/AFTER/AROUND/BETWEEN/TARGETS, reference by `msgid=` or `timestamp=`, server advertises its cap in ISUPPORT as `CHATHISTORY=<n>`, examples cap at 100 per request, default 50). Retention is entirely server or bouncer policy.
- Mattermost: posts have server-assigned string IDs, history fetched by channel with `before`/`after` post-ID cursors, limit default 60, capped at 200. The free tier limits visible and searchable history to the latest 10,000 messages.
- Rocket.Chat: messages are MongoDB documents with a random `_id` plus a separate `ts` timestamp. History uses `count`/`offset` pagination plus `latest`/`oldest` time range.
- Zulip: messages have a sequential integer ID, the primary sort and anchor key. `GET /api/v1/messages` takes `anchor` (newest, oldest, first_unread, or a message ID) plus `num_before`/`num_after`, max 5000 per request, 1000 recommended. A user only sees messages sent to a channel after they subscribed.
- Telegram: per-chat sequential `message_id` plus a server date. `messages.getHistory` takes `offset_id`, `offset_date`, `limit`, `max_id`, `min_id`. Cloud chats have no published per-chat retention cap.

### 1.2 How it maps to our spec

Our CHAT_HISTORY_SPEC.md proposes tran 360 GetChatHistory and tran 361 ChatHistory, a last-50 memory-only ring buffer, one-shot delivery of the whole buffer as repeated field 101 entries, and no message IDs, no cursors, no retention policy, and no persistence.

Mapping:

- Transaction numbers collide with nothing in the ecosystem, but they also match nothing. The ecosystem number is 700, with 701-704 reserved. Every live implementation and client already speaks 700.
- Our "last 50" matches only the ecosystem's default initial page size (50), not its retention. hxd-ng keeps 10,000 lines by default. Discord's default page is 50 with unlimited retention. A 50-message ring buffer is a page, not a history.
- Our memory-only store loses cursor stability, tombstones, and catch-up past 50 lines. Every other implementation persists: SQLite (hxd-ng), JSONL (Lemoniscate), Postgres (Mattermost), MongoDB (Rocket.Chat), or the homeserver event store (Matrix). A restart in our spec wipes all history and invalidates every cursor a client holds.
- Our one-shot reply has no paging. Every other implementation pages with cursors and a has_more flag. GtkHx's known gap (no loop on has_more) shows what happens when a client assumes one shot is enough: gaps over 50 lines are only partly caught up.
- Our spec has no message IDs at all. The ecosystem treats the server-assigned message ID as the single most important primitive: it is the history cursor, the reaction target, and the reply target. Our reactions spec invents its own uint32 IDs in field 115; the ecosystem uses one uint64 ID space shared by history, reactions, and replies.
- Our spec correctly excludes private chats, which matches the ecosystem MUST NOT. Our spec correctly makes history opt-in by request, which matches the ecosystem.

### 1.3 Borrow and avoid

Borrow:

- Tran 700 and fields 0x0F01-0x0F08, capability bit 4, access bit 56 with fallback to bit 9. This is the interoperable shape.
- Uint64 opaque monotonic IDs, never reused, assigned before fan-out so live order equals history order.
- Cursor paging with BEFORE/AFTER/LIMIT/HAS_MORE, oldest first, default page 50, clamp 200, rate limit 10 requests per second.
- Persistent storage in SQLite, in the same file as the inbox, with a hourly sweeper and advertised retention (login reply fields 0x0F07/0x0F08).
- Tombstones: a redacted line keeps its id and timestamp with empty nick and body, so paging past it does not skip or repeat.
- The entry format with flags (action, server message, deleted) and mini-TLV sub-fields that unknown clients skip, so media and reactions can ride on history entries later.
- Structured Chat (bit 17, field 0x0F33) so live lines carry their ids and clients can dedupe live against catch-up.
- The resync rule: after a dropped connection, fetch history with `after` set to the last rendered id and loop on has_more.

Avoid:

- A memory-only ring buffer as the store. It is fine as a cache, not as the history.
- One-shot delivery with no paging and no has_more. It breaks catch-up for any gap over one page.
- Offset paging. Every implementation that pages uses cursors, because new messages arriving mid-page break offsets.
- Legacy replay as plain 106s by default. The spec allows it and hxd-ng ships it off by default for a reason: a period client cannot tell replay from live chat, and thirty lines arriving at once looks like thirty people typing at once. If we offer it, it stays off by default and carries a timestamp prefix.
- Inventing a second ID space for reactions. One ID space, shared by history, reactions, and replies, is the design every implementation converged on.

### 1.4 Recommended spec changes

1. Renumber to tran 700 Get Chat History with fields 0x0F01-0x0F08, capability bit 4, access bit 56. Reserve 701-704. Drop 360/361.
2. Replace the uint32 per-run IDs with server-assigned uint64 opaque monotonic IDs, never reused across restarts (SQLite AUTOINCREMENT rowid). One ID space shared with reactions and replies.
3. Replace one-shot delivery with cursor paging: BEFORE, AFTER, LIMIT (default 50, clamp 200), HAS_MORE, oldest first. Add the 10 requests per second rate limit.
4. Replace the memory-only ring buffer with a persistent SQLite log. Recommended defaults: 10,000 lines, 0 days (unlimited age), hourly prune, same file as the inbox. Advertise retention in the login reply.
5. Add tombstones for redaction (flag bit 2, id and timestamp kept, body emptied). Reserve tran 703 for it.
6. Add Structured Chat (bit 17, field 0x0F33) as a companion piece, so live 106s carry their history entry and clients learn ids live.
7. Keep private chats out of history. Keep history opt-in by request. Keep the rule that the client must not present history lines as if they just arrived live.
8. Keep legacy replay out of v1, or ship it off by default with a timestamped format, as hxd-ng does.

## 2. Emoji reactions

### 2.1 What others did

#### Hotline ecosystem: fogWraith Capabilities-Reactions draft

Source: fogWraith/Hotline, Docs/Protocol/Capabilities-Reactions.md. Draft proposal by Misha Nasledov, merged as a draft, not adopted. No LICENSE file at the repo root.

- Capability bit 19, mask 0x00080000, only beside bit 1 (UTF-8) and bit 17 (Structured Chat), never on a server link.
- Tran 710 Send Reaction (request/reply), tran 711 Reaction Changed (server notification, task id 0), tran 712 Get Reactions (request/reply, 1 to 50 targets).
- Fields: 0x0F24 DATA_TARGET (packed target, from the Replies draft), 0x0F25 DATA_REACTION_KEY, 0x0F26 DATA_REACTION_ACTION (1 add, 2 remove, 3 clear, 4 summary), 0x0F27 DATA_REACTION_COUNT (u32), 0x0F29 DATA_REACTION_SUMMARY, 0x0F2B DATA_REACTION_TARGETS (login reply), 0x0F2C DATA_MAX_REACTION_KEYS, 0x0F2D DATA_MAX_REACTIONS_PER_USER, 0x0F31 DATA_REACTION_MINE, 0x0F2A DATA_CHAT_REASON.
- Targets (packed, from the Replies draft): kind 1 is a line (u8 kind, u32 channel, u64 line id); kind 2 is an instant message (guid plus sender login); kind 4 is an ephemeral line (u32 chat id, u64 ephemeral id); kind 5 is a private message (17-byte reference: u8 stored flag plus 16 random bytes). Kind 3 (signed) is reserved.
- Reaction key: kind 1 is one Unicode emoji, exactly one extended grapheme cluster, 1-64 bytes UTF-8, compared byte for byte. Kind 2 is a server emoji, a u32 emoji id (see Server Emoji below). No image is ever a reaction key.
- Access: AccessReact requested, likely bit 69, not allocated and not claimed. The interim fallback is ACCESS_SEND_CHAT (bit 10). Guests MUST be refused NotAllowed whatever their access bits say. A reaction belongs to an account, not a session or nick, and survives nick change and reconnect. A user may react to their own message.
- Storage and broadcast: reactions are stored per target. Tran 711 sends summaries to every bit 19 session that can read the target; a line summary names no reactor. Tran 712 returns summaries in request order plus DATA_REACTION_MINE for the caller, and with one target plus a key, up to 100 reactor nicks, newest first. History entries carry sub-fields 0x0021 REACTIONS (shared summary) and 0x0023 REACTIONS_MINE.
- Bounds (defaults): max 20 distinct keys per target, max 5 keys per user per target, rate burst 10 then 1 per second, live push window 200 most recent lines per channel, tran 711 batched at least 1 second per channel per session. Ephemeral-line reactions live in memory only, within the Structured Chat ephemeral window (200 lines) and byte cap (16 MiB server-wide); they vanish when the line leaves the window, the chat closes, or the server restarts. A tombstoned or retention-pruned line loses its reactions. Stored private message reactions survive logoff where offered; unstored private message and instant message reactions are relayed only, held nowhere.
- Reason codes for refusals: 3 InvalidKey, 4 TooManyKeys, 5 TooManyOfYours, plus NoSuchTarget, NotAllowed, RateLimited, NoSuchEmoji, InvalidTarget.
- Old clients and fallback: explicit. "A client that does not negotiate bit 19 never sees a reaction. A server MUST NOT synthesize a `*** alice reacted` line, or anything else, for it." There is no plain-text fallback line for reactions. The draft lists as open question 3 whether an optional, off-by-default, author-only notice should exist.
- The related Replies draft (bit 18) does have an optional classic decoration for non-bit-18 sessions: the operator may choose none, nick, or quote (40 chars by default) as the formatted line for a reply. That decoration is for replies, not reactions, and it is the closest thing in the ecosystem to our fallback idea.

#### Hotline ecosystem: Server Emoji draft

Source: fogWraith/Hotline, Docs/Protocol/Capabilities-Server-Emoji.md. Draft, not adopted.

- Capability bit 20, mask 0x00100000, needs bit 1 alone. Tran 713 Get Emoji Catalog, 714 Get Emoji, 715 Emoji Catalog Changed (notification), 716 Manage Emoji. Fields 0x0F38-0x0F42, history sub-field 0x0022 EMOJI_REFS.
- Catalog defaults: max 200 live emoji, max 16,384 bytes per image (never above 65,535), fitted in a 128 px square, max 50 frames. Emoji id is a server-assigned uint32, never reused. Name is `[a-z0-9_]{2,32}` and must not collide with gemoji shortcodes. Hash is SHA-256 of the stored image (first 16 bytes in catalog entries). This is the one place in the ecosystem where a SHA-256 hash rides on an image reference.
- Text is sent as typed `:name:`; the sender client attaches DATA_EMOJI_REFS binding names to ids. A client without bit 20 gets the text as typed.

#### Hotline ecosystem: hxd-ng and GtkHx implementations

- hxd-ng implements reactions on the classic wire and on Hotline-ng (`react` / `reactions` requests, `reactions_changed` event). SQLite schema v35 adds `chat_reaction`, one row per account, key, and line, indexed by line, by line and key in time order, and by account in time order. A redaction or retention delete removes the reactions with the line. In the 0.3.0 notes, hx-ng (the browser ng client) reacts to public lines only; no client yet reacts to instant or stored private messages.
- GtkHx offers reactions only in a build with the hxnet `reactions` feature. It shows chips from the history entry, then from 711. Clicking a chip toggles that reaction; the line menu offers quick reactions plus the GTK emoji chooser, sent fully qualified. It re-asks with 712 after the first history page draws (a 711 arriving during the page may predate it), and on opening a line menu if the line was last told over a minute ago. Moderator clear is Send Reaction action 3, no key, offered where the account holds access bit 22 (disconnect users) as the draft example. Server emoji placeholders cannot be sent and offer no "who reacted" list.

#### Matrix

- MSC2674 (relations shape), MSC2675 (server-side aggregation), MSC2677 (reactions), merged in Matrix v1.7.
- Wire form: a separate event, type `m.reaction`, with no body and no other content except the relation: `{"m.relates_to": {"rel_type": "m.annotation", "event_id": "$target", "key": "thumbs up"}}`.
- Counting: the server bundles an aggregate into the parent event as `unsigned.m.relations["m.annotation"]`, grouped by key with a count. Clients can also page raw children with the relations endpoint.
- Rules: one count per sender per key. Redacted reactions drop out. Reactions to an edit are invalid and should target the original. A reaction is removed by redacting the reaction event. Some servers reject a duplicate same-user, same-key, same-target annotation with 400 M_DUPLICATE_ANNOTATION.
- Unsupported or plain clients: there is no fallback text. `m.reaction` has no `body`, so an old client sees nothing useful, or an "unknown message format" row if it surfaces hidden events. Edits, by contrast, do carry a `* corrected text` fallback body, so the protocol authors knew how to do a fallback and chose not to for reactions.

#### XMPP

- XEP-0444 Message Reactions, namespace `urn:xmpp:reactions:0`, Experimental, version 0.2.1, 2024-04-15.
- Wire form: a normal `<message>` stanza with no `<body>`, containing only the reaction element and a store hint. The `reactions` element names the target message id and holds one `<reaction>` per emoji.
- Target ID rule: for groupchat, never use the stanza `id` attribute. Use the room-issued `stanza-id` whose `by` matches the room bare JID. A group message with no such `stanza-id` cannot be reacted to. For other types, use `origin-id` if present, else the message `id` attribute. Reactions to an edited message should reference the original message ID.
- Semantics: full state per sender, not a delta. Each new `<reactions>` replaces everything that sender had on that message. To add one emoji, resend the whole set. To clear all, send an empty `<reactions>` element. One `<reaction>` per emoji, no duplicates inside one element, each a single emoji codepoint.
- Storage and rendering: the server does not aggregate. Reactions are ordinary messages, archived by MAM when they carry the `<store/>` hint, and each client aggregates them keyed by target message and sender bare JID, latest set wins. Delayed reactions are accepted only if no newer reaction from the same sender was already accepted.
- Restrictions: a room or gateway can advertise limits in a disco data form, `urn:xmpp:reactions:0:restrictions`, with `max_reactions_per_user` and an `allowlist`. Invalid reactions get a `type="error"` message with `not-acceptable`, and the sender must revert its UI.
- Unsupported clients: no fallback text is defined. A client without XEP-0444 support sees a bodyless message and ignores it, so the reaction is invisible to it. The XEP notes this was a deliberate fix versus XEP-0367 Message Attaching, which caused problems with non-supporting clients.

#### Discord

- Reactions are stored per message as `message.reactions[]`: emoji object, `count`, and a `me` flag for the current user.
- Add: `PUT /channels/{id}/messages/{id}/reactions/{emoji}/@me`. Remove own, remove another user's (needs MANAGE_MESSAGES), or clear all. List reactors for one emoji, paged 1-100 with an `after` user ID. Unicode emoji is URL-encoded in the path; custom emoji is `name:id` and must belong to the guild; unknown emoji returns error 10014.
- Cap: max 20 distinct emoji per message, error 30010. Unlimited reactors per emoji. Adding a new distinct emoji needs ADD_REACTIONS; joining an existing reaction does not. The gateway fires Reaction Add and Remove events.
- When rendering fails: a deleted custom emoji can leave a reaction with a null name; a client without access to that guild emoji shows a placeholder or the `:name:` text rather than the image.

#### Slack

- `reactions.add` with channel, timestamp (the `ts`), and emoji name without colons, for example `thumbsup`. `reactions.remove` and `reactions.get` use the same triple. `reactions.get` returns per emoji `name`, `count`, and `users`; the docs note `count` is always the full count even when the `users` array is truncated. `reactions.list` returns everything one user reacted to.
- Cap: 23 distinct emoji per person per message (`too_many_reactions` on the 24th); a separate `too_many_emoji` error covers the per-message distinct total, commonly reported as 50 distinct emoji across all users. Duplicate add returns `already_reacted`.
- In the client a reaction shows emoji plus count, own reactions highlighted, hover or tap shows who reacted. Unknown custom emoji renders as `:name:` text.

#### IRC

- No native reactions in RFC IRC or in the graduated IRCv3 set.
- Workarounds: a bare `+1`, thumbs up, or `^` reply as plain text, unanchored, invisible to any reaction counter; reply anchoring with `+draft/reply` and a `msgid` reference, still just a quoted message; and the draft extension `+draft/react` / `+draft/unreact` sent as TAGMSG, anchored on `msgid`, rendered under the target message by supporting clients (for example VitaIRC). Unsupported clients ignore the TAGMSG entirely and see nothing. No count aggregation is specified in the base draft; each client aggregates the react and unreact events it has seen.
- The IRC case is the cautionary tale for our fallback idea in reverse: the plain-text workaround (`+1` as a message) is what people do when there is no reaction feature, and it pollutes the chat with lines that are not messages. A server-generated fallback line per reaction would do the same thing by design.

#### Mattermost, Rocket.Chat, Zulip, Telegram

- Mattermost: a `Reaction` row keyed by post, user, and emoji name, rendered as emoji plus count under the post. Cap is 50 emoji per message. Custom emoji are workspace uploads (JPG, GIF, PNG, up to 512 KiB).
- Rocket.Chat: reactions live in the message `reactions` object, set by `setReaction` or `POST /api/v1/chat.react` with `messageId` and `emoji`. The object maps emoji to reactor lists and counts. No per-message distinct-emoji cap was found in the docs searched.
- Zulip: a `Reaction` row (user, message, `emoji_name`, `emoji_code`, `reaction_type`: `unicode_emoji`, `realm_emoji`, or `zulip_extra_emoji`), added by `POST /api/v1/messages/{id}/reactions`. Duplicate add raises an error under a row lock. Rendered inline as emoji plus count. No per-message cap was found in the docs searched.
- Telegram: `MessageReactions` on a message holds `ReactionCount` entries (reaction plus count), `recent_reactions`, and `top_reactors`. Types are standard emoji, custom emoji by `document_id`, and paid. Bot API `setMessageReaction` takes a list; an empty list clears. Allowed reactions are per-chat.

### 2.2 How it maps to our spec

Our CHAT_REACTIONS_SPEC.md proposes server-assigned sequential uint32 message IDs in new field 115 on tran 106, tran 362 React (fields 115 and 116 emoji), tran 363 Reaction broadcast (fields 115, 102 name, 116 emoji, 117 add or remove as text), any single emoji allowed, reactions stored with the history buffer, and a plain-text fallback chat line for classic clients in the form `Name <emoji> "quoted original"`.

Mapping:

- Transaction numbers: ours are 362/363. The ecosystem uses 710/711/712. Same collision problem as history: ours match nothing, and every live implementation speaks 710-712.
- Message IDs: ours are uint32, sequential per server run, not stable across restarts, carried in field 115. The ecosystem uses the uint64 history id, opaque, never reused, shared across history, reactions, and replies. Our IDs cannot be a history cursor, cannot survive a restart, and cannot name a line in a reply. The ecosystem's single ID space is strictly better.
- Key format: ours says "a single emoji character". The ecosystem says exactly one extended grapheme cluster, 1-64 bytes UTF-8, compared byte for byte, with the server spelling it in fully qualified form (U+2764 comes back as U+2764 U+FE0F). "One character" is ambiguous across encodings; one grapheme cluster is exact.
- Fallback line: ours proposes it as the core compatibility mechanism. The ecosystem explicitly forbids it. The fogWraith draft says a server MUST NOT synthesize a reaction line for a non-capable client. Matrix and XMPP have no fallback. Discord and Slack have no old-client fallback problem because their clients are versioned and the reaction is part of the message object every client fetches. IRC shows what the fallback degenerates into: reaction chatter as chat lines.
- Storage: ours says reactions are stored with the history buffer, wire form undecided. The ecosystem stores them per target in a table (hxd-ng `chat_reaction`, one row per account, key, and line), serves summaries on history entries (sub-fields 0x0021 and 0x0023), and serves them on demand via 712.
- Broadcast: ours broadcasts every accepted reaction to all clients as tran 363. The ecosystem batches 711 summaries (at least 1 second per channel per session) and sends counts, not one event per reactor. Ours would send one 363 per reaction; the ecosystem sends one 711 per batch.
- Caps: ours has none. Every implementation has them: 20 distinct keys per target and 5 per user (fogWraith/hxd-ng), 20 distinct per message (Discord), 23 per person and 50 distinct total (Slack), 50 per message (Mattermost). Without a cap, reaction spam and render cost grow without bound.
- Guests: ours does not say. The ecosystem refuses guests outright.
- Moderator clear: ours has no clear. The ecosystem has action 3, a moderator clear with a reason.

### 2.3 Borrow and avoid

Borrow:

- Tran 710/711/712, capability bit 19 (beside bits 1 and 17), fields 0x0F24-0x0F31, packed targets (kind 1 line, kind 2 instant message, kind 4 ephemeral line, kind 5 private message).
- The uint64 history id as the reaction target. No second ID space.
- One extended grapheme cluster, 1-64 bytes UTF-8, byte-for-byte comparison, server spelling in fully qualified form.
- Server-side aggregation: store per target, serve summaries with counts, serve the reactor list on demand (712, up to 100 nicks, newest first), serve the caller's own keys separately.
- Caps with named errors: 20 distinct keys per target, 5 per user per target, burst 10 then 1 per second, live window 200, batched 711. Named refusal codes (NoSuchTarget, NotAllowed, InvalidKey, TooManyKeys, TooManyOfYours, RateLimited, NoSuchEmoji, InvalidTarget), not silent drops.
- Reactions belong to accounts, not sessions or nicks. Guests refused.
- Moderator clear (action 3) with a recorded reason.
- Two emoji namespaces from day one: Unicode by codepoint, server emoji by id (bit 20). Keep the short name as display only; the code or id is the key, so a rename does not orphan reactions.
- History entries carry reaction summaries (sub-fields 0x0021 and 0x0023), so a catching-up client sees reactions with the lines.

Avoid:

- The plain-text fallback line as the default. It conflicts with the ecosystem draft, which forbids it, and it turns every reaction into a chat line for classic clients. On a busy server that is a flood of lines that are not messages. IRC's `+1` workaround is the proof of what that looks like.
- A second message ID space. Reactions, history, and replies must name the same line by the same id.
- Silent refusal of unknown or expired targets. Return a named reason code so the client can show something useful.
- Storing reactions as chat lines. Reactions are metadata on a message, not messages. Matrix and XMPP both model them as separate child events that never mutate the original.

### 2.4 Recommended spec changes

1. Renumber to tran 710 Send Reaction, 711 Reaction Changed, 712 Get Reactions, capability bit 19 (beside bits 1 and 17), fields 0x0F24-0x0F31. Drop 362/363 and field 115/116/117 as specified.
2. Target the uint64 history id in a packed target (kind 1 line, channel 0), not a separate uint32 id. This requires the history spec changes in section 1.4 first; reactions cannot be built before message IDs exist.
3. Define the key as one extended grapheme cluster, 1-64 bytes UTF-8, compared byte for byte. Any emoji in v1 is fine, but define it exactly.
4. Drop the plain-text fallback line as the default behavior. Record it as an open question, not a v1 behavior: the fogWraith draft lists an optional, off-by-default, author-only notice as open question 3. If Joshua wants classic clients to see reactions at all, the options are (a) nothing, as the ecosystem does, (b) an opt-in server setting that sends the fallback line, off by default, or (c) the Replies draft's approach of an operator-chosen classic decoration for the line. Do not ship the fallback as the default.
5. Add caps and named errors: 20 distinct keys per target, 5 per user per target, burst 10 then 1 per second, live window 200, batched 711 summaries. Refuse guests.
6. Add moderator clear (action 3) with a fixed recorded reason.
7. Store reactions per target in SQLite (`chat_reaction` shape: one row per account, key, and line), serve summaries on history entries (sub-fields 0x0021 and 0x0023) and on demand via 712. A redaction or retention delete removes the reactions with the line.
8. Defer server emoji keys (bit 20) to a later version, but keep the key type open for them: kind 1 Unicode now, kind 2 server emoji id later.

## 3. Inline image attachments in chat

### 3.1 What others did

#### Hotline ecosystem: fogWraith Capabilities-Inline-Media

Source: fogWraith/Hotline, Docs/Protocol/Capabilities-Inline-Media.md. No LICENSE file at the repo root.

- Capability bit 3, mask 0x0008. Access bit 57 (AccessSendMedia), in the standard 64-bit access bitmap, field 110. Operators grant it explicitly; off by default for guests.
- Tran 750 TranUploadMedia, tran 751 TranDownloadMedia. No new chat transaction: images ride on existing 105/106 (public and private chat) and 108/104 (private messages).
- Fields 0x0201-0x021F: 0x0201 TYPE (canonical MIME, string), 0x0202 ID (opaque handle, binary, max 64 bytes), 0x0203 PAYLOAD (bytes, only in 750/751), 0x0204 DECLARED_TYPE (hint, upload only), 0x0205 WIDTH, 0x0206 HEIGHT, 0x0207 BYTES (u32, server-supplied), 0x0208 UPLOAD_TOKEN, 0x0209 PART_INDEX (u16, zero-based), 0x020A PART_COUNT (u16), 0x020B PART_FINAL (u8), 0x020C MAX_BYTES, 0x020D MAX_DIMENSION, 0x020E MAX_PIXELS, 0x020F CHUNK_SIZE, 0x0210 MAX_FRAMES, 0x0211 MAX_DURATION_MS (all u32, login reply only, advisory), 0x0212 ERROR_CODE (u16: 0 generic, 1 too large, 2 unsupported format, 3 rate limited, 4 not authorized, 5 server busy).
- Flow: the client uploads bytes with 750 (single-shot, or chunked with a token from the first reply, part count, part index, final flag; token idle timeout recommended 30 seconds). The server returns a handle plus canonical type, width, height, and bytes. The client sends 105/108 with 0x0202 plus 0x0201 (both present or both absent; the server overwrites the type with the canonical value). Capable recipients get handle, type, width, height, and bytes on 106/104 and fetch canonical bytes with 751 (chunked replies possible). A handle has at least 128 bits of entropy. Handles are session-scoped from the client view; clients must not cache them across sessions.
- Validation pipeline, in order: AccessSendMedia check, per-account and per-IP quotas, size check, magic-byte sniff (declared MIME is a hint only), trailing-data check, dimension probe, bounded full decode, animated checks, re-encode, issue handle. Re-encode recommendation: PNG for alpha, JPEG otherwise, GIF preserved for animated GIF. EXIF orientation applied before re-encode. Output has no EXIF, ICC, XMP, PNG text chunks, or GIF comments. Original bytes are never relayed.
- Formats: JPEG, PNG, and GIF only (static and animated). SVG, WebP, AVIF, HEIC, TIFF, and ICO are explicitly forbidden under this capability bit.
- Limits (recommended defaults): max encoded payload 256 KiB, max dimension 2048 px per axis, max about 4.2 megapixels, max 150 animation frames, max 15 seconds animation, 1 upload per 10 seconds per account, 30 per hour per account, 100 per hour per IP, 60 downloads per minute per account, 2 concurrent upload sessions, handle lifetime 24 hours, decode budget 2 seconds and 64 MiB.
- Authorization: the download set is fixed at relay time (public chat: connected readers at relay time; private message: sender plus recipient; private room: sender plus members at relay time). Joining later does not grant retroactive access. Expired and unauthorized downloads both return generic "Media not found" (error code 0 or 4, same for both), so the error cannot be used to test whether a handle exists.
- Legacy fallback: strip all media fields and relay the text as-is. An optional media gateway is public chat only, off by default, at most once per chat transaction, canonical bytes only, URL with at least 128 bits of entropy in its path, and it replaces the text fallback (typically `[image]`) with the gateway URL for legacy recipients only. Private contexts never use the gateway.

#### Hotline ecosystem: hxd-ng implementation

Source: hxd-ng (Misha Nasledov), GPL-2.0-or-later, docs/inline-media.md in the hxd-ng repo, and the local reference copy in this workspace.

- Canonical bytes live in memory only, bounded by a total cap of 256 MiB with oldest-first eviction, for the 24-hour handle lifetime. Nothing touches disk, so there is nothing to scrub and nothing a restart leaves behind. The spec tells clients not to count on a handle across sessions.
- Authorization is captured at relay time in the domain, as principals rather than uids: a session for chat fan-out, a mailbox for a private message, so a queued PM's image is still fetchable by the account that eventually reads it. The set may narrow but never widen. The one exception is a moderator judging a reported image.
- The pipeline is its own crate (`hxd-media`) behind a `MediaCodec` trait: magic-byte sniff, hand-written JPEG/PNG/GIF container walkers that refuse polyglots, a bounded decode, and a re-encode that strips every byte of metadata by construction. A server built without the feature has no `[media]` section and never confirms bit 3.
- Deliberate departure from the spec recommendation: format follows source (JPEG in, JPEG out at quality 85 baseline; PNG in, PNG out; animated GIF in, GIF out; static GIF in, PNG out). The reason is that re-encoding an opaque PNG screenshot as JPEG is visibly worse and slightly larger. Nothing in the security argument depends on the choice.
- On the ng wire the bytes go over HTTP, not inside WebSocket JSON: `POST /media` and `GET /media/{handle}` with the session token as bearer. A browser wants fetch and a blob URL; base64 in a JSON frame is the wrong shape for a 200 KiB image.
- History entries carry media as mini-TLV sub-fields 0x0010-0x0014 (handle, MIME, width, height, bytes). A history reader gets the handle only while it can fetch it. The `history_access` setting decides: `recipients` (default, the spec's rule, no retroactive download rights) or `readers` (for public chat only, serving a line through 700 adds the reading session to the handle's set).
- The media gateway is not implemented. The spec requires it off by default; a legacy recipient sees the text the sender typed.
- A moderator can revoke a handle at once and keep the metadata; the canonical hash goes on a block list that refuses the same file's re-upload. A report can extend a handle's life for a moderator to judge.

#### Hotline ecosystem: hxd-ng attachments draft (unbuilt)

Source: hxd-ng, docs/attachments.md, status draft 2026-10-25, nothing built. This is the separate design for arbitrary files, and it is the closest ecosystem analog to our field 118 idea.

- An attachment is a file in the file area, in a server-owned folder (`Attachments/Lobby/2026-10/...`, `Rooms/<id>/...`, `Mail/<folder>/...`), so the local area's path rules, publishing, and resume are reused, and a classic client fetches one with an ordinary Hotline file transfer.
- The bytes are never re-encoded or inspected. Unlike an image, an attachment is served exactly as uploaded, download only, never rendered. Images keep using inline media.
- A reference is an id plus name, size, and SHA-256, recorded by the server at upload. The hash is checked when the file is published and whenever it is served.
- Upload is staged first and attached afterward: ask for a slot with name, size, and SHA-256, send pieces over HTTP, publish to staging on hash match (mismatch discards the partial and answers 422 hash_mismatch), then attach by id in the chat or message request. At most one attachment per line or message in v1. A staged upload not attached within an hour is deleted.
- Who may fetch is decided as inline media decides it: principals fixed at relay, history readers added for a logged room, mailboxes for mail. An attachment lives exactly as long as its row: the chat log line or the inbox message. A context with no row (a private chat, a server without history, a guest's mail) takes no attachment.
- Classic fallback: a recipient of a line with an attachment gets the text, then on a line of its own: `[file] report.pdf (45.9 MB) in Attachments/Lobby/2026-10`. Once the file is gone: `[file] report.pdf (45.9 MB), removed`.
- Defaults: one file max 64 MiB, 30 uploads per hour per sender, quota 512 MiB per sender, staged uploads expire after 1 hour.

#### Hotline ecosystem: GtkHx client

- Paperclip beside the chat and private-message input, hidden unless bit 3 is negotiated. Single-shot and chunked upload, placeholder row with type, dimensions, and size, immediate auto-fetch on receipt, animated GIF plays, click-to-view dialog with Save As and Open Externally. Chunk size is clamped to 60,000 bytes even if the server advertises more, to fit the 65,535-byte field limit. No cross-session image cache, no paste or drag-drop, no compose preview, no resize-on-oversized, no auto-load toggle.

#### Matrix

- Upload: `POST /_matrix/media/v3/upload` (authenticated, filename optional in query). Response is `{"content_uri": "mxc://server.example/mediaId"}`. Synapse generates a 24-character media ID.
- Message: a normal `m.room.message` event, `msgtype: "m.image"`, with `body` as filename, `url` as the `mxc://` URI, and `info: {h, w, mimetype, size, thumbnail_url, thumbnail_info}`. The client may upload its own thumbnail or ask the server to generate one.
- Render: the client converts `mxc://` to HTTP with the download endpoint for full size and the thumbnail endpoint (width, height, scale or crop) for previews. The server caches remote media from federated rooms.
- Auth: MSC3916, Matrix v1.11, moved downloads and thumbnails to authenticated endpoints and deprecated unauthenticated ones. Before that, anyone who knew the URL could fetch media.
- Verification: plain `m.image` has no content hash in the core spec. Integrity is via HTTPS and the homeserver. Hashes appear only in the encrypted-file form, where the event carries a `file` object with key, IV, and SHA-256 hash.
- Limits: no spec-mandated upload size. Synapse defaults: max upload size 50 MB, max image pixels 32M for thumbnailing. A single event (PDU) is capped at 64 KiB canonical JSON in Synapse, which is why bytes go through the media repo, not inside events.

#### XMPP

- Upload: XEP-0363 HTTP File Upload. Discovery lists the upload service; disco info advertises `urn:xmpp:http:upload:0` and, if limited, a `max-file-size` field. The client sends an IQ-get with filename, size, and content type, optionally with a purpose element (`message`, `profile`, `ephemeral`, `permanent`). The service replies with a slot containing a PUT URL and a GET URL. Only `Authorization`, `Cookie`, and `Expires` headers from the slot may be copied into the PUT. Both URLs must be HTTPS.
- Sharing, basic: XEP-0066 Out-of-Band Data (OOB). The message carries the URL in an `<x>` element and the same URL is also put in `<body>`, so a client without OOB support still sees a clickable link. That duplicated body is the fallback.
- Sharing, rich: XEP-0385 Stateless Inline Media Sharing (SIMS). The message wraps a file element with media type, name, size, one or more hashes (XEP-0300, sha3-256), description, a thumbnail, and sources with a reference URI (the XEP-0363 GET URL). Receivers check a local cache by hash before downloading, then verify the downloaded bytes against the advertised hash. XEP-0447 Stateless File Sharing is the successor path, carrying the same metadata plus `<url-data>`, with a fallback body marked by XEP-0428 and an OOB reference recommended for compatibility. XEP-0363 plus XEP-0066 remains the widely deployed baseline.
- Verification: XEP-0363 itself has no hash. Verification comes from SIMS or XEP-0447 hashes, or from an OMEMO-encrypted `aesgcm://` URL for encrypted files. A plain OOB URL is verified only by HTTPS and by trusting the host.
- Limits: no size limit in XEP-0363 itself. The service enforces its advertised `max-file-size` and returns `file-too-large` on overflow. Common deployments: Prosody defaults cited as 10 MiB per file and 100 MiB per day per user; other servers advertise up to 100 MiB.

#### Discord

- Upload with message create (multipart, up to 10 files per message). The attachment object carries `id`, `filename`, `size`, `content_type`, `url`, `proxy_url`, `width`, `height`, and `description`. No content hash. The client shows a resized proxied preview; click opens the original. CDN URLs for attachments are signed and expire; a copied link dies outside Discord in about a day.
- Size limits, per 2026 reporting: free 20 MB per file since 2026-08-13, Nitro Basic 50 MB, Nitro 1 GB since 2026-09-29, boosted servers 50 MB at level 2 and 100 MB at level 3. Size is checked before compression, so an oversize file is refused, not squeezed.

#### Slack

- `files.uploadV2` or file share in a message. The file object has `id`, `name`, `mimetype`, `size`, `url_private`, thumbnails, and `permalink`. Access to `url_private` needs a token. No hash is exposed. Limit is 1 GB per file on every plan. Up to 10 files dragged into one message. Previews are server generated and conditional: images preview only under 45 million pixels total and under 25,000 px on the longest side; Office files over 50 MB get no preview; both still download.

#### IRC

- No inline images in the protocol. A message carries only a URL as text. Options: an external host plus a bare link; `draft/FILEHOST` or `soju.im/FILEHOST` to upload to the server or bouncer host and post the link; classic DCC file transfer, peer to peer, rarely used now. Clients do the rendering: link previews fetch Open Graph or oEmbed data and show image thumbnails, page cards, or inline video, usually with a per-message preview cap and a setting to disable remote fetching for privacy and IP leak reasons. No hash verification is part of the chat protocol; the URL is opaque.
- The IRC case is the cautionary tale for our Files-area path idea: a bare path or URL in text works, but it is not an attachment. It has no authorization, no lifetime, no verification, and a dead host leaves a bare link.

#### Mattermost, Rocket.Chat, Zulip, Telegram

- Mattermost: files are first-class. Up to 10 attachments per post, file size 100 MB default and configurable, images up to 253 MB and 7680x4320, with server-generated previews and thumbnails and a local image proxy.
- Rocket.Chat: files stored in filesystem, GridFS, or S3, referenced in the message `files` or `fileUpload` fields. Default max upload 200 MB, admin configurable, with optional JWT-protected file URLs and room-member-only access.
- Zulip: `POST /api/v1/user_uploads` returns a `uri` like `/user_uploads/<realm>/<random>/<filename>`, embedded in message Markdown as `[name](url)`. Default max 25 MB, resumable `tus` upload in Zulip 10 for larger files. Images get small inline previews, no thumbnails when a message has more than 10 attachments.
- Telegram: files are referenced by opaque `file_id`, downloaded via `getFile`. No hash is exposed, only `file_unique_id` and `file_size`. Photos sent as photos are re-encoded and delivered in several `PhotoSize` variants; sending as a document preserves the original. Limits: users 2 GB per file, 4 GB with Premium; bots 50 MB upload on the standard Bot API, 2000 MB with a self-hosted Local Bot API Server.

### 3.2 How it maps to our spec

Our CHAT_IMAGE_ATTACHMENTS_SPEC.md proposes: upload first via tran 203 to the Files area, then send tran 105 with the usual field 101 text plus a new optional field 118 carrying the Files-area path plus the SHA-256 hash. The server passes field 118 through unchanged. A rich client downloads with tran 202, verifies the SHA-256, and renders inline. Classic clients ignore field 118 and see only the text. Limits: 8 MB max, JPEG/PNG/GIF/WebP only. Paths with `..` segments or absolute paths are rejected.

Mapping:

- The upload-first, reference-in-chat shape is right, and every implementation does it that way. Bytes never ride inside a chat transaction.
- The reference itself is wrong in three ways. First, it names a Files-area path, which leaks server filesystem layout onto the wire and lets any client that can read the path fetch the file through the ordinary file area, bypassing whatever authorization the chat relay intended. The ecosystem uses an opaque server-issued handle (16 bytes, at least 128 bits of entropy) that names nothing and authorizes only its holders. Second, it puts the SHA-256 on the wire as the verification mechanism. The ecosystem does not do that for chat images: Matrix has no hash on plain images, XMPP puts the hash in SIMS but the widely deployed baseline (OOB) has none, Discord and Slack expose no hash. The hash exists in the ecosystem only on the server-emoji catalog and in the unbuilt attachments draft for arbitrary files. Third, the server does nothing but pass the reference through. The ecosystem server validates, canonicalizes, and re-encodes every image before anyone sees it, and strips all metadata by construction. A pass-through reference means a malicious or careless upload (EXIF GPS, polyglot, hostile decoder input) reaches every recipient exactly as sent.
- The 8 MB cap is far above the ecosystem. The fogWraith default is 256 KiB. Matrix Synapse defaults to 50 MB, but that is a homeserver with a media repo and thumbnails, not a chat extension. Discord free is 20 MB. XMPP deployments commonly advertise 10 MiB. Our 8 MB sits between the Hotline extension default and the big-platform defaults, with no justification given.
- WebP is explicitly forbidden under the fogWraith inline-media capability bit. Our spec allows it. The ecosystem forbids it by name along with SVG, AVIF, HEIC, TIFF, and ICO, because the validation pipeline is written for exactly three formats.
- Our spec has no access bit, no quotas, no handle lifetime, and no authorization model. The ecosystem has all four: access bit 57 (off by default for guests), per-account and per-IP quotas, a 24-hour handle lifetime, and a download set fixed at relay time as principals.
- Our spec has no chunked upload or download. A 65,535-byte field cannot carry an 8 MB image in one transaction, and our spec's upload path (tran 203) is the file transfer path, which does carry large files, but the reference design never says how a client learns the upload finished or what to do if it did not. The ecosystem has explicit chunked upload (token, part index, part count, final flag, 60,000-byte chunks in GtkHx) and chunked download.
- Our spec correctly keeps the image in the Files area as a normal file, which matches the attachments draft's approach for arbitrary files. But for images, the ecosystem deliberately does not do that: inline media bytes live in memory for 24 hours and are gone on restart, while attachments live in the file area for as long as their message does. The two lifetimes are different on purpose.

### 3.3 Borrow and avoid

Borrow:

- The handle model: tran 750 upload, tran 751 download, capability bit 3, access bit 57 (off by default), opaque 16-byte handle, canonical type, width, height, and bytes supplied by the server, not the client.
- The validation pipeline in order: access check, quotas, size check, magic-byte sniff (declared MIME is a hint only), trailing-data check, dimension probe, bounded full decode, animated checks, re-encode, issue handle. Re-encode strips metadata by construction; never relay original bytes.
- Format follows source, as hxd-ng does, or the spec recommendation (PNG for alpha, JPEG otherwise, GIF preserved for animated GIF). Either way, the re-encode is the security property.
- Quotas and limits: 256 KiB default max payload, 2048 px per axis, about 4.2 megapixels, 150 frames and 15 seconds for animation, 1 upload per 10 seconds and 30 per hour per account, 100 per hour per IP, 60 downloads per minute, 2 concurrent upload sessions, 24-hour handle lifetime, decode budget 2 seconds and 64 MiB. Advertise the six limits in the login reply (fields 0x020C-0x0211).
- Chunked upload and download with a token, part index, part count, and final flag. Chunk size 60,000 bytes, to fit the 65,535-byte field limit.
- Authorization fixed at relay time as principals (session for chat, mailbox for private messages). Expired and unauthorized downloads answer identically ("Media not found"), so the error cannot be used to test whether a handle exists.
- History entries carry media as mini-TLV sub-fields 0x0010-0x0014, with the handle sent only while the reader can fetch it. A reader without inline media gets `[image]` for an otherwise empty body.
- The attachments model for non-image files: staged upload, SHA-256 recorded at upload and checked on publish and on serve, server-owned folder, classic suffix line `[file] name (size) in Attachments/...`, lifetime tied to the message row. Do not conflate images and arbitrary files; they are two features with different pipelines.
- The slot idea from XMPP XEP-0363 and Matrix: ask for an upload slot, upload over HTTP, share only the reference. For our web client and HTTP relay, the ng wire's `POST /media` and `GET /media/{handle}` shape is the natural fit.
- Advertise the effective upload limit in the login reply so the client can refuse before upload instead of failing mid-send. Discord's silent tier changes are the cautionary case.

Avoid:

- A Files-area path on the wire as the image reference. It leaks layout, bypasses relay-time authorization, and has no lifetime.
- A SHA-256 on the wire as the image verification mechanism. It is the wrong layer: the server's re-encode is the integrity story for images. Keep SHA-256 for the attachments draft, where the bytes are served exactly as uploaded and the hash is the only check.
- Pass-through relay of an unvalidated reference. The server must validate and canonicalize before relay, or the first hostile image reaches every client.
- WebP, SVG, AVIF, HEIC, TIFF, and ICO under the inline-media bit. The pipeline is written for three formats. WebP can come later under a separate capability or not at all.
- An 8 MB cap with no justification. Start at the ecosystem default of 256 KiB and let the operator raise it.
- Storing inline media bytes on disk with no lifetime. The ecosystem keeps them in memory for 24 hours and lets a restart forget them. If a picture must survive a restart, it is an attachment, not inline media.
- Unauthenticated media URLs. Matrix had to retrofit auth in MSC3916 because a bare media link was a public CDN link. Require auth on download from day one, or make the URL itself a capability with an expiry.

### 3.4 Recommended spec changes

1. Replace field 118 (Files-area path plus SHA-256) with the fogWraith inline-media shape: tran 750 upload, tran 751 download, capability bit 3, access bit 57, opaque 16-byte handle in field 0x0202 plus canonical type in 0x0201, width, height, and bytes in 0x0205-0x0207. Images ride on 105/106 and 108/104 as today, with the two companion fields.
2. Add the server-side validation pipeline (sniff, walk to exact end, dimension probe, bounded decode, animated checks, re-encode, metadata stripped by construction) and the six coarse error codes (0 generic, 1 too large, 2 unsupported format, 3 rate limited, 4 not authorized, 5 server busy).
3. Change the cap from 8 MB to 256 KiB default, operator configurable, and the format list from JPEG/PNG/GIF/WebP to JPEG/PNG/GIF only. Note WebP as a future capability, not v1.
4. Add chunked upload and download (token, part index, part count, final flag, 60,000-byte chunks) and the quotas (1 per 10 seconds, 30 per hour per account, 100 per hour per IP, 60 downloads per minute, 2 concurrent sessions, 24-hour handle lifetime, 256 MiB total canonical bytes with oldest-first eviction).
5. Add the authorization model: download set fixed at relay time as principals, expired and unauthorized both answering "Media not found", and the `history_access` decision (default `recipients`, opt-in `readers` for public chat only).
6. Add history sub-fields 0x0010-0x0014 for media on history entries, with the handle sent only while the reader can fetch it.
7. Keep the SHA-256 and Files-area ideas, but move them to a separate attachments spec for arbitrary files, following the hxd-ng attachments draft: staged upload, hash checked on publish and on serve, server-owned folder, classic suffix line, lifetime tied to the message row. Images and files are two features.
8. For the HTTP relay and web client, use the ng wire shape: `POST /media` and `GET /media/{handle}` with a session bearer token, not base64 in a JSON frame.

## 4. Cross-cutting lessons

- One stable, server-assigned message ID, used for every reference: history cursor, reaction target, reply target, and the id the sender learns from its own send. The ecosystem converged on the uint64 history id. XMPP's split between stanza id, origin-id, stanza-id, and MAM UID is the main thing to avoid. Slack's `ts` decimal string and Rocket.Chat's random `_id` plus separate `ts` are the same mistake in smaller form.
- Cursor paging on the ID, not offset paging. Discord `before`/`after`/`around`, Zulip `anchor` plus `num_before`/`num_after`, IRC `CHATHISTORY BEFORE/AFTER/AROUND`, Matrix `from`/`dir`, and XMPP RSM `before`/`after` all do this. Offset paging breaks when messages arrive or are deleted mid-page.
- Server time plus server ID on every message, IRCv3 style (`server-time` plus `msgid`, `echo-message` for the sender). This makes replay, dedupe, and cross-device ordering deterministic. Our history spec has timestamps in the entry format already; the live 106 path needs the same treatment through Structured Chat.
- Reactions as a first-class triple (message id, user, emoji) with a denormalized count, plus add and remove events. Store the reactor list separately from the count, and treat the count as authoritative, because the list is often truncated. Discord, Slack `reactions.get`, and Zulip all do this.
- A hard distinct-emoji cap per message and a per-user cap, with a named error, not a silent drop. Discord 20 (error 30010), Slack 23 per person and 50 distinct total, Mattermost 50, fogWraith 20 per target and 5 per user.
- Images as a first-class attachment object, not a URL or path in text: id, filename, size, MIME, dimensions, original URL, preview URL. Discord, Slack, Mattermost, and Zulip all do this. IRC does not, and pays for it in dead links and IP leaks. Generate the preview server side, serve it through a proxy, and sign the original URL with an expiry.
- Two emoji namespaces from day one: Unicode by codepoint, custom by `name:id` (Discord) or `emoji_code` plus `reaction_type` (Zulip) or server emoji id (fogWraith bit 20). Keep the short name as display only; the code or id is the key, so a rename does not orphan reactions.
- Advertise limits in the login reply or capability response, so the client can refuse before upload instead of failing mid-send. The fogWraith specs do this for history retention and media limits. Discord's silent tier changes are the cautionary case.
- Decide the old-client story explicitly for each feature, rather than discovering it later. The ecosystem decided it three different ways: history has an optional legacy replay (off by default), reactions have no fallback at all (explicitly forbidden), and images strip the fields and keep the text. Our specs should state the old-client story for each feature in the same explicit way.
- Retention must be published as one rule (visible until X, deleted at Y), not a silent visibility cliff. Slack free 90-day hiding versus 1-year deletion is the confusing case. The fogWraith login reply fields (0x0F07/0x0F08) are the mechanism.
- History visibility is fixed at send time (Matrix `m.room.history_visibility`), so a later setting change cannot retroactively expose or hide old messages. Private chats are never logged, everywhere, and that rule is load-bearing.
- Upload as a slot: ask for a PUT URL and a GET URL, upload over HTTP, then share only the reference in chat. Matrix `mxc://` and XMPP XEP-0363 both do this. Bytes never ride inside a chat transaction.
- Do not trust the client to verify files. No major system puts a content hash in the plain attachment object; verification is access control plus signed URLs plus server-side type and size checks. If integrity matters, add an explicit hash field at design time, as XMPP SIMS does, and do not assume the URL implies one.

## 5. Sources and credits

Hotline ecosystem:

- fogWraith/Hotline protocol documents (Capabilities, Capabilities-Chat-History, Capabilities-Reactions, Capabilities-Replies, Capabilities-Structured-Chat, Capabilities-Inline-Media, Capabilities-Server-Emoji), fogWraith and contributors, draft status, no LICENSE file found at the repo root. https://github.com/fogWraith/Hotline
- hxd-ng server and docs (chat-history.md, reactions.md, inline-media.md, attachments.md, server-emoji.md, hotline-ng.md), Misha Nasledov, GPL-2.0-or-later. https://github.com/mishan/hxd-ng
- GtkHx client and docs (hotline-protocol.md, inline-media.md), Misha Nasledov. https://github.com/mishan/gtkhx
- Hotline Navigator client, bourbonicfisky/Hotline-Navigator. License not verified in this research. https://github.com/bourbonicfisky/Hotline-Navigator
- OpenLine (Hotsprings 1.9 GPL source), scottanderson/openline. The 1.9.1 baseline.
- Lemoniscate server, persistent chat history with JSONL storage. https://www.vivahx.com/software/lemoniscate.html
- Mobius (MIT, github.com/jhalter/mobius, forked as github.com/j0shed/htln): the TRTP server our specs target.
- gemoji shortcode list, used by the hxd-ng server emoji catalog, MIT license.

Other protocols and apps:

- Matrix spec and MSC2674, MSC2675, MSC2677 (reactions), MSC3916 (authenticated media). https://spec.matrix.org
- XMPP XEP-0313 (Message Archive Management), XEP-0359 (Unique and Stable Stanza IDs), XEP-0444 (Message Reactions), XEP-0363 (HTTP File Upload), XEP-0066 (Out-of-Band Data), XEP-0385 (Stateless Inline Media Sharing), XEP-0447 (Stateless File Sharing), XEP-0059 (Result Set Management). https://xmpp.org/extensions/
- Discord developer documentation (message object, reactions, attachments, snowflakes). https://docs.discord.com/developers/
- Slack API documentation (conversations.history, reactions.add/get, files.uploadV2). https://docs.slack.dev/
- IRCv3 specifications (message-tags, server-time, echo-message, chathistory) and the `+draft/react` draft. https://ircv3.net/
- Mattermost documentation (posts, reactions, file limits). https://docs.mattermost.com/
- Rocket.Chat developer documentation (message schema, channel history, file storage). https://developer.rocket.chat/
- Zulip API documentation (get-messages, upload-file, reactions). https://zulip.com/api/
- Telegram API documentation (reactions, messages.getHistory, files). https://core.telegram.org/

Research assistance: three parallel research passes (Hotline ecosystem, Matrix and XMPP, Discord/Slack/IRC and others) contributed the per-system findings above. All limits and behaviors are as found on 2026-12-08 and change often; verify against the linked sources before building on a number.
