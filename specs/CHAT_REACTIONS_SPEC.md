# Chat Reactions Spec

Hotline 2.0 protocol extension. Version 0.2.0, revised 2026-12-08.

Version 0.1.0 invented its own transaction numbers (362/363), its own uint32 message IDs, and a plain-text fallback line as the default. Version 0.2.0 adopts the ecosystem shapes documented in CHAT_FEATURES_PRIOR_ART_2026-12-08.md: trans 710/711/712, the fogWraith Capabilities-Reactions draft, and the hxd-ng implementation, with the uint64 history ID as the reaction target. Joshua approved the adoption on 2026-12-08, and chose to keep the plain-text fallback idea as a server-side opt-in setting, off by default.

## Scope: a Hotline 2.0 extension

This is a Hotline 2.0 extension. It is not part of Hotline 1.9.1 or the OpenLine spec. Anything not in 1.9.1 or OpenLine is reserved for the 2.0 spec, and this feature lives there. Clients that speak only 1.9.1 see nothing new and lose nothing.

## Problem

There are no emoji reactions in the protocol, and chat messages have no message IDs. Tran 106 carries only field 101 text, plus optional field 114 chat ID for private chats. There is nothing to react to: a client cannot point at a message and say "this one, with this emoji", because the message has no stable identity to point at. Reactions need message IDs first, then a reaction transaction set on top of them.

## Proposal

The server assigns a message ID to every public chat message, and clients react to a message by its ID. The message ID is the uint64 history ID defined in CHAT_HISTORY_SPEC.md: one ID space, shared by history, reactions, and replies. There is no second ID space. Reactions cannot be built before message IDs exist; the history spec is a prerequisite.

A client sends tran 710 to react. The server stores the reaction per target and broadcasts summaries with tran 711. A client asks for current reactions with tran 712.

## Protocol

### Capability and access

- Capability bit 19, mask 0x00080000, only beside bit 1 (UTF-8) and bit 17 (Structured Chat), never on a server link.
- Access: AccessReact requested, likely bit 69, not allocated and not claimed. The interim fallback is ACCESS_SEND_CHAT (bit 10). Guests MUST be refused NotAllowed, whatever their access bits say.
- A reaction belongs to an account, not a session or nick, and survives nick change and reconnect. A user may react to their own message.

### Transactions

| Transaction | Direction | Description |
| --- | --- | --- |
| 710 Send Reaction | Client to server, request/reply | Add, remove, or clear a reaction |
| 711 Reaction Changed | Server to client, notification, task ID 0 | Batched summary broadcast |
| 712 Get Reactions | Client to server, request/reply | Current reactions for 1 to 50 targets |

### Fields

| Field | Type | Description |
| --- | --- | --- |
| 0x0F24 | bytes | DATA_TARGET, packed target (see below) |
| 0x0F25 | text | DATA_REACTION_KEY, the emoji key |
| 0x0F26 | u8 | DATA_REACTION_ACTION: 1 add, 2 remove, 3 clear, 4 summary |
| 0x0F27 | u32 | DATA_REACTION_COUNT |
| 0x0F29 | bytes | DATA_REACTION_SUMMARY |
| 0x0F2B | bytes | DATA_REACTION_TARGETS, login reply |
| 0x0F2C | u32 | DATA_MAX_REACTION_KEYS, login reply |
| 0x0F2D | u32 | DATA_MAX_REACTIONS_PER_USER, login reply |
| 0x0F31 | bytes | DATA_REACTION_MINE, the caller's own keys |
| 0x0F2A | text | DATA_CHAT_REASON, refusal reason code |

### Packed targets

Targets are packed binary, from the Replies draft:

- Kind 1, a line: u8 kind, u32 channel, u64 line ID. This is the v1 target: a public chat line named by its uint64 history ID, channel 0.
- Kind 2, an instant message: guid plus sender login.
- Kind 4, an ephemeral line: u32 chat ID, u64 ephemeral ID.
- Kind 5, a private message: 17-byte reference, u8 stored flag plus 16 random bytes.
- Kind 3 (signed) is reserved.

V1 covers kind 1 only. Kinds 2, 4, and 5 are defined for later versions, not built in v1.

### Reaction key

Kind 1 is one Unicode emoji: exactly one extended grapheme cluster, 1-64 bytes UTF-8, compared byte for byte. The server spells the key back in fully qualified form. Any emoji is allowed in v1; there is no fixed set. Kind 2 is a server emoji, a u32 emoji ID (see Server Emoji below). No image is ever a reaction key.

### Tran 710, 711, 712

Tran 710 Send Reaction carries the packed target (0x0F24), the key (0x0F25), and the action (0x0F26): 1 add, 2 remove, 3 clear. Action 3 is a moderator clear: no key, offered where the account holds access bit 22 (disconnect users) as the draft example, with a fixed recorded reason. The reply carries a reason code in 0x0F2A when the reaction is refused.

Tran 711 Reaction Changed is a server notification to every bit 19 session that can read the target. It carries summaries, not one event per reactor. A line summary names no reactor. Tran 711 is batched at least 1 second per channel per session.

Tran 712 Get Reactions takes 1 to 50 targets and returns summaries in request order, plus DATA_REACTION_MINE for the caller. With one target plus a key, it returns up to 100 reactor nicks, newest first.

History entries carry reaction summaries as mini-TLV sub-fields: 0x0021 REACTIONS (shared summary) and 0x0023 REACTIONS_MINE. See CHAT_HISTORY_SPEC.md.

### Reason codes

