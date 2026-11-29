package web

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"astr-0/internal/game"
)

func newTestServer(t *testing.T) (*Server, *game.State) {
	t.Helper()
	state := game.NewState(rand.New(rand.NewSource(11)))
	savePath := filepath.Join(t.TempDir(), "save.json")
	srv := NewServer(state, savePath)
	t.Cleanup(srv.Stop)
	return srv, state
}

func TestWebIndexAndState(t *testing.T) {
	srv, _ := newTestServer(t)
	h := srv.Handler()

	// GET /
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "ASTR-0") {
		t.Fatal("expected ASTR-0 title in HTML response")
	}

	// GET /api/state
	req = httptest.NewRequest(http.MethodGet, "/api/state", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/state status = %d, want 200", rec.Code)
	}

	var snap stateSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("failed to decode /api/state: %v", err)
	}
	if snap.State == nil || snap.State.Target == nil || len(snap.StationOptions) != 6 {
		t.Fatalf("unexpected state snapshot: %+v", snap)
	}
}

func TestWebActionsAndValidation(t *testing.T) {
	srv, state := newTestServer(t)
	state.Target.RemainingMass = 20
	h := srv.Handler()

	post := func(action string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"action": action})
		req := httptest.NewRequest(http.MethodPost, "/api/action", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if rec := post("mine"); rec.Code != http.StatusOK || state.Ship.CargoUsed() != 1 {
		t.Fatalf("mine failed: code=%d cargo=%d", rec.Code, state.Ship.CargoUsed())
	}
	if rec := post("scan"); rec.Code != http.StatusOK || state.Ship.Fuel != 100-game.ScanFuelCost {
		t.Fatalf("scan failed: code=%d fuel=%d", rec.Code, state.Ship.Fuel)
	}
	if rec := post("arrive"); rec.Code != http.StatusOK || state.Ship.Fuel != 100-game.ScanFuelCost-game.DockFuelCost {
		t.Fatalf("arrive failed: code=%d fuel=%d", rec.Code, state.Ship.Fuel)
	}
	if rec := post("sell"); rec.Code != http.StatusOK || state.Ship.CargoUsed() != 0 || state.Ship.Credits == 0 {
		t.Fatalf("sell failed: code=%d cargo=%d credits=%d", rec.Code, state.Ship.CargoUsed(), state.Ship.Credits)
	}
	state.Ship.Credits += 50
	if rec := post("service"); rec.Code != http.StatusOK || state.Ship.Fuel != 100 {
		t.Fatalf("service failed: code=%d fuel=%d", rec.Code, state.Ship.Fuel)
	}

	state.Ship.Credits = 400
	for _, upg := range []string{"upgrade_drill", "upgrade_cargo", "upgrade_heatsink", "upgrade_tank"} {
		if rec := post(upg); rec.Code != http.StatusOK {
			t.Fatalf("%s failed with status %d", upg, rec.Code)
		}
	}
	if state.Ship.DrillLevel != 2 || state.Ship.CargoCapacity != 15 || state.Ship.HeatsinkLevel != 2 || state.Ship.MaxFuel != 125 {
		t.Fatalf("unexpected ship after upgrades: %+v", state.Ship)
	}

	// Unknown action -> 400
	if rec := post("warp_drive"); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown action, got %d", rec.Code)
	}
}
