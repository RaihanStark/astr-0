package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"sync"
	"time"

	"astr-0/internal/game"
)

//go:embed all:dist
var distFS embed.FS

// Server serves the ASTR-0 web dashboard and JSON API.
type Server struct {
	mu       sync.Mutex
	state    *game.State
	savePath string
	stopCh   chan struct{}
	stopOnce sync.Once
}

// NewServer creates a web server backed by the given game state and starts passive cooling.
func NewServer(state *game.State, savePath string) *Server {
	s := &Server{
		state:    state,
		savePath: savePath,
		stopCh:   make(chan struct{}),
	}
	go s.coolLoop()
	return s
}

// Stop terminates the background passive cooling loop.
func (s *Server) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
}

func (s *Server) coolLoop() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	tickCount := 0
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			tickCount++
			s.mu.Lock()
			s.state.TickCool()
			if tickCount%2 == 0 {
				s.state.MineTick()
			}
			s.mu.Unlock()
		}
	}
}

// Handler returns the HTTP handler for the web UI and API endpoints.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, err := fs.Sub(distFS, "dist")
	if err == nil {
		mux.Handle("/", http.FileServer(http.FS(sub)))
	}
	mux.HandleFunc("GET /api/state", s.handleGetState)
	mux.HandleFunc("POST /api/action", s.handleAction)
	return mux
}

func (s *Server) handleGetState(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	snap := s.snapshot("")
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, snap)
}

type actionRequest struct {
	Action string `json:"action"`
	Index  int    `json:"index"`
	Amount int    `json:"amount"`
}

func (s *Server) handleAction(w http.ResponseWriter, r *http.Request) {
	var req actionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	var msg string
	shouldSave := false
	switch req.Action {
	case "mine":
		msg = s.state.Mine()
	case "mode_off":
		msg = s.state.SetMiningMode(game.ModeOff)
	case "mode_standard":
		msg = s.state.SetMiningMode(game.ModeStandard)
	case "mode_overcharge":
		msg = s.state.SetMiningMode(game.ModeOvercharge)
	case "claim_contract":
		msg = s.state.ClaimContract()
		shouldSave = true
	case "accept_contract":
		msg = s.state.AcceptContract(req.Index)
		shouldSave = true
	case "abandon_contract":
		msg = s.state.AbandonContract()
		shouldSave = true
	case "refresh_contracts":
		msg = s.state.RefreshContractBoard()
		shouldSave = true
	case "borrow_100":
		msg = s.state.BorrowLoan(100)
		shouldSave = true
	case "borrow_250":
		msg = s.state.BorrowLoan(250)
		shouldSave = true
	case "repay":
		msg = s.state.RepayDebt(req.Amount)
		shouldSave = true
	case "repay_50":
		msg = s.state.RepayDebt(50)
		shouldSave = true
	case "repay_all":
		msg = s.state.RepayDebt(0)
		shouldSave = true
	case "scan":
		msg = s.state.Scan()
	case "arrive":
		msg = s.state.ArriveAtStation()
		shouldSave = true
	case "undock":
		msg = s.state.UndockFromStation()
		shouldSave = true
	case "sell":
		msg = s.state.SellCargo()
		shouldSave = true
	case "service":
		msg = s.state.RefuelAndRepair()
		shouldSave = true
	case "upgrade_drill":
		msg = s.state.UpgradeDrill()
		shouldSave = true
	case "upgrade_cargo":
		msg = s.state.UpgradeCargo()
		shouldSave = true
	case "upgrade_heatsink":
		msg = s.state.UpgradeHeatsink()
		shouldSave = true
	case "upgrade_tank":
		msg = s.state.UpgradeFuelTank()
		shouldSave = true
	default:
		s.mu.Unlock()
		http.Error(w, fmt.Sprintf("unknown action: %s", req.Action), http.StatusBadRequest)
		return
	}

	if shouldSave && s.savePath != "" {
		_ = s.state.Save(s.savePath)
	}
	snap := s.snapshot(msg)
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, snap)
}

type stationOptionDTO struct {
	Key       string `json:"key"`
	Action    string `json:"action"`
	Name      string `json:"name"`
	Detail    string `json:"detail"`
	Effect    string `json:"effect"`
	CostLabel string `json:"costLabel"`
	Ready     bool   `json:"ready"`
}

type constantsDTO struct {
	ScanFuelCost       int `json:"scanFuelCost"`
	DockFuelCost       int `json:"dockFuelCost"`
	FuelPricePerUnit   int `json:"fuelPricePerUnit"`
	EmergencyTowFee    int `json:"emergencyTowFee"`
	MineHeatCost       int `json:"mineHeatCost"`
	OverchargeHeatCost int `json:"overchargeHeatCost"`
	StandardFuelPerSec int `json:"standardFuelPerSec"`
	OverchargeFuelPerSec int `json:"overchargeFuelPerSec"`
	PassiveCoolPerTick int `json:"passiveCoolPerTick"`
	ScanCoolAmount     int `json:"scanCoolAmount"`
	OverheatHullDamage int `json:"overheatHullDamage"`
	MaxLoanDebt        int `json:"maxLoanDebt"`
}

