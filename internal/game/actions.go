package game

import (
	"fmt"
	"strings"
)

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

	extracted := s.Ship.DrillPower()
	if extracted > s.Target.RemainingMass {
		extracted = s.Target.RemainingMass
	}
	if extracted > free {
		extracted = free
	}

	ironCount := 0
	titaniumCount := 0
	for i := 0; i < extracted; i++ {
		if s.rng.Float64() < s.Target.TitaniumChance {
			s.Ship.Cargo[OreTitanium]++
			titaniumCount++
		} else {
			s.Ship.Cargo[OreIron]++
			ironCount++
		}
	}

	s.Target.RemainingMass -= extracted
	s.TotalMined += extracted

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
		s.AddLog(fmt.Sprintf("%s depleted! Scan a new rock.", s.Target.Name))
	}

	s.Ship.Heat += MineHeatCost
	if s.Ship.Heat >= s.Ship.MaxHeat {
		s.Ship.Heat = s.Ship.MaxHeat
		s.Ship.Overheated = true
		s.Ship.Hull -= OverheatHullDamage
		if s.Ship.Hull < 0 {
			s.Ship.Hull = 0
		}
		overheatMsg := fmt.Sprintf("OVERHEAT! Drill locked (-%d hull). Cooling down...", OverheatHullDamage)
		s.AddLog(overheatMsg)
	}
	return msg
}

// TickCool passively cools the drill each tick and clears overheat once at 0%.
func (s *State) TickCool() bool {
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

// ArriveAtStation burns dock fuel (or triggers emergency tow if < DockFuelCost), cools the drill, and patches 0 hull.
func (s *State) ArriveAtStation() string {
	var parts []string
	if s.Ship.Fuel < DockFuelCost {
		s.Ship.Fuel = 0
		if msg := s.serviceResource(&s.Ship.Fuel, EmergencyFuelGrant, FuelPricePerUnit, EmergencyTowFee, "Refueled", "Emergency tow (+25 fuel)", "refuel"); msg != "" {
			parts = append(parts, msg)
		}
	} else {
		s.Ship.Fuel -= DockFuelCost
		parts = append(parts, fmt.Sprintf("-%d fuel", DockFuelCost))
	}
	if s.Ship.Hull == 0 {
		if msg := s.serviceResource(&s.Ship.Hull, s.Ship.MaxHull, HullRepairPricePerUnit, EmergencyTowFee, "Repaired hull", "Emergency hull patch", "repair"); msg != "" {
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

func (s *State) serviceResource(current *int, max, unitPrice, emergencyFee int, actionLabel, emergencyLabel, verb string) string {
	needed := max - *current
	if needed <= 0 {
		return ""
	}
	if *current == 0 {
		fee := emergencyFee
		if s.Ship.Credits < fee {
			fee = s.Ship.Credits
		}
		s.Ship.Credits -= fee
		if max > *current {
			*current = max
		}
		return fmt.Sprintf("%s (-%d cr)", emergencyLabel, fee)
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
