# Chat History Spec

Hotline 2.0 protocol extension. Version 0.2.0, revised 2026-12-08.

Version 0.1.0 invented its own transaction numbers (360/361) and a memory-only ring buffer. Version 0.2.0 adopts the ecosystem shapes documented in CHAT_FEATURES_PRIOR_ART_2026-12-08.md: tran 700, the fogWraith Capabilities-Chat-History draft, and the hxd-ng implementation. Joshua approved the adoption on 2026-12-08.

## Scope: a Hotline 2.0 extension

This is a Hotline 2.0 extension. It is not part of Hotline 1.9.1 or the OpenLine spec. Anything not in 1.9.1 or OpenLine is reserved for the 2.0 spec, and this feature lives there. Clients that speak only 1.9.1 see nothing new and lose nothing.

## Problem

The server keeps no chat history. Chat is ephemeral and broadcast live only. A user who logs in sees nothing said before they arrived. A conversation that happened five minutes ago is gone for anyone who was not there to see it. New users join a silent room with no context, and returning users cannot catch up on what they missed.

## Proposal

The server keeps a persistent log of public chat lines, each with a server-assigned message ID, and serves it to a client on request with cursor paging. History is opt-in: only clients that request it receive it. Nothing changes for clients that never ask.

## Message IDs

Every public chat message gets a server-assigned message ID. The ID is a uint64, opaque, monotonically increasing, never reused, not even across restarts or deletes. Clients must not interpret the value, only compare it for order and pass it back as a cursor.

The message ID is the single ID space shared by history, reactions, and replies. There is no second ID space. A reaction names a line by its history ID. A reply names a line by its history ID. A client that learns a line's ID from a live message, from a history page, or from a reaction can use that same ID everywhere.

IDs come from the storage rowid (SQLite AUTOINCREMENT), so they are never reused. A line is appended and given its ID before it is fanned out to clients, under one lock, so history order is live order. That is what lets a client dedupe a live line against a catch-up page by ID alone.

## Protocol

### Capability and access

- Capability bit 4, mask 0x0010, negotiated in field 0x01F0 (DATA_CAPABILITIES) at login.
- Access bit 56 (AccessReadChatHistory), falling back to access bit 9 (ACCESS_READ_CHAT) where bit 56 has no meaning.
- The login reply advertises retention in fields 0x0F07 MAX_MSGS and 0x0F08 MAX_DAYS (u32, 0 means unlimited), when non-zero.

### Transactions

| Transaction | Direction | Description |
| --- | --- | --- |
| 700 Get Chat History | Client to server | Request a page of public chat history |
| 701 Get Chat History Info | Reserved | Reserved by the ecosystem draft |
| 702 Channel Management | Reserved | Reserved by the ecosystem draft |
| 703 Delete (tombstone) | Reserved | Reserved by the ecosystem draft, for redaction |
| 704 Edit | Reserved | Reserved by the ecosystem draft |
| 705-709 | Unassigned | Unassigned |

### Fields

| Field | Type | Description |
| --- | --- | --- |
| 0x0F01 | u32 | Channel ID. 0 is public chat. Channels 1 and up are reserved for the future; channel 0 is the only required channel |
| 0x0F02 | u64 | BEFORE cursor, exclusive |
| 0x0F03 | u64 | AFTER cursor, exclusive |
| 0x0F04 | u16 | LIMIT, default 50 |
| 0x0F05 | bytes | ENTRY, repeated packed binary, one per line |
| 0x0F06 | u8 | HAS_MORE |
| 0x0F07 | u32 | MAX_MSGS, login reply only, informational, 0 means unlimited |
| 0x0F08 | u32 | MAX_DAYS, login reply only, informational, 0 means unlimited |

### Entry layout

One field 0x0F05 per line, packed binary:

u64 id, i64 Unix seconds, u16 flags, u16 icon, u16 nick length, nick, u16 message length, message, then optional mini-TLV sub-fields (u16 type, u16 length, bytes; unknown types are skipped).

Flags: bit 0 action (/me), bit 1 server message, bit 2 deleted (tombstone: id and timestamp kept, nick and text may be empty). Bit 3 ephemeral is proposed by Structured Chat for live lines only, never in a 700 entry.

Media on a history entry rides as mini-TLV sub-fields: 0x0010 media handle, 0x0011 MIME type, 0x0012 width, 0x0013 height, 0x0014 byte size. See CHAT_IMAGE_ATTACHMENTS_SPEC.md. A recipient without inline media gets `[image]` substituted for an otherwise empty body.

