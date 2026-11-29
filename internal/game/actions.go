package game

import (
	"fmt"
	"math"
	"strings"
)

// SetMiningMode switches the active mining laser between off, standard, and overcharge.
func (s *State) SetMiningMode(mode MiningMode) string {
	if mode == ModeOff {
		if s.MiningMode == ModeOff {
			return "Laser is already offline."
		}
		s.MiningMode = ModeOff
		msg := "Mining laser disengaged."
		s.AddLog(msg)
		return msg
	}

	if s.Ship.Hull <= 0 {
		s.MiningMode = ModeOff
		msg := "Hull critical! Dock at Orbital Station to repair."
		s.AddLog(msg)
		return msg
	}
	if s.Ship.Overheated {
		s.MiningMode = ModeOff
		msg := fmt.Sprintf("Drill overheated (%d%%)! Wait for cooling or dock at station.", s.Ship.Heat)
		s.AddLog(msg)
		return msg
	}
	if s.Target == nil || s.Target.RemainingMass <= 0 {
		s.MiningMode = ModeOff
		msg := "Target asteroid depleted. Scan a new rock."
		s.AddLog(msg)
		return msg
	}
	if s.Ship.CargoFree() <= 0 {
		s.MiningMode = ModeOff
		msg := "Cargo bay full! Dock at Orbital Station to sell."
		s.AddLog(msg)
		return msg
	}
	fuelNeed := StandardFuelPerSec
	if mode == ModeOvercharge {
		fuelNeed = OverchargeFuelPerSec
	}
	if s.Ship.Fuel < fuelNeed {
		s.MiningMode = ModeOff
		msg := "Out of fuel! Dock at Orbital Station to refuel."
		s.AddLog(msg)
		return msg
	}

	s.MiningMode = mode
	msg := "Laser engaged: STANDARD mode."
	if mode == ModeOvercharge {
		msg = "Laser engaged: OVERCHARGE mode (2x yield, high heat)."
	}
	s.AddLog(msg)
	return msg
}

// MineTick executes one 1-second mining cycle when MiningMode is active.
func (s *State) MineTick() bool {
	if s.MiningMode == ModeOff {
		return false
	}
	if s.Ship.Hull <= 0 || s.Ship.Overheated || s.Target == nil || s.Target.RemainingMass <= 0 || s.Ship.CargoFree() <= 0 {
		s.MiningMode = ModeOff
		return false
	}

	fuelCost := StandardFuelPerSec
	heatCost := MineHeatCost - (s.Ship.HeatsinkLevel - 1)
	if heatCost < 4 {
		heatCost = 4
	}
	yieldMult := 1
	tiBonus := 0.0
	if s.MiningMode == ModeOvercharge {
		fuelCost = OverchargeFuelPerSec
		heatCost = OverchargeHeatCost - (s.Ship.HeatsinkLevel-1)*2
		if heatCost < 10 {
			heatCost = 10
		}
		yieldMult = 2
		tiBonus = 0.15
	}

	if s.Ship.Fuel < fuelCost {
		s.MiningMode = ModeOff
		s.AddLog("Out of fuel! Laser disengaged.")
		return true
	}
	s.Ship.Fuel -= fuelCost

	s.extractFromTarget(s.Ship.DrillPower()*yieldMult, tiBonus, heatCost)

	// Live rock events during active mining
	if s.Target != nil && s.Target.RemainingMass > 0 && !s.Ship.Overheated {
		roll := s.rng.Float64()
		if s.Target.RichVeinTicks == 0 && roll < 0.10 {
			s.Target.RichVeinTicks = 3
			s.AddLog("EVENT: Rich Titanium vein exposed! (100% Ti for 3s)")
		} else if s.MiningMode == ModeOvercharge && roll > 0.75 {
			s.Ship.Hull -= 15
			if s.Ship.Hull < 0 {
				s.Ship.Hull = 0
			}
			s.Ship.Heat += 20
			if s.Ship.Heat >= s.Ship.MaxHeat {
				s.Ship.Heat = s.Ship.MaxHeat
				s.Ship.Overheated = true
				s.MiningMode = ModeOff
			}
			s.AddLog("HAZARD: Gas pocket blowout! (-15 hull, +20% heat)")
		} else if s.MiningMode == ModeStandard && roll > 0.96 {
			s.Ship.Hull -= 5
			if s.Ship.Hull < 0 {
				s.Ship.Hull = 0
			}
			s.AddLog("HAZARD: Micrometeorite impact! (-5 hull)")
		}
	}

	if s.Ship.CargoFree() <= 0 || s.Target.RemainingMass <= 0 || s.Ship.Overheated || s.Ship.Hull <= 0 {
		s.MiningMode = ModeOff
	}
	return true
}

