package game

import (
	"math/rand"
	"strings"
	"testing"
)

func newTestState() *State {
	return NewState(rand.New(rand.NewSource(42)))
}

func TestMineNormalAndTotalMined(t *testing.T) {
	s := newTestState()
	s.Target.RemainingMass = 10
	s.Target.MaxMass = 10
	s.Ship.DrillLevel = 2

	msg := s.Mine()
	if !strings.Contains(msg, "Mined") {
		t.Fatalf("expected mine message, got %q", msg)
	}
	if s.Target.RemainingMass != 8 {
		t.Fatalf("expected remaining mass 8, got %d", s.Target.RemainingMass)
	}
	if s.Ship.CargoUsed() != 2 {
		t.Fatalf("expected 2t cargo used, got %d", s.Ship.CargoUsed())
	}
	if s.TotalMined != 2 {
		t.Fatalf("expected TotalMined 2, got %d", s.TotalMined)
	}
}

func TestMineOreProbabilities(t *testing.T) {
	s := newTestState()
	s.Ship.CargoCapacity = 50
	s.Ship.DrillLevel = 10
	s.Target.RemainingMass = 20
	s.Target.TitaniumChance = 0.0

	s.Mine()
	if s.Ship.Cargo[OreIron] != 10 || s.Ship.Cargo[OreTitanium] != 0 {
		t.Fatalf("with 0%% titanium chance expected 10 Iron / 0 Titanium, got %v", s.Ship.Cargo)
	}

	s.Target.TitaniumChance = 1.0
	s.Mine()
	if s.Ship.Cargo[OreTitanium] != 10 {
		t.Fatalf("with 100%% titanium chance expected 10 Titanium, got %v", s.Ship.Cargo)
	}
}

func TestMineAndCargoLimit(t *testing.T) {
	s := newTestState()
	s.Target.RemainingMass = 20
	s.Ship.CargoCapacity = 3
	s.Ship.DrillLevel = 2

	s.Mine()
	s.Mine() // Should cap at 1t remaining free space.
	if s.Ship.CargoUsed() != 3 {
		t.Fatalf("expected 3t cargo used, got %d", s.Ship.CargoUsed())
	}
	if s.Target.RemainingMass != 17 {
		t.Fatalf("expected 17t remaining mass, got %d", s.Target.RemainingMass)
	}

	// Mining with full cargo should not consume asteroid mass.
	msg := s.Mine()
	if !strings.Contains(msg, "Cargo bay full") {
		t.Fatalf("expected cargo full message, got %q", msg)
	}
	if s.Target.RemainingMass != 17 {
		t.Fatalf("expected mass unchanged at 17t when cargo full, got %d", s.Target.RemainingMass)
	}
}

func TestMineDepletesAsteroidAndHandlesNilOrEmpty(t *testing.T) {
	s := newTestState()
	s.Target.RemainingMass = 1
	s.Ship.DrillLevel = 3

	s.Mine()
	if s.Target.RemainingMass != 0 {
		t.Fatalf("expected asteroid remaining mass 0, got %d", s.Target.RemainingMass)
	}
	if s.Ship.CargoUsed() != 1 {
		t.Fatalf("expected 1t extracted from 1t rock, got %d", s.Ship.CargoUsed())
	}
	if s.AsteroidsCleared != 1 {
		t.Fatalf("expected AsteroidsCleared = 1, got %d", s.AsteroidsCleared)
	}

	// Mining an already depleted rock should not increment AsteroidsCleared again.
	msg := s.Mine()
	if !strings.Contains(msg, "depleted") {
		t.Fatalf("expected depleted message, got %q", msg)
	}
	if s.AsteroidsCleared != 1 {
		t.Fatalf("expected AsteroidsCleared to remain 1, got %d", s.AsteroidsCleared)
	}

	// Mining with nil target should be safe.
	s.Target = nil
	msg = s.Mine()
	if !strings.Contains(msg, "depleted") {
		t.Fatalf("expected depleted message for nil target, got %q", msg)
	}
}

