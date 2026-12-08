# Web client spec: Hotline in the browser (chat-first)

Joshua chose 2026-12-07: build our own chat-first web client, not
host hx-ng (no license at its repo root). Host it on his own box
and link it from the hl.htln.fyi landing page.

## Goal

A browser client for the Hotline server at hl.htln.fyi. Anyone can
open https://hl.htln.fyi/chat/ in a modern browser, including on a
phone, log in as a guest or with a Hotline account, and chat. No
install, no build step, no account needed to visit.

## Design

Modern like Discord, built to invoke the feel of the original
Hotline. Joshua refined this 2026-12-07 after the Mierau window
and the classic 1.x window references. This is also the Hotline
2.0 blueprint UI: a Discord-style left rail, a content pane, a
persistent right user list, and a notification bell replacing
Tasks.

- Left side: the section list, Chat, News, Board, Files, top to
  bottom. Clicking one shows its content in the middle pane.
- Middle pane: the content for the selected left item. Chat shows
  the chat log and message box. News, Board, and Files show a
  short coming soon note in v1.
- Very right: the user list, persistent, with each user icon and
  name, always visible on wide screens.
- Top right: a notifications bell. There is no Tasks section
  anywhere. Active and former tasks and notifications live in the
  bell: clicking it opens a panel listing them. In v1 the bell
  holds connection and chat notices (joined, left, reconnected,
  messages while away).
- Top bar: the red H glyph and the server name on the left, the
  bell on the right, and About.
- Feel of the original: the red H glyph as the client mark; the
  Agreement modal after login, with the server agreement text and
  Disagree and Agree buttons (Agree sends 121, Disagree
  disconnects); the About dialog, modeled on the classic About
  Hotline box, showing a HOTLINE banner, "Hotline 2.0 Web
  Client", "Inspired by Hotline 1.2, Hotline Communications,
  1996-1998", and "Built by Shear LLC". The original Programmed
  by credits are not copied as our own. The red H glyph is the
  client mark; the Hotline Communications Ltd. company text is not
  presented as if this client were theirs.
- Narrow screens: the panes stack, Chat first. The left list
  becomes a toggleable drawer or a bottom nav, and the user list
  becomes a toggle. Nothing requires hover to use.

Chat is the selected view in v1. News, Board, and Files show a
short coming soon note when opened; they are the next steps, not
v1. Transfers and private messages are later too.

## Wire

Classic TRTP over WebSocket through the relay already live at
wss://hl.htln.fyi/trtp. The browser cannot open TCP, so the relay
carries it. No new server work. File transfers later use
wss://hl.htln.fyi/htxf.

Protocol facts the client must get right (proven by the Python
listener and the relay test):

- WebSocket binary frames; frame boundaries carry no meaning.
  Concatenate payloads into one byte stream.
- Hello is 12 bytes: TRTP + HOTL + version uint16 1 + subversion
  uint16 2. Server replies TRTP + uint32 error, 0 is success.
- Transaction header is 22 bytes, struct >BBHIIIIH (flags,
  isreply, type, id, error, total, dsize, count). After the
  header, read TotalSize minus 2 bytes of field data, NOT DataSize.
  Reading DataSize blocks forever.
- Fields are uint16 id, uint16 size, then data.
- Login is transaction 107. Fields: 102 nickname (plain), 104 icon
  uint16, 105 login obfuscated, 106 password obfuscated.
  Obfuscation is each byte as 255 minus the byte. Guest login is
  login "guest" with an empty password. Account login sends the
  account name and password the same way.
- After login the server sends 354 (user access) and 109
  (agreement). The client must send 121 (agreed) with fields 102
  nickname and 104 icon, then it may chat.
- Chat send is transaction 105 with field 101 text. Chat arrives
  as transaction 106, formatted as carriage return, padded speaker
  name, colon, message. Parse the speaker name out of it.
- User list: the server replies to the login with type 0 carrying
  field 300 entries (uint16 id, uint16 icon, uint16 flags, uint16
  name length, name bytes). Joins and leaves arrive as 301 and 302
  with fields 102 name, 103 id, 104 icon, 112 flags. Accept both
  shapes.
- Keepalive is transaction 500 every 60 seconds.
- Mobius allows one new connection per 2 seconds per IP, and every
  relayed client arrives from the relay address. If connect fails,
  retry with backoff and say so in the UI; do not hammer it.
- The relay needs no auth. The discovery document at
  https://hl.htln.fyi/.well-known/hotline names the paths.

## Login

- Guest by default: pick a nickname, log in, no password.
- Account login: login name plus password, for Hotline accounts
  made in the user manager. The password is never stored anywhere
  (no localStorage, no cookie); it lives only in memory for the
  session.
- Icon: a small picker of classic icon ids, default 191. The icon
  is sent at login in field 104. It is not saved anywhere in v1.

## Files

- Static, no build step, no frameworks, no npm. One index.html
  and one app.js, plain JavaScript.
- Source: ~/workspace/hotline-2.0/web-client/ (index.html, app.js).
- On the box: /srv/hl-web/chat/ (index.html, app.js).
- Caddy: handle /chat/* with file_server root /srv/hl-web, added
  before the exact-root handle and the catch-all.
- Landing page: add a "Chat in your browser" button in the
  Connect panel linking to /chat/.

## Verification

- node --check on the JS, and a Node WebSocket end-to-end test
  against the live relay: hello, guest login, agreement, send a
  chat message, receive it back, read the user list. Run it from
  the sandbox against wss://129.146.246.38/trtp with certificate
  verification off and Host hl.htln.fyi (sandbox DNS intercepts
  the hostname).
- After deploy: curl the page, the JS, and the landing page for
  200, and confirm the chat link is present.
- A real browser try-out by Joshua is the final check; his Chrome
  was offline when this was built.

## Status

Spec written 2026-12-07. Build finished the same day and deployed
live at https://hl.htln.fyi/chat/, linked from the landing page
Connect panel. Node end-to-end test PASS (verified again by hand
after the build): hello ok, login ok, agreement 38 bytes, chat
sent and echoed back, user list 2 users. Caddy handle /chat/*
serves /srv/hl-web/chat/. A deploy mistake briefly put the landing
page at /chat/ instead of the client; caught by the live check
and fixed the same hour, the client index.html is 21407 bytes.
News, Board, Files, Transfers, and private messages are not in
v1. The client mark (h.png) is a 256px resize of the red
globe-and-H client icon, live at /srv/hl-web/chat/h.png since
2026-12-07. Skins and windowed mode added 2026-12-07 and deployed
live the same day: a hamburger menu top right offers Skin (Modern,
Classic, KDX, Carracho) and View (Single window, Windowed), plus a
Breakout action. Windowed mode detaches Chat, News, Board, Files,
and Online Users into draggable floating windows with title bars
(red when focused in KDX, orange in Carracho), close buttons, and
resize. Skin and window positions persist in localStorage.
Reference: KDX look in ~/workspace/hotline-2.0/kdx-ref/, Carracho
look in ~/workspace/hotline-2.0/carracho-ref/, Hotline 1.x look in
~/workspace/hotline-2.0/hotline-ref/. The About dialog banner is the
actual Hotline 1.2 About banner (red HOTLINE over Earth), cropped
from the upload at hotline-ref/about-hotline-12.png, served as
about-hotline.png, 358x214, byte-identical live.