// AcceptContract assigns the chosen contract from ContractBoard as ActiveContract.
func (s *State) AcceptContract(index int) string {
	if s.ActiveContract != nil {
		msg := "Already have an active contract. Complete or abandon it first."
		s.AddLog(msg)
		return msg
	}
	if index < 0 || index >= len(s.ContractBoard) {
		msg := "Invalid contract selection."
		s.AddLog(msg)
		return msg
	}
	chosen := s.ContractBoard[index]
	s.ActiveContract = chosen
	s.ContractBoard = append(s.ContractBoard[:index], s.ContractBoard[index+1:]...)
	msg := fmt.Sprintf("Accepted %s.", chosen.Title)
	s.AddLog(msg)
	return msg
}

// AbandonContract cancels the current ActiveContract without reward.
func (s *State) AbandonContract() string {
	if s.ActiveContract == nil {
		return "No active contract to abandon."
	}
	title := s.ActiveContract.Title
	s.ActiveContract = nil
	msg := fmt.Sprintf("Abandoned %s.", title)
	s.AddLog(msg)
	return msg
}

// RefreshContractBoard generates 3 fresh corporate contracts on the board.
func (s *State) RefreshContractBoard() string {
	s.ContractBoard = s.generateContractBoard()
	msg := "Refreshed corporate contract board."
	s.AddLog(msg)
	return msg
}

// ClaimContract awards the active contract's bonus credits and clears ActiveContract.
func (s *State) ClaimContract() string {
	if s.ActiveContract == nil || s.ActiveContract.Progress < s.ActiveContract.Target {
		msg := "Contract not yet complete."
		s.AddLog(msg)
		return msg
	}
	reward := s.ActiveContract.RewardCredits
	title := s.ActiveContract.Title
	s.Ship.Credits += reward
	s.ActiveContract = nil
	s.ContractBoard = s.generateContractBoard()
	s.AddLog(fmt.Sprintf("Contract complete (%s)! +%d cr", title, reward))
	return fmt.Sprintf("Claimed +%d cr!", reward)
}

// Mine extracts ore from the current asteroid up to drill power, remaining mass, and free cargo.
func (s *State) Mine() string {
	if s.Ship.Hull <= 0 {
		msg := "Hull critical! Dock at Orbital Station to repair."
		s.AddLog(msg)
		return msg
	}
	if s.Ship.Overheated {
		msg := fmt.Sprintf("Drill overheated (%d%%)! Wait for cooling or dock at station.", s.Ship.Heat)
		s.AddLog(msg)
		return msg
	}
	if s.Target == nil || s.Target.RemainingMass <= 0 {
		msg := "Target asteroid depleted. Scan a new rock."
		s.AddLog(msg)
		return msg
	}

	free := s.Ship.CargoFree()
	if free <= 0 {
		msg := "Cargo bay full! Dock at Orbital Station to sell."
		s.AddLog(msg)
		return msg
	}

	return s.extractFromTarget(s.Ship.DrillPower(), 0, MineHeatCost)
}

