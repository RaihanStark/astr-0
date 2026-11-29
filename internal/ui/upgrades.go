package ui

import (
	"fmt"
	"strings"

	"astr-0/internal/game"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type stationOption struct {
	key    string
	name   string
	detail string
	effect string
	status string
	ready  bool
	action func(*game.State) string
}

func stationOptions(s *game.State) []stationOption {
	cargoTons := s.Ship.CargoUsed()
	cargoVal := s.Ship.CargoValue()
	sellDetail := "Empty"
	sellStatus := mutedStyle.Render("EMPTY")
	sellReady := false
	if cargoTons > 0 {
		sellDetail = fmt.Sprintf("%dt ore", cargoTons)
		sellStatus = creditStyle.Render(fmt.Sprintf("+%d cr", cargoVal))
		sellReady = true
	}

	fuelNeed := s.Ship.MaxFuel - s.Ship.Fuel
	hullNeed := s.Ship.MaxHull - s.Ship.Hull
	serviceCost := fuelNeed*game.FuelPricePerUnit + hullNeed*game.HullRepairPricePerUnit
	serviceDetail := "100% nominal"
	serviceStatus := mutedStyle.Render("FULL")
	serviceReady := false
	if serviceCost > 0 {
		serviceDetail = fmt.Sprintf("+%d fuel, +%d hull", fuelNeed, hullNeed)
		if s.Ship.Credits >= serviceCost {
			serviceStatus = creditStyle.Render(fmt.Sprintf("-%d cr", serviceCost))
			serviceReady = true
		} else if s.Ship.Credits > 0 {
			serviceStatus = titleStyle.Render("PARTIAL")
			serviceReady = true
		} else {
			serviceStatus = warnStyle.Render(fmt.Sprintf("-%d cr", serviceCost))
		}
	}

	makeUpgrade := func(key, name, detail, effect string, cost int, fn func(*game.State) string) stationOption {
		st := mutedStyle.Render(fmt.Sprintf("%d cr", cost))
		ready := false
		if s.Ship.Credits >= cost {
			st = creditStyle.Render(fmt.Sprintf("%d cr [READY]", cost))
			ready = true
		}
		return stationOption{
			key:    key,
			name:   name,
			detail: detail,
			effect: effect,
			status: st,
			ready:  ready,
			action: fn,
		}
	}

	return []stationOption{
		{
			key:    "1",
			name:   "Sell Cargo",
			detail: sellDetail,
			effect: "Cash out ore hold",
			status: sellStatus,
			ready:  sellReady,
			action: func(st *game.State) string { return st.SellCargo() },
		},
		{
			key:    "2",
			name:   "Refuel & Repair",
			detail: serviceDetail,
			effect: "Top off fuel & hull",
			status: serviceStatus,
			ready:  serviceReady,
			action: func(st *game.State) string { return st.RefuelAndRepair() },
		},
		makeUpgrade("3", "Laser Drill", fmt.Sprintf("Lv.%d -> Lv.%d", s.Ship.DrillLevel, s.Ship.DrillLevel+1), "+1t mined per pulse", game.DrillUpgradeCost(s.Ship.DrillLevel), func(st *game.State) string { return st.UpgradeDrill() }),
		makeUpgrade("4", "Cargo Bay", fmt.Sprintf("%dt -> %dt", s.Ship.CargoCapacity, s.Ship.CargoCapacity+5), "+5t hold capacity", game.CargoUpgradeCost(s.Ship.CargoCapacity), func(st *game.State) string { return st.UpgradeCargo() }),
		makeUpgrade("5", "Heatsink", fmt.Sprintf("Lv.%d -> Lv.%d", s.Ship.HeatsinkLevel, s.Ship.HeatsinkLevel+1), "+3% cooling per tick", game.HeatsinkUpgradeCost(s.Ship.HeatsinkLevel), func(st *game.State) string { return st.UpgradeHeatsink() }),
		makeUpgrade("6", "Fuel Tank", fmt.Sprintf("%d -> %d", s.Ship.MaxFuel, s.Ship.MaxFuel+25), "+25 max fuel & top-off", game.FuelTankUpgradeCost(s.Ship.MaxFuel), func(st *game.State) string { return st.UpgradeFuelTank() }),
	}
}

func affordableUpgradeCount(s *game.State) int {
	opts := stationOptions(s)
	count := 0
	for _, opt := range opts[2:] {
		if opt.ready {
			count++
		}
	}
	return count
}

func (m Model) viewStation(totalW, totalH int) string {
	s := m.state
	opts := stationOptions(s)

	modalW := totalW - 8
	if modalW < 76 {
		modalW = totalW - 2
	}
	if modalW > 100 {
		modalW = 100
	}

	header := fmt.Sprintf(
		"%s  │  Credits: %s  │  Fuel: %d/%d  │  Hull: %d/%d",
		brandStyle.Render("WELCOME TO ORBITAL STATION"),
		creditStyle.Render(fmt.Sprintf("%d cr", s.Ship.Credits)),
		s.Ship.Fuel, s.Ship.MaxFuel,
		s.Ship.Hull, s.Ship.MaxHull,
	)

	lines := []string{
		header,
		mutedStyle.Render("Docking bay pressurized. Drill cooled to 0%. Select a service or upgrade:"),
		"",
		mutedStyle.Render(fmt.Sprintf("  %-4s %-16s %-18s %-23s %s", "KEY", "SERVICE", "DETAILS", "EFFECT", "COST / PAYOUT")),
	}

	for i, opt := range opts {
		cursor := "  "
		if i == m.stationCursor {
			cursor = titleStyle.Render("> ")
		}

		rowLeft := fmt.Sprintf("[%s]  %-16s %-18s %-23s ", opt.key, opt.name, opt.detail, opt.effect)
		if i == m.stationCursor {
			rowLeft = lipgloss.NewStyle().Bold(true).Render(rowLeft)
		}
		lines = append(lines, cursor+rowLeft+opt.status)
		if i == 1 {
			lines = append(lines, mutedStyle.Render("  "+strings.Repeat("─", 74)))
		}
	}

	lines = append(lines, "")
	if len(s.Log) > 0 {
		lines = append(lines, titleStyle.Render("STATION COMMS: ")+styleLogEntry(s.Log[len(s.Log)-1]))
	}
	lines = append(lines, "", helpStyle.Render("[↑/↓ or j/k] Select   [Enter] Confirm   [1-6] Quick Select   [d / Esc] Undock"))

	modal := boxStyle.
		BorderForeground(colorPrimary).
		Width(modalW - 2).
		Padding(1, 2).
		Render(strings.Join(lines, "\n"))

	bg := m.viewBridge(totalW, totalH)
	return overlayCenter(bg, modal, totalW, totalH)
}

func overlayCenter(bg, fg string, totalW, totalH int) string {
	bgLines := strings.Split(bg, "\n")
	for len(bgLines) < totalH {
		bgLines = append(bgLines, "")
	}

	fgLines := strings.Split(fg, "\n")
	fgH := len(fgLines)
	fgW := lipgloss.Width(fg)

	startY := (totalH - fgH) / 2
	if startY < 0 {
		startY = 0
	}
	startX := (totalW - fgW) / 2
	if startX < 0 {
		startX = 0
	}

	dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("239"))
	out := make([]string, len(bgLines))
	for y, bgLine := range bgLines {
		plain := ansi.Strip(bgLine)
		if w := ansi.StringWidth(plain); w < totalW {
			plain += strings.Repeat(" ", totalW-w)
		}

		if y >= startY && y < startY+fgH {
			left := dimStyle.Render(ansi.Cut(plain, 0, startX))
			right := dimStyle.Render(ansi.Cut(plain, startX+fgW, totalW))
			out[y] = left + fgLines[y-startY] + right
		} else {
			out[y] = dimStyle.Render(plain)
		}
	}
	return strings.Join(out, "\n")
}
