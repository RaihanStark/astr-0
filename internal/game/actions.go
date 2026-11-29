package game

import "fmt"

// Mine extracts ore from the current asteroid up to drill power, remaining mass, and free cargo.
func (s *State) Mine() string {
	if s.Target == nil || s.Target.RemainingMass <= 0 {
		msg := "Target asteroid depleted. Press [s] to scan a new rock."
		s.AddLog(msg)
		return msg
	}

	free := s.Ship.CargoFree()
	if free <= 0 {
		msg := "Cargo bay full! Press [d] to dock and sell."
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
		s.AddLog(fmt.Sprintf("%s depleted! Press [s] to scan a new rock.", s.Target.Name))
	}
	return msg
}

// Scan locates a fresh asteroid in the current sector.
func (s *State) Scan() string {
	s.Target = s.generateAsteroid()
	msg := fmt.Sprintf("Scanned %s (%s, %dt).", s.Target.Name, s.Target.Class, s.Target.MaxMass)
	s.AddLog(msg)
	return msg
}

// DockAndSell sells all ore in the cargo bay for credits.
func (s *State) DockAndSell() string {
	if s.Ship.CargoUsed() == 0 {
		msg := "Docked at station: cargo bay is empty."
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
	msg := fmt.Sprintf("Sold %dt ore at station for +%d cr.", soldTons, earned)
	s.AddLog(msg)
	return msg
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