func (s *State) extractFromTarget(power int, tiBonus float64, heatCost int) string {
	free := s.Ship.CargoFree()
	extracted := power
	if extracted > s.Target.RemainingMass {
		extracted = s.Target.RemainingMass
	}
	if extracted > free {
		extracted = free
	}

	tiChance := s.Target.TitaniumChance + tiBonus
	if s.Target.RichVeinTicks > 0 {
		tiChance = 1.0
		s.Target.RichVeinTicks--
	}
	if tiChance > 1.0 {
		tiChance = 1.0
	}

	ironCount := 0
	titaniumCount := 0
	for i := 0; i < extracted; i++ {
		if s.rng.Float64() < tiChance {
			s.Ship.Cargo[OreTitanium]++
			titaniumCount++
		} else {
			s.Ship.Cargo[OreIron]++
			ironCount++
		}
	}

	s.Target.RemainingMass -= extracted
	s.TotalMined += extracted

	if s.ActiveContract != nil {
		switch s.ActiveContract.Kind {
		case ContractMineIron:
			s.ActiveContract.Progress += ironCount
		case ContractMineTitanium:
			s.ActiveContract.Progress += titaniumCount
		}
	}

	var msg string
	switch {
	case titaniumCount > 0 && ironCount > 0:
		msg = fmt.Sprintf("Mined %dt Iron, %dt Titanium from %s.", ironCount, titaniumCount, s.Target.Name)
	case titaniumCount > 0:
		msg = fmt.Sprintf("Mined %dt Titanium from %s!", titaniumCount, s.Target.Name)
	default:
		msg = fmt.Sprintf("Mined %dt Iron from %s.", ironCount, s.Target.Name)
	}
	s.AddLog(msg)

	if s.Target.RemainingMass == 0 {
		s.AsteroidsCleared++
		if s.ActiveContract != nil && s.ActiveContract.Kind == ContractClearRocks {
			s.ActiveContract.Progress++
		}
		s.AddLog(fmt.Sprintf("%s depleted! Scan a new rock.", s.Target.Name))
	}

	s.Ship.Heat += heatCost
	if s.Ship.Heat >= s.Ship.MaxHeat {
		s.Ship.Heat = s.Ship.MaxHeat
		s.Ship.Overheated = true
		s.MiningMode = ModeOff
		s.Ship.Hull -= OverheatHullDamage
		if s.Ship.Hull < 0 {
			s.Ship.Hull = 0
		}
		overheatMsg := fmt.Sprintf("OVERHEAT! Drill locked (-%d hull). Cooling down...", OverheatHullDamage)
		s.AddLog(overheatMsg)
	}
	return msg
}

// TickCool passively cools the drill each tick when the laser is off and clears overheat once at 0%.
func (s *State) TickCool() bool {
	if s.MiningMode != ModeOff {
		return false
	}
	if s.Ship.Heat == 0 && !s.Ship.Overheated {
		return false
	}

	s.Ship.Heat -= s.Ship.CoolingRate()
	if s.Ship.Heat < 0 {
		s.Ship.Heat = 0
	}

	if s.Ship.Overheated && s.Ship.Heat == 0 {
		s.Ship.Overheated = false
		s.AddLog("Drill cooled to 0%. Overheat cleared!")
	}
	return true
}

// Scan locates a fresh asteroid in the current sector, consuming fuel.
func (s *State) Scan() string {
	if s.Ship.Fuel < ScanFuelCost {
		msg := fmt.Sprintf("Out of fuel! Need %d fuel to scan. Dock at Orbital Station.", ScanFuelCost)
		s.AddLog(msg)
		return msg
	}

	s.MiningMode = ModeOff
	s.Ship.Fuel -= ScanFuelCost
	if !s.Ship.Overheated && s.Ship.Heat > 0 {
		s.Ship.Heat -= ScanCoolAmount
		if s.Ship.Heat < 0 {
			s.Ship.Heat = 0
		}
	}
	s.Target = s.generateAsteroid()
	msg := fmt.Sprintf("Scanned %s (%s • %s, %dt) [-%d fuel].", s.Target.Name, s.Target.SizeTier, s.Target.Class, s.Target.MaxMass, ScanFuelCost)
	s.AddLog(msg)
	return msg
}

// ArriveAtStation disengages laser, applies debt interest/repo, burns dock fuel (or emergency tow), cools drill, and patches 0 hull.
func (s *State) ArriveAtStation() string {
	s.Docked = true
	s.MiningMode = ModeOff
	var parts []string

	if s.Ship.Debt > 0 {
		interest := int(math.Ceil(float64(s.Ship.Debt) * DockInterestRate))
		if interest < 5 {
			interest = 5
		}
		s.Ship.Debt += interest
		s.Ship.DebtDocksLeft--
		parts = append(parts, fmt.Sprintf("Debt +%d cr interest", interest))

		if s.Ship.DebtDocksLeft <= 0 {
			seizedMsg := s.seizeOverdueDebt()
			parts = append(parts, seizedMsg)
		}
	}

	if s.Ship.Fuel < DockFuelCost {
		s.Ship.Fuel = 0
		if msg := s.serviceResource(&s.Ship.Fuel, EmergencyFuelGrant, FuelPricePerUnit, EmergencyTowFee, "Refueled", fmt.Sprintf("Emergency tow (+%d fuel)", EmergencyFuelGrant), "refuel"); msg != "" {
			parts = append(parts, msg)
		}
		if impounded := s.impoundCargo(EmergencyCargoImpoundRate); impounded > 0 {
			parts = append(parts, fmt.Sprintf("Impounded -%dt cargo", impounded))
		}
	} else {
		s.Ship.Fuel -= DockFuelCost
		parts = append(parts, fmt.Sprintf("-%d fuel", DockFuelCost))
	}
	if s.Ship.Hull == 0 {
		if msg := s.serviceResource(&s.Ship.Hull, EmergencyHullGrant, HullRepairPricePerUnit, EmergencyTowFee, "Repaired hull", fmt.Sprintf("Emergency hull patch (+%d hull)", EmergencyHullGrant), "repair"); msg != "" {
			parts = append(parts, msg)
		}
	}
	if s.Ship.Heat > 0 || s.Ship.Overheated {
		s.Ship.Heat = 0
		s.Ship.Overheated = false
		parts = append(parts, "Drill cooled")
	}
	msg := "Docked at Orbital Station (" + strings.Join(parts, " | ") + ")."
	s.AddLog(msg)
	return msg
}

