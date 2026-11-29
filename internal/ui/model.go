package ui

import (
	"fmt"
	"strings"
	"time"

	"astr-0/internal/game"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const coolTickInterval = 500 * time.Millisecond

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(coolTickInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Model wraps the game state and terminal dimensions for Bubble Tea.
type Model struct {
	state         *game.State
	savePath      string
	showCodex     bool
	showStation   bool
	stationCursor int
	width         int
	height        int
}

// NewModel creates a Bubble Tea model backed by the given game state.
func NewModel(state *game.State) Model {
	return Model{
		state:  state,
		width:  100,
		height: 30,
	}
}

// SetSavePath configures a JSON path for automatic saving on dock and upgrade actions.
func (m *Model) SetSavePath(path string) {
	m.savePath = path
}

func (m Model) autoSave() {
	if m.savePath != "" {
		_ = m.state.Save(m.savePath)
	}
}

func (m Model) Init() tea.Cmd {
	return tickCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		m.state.TickCool()
		return m, tickCmd()
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "?":
			m.showStation = false
			m.showCodex = !m.showCodex
			return m, nil
		case "d":
			if !m.showCodex {
				m.showStation = !m.showStation
				if m.showStation {
					m.state.ArriveAtStation()
				}
				m.autoSave()
				return m, nil
			}
		case "esc":
			if m.showCodex || m.showStation {
				m.showCodex = false
				m.showStation = false
				m.autoSave()
				return m, nil
			}
		}
		if m.showCodex {
			return m, nil
		}
		if m.showStation {
			return m.updateStation(msg.String())
		}
		switch msg.String() {
		case " ", "m":
			m.state.Mine()
		case "s":
			m.state.Scan()
		}
	}
	return m, nil
}

func (m Model) updateStation(key string) (tea.Model, tea.Cmd) {
	opts := stationOptions(m.state)
	switch key {
	case "up", "k":
		if m.stationCursor > 0 {
			m.stationCursor--
		}
	case "down", "j":
		if m.stationCursor < len(opts)-1 {
			m.stationCursor++
		}
	case "enter", " ":
		opts[m.stationCursor].action(m.state)
		m.autoSave()
	case "1", "2", "3", "4", "5", "6":
		idx := int(key[0] - '1')
		if idx >= 0 && idx < len(opts) {
			m.stationCursor = idx
			opts[idx].action(m.state)
			m.autoSave()
		}
	}
	return m, nil
}

func (m Model) View() string {
	// Fill the entire terminal width and height.
	totalW := m.width
	if totalW < 60 {
		totalW = 60
	}
	totalH := m.height
	if totalH < 20 {
		totalH = 20
	}

	if m.showCodex {
		return m.viewCodex(totalW, totalH)
	}
	if m.showStation {
		return m.viewStation(totalW, totalH)
	}

	return m.viewBridge(totalW, totalH)
}