func TestDockAndSellAndRefuel(t *testing.T) {
	s := newTestState()

	emptyMsg := s.DockAndSell()
	if !strings.Contains(emptyMsg, "systems nominal") {
		t.Fatalf("expected systems nominal message, got %q", emptyMsg)
	}

	s.Ship.Fuel = 30
	s.Ship.Cargo[OreIron] = 2
	s.Ship.Cargo[OreTitanium] = 1

	sellMsg := s.DockAndSell()
	if !strings.Contains(sellMsg, "Sold 3t") || !strings.Contains(sellMsg, "Refueled +20") {
		t.Fatalf("expected sold + refuel message, got %q", sellMsg)
	}

	expected := 2*Ores[OreIron].BaseValue + 1*Ores[OreTitanium].BaseValue - 20*FuelPricePerUnit
	if s.Ship.Credits != expected {
		t.Fatalf("expected %d credits after refuel, got %d", expected, s.Ship.Credits)
	}
	if s.Ship.Fuel != s.Ship.MaxFuel {
		t.Fatalf("expected full fuel %d, got %d", s.Ship.MaxFuel, s.Ship.Fuel)
	}
	if s.Ship.CargoUsed() != 0 {
		t.Fatalf("expected empty cargo after selling, got %d", s.Ship.CargoUsed())
	}
}

func TestDockPartialRefuelAndEmergencyTow(t *testing.T) {
	s := newTestState()
	s.Ship.Fuel = 20
	s.Ship.Credits = 10

	msg := s.DockAndSell()
	if !strings.Contains(msg, "Refueled +10") {
		t.Fatalf("expected partial refuel message, got %q", msg)
	}
	if s.Ship.Fuel != 30 || s.Ship.Credits != 0 {
		t.Fatalf("expected 30 fuel and 0 credits, got fuel=%d credits=%d", s.Ship.Fuel, s.Ship.Credits)
	}

	// Emergency tow at 0 fuel with 10 credits (< EmergencyTowFee) should not go negative.
	s.Ship.Fuel = 0
	s.Ship.Credits = 10
	towMsg := s.DockAndSell()
	if !strings.Contains(towMsg, "Emergency tow") {
		t.Fatalf("expected emergency tow message, got %q", towMsg)
	}
	if s.Ship.Fuel != s.Ship.MaxFuel || s.Ship.Credits != 0 {
		t.Fatalf("expected full fuel and 0 credits after tow, got fuel=%d credits=%d", s.Ship.Fuel, s.Ship.Credits)
	}
}

func TestUpgradeDrill(t *testing.T) {
	s := newTestState()
	cost := DrillUpgradeCost(s.Ship.DrillLevel)

	s.Ship.Credits = cost - 1
	failMsg := s.UpgradeDrill()
	if !strings.Contains(failMsg, "Need") {
		t.Fatalf("expected insufficient credits message, got %q", failMsg)
	}
	if s.Ship.DrillLevel != 1 {
		t.Fatalf("expected drill to remain Lv.1 without enough credits")
	}

	s.Ship.Credits = cost
	okMsg := s.UpgradeDrill()
	if !strings.Contains(okMsg, "Lv.2") {
		t.Fatalf("expected upgrade message, got %q", okMsg)
	}
	if s.Ship.DrillLevel != 2 {
		t.Fatalf("expected drill to upgrade to Lv.2, got Lv.%d", s.Ship.DrillLevel)
	}
	if s.Ship.Credits != 0 {
		t.Fatalf("expected 0 credits remaining, got %d", s.Ship.Credits)
	}
}

func TestUpgradeCargo(t *testing.T) {
	s := newTestState()
	cost := CargoUpgradeCost(s.Ship.CargoCapacity)

	s.Ship.Credits = cost - 1
	failMsg := s.UpgradeCargo()
	if !strings.Contains(failMsg, "Need") {
		t.Fatalf("expected insufficient credits message, got %q", failMsg)
	}
	if s.Ship.CargoCapacity != 10 {
		t.Fatalf("expected cargo capacity to remain 10t without enough credits")
	}

	s.Ship.Credits = cost
	okMsg := s.UpgradeCargo()
	if !strings.Contains(okMsg, "15t") {
		t.Fatalf("expected cargo upgrade message, got %q", okMsg)
	}
	if s.Ship.CargoCapacity != 15 {
		t.Fatalf("expected cargo capacity to upgrade to 15t, got %dt", s.Ship.CargoCapacity)
	}
	if s.Ship.Credits != 0 {
		t.Fatalf("expected 0 credits remaining, got %d", s.Ship.Credits)
	}
}

