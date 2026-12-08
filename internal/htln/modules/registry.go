// Package modules is the htln built-in module registry, Tier 1 of the
// plugin system. A module is a Go package compiled into htln. It
// registers itself at startup and declares the API routes it adds.
// The core mounts those routes; a module never edits the core.
package modules

import (
	"log/slog"
	"net/http"
	"sync"

	"github.com/jhalter/mobius/hotline"
)

// Host is what the core hands to a module when it loads. It is the
// module's only access to the server.
type Host struct {
	Server *hotline.Server
	Logger *slog.Logger
}

func (h *Host) logger() *slog.Logger {
	if h.Logger != nil {
		return h.Logger
	}
	return slog.Default()
}

// Route is one HTTP API route a module adds.
type Route struct {
	Pattern string
	Handler http.HandlerFunc
}

// Module describes one built-in module.
type Module struct {
	Name        string
	Version     string
	Description string
	Provides    string
	// Routes returns the API routes the module adds, or nil.
	Routes func(h *Host) []Route
	// Init runs when the module is loaded. An error refuses the load.
	Init func(h *Host) error
}

// Loaded is a module that was loaded, with the routes it added.
type Loaded struct {
	Module Module
	Routes []Route
}

// Registry holds the registered built-in modules.
type Registry struct {
	mu         sync.Mutex
	registered map[string]Module
	order      []string
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{registered: make(map[string]Module)}
}

// Default is the registry the htln binary loads modules from.
var Default = NewRegistry()

// Register adds a module to the registry. A duplicate name is refused
// and logged; the first registration wins. Register is normally called
// from a module package's init function.
func (r *Registry) Register(m Module) {
	if m.Name == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.registered[m.Name]; exists {
		slog.Default().Warn("module name already registered, refusing duplicate", "module", m.Name)
		return
	}
	r.registered[m.Name] = m
	r.order = append(r.order, m.Name)
}

// Registered returns the registered modules in registration order.
func (r *Registry) Registered() []Module {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Module, 0, len(r.order))
	for _, name := range r.order {
		out = append(out, r.registered[name])
	}
	return out
}

// Enabled reports whether a module is enabled. A module absent from
// the enabled map is enabled by default, so existing deployments keep
// working without a config change.
func Enabled(name string, enabled map[string]bool) bool {
	if enabled == nil {
		return true
	}
	on, ok := enabled[name]
	return !ok || on
}

// Load loads the enabled registered modules in registration order.
// A module whose Init fails is logged and skipped, and loading
// continues, so htln starts without it.
func (r *Registry) Load(enabled map[string]bool, h *Host) []Loaded {
	logger := h.logger()
	var loaded []Loaded
	for _, m := range r.Registered() {
		if !Enabled(m.Name, enabled) {
			logger.Info("module disabled, skipping", "module", m.Name)
			continue
		}
		if m.Init != nil {
			if err := m.Init(h); err != nil {
				logger.Error("module failed to load, skipping", "module", m.Name, "err", err)
				continue
			}
		}
		var routes []Route
		if m.Routes != nil {
			routes = m.Routes(h)
		}
		logger.Info("module loaded", "module", m.Name, "version", m.Version)
		loaded = append(loaded, Loaded{Module: m, Routes: routes})
	}
	return loaded
}