func (m Model) viewBridge(totalW, totalH int) string {
	s := m.state

	// Vertical budget:
	//   HUD box:   3 lines (1 content + 2 border)
	//   Help bar:  1 line
	//   Remaining: split between middle row (~55%) and log panel (~45%)
	remainingH := totalH - 4
	midOuterH := (remainingH * 55) / 100
	if midOuterH < 18 {
		midOuterH = 18
	}
	logOuterH := remainingH - midOuterH
	if logOuterH < 6 {
		logOuterH = 6
	}

	// Horizontal budget for the 2 middle panels + 1 space gap between them.
	leftOuterW := (totalW - 1) / 2
	rightOuterW := totalW - 1 - leftOuterW

	// 1. Top HUD bar (left-aligned stats, right-aligned status badge)
	statusBadge := creditStyle.Render("ONLINE")
	switch {
	case s.Ship.Hull <= 0:
		statusBadge = warnStyle.Render("HULL CRITICAL")
	case s.Ship.Overheated:
		statusBadge = warnStyle.Render("OVERHEAT!")
	case s.Ship.Fuel < game.ScanFuelCost:
		statusBadge = warnStyle.Render("OUT OF FUEL")
	case s.Ship.CargoFree() == 0:
		statusBadge = warnStyle.Render("CARGO FULL")
	case s.Target.RemainingMass == 0:
		statusBadge = titleStyle.Render("ROCK DEPLETED")
	case s.Ship.Fuel <= 20:
		statusBadge = titleStyle.Render("LOW FUEL")
	}

	hudLeft := fmt.Sprintf(
		"%s  │  %s  │  Credits: %s  │  Fuel: %d/%d  │  Hull: %d/%d  │  Heat: %d%%  │  Cargo: %d/%dt  │  Drill: Lv.%d",
		brandStyle.Render("ASTR-0 // RIG OS v0.2"),
		s.SectorName,
		creditStyle.Render(fmt.Sprintf("%d cr", s.Ship.Credits)),
		s.Ship.Fuel,
		s.Ship.MaxFuel,
		s.Ship.Hull,
		s.Ship.MaxHull,
		s.Ship.Heat,
		s.Ship.CargoUsed(),
		s.Ship.CargoCapacity,
		s.Ship.DrillLevel,
	)

	hudInnerW := totalW - 4 // minus 2 border + 2 horizontal padding
	gap := hudInnerW - lipgloss.Width(hudLeft) - lipgloss.Width(statusBadge)
	if gap < 2 {
		gap = 2
	}
	hudContent := hudLeft + strings.Repeat(" ", gap) + statusBadge
	hud := boxStyle.Width(totalW - 2).Render(hudContent)

	// 2. Left Panel: Target Asteroid + ASCII Scanner
	target := s.Target
	barW := 24
	if leftOuterW < 50 {
		barW = 16
	}
	massBar := renderColorBar(target.RemainingMass, target.MaxMass, barW, colorPrimary)

	rockStatus := creditStyle.Render("INTACT")
	if target.RemainingMass == 0 {
		rockStatus = warnStyle.Render("DEPLETED")
	} else if target.RemainingMass <= target.MaxMass/2 {
		rockStatus = titleStyle.Render("FRACTURED")
	}

	art := asteroidASCII(target.Class, target.RemainingMass == 0)
	targetContent := strings.Join([]string{
		titleStyle.Render("TARGET SCANNER") + "  " + rockStatus,
		"",
		rockArtStyle.Render(art),
		"",
		fmt.Sprintf("ID:          %s", target.Name),
		fmt.Sprintf("Size:        %s", target.SizeTier),
		fmt.Sprintf("Class:       %s", target.Class),
		fmt.Sprintf("Mass:        %s %d/%dt", massBar, target.RemainingMass, target.MaxMass),
		fmt.Sprintf("Composition: %.0f%% Iron / %s", (1-target.TitaniumChance)*100, rareStyle.Render(fmt.Sprintf("%.0f%% Titanium", target.TitaniumChance*100))),
	}, "\n")
	targetPanel := boxStyle.Width(leftOuterW - 2).Height(midOuterH - 2).Render(targetContent)

	// 3. Right Panel: Cargo Bay, Telemetry & Upgrades
	iron := s.Ship.Cargo[game.OreIron]
	titanium := s.Ship.Cargo[game.OreTitanium]
	cargoBar := renderColorBar(s.Ship.CargoUsed(), s.Ship.CargoCapacity, barW, colorAccent)
	fuelColor := colorSuccess
	if s.Ship.Fuel <= 20 {
		fuelColor = colorWarning
	}
	fuelBar := renderColorBar(s.Ship.Fuel, s.Ship.MaxFuel, barW, fuelColor)

	heatColor := colorPrimary
	if s.Ship.Overheated || s.Ship.Heat >= 75 {
		heatColor = colorWarning
	} else if s.Ship.Heat >= 45 {
		heatColor = colorAccent
	}
	heatBar := renderColorBar(s.Ship.Heat, s.Ship.MaxHeat, barW, heatColor)
	heatLabel := fmt.Sprintf("%d%%", s.Ship.Heat)
	if s.Ship.Overheated {
		heatLabel = warnStyle.Render(fmt.Sprintf("LOCKED (%d%%)", s.Ship.Heat))
	}

	hullColor := colorSuccess
	if s.Ship.Hull <= 30 {
		hullColor = colorWarning
	} else if s.Ship.Hull <= 60 {
		hullColor = colorAccent
	}
	hullBar := renderColorBar(s.Ship.Hull, s.Ship.MaxHull, barW, hullColor)

	readyUpgrades := affordableUpgradeCount(s)
	stationSummary := mutedStyle.Render("[d] Dock at Station")
	if readyUpgrades > 0 {
		stationSummary = creditStyle.Render(fmt.Sprintf("[d] Dock at Station (%d upgrades READY)", readyUpgrades))
	} else if s.Ship.CargoUsed() > 0 {
		stationSummary = titleStyle.Render(fmt.Sprintf("[d] Dock at Station (+%d cr cargo)", s.Ship.CargoValue()))
	}

	cargoContent := strings.Join([]string{
		titleStyle.Render("CARGO BAY") + "  " + mutedStyle.Render(fmt.Sprintf("(Est. Value: %d cr)", s.Ship.CargoValue())),
		fmt.Sprintf("Hold: %s %d/%dt", cargoBar, s.Ship.CargoUsed(), s.Ship.CargoCapacity),
		fmt.Sprintf("  • Iron     (%2d cr/t): %3dt", game.Ores[game.OreIron].BaseValue, iron),
		fmt.Sprintf("  • Titanium (%2d cr/t): %3dt", game.Ores[game.OreTitanium].BaseValue, titanium),
		"",
		titleStyle.Render("RIG TELEMETRY"),
		fmt.Sprintf("Fuel: %s %d/%d (-%d/scan)", fuelBar, s.Ship.Fuel, s.Ship.MaxFuel, game.ScanFuelCost),
		fmt.Sprintf("Heat: %s %s (-%d%%/tick)", heatBar, heatLabel, s.Ship.CoolingRate()),
		fmt.Sprintf("Hull: %s %d/%d", hullBar, s.Ship.Hull, s.Ship.MaxHull),
		fmt.Sprintf("  • Extracted: %dt  |  Cleared: %d", s.TotalMined, s.AsteroidsCleared),
		"",
		titleStyle.Render("ORBITAL STATION"),
		"  " + stationSummary,
	}, "\n")
	cargoPanel := boxStyle.Width(rightOuterW - 2).Height(midOuterH - 2).Render(cargoContent)

	midRow := lipgloss.JoinHorizontal(lipgloss.Top, targetPanel, " ", cargoPanel)

	// 4. Bottom Panel: Comms & Log (shows as many recent lines as fit in logOuterH)
	maxVisibleLogs := logOuterH - 3 // minus 2 border + 1 title line
	if maxVisibleLogs < 1 {
		maxVisibleLogs = 1
	}
	startIdx := 0
	if len(s.Log) > maxVisibleLogs {
		startIdx = len(s.Log) - maxVisibleLogs
	}

	logLines := []string{titleStyle.Render("COMMS & TELEMETRY LOG")}
	for _, entry := range s.Log[startIdx:] {
		logLines = append(logLines, styleLogEntry(entry))
	}
	logPanel := boxStyle.Width(totalW - 2).Height(logOuterH - 2).Render(strings.Join(logLines, "\n"))

	// 5. Footer Controls
	help := helpStyle.Render("[Space] Mine   [s] Scan   [d] Dock at Station   [?] Guide   [q] Quit")

	return lipgloss.JoinVertical(lipgloss.Left, hud, midRow, logPanel, help)
}

