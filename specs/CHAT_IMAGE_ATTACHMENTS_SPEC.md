# Chat Image Attachments Spec

Hotline 2.0 protocol extension. Version 0.2.0, revised 2026-12-08.

Version 0.1.0 put a Files-area path plus a SHA-256 hash in a new field 118 on the chat transaction, and passed it through unchanged. Version 0.2.0 adopts the ecosystem shapes documented in CHAT_FEATURES_PRIOR_ART_2026-12-08.md: trans 750/751, the fogWraith Capabilities-Inline-Media draft, and the hxd-ng implementation, with an opaque server-issued handle and a server validation pipeline. Joshua approved the adoption on 2026-12-08.

## Scope: a Hotline 2.0 extension

This is a Hotline 2.0 extension. It is not part of Hotline 1.9.1 or the OpenLine spec. Anything not in 1.9.1 or OpenLine is reserved for the 2.0 spec, and this feature lives there. Clients that speak only 1.9.1 see nothing new and lose nothing.

## Problem

Chat is text only. Tran 105 send and tran 106 receive carry field 101 text, and the server formats public chat as "\r%13.13s:  %s". There is no image in chat. Files go through the file area instead (tran 200 list, tran 202 download, tran 203 upload), which is a separate flow from chatting: a user uploads a file, then has to tell people in chat to go find it. There is no way to put a picture in the conversation itself.

## Proposal

An image is uploaded first through a dedicated upload transaction, validated and re-encoded by the server, and issued an opaque handle. The chat message then carries only the handle. Rich clients fetch the canonical bytes with the download transaction and render the image inline in the chat line. Classic clients ignore the handle fields and see only the text, unchanged. Image bytes never ride inside a chat transaction.

## Protocol

### Capability and access

- Capability bit 3, mask 0x0008, negotiated at login.
- Access bit 57 (AccessSendMedia), in the standard 64-bit access bitmap, field 110. Operators grant it explicitly; off by default for guests.
- The login reply advertises the media limits in fields 0x020C-0x0211 (all u32, advisory): MAX_BYTES, MAX_DIMENSION, MAX_PIXELS, CHUNK_SIZE, MAX_FRAMES, MAX_DURATION_MS.

### Transactions

| Transaction | Direction | Description |
| --- | --- | --- |
| 750 Upload Media | Client to server | Upload image bytes, single-shot or chunked |
| 751 Download Media | Client to server | Fetch canonical image bytes by handle |

No new chat transaction. Images ride on existing tran 105/106 (public and private chat) and tran 108/104 (private messages), as companion fields on those transactions.

### Fields

| Field | Type | Description |
| --- | --- | --- |
| 0x0201 | text | TYPE, canonical MIME type, server-supplied |
| 0x0202 | bytes | ID, opaque handle, max 64 bytes |
| 0x0203 | bytes | PAYLOAD, image bytes, only in 750/751 |
| 0x0204 | text | DECLARED_TYPE, MIME hint, upload only |
| 0x0205 | u32 | WIDTH, server-supplied |
| 0x0206 | u32 | HEIGHT, server-supplied |
| 0x0207 | u32 | BYTES, server-supplied |
| 0x0208 | bytes | UPLOAD_TOKEN, chunked upload session |
| 0x0209 | u16 | PART_INDEX, zero-based |
| 0x020A | u16 | PART_COUNT |
| 0x020B | u8 | PART_FINAL |
| 0x020C | u32 | MAX_BYTES, login reply only |
| 0x020D | u32 | MAX_DIMENSION, login reply only |
| 0x020E | u32 | MAX_PIXELS, login reply only |
| 0x020F | u32 | CHUNK_SIZE, login reply only |
| 0x0210 | u32 | MAX_FRAMES, login reply only |
| 0x0211 | u32 | MAX_DURATION_MS, login reply only |
| 0x0212 | u16 | ERROR_CODE: 0 generic, 1 too large, 2 unsupported format, 3 rate limited, 4 not authorized, 5 server busy |

### Flow