Refusals carry a named reason code in field 0x0F2A, not a silent drop: NoSuchTarget, NotAllowed, InvalidKey, TooManyKeys, TooManyOfYours, RateLimited, NoSuchEmoji, InvalidTarget. The numeric codes for InvalidKey (3), TooManyKeys (4), and TooManyOfYours (5) follow the ecosystem draft.

## Behavior

- The server assigns message IDs in order, one per public chat message, as it broadcasts each message. See CHAT_HISTORY_SPEC.md.
- A reaction targets a message ID the server has issued. Reacting to an unknown or expired target is refused with a named reason code.
- A user has at most one reaction of a given emoji on a given message. Sending the same emoji twice does not stack it. Sending it again after a remove re-adds it. Each emoji is a separate reaction.
- The server stores reactions per target (one row per account, key, and line) and serves summaries with counts, the reactor list on demand, and the caller's own keys separately.
- Reactions are stored with the history log. When a client requests history, reactions to buffered messages travel with it as sub-fields 0x0021 and 0x0023, so a client that catches up sees the reactions too.
- A tombstoned or retention-pruned line loses its reactions. Stored private message reactions survive logoff where offered; unstored private message and instant message reactions are relayed only, held nowhere.
- Ephemeral-line reactions live in memory only, within the Structured Chat ephemeral window (200 lines) and byte cap (16 MiB server-wide). They vanish when the line leaves the window, the chat closes, or the server restarts.

## Classic-client behavior

A client that does not negotiate bit 19 never sees a reaction. The server MUST NOT synthesize a reaction line for it, by default. This is the ecosystem rule, and it is the default here too.

### Plain-text fallback: server-side opt-in, off by default

Joshua chose to keep the plain-text fallback idea as an opt-in server setting, not as the default. The setting is:

- Config key `ReactionFallbackLine`, boolean, default false.
- Managed in the user manager like the broadcast policy (a checkbox in Server Control, saved through the config helper, no restart to change).
- When ON, the server also sends a fallback plain-text chat line for each reaction, to sessions without bit 19, in the form:

`Name <emoji> "quoted original"`

For example, if Dana reacts with a heart to the message "good morning", a classic client sees a chat line reading: Dana <heart> "good morning". This follows the iOS SMS style, where a reaction appears as a readable line quoting the original. Rich clients that understand tran 711 render the reaction on the message and ignore the fallback line, so the reaction does not appear twice.

- When OFF (the default), no fallback line is sent, and classic clients see nothing, matching the ecosystem.

The ecosystem position is recorded here for the record: the fogWraith reactions draft explicitly forbids synthesizing a reaction line for non-capable clients, and lists an optional, off-by-default, author-only notice as open question 3. This server's opt-in setting is the equivalent of that open question, answered yes by the operator, off by default.

## Limits

- Max 20 distinct keys per target.
- Max 5 keys per user per target.
- Rate: burst 10, then 1 per second.
- Live push window: 200 most recent lines per channel.
- Tran 711 batched at least 1 second per channel per session.
- Tran 712 takes 1 to 50 targets per request, and returns up to 100 reactor nicks for one target plus a key.
- One emoji per reaction. Field 0x0F25 carries one extended grapheme cluster, 1-64 bytes UTF-8.
- Reactions apply to public chat messages (kind 1 targets) in v1.
- Guests are refused, always.

## Out of scope

- Reaction counts UI. How a client shows a count, a list of reactors, or a picker is a client decision. The protocol only carries the reaction events and summaries.
- Custom stickers. Reactions are emoji only in v1. Stickers, custom images, and animated reactions are not in this spec.
- Reactions on PMs and instant messages (kinds 2, 4, 5). Defined as target kinds for later versions, not built in v1.
- Server emoji keys (capability bit 20, tran 713-716). Deferred to a later version. The key type is kept open for them: kind 1 Unicode now, kind 2 server emoji ID later. Two emoji namespaces from day one: Unicode by codepoint, server emoji by ID. The short name is display only; the code or ID is the key, so a rename does not orphan reactions.

## Open Questions

- Fixed emoji set or any emoji: any emoji is the v1 choice. A fixed set would give a tidier UI and a smaller abuse surface, but needs a list and a way to update it.
- Fallback line scope: the opt-in sends the fallback to sessions without bit 19. Should it be author-only (only the message author sees the notice), as the fogWraith draft's open question 3 suggests, or to every non-capable session? This spec sends it to every non-capable session that can read the line, matching the original idea. The author-only variant stays open.

## Credits

- Hotline Protocol 1.9 document: transaction and field numbers, and the chat transaction shapes this extension builds on.
- fogWraith/Hotline protocol documents, Capabilities-Reactions and Capabilities-Replies (draft, no LICENSE file found at the repo root, https://github.com/fogWraith/Hotline): trans 710/711/712, capability bit 19, fields 0x0F24-0x0F31, packed targets, key definition, caps, reason codes, and the explicit rule against synthesizing reaction lines. Studied, not copied; no code reused.
- hxd-ng, Misha Nasledov, GPL-2.0-or-later (https://github.com/mishan/hxd-ng): the `chat_reaction` table shape, the batched 711 summaries, and the GtkHx client behavior. Studied, not copied; no code reused.
- CHAT_FEATURES_PRIOR_ART_2026-12-08.md: the comparison that drove this revision, including Matrix MSC2674/2675/2677, XMPP XEP-0444, Discord, Slack, and IRC `+draft/react`.
- Mobius (MIT, github.com/jhalter/mobius, forked as github.com/j0shed/htln): the TRTP server this extension targets.
- The htln codebase itself: the server implementation the reaction store will live in.
