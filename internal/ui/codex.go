package ui

import (
	"fmt"
	"strings"

	"astr-0/internal/game"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) viewCodex(totalW, totalH int) string {
	// Top bar
	hudLeft := fmt.Sprintf(
		"%s  │  %s",
		brandStyle.Render("ASTR-0 // FIELD GUIDE & CODEX"),
		mutedStyle.Render("Live Reference Manual"),
	)
	badge := titleStyle.Render("READ-ONLY")
	hudInnerW := totalW - 4
	gap := hudInnerW - lipgloss.Width(hudLeft) - lipgloss.Width(badge)
	if gap < 2 {
		gap = 2
	}
	hud := boxStyle.Width(totalW - 2).Render(hudLeft + strings.Repeat(" ", gap) + badge)

	remainingH := totalH - 4
	topOuterH := (remainingH * 48) / 100
	if topOuterH < 10 {
		topOuterH = 10
	}
	botOuterH := remainingH - topOuterH
	if botOuterH < 10 {
		botOuterH = 10
	}

	leftOuterW := (totalW - 1) / 2
	rightOuterW := totalW - 1 - leftOuterW

	// Top-Left: Asteroid Classes
	classLines := []string{
		titleStyle.Render("ASTEROID CLASSES"),
		mutedStyle.Render(fmt.Sprintf("%-24s %-11s %s", "CLASS", "BASE MASS", "BASE TI%")),
	}
	for _, tmpl := range game.AsteroidTemplates {
		massRange := fmt.Sprintf("%d-%dt", tmpl.MinMass, tmpl.MaxMass)
		classLines = append(classLines, fmt.Sprintf("%-24s %-11s %.0f%%", tmpl.Class, massRange, tmpl.TitaniumChance*100))
	}
	classPanel := boxStyle.Width(leftOuterW - 2).Height(topOuterH - 2).Render(strings.Join(classLines, "\n"))

	// Top-Right: Size Tiers
	totalWeight := 0
	for _, tier := range game.AsteroidSizeTiers {
		totalWeight += tier.Weight
	}
	sizeLines := []string{
		titleStyle.Render("BODY SIZE TIERS"),
		mutedStyle.Render(fmt.Sprintf("%-16s %-8s %-10s %s", "TIER", "ODDS", "MASS MULT", "TI BONUS")),
	}
	for _, tier := range game.AsteroidSizeTiers {
		odds := float64(tier.Weight) / float64(totalWeight) * 100
		sizeLines = append(sizeLines, fmt.Sprintf("%-16s %4.0f%%    %-10s +%.0f%%",
			tier.Name,
			odds,
			fmt.Sprintf("%.1fx", tier.MassMult),
			tier.TitaniumBonus*100,
		))
	}
	sizePanel := boxStyle.Width(rightOuterW - 2).Height(topOuterH - 2).Render(strings.Join(sizeLines, "\n"))

	topRow := lipgloss.JoinHorizontal(lipgloss.Top, classPanel, " ", sizePanel)

	// Bottom-Left: Ore Valuation
	oreLines := []string{
		titleStyle.Render("ORE VALUATION"),
		mutedStyle.Render(fmt.Sprintf("%-12s %-11s %s", "ORE", "PRICE", "NOTES")),
		fmt.Sprintf("%-12s %-11s %s", string(game.OreIron), fmt.Sprintf("%d cr/t", game.Ores[game.OreIron].BaseValue), "Common structural ore"),
		fmt.Sprintf("%s %-11s %s", rareStyle.Render(fmt.Sprintf("%-12s", string(game.OreTitanium))), fmt.Sprintf("%d cr/t", game.Ores[game.OreTitanium].BaseValue), "High-value alloy ore"),
		"",
		titleStyle.Render("UPGRADE FORMULAS"),
		fmt.Sprintf("  • [u] Drill:    50 x level cr   (+1t/pulse)"),
		fmt.Sprintf("  • [c] Cargo:    60 x tier cr    (+5t capacity)"),
		fmt.Sprintf("  • [h] Heatsink: 75 x level cr   (+3%%/tick cool)"),
		fmt.Sprintf("  • [f] Tank:     80 x tier cr    (+25 max fuel)"),
	}
	orePanel := boxStyle.Width(leftOuterW - 2).Height(botOuterH - 2).Render(strings.Join(oreLines, "\n"))

	// Bottom-Right: Rig Systems & Rules
	rulesLines := []string{
		titleStyle.Render("RIG SYSTEMS & RULES"),
		fmt.Sprintf("  • Scan [s]:      -%d fuel, cools -%d%% heat", game.ScanFuelCost, game.ScanCoolAmount),
		fmt.Sprintf("  • Mine [Space]:  +%d%% heat per pulse", game.MineHeatCost),
		fmt.Sprintf("  • Cooling:       -%d%% heat / 500ms (+3%%/Heatsink Lv)", game.PassiveCoolPerTick),
		fmt.Sprintf("  • Overheat:      At 100%% heat -> locked until 0%%, -%d hull", game.OverheatHullDamage),
		fmt.Sprintf("  • Dock [d]:      -%d fuel, cools drill, opens station menu", game.DockFuelCost),
		fmt.Sprintf("  • Services:      Refuel & repair (%d cr/u)", game.FuelPricePerUnit),
		fmt.Sprintf("  • Emergency:     At <%d fuel or 0 hull -> tow/patch (max %d cr)", game.DockFuelCost, game.EmergencyTowFee),
		"  • Auto-Save:     Saves on dock, upgrade, and quit",
	}
	rulesPanel := boxStyle.Width(rightOuterW - 2).Height(botOuterH - 2).Render(strings.Join(rulesLines, "\n"))

	botRow := lipgloss.JoinHorizontal(lipgloss.Top, orePanel, " ", rulesPanel)

	help := helpStyle.Render("[?] / [Esc] Return to Bridge   [q] Save & Quit")

	return lipgloss.JoinVertical(lipgloss.Left, hud, topRow, botRow, help)
}