1. The client uploads bytes with tran 750, single-shot, or chunked with a token from the first reply, part count, part index, and final flag. Token idle timeout recommended 30 seconds. Chunk size 60,000 bytes, to fit the 65,535-byte field limit.
2. The server validates and re-encodes the image (see Validation pipeline), then returns a handle plus canonical type, width, height, and bytes.
3. The client sends tran 105 or 108 with field 0x0202 (handle) plus field 0x0201 (type). Both are present or both are absent. The server overwrites the type with the canonical value.
4. Capable recipients get the handle, type, width, height, and bytes on tran 106 or 104, and fetch canonical bytes with tran 751. Chunked replies are possible.
5. A handle has at least 128 bits of entropy. Handles are session-scoped from the client view; clients must not cache them across sessions.

### Validation pipeline

The server validates every image before anyone sees it, in this order:

1. AccessSendMedia check.
2. Per-account and per-IP quotas.
3. Size check.
4. Magic-byte sniff. The declared MIME is a hint only.
5. Trailing-data check.
6. Dimension probe.
7. Bounded full decode.
8. Animated checks.
9. Re-encode, then issue the handle.

Re-encode recommendation: PNG for alpha, JPEG otherwise, GIF preserved for animated GIF. EXIF orientation is applied before re-encode. Output has no EXIF, ICC, XMP, PNG text chunks, or GIF comments. Original bytes are never relayed. The re-encode strips metadata by construction; that is the security property.

Known implementation variance: hxd-ng re-encodes format-follows-source (JPEG in, JPEG out at quality 85 baseline; PNG in, PNG out; animated GIF in, GIF out; static GIF in, PNG out), because re-encoding an opaque PNG screenshot as JPEG is visibly worse and slightly larger. Nothing in the security argument depends on the choice. Either re-encode shape is conforming, as long as every byte is re-encoded and no original byte is relayed.

### Formats

JPEG, PNG, and GIF only, static and animated. SVG, WebP, AVIF, HEIC, TIFF, and ICO are explicitly forbidden under this capability bit. The validation pipeline is written for exactly three formats. WebP can come later under a separate capability, not in v1.

### Limits

Defaults, operator configurable, advertised in the login reply:

- Max encoded payload 256 KiB.
- Max dimension 2048 px per axis.
- Max about 4.2 megapixels.
- Max 150 animation frames, max 15 seconds animation.
- 1 upload per 10 seconds per account, 30 per hour per account, 100 per hour per IP.
- 60 downloads per minute per account.
- 2 concurrent upload sessions.
- Handle lifetime 24 hours.
- Decode budget 2 seconds and 64 MiB.
- Total canonical bytes held in memory: 256 MiB, oldest-first eviction.

### Authorization

The download set is fixed at relay time, as principals:

- Public chat: connected readers at relay time.
- Private message: sender plus recipient.
- Private room: sender plus members at relay time.

Joining later does not grant retroactive access. Expired and unauthorized downloads both return generic "Media not found" (error code 0 or 4, same for both), so the error cannot be used to test whether a handle exists.

Canonical bytes live in memory only, bounded by the total cap with oldest-first eviction, for the 24-hour handle lifetime. Nothing touches disk, so there is nothing to scrub and nothing a restart leaves behind. A restart forgets every handle. If a picture must survive a restart, it is an attachment, not inline media. See Attachments below.

A moderator can revoke a handle at once and keep the metadata. The canonical hash goes on a block list that refuses the same file's re-upload. A report can extend a handle's life for a moderator to judge.

### History

History entries carry media as mini-TLV sub-fields: 0x0010 media handle, 0x0011 MIME type, 0x0012 width, 0x0013 height, 0x0014 byte size. See CHAT_HISTORY_SPEC.md. A history reader gets the handle only while it can fetch it.