func TestUpgradeHeatsinkAndFuelTank(t *testing.T) {
	s := newTestState()

	// Insufficient credits check
	s.Ship.Credits = 10
	if msg := s.UpgradeHeatsink(); !strings.Contains(msg, "Need") || s.Ship.HeatsinkLevel != 1 {
		t.Fatalf("expected heatsink upgrade to fail, got %q (lv=%d)", msg, s.Ship.HeatsinkLevel)
	}
	if msg := s.UpgradeFuelTank(); !strings.Contains(msg, "Need") || s.Ship.MaxFuel != 50 {
		t.Fatalf("expected fuel tank upgrade to fail, got %q (max=%d)", msg, s.Ship.MaxFuel)
	}

	// Sufficient credits check
	s.Ship.Credits = HeatsinkUpgradeCost(1) + FuelTankUpgradeCost(50)
	s.Ship.Fuel = 30

	if msg := s.UpgradeHeatsink(); !strings.Contains(msg, "Lv.2") || s.Ship.HeatsinkLevel != 2 {
		t.Fatalf("expected heatsink Lv.2, got %q (lv=%d)", msg, s.Ship.HeatsinkLevel)
	}
	if s.Ship.CoolingRate() <= PassiveCoolPerTick {
		t.Fatalf("expected faster cooling rate at Lv.2, got %d", s.Ship.CoolingRate())
	}

	if msg := s.UpgradeFuelTank(); !strings.Contains(msg, "75") || s.Ship.MaxFuel != 75 || s.Ship.Fuel != 55 {
		t.Fatalf("expected max fuel 75 and fuel 55, got %q (fuel=%d/%d)", msg, s.Ship.Fuel, s.Ship.MaxFuel)
	}
	if s.Ship.Credits != 0 {
		t.Fatalf("expected 0 credits remaining, got %d", s.Ship.Credits)
	}
}

func TestScanGeneratesMultipleSizeTiers(t *testing.T) {
	s := newTestState()
	s.Ship.Fuel = 500
	seen := make(map[string]bool)
	for i := 0; i < 30; i++ {
		s.Scan()
		seen[s.Target.SizeTier] = true
	}
	if len(seen) < 2 {
		t.Fatalf("expected multiple asteroid size tiers over 30 scans, saw %v", seen)
	}
}

func TestScanConsumesFuelAndBlocksWhenEmpty(t *testing.T) {
	s := newTestState()
	first := s.Target.Name

	for i := 0; i < 4; i++ {
		s.Scan()
		if s.Target.Name == first {
			t.Fatalf("expected new asteroid name after scan, still got %s", first)
		}
		if s.Target.MaxMass <= 0 || s.Target.RemainingMass != s.Target.MaxMass {
			t.Fatalf("expected valid full mass on scanned asteroid, got %d/%d", s.Target.RemainingMass, s.Target.MaxMass)
		}
	}

	wantFuel := 50 - 4*ScanFuelCost
	if s.Ship.Fuel != wantFuel {
		t.Fatalf("expected %d fuel after 4 scans, got %d", wantFuel, s.Ship.Fuel)
	}

	// Drain below ScanFuelCost and verify scan is blocked.
	s.Ship.Fuel = ScanFuelCost - 1
	lockedTarget := s.Target.Name
	msg := s.Scan()
	if !strings.Contains(msg, "Out of fuel") {
		t.Fatalf("expected out of fuel message, got %q", msg)
	}
	if s.Target.Name != lockedTarget {
		t.Fatalf("expected target to remain %s when out of fuel, got %s", lockedTarget, s.Target.Name)
	}
}