// UndockFromStation leaves the Orbital Station and returns the rig to the mining sector.
func (s *State) UndockFromStation() string {
	s.Docked = false
	msg := "Undocked from Orbital Station."
	s.AddLog(msg)
	return msg
}

// SellCargo sells all ore currently in the cargo bay for credits.
func (s *State) SellCargo() string {
	if s.Ship.CargoUsed() == 0 {
		msg := "Cargo bay is empty."
		s.AddLog(msg)
		return msg
	}

	earned := 0
	soldTons := 0
	for ore, tons := range s.Ship.Cargo {
		if tons <= 0 {
			continue
		}
		earned += tons * Ores[ore].BaseValue
		soldTons += tons
		delete(s.Ship.Cargo, ore)
	}
	s.Ship.Credits += earned

	msg := fmt.Sprintf("Sold %dt ore (+%d cr).", soldTons, earned)
	s.AddLog(msg)
	return msg
}

// RefuelAndRepair tops up fuel and repairs hull at station rates.
func (s *State) RefuelAndRepair() string {
	var parts []string
	if msg := s.serviceResource(&s.Ship.Fuel, s.Ship.MaxFuel, FuelPricePerUnit, EmergencyTowFee, "Refueled", "Emergency tow & refuel", "refuel"); msg != "" {
		parts = append(parts, msg)
	}
	if msg := s.serviceResource(&s.Ship.Hull, s.Ship.MaxHull, HullRepairPricePerUnit, EmergencyTowFee, "Repaired hull", "Emergency hull patch", "repair"); msg != "" {
		parts = append(parts, msg)
	}
	if len(parts) == 0 {
		msg := "Fuel and hull are already at 100%."
		s.AddLog(msg)
		return msg
	}
	msg := strings.Join(parts, " | ") + "."
	s.AddLog(msg)
	return msg
}

// DockAndSell sells all ore in cargo, cools the drill, refuels, and repairs hull.
func (s *State) DockAndSell() string {
	earned := 0
	soldTons := 0
	for ore, tons := range s.Ship.Cargo {
		if tons <= 0 {
			continue
		}
		earned += tons * Ores[ore].BaseValue
		soldTons += tons
		delete(s.Ship.Cargo, ore)
	}
	s.Ship.Credits += earned

	var parts []string
	if soldTons > 0 {
		parts = append(parts, fmt.Sprintf("Sold %dt ore (+%d cr)", soldTons, earned))
	}

	if msg := s.serviceResource(&s.Ship.Fuel, s.Ship.MaxFuel, FuelPricePerUnit, EmergencyTowFee, "Refueled", "Emergency tow & refuel", "refuel"); msg != "" {
		parts = append(parts, msg)
	}
	if msg := s.serviceResource(&s.Ship.Hull, s.Ship.MaxHull, HullRepairPricePerUnit, EmergencyTowFee, "Repaired hull", "Emergency hull patch", "repair"); msg != "" {
		parts = append(parts, msg)
	}

	if s.Ship.Heat > 0 || s.Ship.Overheated {
		s.Ship.Heat = 0
		s.Ship.Overheated = false
		parts = append(parts, "Drill cooled")
	}

	if len(parts) == 0 {
		msg := "Docked at station: systems nominal."
		s.AddLog(msg)
		return msg
	}

	msg := strings.Join(parts, " | ") + "."
	s.AddLog(msg)
	return msg
}

