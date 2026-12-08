# htln specs

Public specs for htln, the Hotline server. These are the specs for
the open parts: the plugin system, the web module, the relay proxy,
the relay, the tracker, and the web client.

Proprietary Hotline 2.0 specs (the Hotline 2.0 protocol, identity,
icon persistence, and the blueprint) are not published here. They
live in the private Hotline 2.0 workspace.

## Specs

- `PLUGIN_SYSTEM_SPEC.md` - The two-tier plugin system: built-in
  modules we made, plus an external API so anyone can write and
  import their own add-ons.
- `WEB_MODULE_SPEC.md` - The `web` module: a relay plus the web
  client in one package, so any htln server is web-capable.
- `RELAY_PROXY_SPEC.md` - The relay proxy: a proxy mode for the
  relay, so the web client can log into servers that run no relay
  of their own. Off by default.
- `HLRELAY_SPEC.md` - The WebSocket relay: how a browser reaches
  a classic Hotline server, and how it runs here.
- `TRACKER_RESEARCH_2026-12-07.md` - Tracker research: Hotline,
  KDX, and Carracho trackers, HTRK v1/v2/v3, federation, and the
  plan for a tracker that supports them all.
- `WEB_CLIENT_SPEC.md` - The web client: Hotline in the browser,
  chat-first.

## Credits

These specs record code used and inspected, per the standing rule.
See each spec for its credits, and the Credits panel on
https://hl.htln.fyi/ for the full list.