type stateSnapshot struct {
	Message        string                     `json:"message,omitempty"`
	State          *game.State                `json:"state"`
	CargoUsed      int                        `json:"cargoUsed"`
	CargoFree      int                        `json:"cargoFree"`
	CargoValue     int                        `json:"cargoValue"`
	DrillPower     int                        `json:"drillPower"`
	CoolingRate    int                        `json:"coolingRate"`
	Ores           map[game.OreType]game.OreInfo `json:"ores"`
	Templates      []game.AsteroidTemplate    `json:"templates"`
	SizeTiers      []game.AsteroidSizeTier    `json:"sizeTiers"`
	Constants      constantsDTO               `json:"constants"`
	StationOptions []stationOptionDTO         `json:"stationOptions"`
}

func (s *Server) snapshot(msg string) stateSnapshot {
	st := s.state
	cargoTons := st.Ship.CargoUsed()
	cargoVal := st.Ship.CargoValue()
	sellDetail := "Empty"
	sellCost := "EMPTY"
	sellReady := false
	if cargoTons > 0 {
		sellDetail = fmt.Sprintf("%dt ore", cargoTons)
		sellCost = fmt.Sprintf("+%d cr", cargoVal)
		sellReady = true
	}

	fuelNeed := st.Ship.MaxFuel - st.Ship.Fuel
	hullNeed := st.Ship.MaxHull - st.Ship.Hull
	serviceCost := fuelNeed*game.FuelPricePerUnit + hullNeed*game.HullRepairPricePerUnit
	serviceDetail := "100% nominal"
	serviceLabel := "FULL"
	serviceReady := false
	if serviceCost > 0 {
		serviceDetail = fmt.Sprintf("+%d fuel, +%d hull", fuelNeed, hullNeed)
		if st.Ship.Credits >= serviceCost {
			serviceLabel = fmt.Sprintf("-%d cr", serviceCost)
			serviceReady = true
		} else if st.Ship.Credits > 0 {
			serviceLabel = "PARTIAL"
			serviceReady = true
		} else {
			serviceLabel = fmt.Sprintf("-%d cr", serviceCost)
		}
	}

	makeUpgrade := func(key, action, name, detail, effect string, cost int) stationOptionDTO {
		ready := st.Ship.Credits >= cost
		label := fmt.Sprintf("%d cr", cost)
		if ready {
			label = fmt.Sprintf("%d cr [READY]", cost)
		}
		return stationOptionDTO{
			Key: key, Action: action, Name: name, Detail: detail, Effect: effect, CostLabel: label, Ready: ready,
		}
	}

	opts := []stationOptionDTO{
		{Key: "1", Action: "sell", Name: "Sell Cargo", Detail: sellDetail, Effect: "Cash out ore hold", CostLabel: sellCost, Ready: sellReady},
		{Key: "2", Action: "service", Name: "Refuel & Repair", Detail: serviceDetail, Effect: "Top off fuel & hull", CostLabel: serviceLabel, Ready: serviceReady},
		makeUpgrade("3", "upgrade_drill", "Laser Drill", fmt.Sprintf("Lv.%d -> Lv.%d", st.Ship.DrillLevel, st.Ship.DrillLevel+1), "+1t mined per pulse", game.DrillUpgradeCost(st.Ship.DrillLevel)),
		makeUpgrade("4", "upgrade_cargo", "Cargo Bay", fmt.Sprintf("%dt -> %dt", st.Ship.CargoCapacity, st.Ship.CargoCapacity+5), "+5t hold capacity", game.CargoUpgradeCost(st.Ship.CargoCapacity)),
		makeUpgrade("5", "upgrade_heatsink", "Heatsink", fmt.Sprintf("Lv.%d -> Lv.%d", st.Ship.HeatsinkLevel, st.Ship.HeatsinkLevel+1), "+3% cooling per tick", game.HeatsinkUpgradeCost(st.Ship.HeatsinkLevel)),
		makeUpgrade("6", "upgrade_tank", "Fuel Tank", fmt.Sprintf("%d -> %d", st.Ship.MaxFuel, st.Ship.MaxFuel+25), "+25 max fuel & top-off", game.FuelTankUpgradeCost(st.Ship.MaxFuel)),
	}

	return stateSnapshot{
		Message:     msg,
		State:       st,
		CargoUsed:   cargoTons,
		CargoFree:   st.Ship.CargoFree(),
		CargoValue:  cargoVal,
		DrillPower:  st.Ship.DrillPower(),
		CoolingRate: st.Ship.CoolingRate(),
		Ores:        game.Ores,
		Templates:   game.AsteroidTemplates,
		SizeTiers:   game.AsteroidSizeTiers,
		Constants: constantsDTO{
			ScanFuelCost:         game.ScanFuelCost,
			DockFuelCost:         game.DockFuelCost,
			FuelPricePerUnit:     game.FuelPricePerUnit,
			EmergencyTowFee:      game.EmergencyTowFee,
			MineHeatCost:         game.MineHeatCost,
			OverchargeHeatCost:   game.OverchargeHeatCost,
			StandardFuelPerSec:   game.StandardFuelPerSec,
			OverchargeFuelPerSec: game.OverchargeFuelPerSec,
			PassiveCoolPerTick:   game.PassiveCoolPerTick,
			ScanCoolAmount:       game.ScanCoolAmount,
			OverheatHullDamage:   game.OverheatHullDamage,
			MaxLoanDebt:          game.MaxLoanDebt,
		},
		StationOptions: opts,
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