func renderColorBar(current, max, width int, fillColor lipgloss.Color) string {
	if max <= 0 {
		return "[" + mutedStyle.Render(strings.Repeat("░", width)) + "]"
	}
	filled := (current * width) / max
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	fillPart := lipgloss.NewStyle().Foreground(fillColor).Render(strings.Repeat("█", filled))
	emptyPart := mutedStyle.Render(strings.Repeat("░", width-filled))
	return "[" + fillPart + emptyPart + "]"
}

func styleLogEntry(entry string) string {
	switch {
	case strings.Contains(entry, "Titanium"):
		return rareStyle.Render("> " + entry)
	case strings.Contains(entry, "Sold"), strings.Contains(entry, "Upgraded"), strings.Contains(entry, "Expanded"):
		return creditStyle.Render("> " + entry)
	case strings.Contains(entry, "full"), strings.Contains(entry, "depleted"), strings.Contains(entry, "Need"), strings.Contains(entry, "Out of fuel"), strings.Contains(entry, "Emergency"), strings.Contains(entry, "Insufficient"), strings.Contains(entry, "OVERHEAT"), strings.Contains(entry, "overheated"), strings.Contains(entry, "critical"):
		return warnStyle.Render("> " + entry)
	default:
		return "> " + entry
	}
}

func asteroidASCII(class string, depleted bool) string {
	if depleted {
		return strings.Join([]string{
			"       .   *    .    ",
			"    .    .   .    .  ",
			"      [ NO MASS ]    ",
			"    .   *     .  *   ",
		}, "\n")
	}

	switch {
	case strings.HasPrefix(class, "M-Type"):
		return strings.Join([]string{
			"       _.-'''''-._   ",
			"     .'  ##   ##  '. ",
			"    /   ###   ###   \\",
			"    \\   '##' '##'   /",
			"     '._         _.' ",
		}, "\n")
	case strings.HasPrefix(class, "S-Type"):
		return strings.Join([]string{
			"        .---.__      ",
			"      .'  o  . '.    ",
			"     /  .   o    \\   ",
			"     \\   o    .  /   ",
			"      '._  .___.'    ",
		}, "\n")
	default: // C-Type
		return strings.Join([]string{
			"       .---.         ",
			"     .' : : '.       ",
			"    /  :   :  \\      ",
			"    \\   : :   /      ",
			"     '._..._.'       ",
		}, "\n")
	}
}
