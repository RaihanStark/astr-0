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
	if rec := post("mode_standard"); rec.Code != http.StatusOK || state.MiningMode != game.ModeStandard {
		t.Fatalf("mode_standard failed: code=%d mode=%s", rec.Code, state.MiningMode)
	}
	if rec := post("mode_overcharge"); rec.Code != http.StatusOK || state.MiningMode != game.ModeOvercharge {
		t.Fatalf("mode_overcharge failed: code=%d mode=%s", rec.Code, state.MiningMode)
	}
	if rec := post("mode_off"); rec.Code != http.StatusOK || state.MiningMode != game.ModeOff {
		t.Fatalf("mode_off failed: code=%d mode=%s", rec.Code, state.MiningMode)
	}
	if rec := post("claim_contract"); rec.Code != http.StatusOK {
		t.Fatalf("claim_contract failed: code=%d", rec.Code)
	}
	if rec := post("accept_contract"); rec.Code != http.StatusOK || state.ActiveContract == nil {
		t.Fatalf("accept_contract failed: code=%d active=%+v", rec.Code, state.ActiveContract)
	}
	if rec := post("abandon_contract"); rec.Code != http.StatusOK || state.ActiveContract != nil {
		t.Fatalf("abandon_contract failed: code=%d", rec.Code)
	}
	if rec := post("refresh_contracts"); rec.Code != http.StatusOK || len(state.ContractBoard) != 3 {
		t.Fatalf("refresh_contracts failed: code=%d", rec.Code)
	}
	if rec := post("borrow_100"); rec.Code != http.StatusOK || state.Ship.Debt != 120 {
		t.Fatalf("borrow_100 failed: code=%d debt=%d", rec.Code, state.Ship.Debt)
	}
	if rec := post("repay_50"); rec.Code != http.StatusOK || state.Ship.Debt != 70 {
		t.Fatalf("repay_50 failed: code=%d debt=%d", rec.Code, state.Ship.Debt)
	}
	repayBody, _ := json.Marshal(map[string]any{"action": "repay", "amount": 20})
	req := httptest.NewRequest(http.MethodPost, "/api/action", bytes.NewReader(repayBody))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || state.Ship.Debt != 50 {
		t.Fatalf("custom repay failed: code=%d debt=%d", rec.Code, state.Ship.Debt)
	}
	if rec := post("scan"); rec.Code != http.StatusOK || state.Ship.Fuel != 50-game.ScanFuelCost {
		t.Fatalf("scan failed: code=%d fuel=%d", rec.Code, state.Ship.Fuel)
	}
	if rec := post("arrive"); rec.Code != http.StatusOK || state.Ship.Fuel != 50-game.ScanFuelCost-game.DockFuelCost || !state.Docked {
		t.Fatalf("arrive failed: code=%d fuel=%d docked=%v", rec.Code, state.Ship.Fuel, state.Docked)
	}
	if rec := post("undock"); rec.Code != http.StatusOK || state.Docked {
		t.Fatalf("undock failed: code=%d docked=%v", rec.Code, state.Docked)
	}
	if rec := post("sell"); rec.Code != http.StatusOK || state.Ship.CargoUsed() != 0 || state.Ship.Credits == 0 {
		t.Fatalf("sell failed: code=%d cargo=%d credits=%d", rec.Code, state.Ship.CargoUsed(), state.Ship.Credits)
	}
	state.Ship.Credits += 50
	if rec := post("service"); rec.Code != http.StatusOK || state.Ship.Fuel != 50 {
		t.Fatalf("service failed: code=%d fuel=%d", rec.Code, state.Ship.Fuel)
	}

	state.Ship.Credits = 400
	for _, upg := range []string{"upgrade_drill", "upgrade_cargo", "upgrade_heatsink", "upgrade_tank"} {
		if rec := post(upg); rec.Code != http.StatusOK {
			t.Fatalf("%s failed with status %d", upg, rec.Code)
		}
	}
	if state.Ship.DrillLevel != 2 || state.Ship.CargoCapacity != 15 || state.Ship.HeatsinkLevel != 2 || state.Ship.MaxFuel != 75 {
		t.Fatalf("unexpected ship after upgrades: %+v", state.Ship)
	}

	// Unknown action -> 400
	if rec := post("warp_drive"); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown action, got %d", rec.Code)
	}
}
