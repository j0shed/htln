// Package servercontrol is the htln server-control module. It adds
// the server control API routes, starting with POST /api/v1/broadcast.
// The broadcast endpoint moved here from internal/mobius/api.go
// (commit 604ea08); it behaves exactly as it did there.
package servercontrol

import (
	"encoding/json"
	"net/http"

	"github.com/jhalter/mobius/hotline"
	"github.com/jhalter/mobius/internal/htln/modules"
)

func init() {
	modules.Default.Register(modules.Module{
		Name:        "server-control",
		Version:     "1.0.0",
		Description: "Server control API: broadcast and other server control functions.",
		Provides:    "server-control",
		Routes:      routes,
	})
}

func routes(h *modules.Host) []modules.Route {
	return []modules.Route{
		{Pattern: "/api/v1/broadcast", Handler: broadcastHandler(h.Server)},
	}
}

// BroadcastRequest represents a broadcast message payload.
type BroadcastRequest struct {
	Message string `json:"message"`
}

// broadcastHandler sends a server message to all connected clients.
// POST /api/v1/broadcast
// Upstream Mobius has no broadcast endpoint; broadcast exists only as
// a protocol transaction (TranUserBroadcast) sent by a logged-in admin
// client. This exposes the same SendAll used by HandleUserBroadcast
// behind the API key, so the web server control can broadcast without
// holding a Hotline login.
func broadcastHandler(srv *hotline.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req BroadcastRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		if req.Message == "" {
			http.Error(w, "message required", http.StatusBadRequest)
			return
		}

		srv.SendAll(
			hotline.TranServerMsg,
			hotline.NewField(hotline.FieldData, []byte(req.Message)),
			hotline.NewField(hotline.FieldChatOptions, []byte{0}),
		)

		_, _ = w.Write([]byte(`{"msg":"broadcast sent"}`))
	}
}