The `history_access` setting decides who can fetch a handle from a history entry: `recipients` (default, the relay-time rule, no retroactive download rights) or `readers` (public chat only, serving a line through tran 700 adds the reading session to the handle's set).

A recipient without inline media gets `[image]` substituted for an otherwise empty body.

## Classic-client behavior

Strip all media fields and relay the text as-is. A classic client sees the caption exactly as if no image had been attached. No new transaction, no new display requirement, no change to the text flow.

An optional media gateway is public chat only, off by default, at most once per chat transaction, canonical bytes only, URL with at least 128 bits of entropy in its path. It replaces the text fallback (typically `[image]`) with the gateway URL for legacy recipients only. Private contexts never use the gateway. The gateway is not implemented in v1.

## HTTP relay and web client

For the HTTP relay and the web client, bytes go over HTTP, not inside a JSON frame. The ng wire shape is `POST /media` to upload and `GET /media/{handle}` to download, with the session token as bearer. A browser wants fetch and a blob URL; base64 in a JSON frame is the wrong shape for a 256 KiB image. The relay mapping is defined here so the relay can implement it later; it is not part of v1 of this spec.

## Attachments: the separate model for arbitrary files

Images and arbitrary files are two features with different pipelines. The SHA-256 and Files-area ideas from version 0.1.0 of this spec belong to the attachments model, not to inline media. That model is a separate future spec, following the hxd-ng attachments draft (unbuilt, 2026-10-25):

- An attachment is a file in the file area, in a server-owned folder, so the local area's path rules, publishing, and resume are reused, and a classic client fetches one with an ordinary Hotline file transfer.
- The bytes are never re-encoded or inspected. Unlike an image, an attachment is served exactly as uploaded, download only, never rendered.
- A reference is an ID plus name, size, and SHA-256, recorded by the server at upload. The hash is checked when the file is published and whenever it is served.
- Upload is staged first and attached afterward: ask for a slot with name, size, and SHA-256, send pieces over HTTP, publish to staging on hash match (mismatch discards the partial and answers 422 hash_mismatch), then attach by ID in the chat or message request. At most one attachment per line or message in v1. A staged upload not attached within an hour is deleted.
- Who may fetch is decided as inline media decides it: principals fixed at relay, history readers added for a logged room, mailboxes for mail. An attachment lives exactly as long as its row: the chat log line or the inbox message.
- Classic fallback: a recipient of a line with an attachment gets the text, then on a line of its own: `[file] report.pdf (45.9 MB) in Attachments/Lobby/2026-10`. Once the file is gone: `[file] report.pdf (45.9 MB), removed`.
- Defaults: one file max 64 MiB, 30 uploads per hour per sender, quota 512 MiB per sender, staged uploads expire after 1 hour.

The attachments spec is not written yet. It is listed in HOTLINE_2_0_EXTENSIONS.md as a future extension.

## Out of scope

- Inline image bytes in the chat transaction. Image bytes never travel inside tran 105 or tran 106. They travel through tran 750 and 751 only.
- Video. Video attachments are not in this spec. A video file can still be uploaded and linked by name in chat text, but there is no inline video rendering defined here.
- Animated stickers. Sticker packs, animated reactions, and custom sticker images are not in this spec. See CHAT_REACTIONS_SPEC.md for emoji reactions.
- Paste and drop auto-upload behavior in clients. Whether a client auto-uploads a pasted or dropped image and sends it as an attachment, or asks first, is a client choice. This spec defines the wire format only.

## Open Questions

- Size limits: 256 KiB is the ecosystem default. Is that the right cap for this server, or should the operator raise it? The cap is operator configurable.
- Paste and drop auto-uploads: should clients auto-upload an image when the user pastes or drops it into chat, or should they ask first? Auto-upload is faster. Asking first is safer, and avoids surprise uploads of clipboard contents.
- Re-encode shape: the fogWraith recommendation (PNG for alpha, JPEG otherwise) or the hxd-ng departure (format follows source)? Both are conforming. This spec recommends the fogWraith shape and records the hxd-ng shape as a known variance.

## Credits

- Hotline Protocol 1.9 document: transaction and field numbers, the chat transaction shapes, and the file transaction shapes this extension builds on.
- fogWraith/Hotline protocol documents, Capabilities-Inline-Media (draft, no LICENSE file found at the repo root, https://github.com/fogWraith/Hotline): tran 750/751, capability bit 3, access bit 57, fields 0x0201-0x021F, the validation pipeline, the limits, and the authorization model. Studied, not copied; no code reused.
- hxd-ng, Misha Nasledov, GPL-2.0-or-later (https://github.com/mishan/hxd-ng): the `hxd-media` pipeline, the in-memory canonical store, the format-follows-source departure, the ng wire `POST /media` shape, and the attachments draft. Studied, not copied; no code reused.
- CHAT_FEATURES_PRIOR_ART_2026-12-08.md: the comparison that drove this revision, including Matrix `mxc://`, XMPP XEP-0363/XEP-0385/XEP-0447, Discord, Slack, and IRC.
- Mobius (MIT, github.com/jhalter/mobius, forked as github.com/j0shed/htln): the TRTP server this extension targets.
- The htln codebase itself: the server implementation the media pipeline will live in.