func TestEndToEndGameplayLoop(t *testing.T) {
	s := newTestState()

	// Mine until cargo is full (rescanning if asteroid depletes, cooling if overheated).
	for s.Ship.CargoFree() > 0 {
		for s.Ship.Overheated {
			s.TickCool()
		}
		if s.Target.RemainingMass == 0 {
			s.Scan()
		}
		s.Mine()
	}

	if s.Ship.CargoUsed() != 10 {
		t.Fatalf("expected full 10t cargo, got %d", s.Ship.CargoUsed())
	}

	s.DockAndSell()
	if s.Ship.Credits < 90 {
		t.Fatalf("expected at least 90 cr after sale/refuel/repair, got %d", s.Ship.Credits)
	}

	s.UpgradeDrill()
	if s.Ship.DrillLevel != 2 {
		t.Fatalf("expected Drill Lv.2 after first sale, got Lv.%d", s.Ship.DrillLevel)
	}
}

func TestDrillHeatOverheatCoolAndHull(t *testing.T) {
	s := newTestState()
	s.Ship.CargoCapacity = 50
	s.Target.RemainingMass = 50

	// TickCool when already cool is a no-op.
	if changed := s.TickCool(); changed {
		t.Fatal("expected TickCool() to return false when already at 0 heat")
	}

	// Mine until overheat (100 / 10 -> 10th mine triggers overheat).
	for i := 0; i < 10; i++ {
		s.Mine()
	}
	if !s.Ship.Overheated || s.Ship.Heat != 100 {
		t.Fatalf("expected overheated at 100%% heat, got overheated=%v heat=%d", s.Ship.Overheated, s.Ship.Heat)
	}
	if s.Ship.Hull != 100-OverheatHullDamage {
		t.Fatalf("expected hull %d after overheat, got %d", 100-OverheatHullDamage, s.Ship.Hull)
	}

	// Further mining is blocked while overheated.
	minedBefore := s.TotalMined
	lockMsg := s.Mine()
	if !strings.Contains(lockMsg, "overheated") || s.TotalMined != minedBefore {
		t.Fatalf("expected mining blocked while overheated, got %q (mined=%d)", lockMsg, s.TotalMined)
	}

	// Partial passive cooling reduces heat but keeps overheat until 0%.
	if changed := s.TickCool(); !changed {
		t.Fatal("expected TickCool() to return true while cooling")
	}
	if s.Ship.Heat != 100-PassiveCoolPerTick || !s.Ship.Overheated {
		t.Fatalf("expected heat=%d and still overheated, got heat=%d overheated=%v", 100-PassiveCoolPerTick, s.Ship.Heat, s.Ship.Overheated)
	}

	// Cool all the way to 0% to clear overheat.
	for s.Ship.Heat > 0 {
		s.TickCool()
	}
	if s.Ship.Overheated || s.Ship.Heat != 0 {
		t.Fatalf("expected overheat cleared at 0%% heat, got overheated=%v heat=%d", s.Ship.Overheated, s.Ship.Heat)
	}

	// Hull critical blocks mining until docked.
	s.Ship.Hull = 0
	hullMsg := s.Mine()
	if !strings.Contains(hullMsg, "Hull critical") {
		t.Fatalf("expected hull critical message, got %q", hullMsg)
	}

	s.Ship.Credits = 10
	dockMsg := s.DockAndSell()
	if !strings.Contains(dockMsg, "Emergency hull patch") || s.Ship.Hull != s.Ship.MaxHull || s.Ship.Heat != 0 {
		t.Fatalf("expected emergency hull repair and zero heat on dock, got %q (hull=%d, heat=%d)", dockMsg, s.Ship.Hull, s.Ship.Heat)
	}
}