func (s *State) impoundCargo(rate float64) int {
	total := s.Ship.CargoUsed()
	if total <= 0 {
		return 0
	}
	toRemove := int(float64(total)*rate + 0.999) // ceil
	if toRemove < 1 {
		toRemove = 1
	}
	removed := 0
	for _, ore := range []OreType{OreTitanium, OreIron} {
		if removed >= toRemove {
			break
		}
		have := s.Ship.Cargo[ore]
		if have <= 0 {
			continue
		}
		take := toRemove - removed
		if take > have {
			take = have
		}
		s.Ship.Cargo[ore] -= take
		if s.Ship.Cargo[ore] == 0 {
			delete(s.Ship.Cargo, ore)
		}
		removed += take
	}
	return removed
}

func (s *State) serviceResource(current *int, max, unitPrice, emergencyFee int, actionLabel, emergencyLabel, verb string) string {
	needed := max - *current
	if needed <= 0 {
		return ""
	}
	if *current == 0 {
		fee := emergencyFee
		paid := fee
		if s.Ship.Credits < fee {
			paid = s.Ship.Credits
			unpaid := fee - paid
			bailoutDebt := int(math.Ceil(float64(unpaid) * (1.0 + LoanOriginationRate)))
			if s.Ship.Debt == 0 {
				s.Ship.DebtDocksLeft = LoanGraceDocks
			}
			s.Ship.Debt += bailoutDebt
		}
		s.Ship.Credits -= paid
		if max > *current {
			*current = max
		}
		if paid < fee {
			return fmt.Sprintf("%s (-%d cr, +%d debt)", emergencyLabel, paid, int(math.Ceil(float64(fee-paid)*(1.0+LoanOriginationRate))))
		}
		return fmt.Sprintf("%s (-%d cr)", emergencyLabel, paid)
	}
	affordable := s.Ship.Credits / unitPrice
	bought := needed
	if affordable < bought {
		bought = affordable
	}
	if bought > 0 {
		cost := bought * unitPrice
		s.Ship.Credits -= cost
		*current += bought
		return fmt.Sprintf("%s +%d (-%d cr)", actionLabel, bought, cost)
	}
	return fmt.Sprintf("Insufficient credits to %s", verb)
}

// UpgradeDrill spends credits to increase drill level by 1.
func (s *State) UpgradeDrill() string {
	cost := DrillUpgradeCost(s.Ship.DrillLevel)
	if s.Ship.Credits < cost {
		msg := fmt.Sprintf("Need %d cr to upgrade drill (have %d cr).", cost, s.Ship.Credits)
		s.AddLog(msg)
		return msg
	}

	s.Ship.Credits -= cost
	s.Ship.DrillLevel++
	msg := fmt.Sprintf("Upgraded Drill to Lv.%d (-%d cr).", s.Ship.DrillLevel, cost)
	s.AddLog(msg)
	return msg
}

// UpgradeCargo spends credits to expand cargo bay capacity by +5t.
func (s *State) UpgradeCargo() string {
	cost := CargoUpgradeCost(s.Ship.CargoCapacity)
	if s.Ship.Credits < cost {
		msg := fmt.Sprintf("Need %d cr to expand cargo (have %d cr).", cost, s.Ship.Credits)
		s.AddLog(msg)
		return msg
	}

	s.Ship.Credits -= cost
	s.Ship.CargoCapacity += 5
	msg := fmt.Sprintf("Expanded Cargo Bay to %dt (-%d cr).", s.Ship.CargoCapacity, cost)
	s.AddLog(msg)
	return msg
}

// UpgradeHeatsink spends credits to improve passive drill cooling rate.
func (s *State) UpgradeHeatsink() string {
	cost := HeatsinkUpgradeCost(s.Ship.HeatsinkLevel)
	if s.Ship.Credits < cost {
		msg := fmt.Sprintf("Need %d cr to upgrade heatsink (have %d cr).", cost, s.Ship.Credits)
		s.AddLog(msg)
		return msg
	}

	s.Ship.Credits -= cost
	s.Ship.HeatsinkLevel++
	msg := fmt.Sprintf("Upgraded Heatsink to Lv.%d (%d%%/tick, -%d cr).", s.Ship.HeatsinkLevel, s.Ship.CoolingRate(), cost)
	s.AddLog(msg)
	return msg
}