Reactions on a history entry ride as mini-TLV sub-fields: 0x0021 REACTIONS (shared summary), 0x0023 REACTIONS_MINE (the caller's own keys). See CHAT_REACTIONS_SPEC.md.

### Paging

BEFORE and AFTER are exclusive cursors. Neither means the newest up to limit. BEFORE only means older. AFTER only means catch-up since the last seen ID. Both mean the exclusive range between them. Replies are always oldest first. HAS_MORE means more exists in the direction of the query. The server may clamp the limit; the maximum page is 200.

Rate limit: 10 requests per second per client.

Resync rule: after a dropped connection, fetch history with AFTER set to the last rendered line ID and loop on HAS_MORE until it is false. A client that assumes one page is enough will miss lines when the gap is over one page.

### Structured Chat companion

Capability bit 17, field 0x0F33 DATA_CHAT_LINE, sends every live tran 106 with its history entry attached, so a capable client learns a line's ID live instead of only from tran 700. A kept line carries its history ID. A line nobody keeps (private chat, or a public line on a server without history) carries an ephemeral ID from a per-chat counter starting at a random value below 2^62, with the ephemeral flag set. A line sent to one session alone is numbered 0 and cannot be named.

## Behavior

- The server appends every public chat message to the log as it broadcasts it, under the same lock, so the log order matches the broadcast order.
- History is public chat only. Private chats are never stored and never served. Servers MUST NOT persist private chats.
- The client marks history lines as history. How it marks them is a client choice: a divider, a dimmed style, a "catching up" label, or plain display with no mark. The protocol does not dictate the display. The client must not present history lines as if they just arrived live.
- A client that requests history and then stays connected receives live chat normally after that. History is a catch-up, not a subscription.
- Server messages and broadcasts are not chat messages and are not stored in the log, unless they were sent as public chat.

## Classic-client behavior

Clients that never send tran 700 get nothing new, no change. They see live chat exactly as before. No history transaction is ever pushed to a client that did not ask for one.

Legacy replay is off by default. A server MAY send recent lines as ordinary tran 106 to clients without bit 4, formatted as `\r[HH:MM] name:  text`, after USER_GETLIST, never to a bit 4 session. The common default is 30 lines. A period client cannot tell replay from live chat, which is why replay defaults off.

## Storage

Persistent SQLite log. One table (`chat_line`) in a SQLite file under the server config directory. The ID is an AUTOINCREMENT rowid, so IDs are never reused, even across deletes.

Defaults: 10,000 lines, 0 days (unlimited age). A sweeper prunes past retention once an hour, never on the request path. Retention is operator policy, advertised in the login reply (fields 0x0F07 and 0x0F08).

Tombstones: a redacted line keeps its ID and timestamp with nick and body emptied, so a client paging past it does not skip or repeat. Tran 703 is reserved for the delete that creates a tombstone.

## Limits

- Page default 50, maximum 200. The server clamps larger requests.
- Rate limit 10 history requests per second per client.
- Retention default 10,000 lines, 0 days. Operator configurable.
- Each message is capped at the existing chat line length. History does not raise the length limit.
- History is the lobby public chat only (channel 0). No per-user filtering in v1.

## Out of scope

- Search. No query, no keyword filter, no date range. The client pages with cursors.
- Per-room history. Rooms are a separate module, planned later. When rooms exist, history per room is a rooms question, not this spec. Channels 1 and up are reserved for that.
- Edit (tran 704) and channel management (tran 702). Reserved, not defined here.
- File attachments in history beyond the media sub-fields. An image attachment message appears in history as its text line plus its media sub-fields. See CHAT_IMAGE_ATTACHMENTS_SPEC.md.

## Open Questions

- Retention defaults: 10,000 lines and unlimited age follow the hxd-ng defaults. Is that the right retention for this server, or should it be smaller?
- Legacy replay: off by default in this spec. Should it stay off, or should this server enable it with a count?

## Credits

- Hotline Protocol 1.9 document: transaction and field numbers, and the chat transaction shapes this extension builds on.
- fogWraith/Hotline protocol documents, Capabilities-Chat-History (draft, no LICENSE file found at the repo root, https://github.com/fogWraith/Hotline): tran 700, fields 0x0F01-0x0F08, capability bit 4, access bit 56, entry layout, paging rules, tombstones. Studied, not copied; no code reused.
- hxd-ng, Misha Nasledov, GPL-2.0-or-later (https://github.com/mishan/hxd-ng): the SQLite `chat_line` implementation, the hourly sweeper, the legacy replay default, and Structured Chat bit 17. Studied, not copied; no code reused.
- CHAT_FEATURES_PRIOR_ART_2026-12-08.md: the comparison that drove this revision, including Matrix, XMPP MAM, Discord, Slack, and IRC chathistory.
- Mobius (MIT, github.com/jhalter/mobius, forked as github.com/j0shed/htln): the TRTP server this extension targets.
- The htln codebase itself: the server implementation the history log will live in.