func TestArriveAtStationFuelAndEmergencyTow(t *testing.T) {
	s := newTestState()
	s.Ship.Heat = 30
	s.Ship.Overheated = true

	// Normal arrival burns DockFuelCost and cools drill.
	msg := s.ArriveAtStation()
	if !strings.Contains(msg, "-15 fuel") || s.Ship.Fuel != 50-DockFuelCost || s.Ship.Heat != 0 || s.Ship.Overheated {
		t.Fatalf("expected -15 fuel and cooled drill, got %q (fuel=%d heat=%d overheated=%v)", msg, s.Ship.Fuel, s.Ship.Heat, s.Ship.Overheated)
	}

	// Arrival with < DockFuelCost triggers emergency tow: -50 cr max, +15 fuel, and 30% cargo impounded.
	s.Ship.Fuel = DockFuelCost - 1
	s.Ship.Credits = 80
	s.Ship.Cargo[OreIron] = 10
	towMsg := s.ArriveAtStation()
	if !strings.Contains(towMsg, "Emergency tow") || s.Ship.Fuel != EmergencyFuelGrant || s.Ship.Credits != 80-EmergencyTowFee || s.Ship.CargoUsed() != 7 {
		t.Fatalf("expected emergency tow (-50 cr, +15 fuel, -3t cargo), got %q (fuel=%d credits=%d cargo=%d)", towMsg, s.Ship.Fuel, s.Ship.Credits, s.Ship.CargoUsed())
	}
}

func TestToggleMiningModesAndMineTick(t *testing.T) {
	s := newTestState()
	s.Target.RemainingMass = 50
	s.Ship.CargoCapacity = 50

	// Idle MineTick does nothing.
	if s.MineTick() {
		t.Fatal("expected MineTick() false when ModeOff")
	}

	// Engage Standard mode.
	msg := s.SetMiningMode(ModeStandard)
	if !strings.Contains(msg, "STANDARD") || s.MiningMode != ModeStandard {
		t.Fatalf("expected STANDARD mode, got %q (%s)", msg, s.MiningMode)
	}

	// TickCool should NOT cool while laser is active.
	s.MineTick()
	if s.Ship.Fuel != 50-StandardFuelPerSec || s.Ship.CargoUsed() != 1 {
		t.Fatalf("expected %d fuel spent and 1t mined, got fuel=%d cargo=%d", StandardFuelPerSec, s.Ship.Fuel, s.Ship.CargoUsed())
	}
	heatAfterMine := s.Ship.Heat
	if s.TickCool() || s.Ship.Heat != heatAfterMine {
		t.Fatalf("expected TickCool to pause while mining is active")
	}

	// Switch to Overcharge mode (2x yield, 2 fuel/s).
	s.SetMiningMode(ModeOvercharge)
	cargoBefore := s.Ship.CargoUsed()
	fuelBefore := s.Ship.Fuel
	s.MineTick()
	if s.Ship.CargoUsed() != cargoBefore+2 || s.Ship.Fuel != fuelBefore-OverchargeFuelPerSec {
		t.Fatalf("expected +2t cargo and -%d fuel in Overcharge, got cargo=%d fuel=%d", OverchargeFuelPerSec, s.Ship.CargoUsed(), s.Ship.Fuel)
	}

	// Disengage laser allows cooling.
	s.SetMiningMode(ModeOff)
	if !s.TickCool() {
		t.Fatal("expected TickCool to resume once ModeOff")
	}
}

