package main

import (
	"fmt"
	"os"

	"astr-0/internal/game"
	"astr-0/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	state := game.NewState(nil)
	p := tea.NewProgram(ui.NewModel(state), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running ASTR-0: %v\n", err)
		os.Exit(1)
	}
}