// UpgradeFuelTank spends credits to expand max fuel capacity by +25 and top off the added space.
func (s *State) UpgradeFuelTank() string {
	cost := FuelTankUpgradeCost(s.Ship.MaxFuel)
	if s.Ship.Credits < cost {
		msg := fmt.Sprintf("Need %d cr to expand fuel tank (have %d cr).", cost, s.Ship.Credits)
		s.AddLog(msg)
		return msg
	}

	s.Ship.Credits -= cost
	s.Ship.MaxFuel += 25
	s.Ship.Fuel += 25
	if s.Ship.Fuel > s.Ship.MaxFuel {
		s.Ship.Fuel = s.Ship.MaxFuel
	}
	msg := fmt.Sprintf("Expanded Fuel Tank to %d (-%d cr).", s.Ship.MaxFuel, cost)
	s.AddLog(msg)
	return msg
}

// BorrowLoan issues a bank loan with 20% origination interest up to MaxLoanDebt.
func (s *State) BorrowLoan(amount int) string {
	if amount <= 0 {
		return "Invalid loan amount."
	}
	debtAdded := int(math.Ceil(float64(amount) * (1.0 + LoanOriginationRate)))
	if s.Ship.Debt+debtAdded > MaxLoanDebt {
		msg := fmt.Sprintf("Loan denied: exceeds %d cr credit limit.", MaxLoanDebt)
		s.AddLog(msg)
		return msg
	}
	if s.Ship.Debt == 0 {
		s.Ship.DebtDocksLeft = LoanGraceDocks
	}
	s.Ship.Credits += amount
	s.Ship.Debt += debtAdded
	msg := fmt.Sprintf("Bank loan approved: +%d cr (+%d cr debt, %d docks).", amount, debtAdded, s.Ship.DebtDocksLeft)
	s.AddLog(msg)
	return msg
}

// RepayDebt pays off up to amount (or full debt if amount <= 0) from Credits.
func (s *State) RepayDebt(amount int) string {
	if s.Ship.Debt <= 0 {
		msg := "No outstanding bank debt."
		s.AddLog(msg)
		return msg
	}
	if s.Ship.Credits <= 0 {
		msg := "Insufficient credits to repay debt."
		s.AddLog(msg)
		return msg
	}

	pay := amount
	if pay <= 0 || pay > s.Ship.Debt {
		pay = s.Ship.Debt
	}
	if pay > s.Ship.Credits {
		pay = s.Ship.Credits
	}

	s.Ship.Credits -= pay
	s.Ship.Debt -= pay
	if s.Ship.Debt == 0 {
		s.Ship.DebtDocksLeft = 0
		msg := fmt.Sprintf("Repaid -%d cr! Bank debt cleared.", pay)
		s.AddLog(msg)
		return msg
	}
	msg := fmt.Sprintf("Repaid -%d cr (%d cr debt remaining).", pay, s.Ship.Debt)
	s.AddLog(msg)
	return msg
}

func (s *State) seizeOverdueDebt() string {
	seizedCredits := s.Ship.Credits
	if seizedCredits > s.Ship.Debt {
		seizedCredits = s.Ship.Debt
	}
	s.Ship.Credits -= seizedCredits
	s.Ship.Debt -= seizedCredits

	repoItem := ""
	if s.Ship.Debt > 0 {
		switch {
		case s.Ship.CargoCapacity > 10:
			s.Ship.CargoCapacity -= 5
			repoItem = "Cargo Bay -5t"
		case s.Ship.DrillLevel > 1:
			s.Ship.DrillLevel--
			repoItem = "Laser Drill -1 Lv"
		case s.Ship.MaxFuel > 50:
			s.Ship.MaxFuel -= 25
			if s.Ship.Fuel > s.Ship.MaxFuel {
				s.Ship.Fuel = s.Ship.MaxFuel
			}
			repoItem = "Fuel Tank -25"
		case s.Ship.HeatsinkLevel > 1:
			s.Ship.HeatsinkLevel--
			repoItem = "Heatsink -1 Lv"
		}
		if repoItem != "" {
			s.Ship.Debt -= 50
			if s.Ship.Debt < 0 {
				s.Ship.Debt = 0
			}
		}
	}

	if s.Ship.Debt > 0 {
		s.Ship.DebtDocksLeft = 3
	} else {
		s.Ship.DebtDocksLeft = 0
	}

	if repoItem != "" {
		return fmt.Sprintf("REPO SEIZURE: -%d cr & %s", seizedCredits, repoItem)
	}
	return fmt.Sprintf("DEBT SEIZURE: -%d cr", seizedCredits)
}