func TestRichVeinAndContracts(t *testing.T) {
	s := newTestState()
	s.Target.RemainingMass = 20
	s.Target.TitaniumChance = 0.0
	s.Target.RichVeinTicks = 2

	s.Mine()
	if s.Ship.Cargo[OreTitanium] != 1 || s.Target.RichVeinTicks != 1 {
		t.Fatalf("expected RichVeinTicks to guarantee Titanium, got cargo=%v ticks=%d", s.Ship.Cargo, s.Target.RichVeinTicks)
	}

	// Contract claim flow.
	s.ActiveContract = &Contract{
		Title:         "Test Contract",
		Kind:          ContractClearRocks,
		Target:        1,
		Progress:      0,
		RewardCredits: 250,
	}
	if msg := s.ClaimContract(); !strings.Contains(msg, "not yet complete") {
		t.Fatalf("expected incomplete contract message, got %q", msg)
	}

	s.Target.RemainingMass = 1
	s.Mine()
	if s.ActiveContract.Progress != 1 {
		t.Fatalf("expected contract progress 1 after clearing rock, got %d", s.ActiveContract.Progress)
	}
	claimMsg := s.ClaimContract()
	if !strings.Contains(claimMsg, "+250 cr") || s.Ship.Credits != 250 || s.ActiveContract != nil || len(s.ContractBoard) != 3 {
		t.Fatalf("expected +250 cr, nil ActiveContract, and refreshed 3-item ContractBoard, got %q credits=%d active=%+v board=%d", claimMsg, s.Ship.Credits, s.ActiveContract, len(s.ContractBoard))
	}

	// AcceptContract, AbandonContract, RefreshContractBoard
	accMsg := s.AcceptContract(0)
	if !strings.Contains(accMsg, "Accepted") || s.ActiveContract == nil || len(s.ContractBoard) != 2 {
		t.Fatalf("expected contract accepted from board, got %q (active=%+v board=%d)", accMsg, s.ActiveContract, len(s.ContractBoard))
	}
	if dupMsg := s.AcceptContract(0); !strings.Contains(dupMsg, "Already") {
		t.Fatalf("expected duplicate accept blocked, got %q", dupMsg)
	}
	s.AbandonContract()
	if s.ActiveContract != nil {
		t.Fatal("expected ActiveContract nil after abandon")
	}
	s.RefreshContractBoard()
	if len(s.ContractBoard) != 3 {
		t.Fatalf("expected 3 contracts after refresh, got %d", len(s.ContractBoard))
	}
}

func TestBankLoansInterestAndRepoSeizure(t *testing.T) {
	s := newTestState()

	// Borrow 100 cr -> 120 cr Debt, 5 docks grace.
	msg := s.BorrowLoan(100)
	if !strings.Contains(msg, "+100 cr") || s.Ship.Credits != 100 || s.Ship.Debt != 120 || s.Ship.DebtDocksLeft != LoanGraceDocks {
		t.Fatalf("unexpected loan state: %q credits=%d debt=%d docks=%d", msg, s.Ship.Credits, s.Ship.Debt, s.Ship.DebtDocksLeft)
	}

	// Credit limit blocks borrowing past MaxLoanDebt (500 cr).
	s.BorrowLoan(250) // 120 + 300 = 420 <= 500
	if deny := s.BorrowLoan(100); !strings.Contains(deny, "denied") {
		t.Fatalf("expected credit limit denial, got %q", deny)
	}

	// Partial & full manual repayment.
	s.Ship.Credits = 500
	s.RepayDebt(100)
	if s.Ship.Debt != 320 || s.Ship.Credits != 400 {
		t.Fatalf("expected debt=320 credits=400 after 100 repay, got debt=%d credits=%d", s.Ship.Debt, s.Ship.Credits)
	}
	s.RepayDebt(0)
	if s.Ship.Debt != 0 || s.Ship.DebtDocksLeft != 0 {
		t.Fatalf("expected debt cleared, got debt=%d docks=%d", s.Ship.Debt, s.Ship.DebtDocksLeft)
	}

	// Overdue debt seizure: +10% interest per dock, then after 5 docks seizes credits + 1 upgrade tier.
	s.Ship.Credits = 0
	s.Ship.DrillLevel = 2
	s.BorrowLoan(100)    // credits=100, debt=120, docks=5
	s.Ship.Credits = 20 // spent most credits
	for i := 0; i < 5; i++ {
		s.Ship.Fuel = 50
		s.ArriveAtStation()
	}
	if s.Ship.Credits != 0 || s.Ship.DrillLevel != 1 {
		t.Fatalf("expected repo seizure to take 20 cr and Drill Lv.2 -> Lv.1, got credits=%d drill=%d", s.Ship.Credits, s.Ship.DrillLevel)
	}
}

func TestEmergencyBailoutCreatesDebt(t *testing.T) {
	s := newTestState()
	s.Ship.Fuel = 0
	s.Ship.Credits = 0
	msg := s.ArriveAtStation()
	if !strings.Contains(msg, "debt") || s.Ship.Debt == 0 || s.Ship.DebtDocksLeft != LoanGraceDocks {
		t.Fatalf("expected unpaid emergency tow to create bailout debt, got %q (debt=%d docks=%d)", msg, s.Ship.Debt, s.Ship.DebtDocksLeft)
	}
}
