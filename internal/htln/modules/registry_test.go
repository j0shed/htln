package modules

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestRegisterKeepsOrderAndRefusesDuplicates(t *testing.T) {
	r := NewRegistry()
	r.Register(Module{Name: "alpha", Version: "1.0.0"})
	r.Register(Module{Name: "beta", Version: "1.0.0"})
	r.Register(Module{Name: "alpha", Version: "2.0.0"})

	mods := r.Registered()
	if len(mods) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(mods))
	}
	if mods[0].Name != "alpha" || mods[0].Version != "1.0.0" {
		t.Fatalf("first registration must win, got %+v", mods[0])
	}
	if mods[1].Name != "beta" {
		t.Fatalf("expected beta second, got %+v", mods[1])
	}
}

func TestEnabledDefaultsToTrue(t *testing.T) {
	if !Enabled("anything", nil) {
		t.Fatal("nil map must enable the module")
	}
	if !Enabled("anything", map[string]bool{}) {
		t.Fatal("absent module must be enabled by default")
	}
	if !Enabled("on", map[string]bool{"on": true}) {
		t.Fatal("explicit true must enable the module")
	}
	if Enabled("off", map[string]bool{"off": false}) {
		t.Fatal("explicit false must disable the module")
	}
}

func TestLoadSkipsDisabledAndFailingModules(t *testing.T) {
	r := NewRegistry()
	r.Register(Module{
		Name: "good",
		Routes: func(h *Host) []Route {
			return []Route{{Pattern: "/api/v1/good", Handler: func(w http.ResponseWriter, r *http.Request) {}}}
		},
	})
	r.Register(Module{
		Name: "broken",
		Init: func(h *Host) error { return errors.New("boom") },
	})
	r.Register(Module{
		Name: "off",
		Routes: func(h *Host) []Route {
			return []Route{{Pattern: "/api/v1/off", Handler: func(w http.ResponseWriter, r *http.Request) {}}}
		},
	})

	loaded := r.Load(map[string]bool{"off": false}, &Host{Logger: discardLogger()})
	if len(loaded) != 1 {
		t.Fatalf("expected 1 loaded module, got %d", len(loaded))
	}
	if loaded[0].Module.Name != "good" {
		t.Fatalf("expected good to load, got %s", loaded[0].Module.Name)
	}
	if len(loaded[0].Routes) != 1 || loaded[0].Routes[0].Pattern != "/api/v1/good" {
		t.Fatalf("expected the good module route, got %+v", loaded[0].Routes)
	}
}
