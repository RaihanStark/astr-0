package main

import (
	"fmt"
	"os"

	"astr-0/internal/game"
	"astr-0/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	savePath, _ := game.DefaultSavePath()
	state, _ := game.LoadOrNewState(savePath, nil)

	model := ui.NewModel(state)
	model.SetSavePath(savePath)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running ASTR-0: %v\n", err)
		os.Exit(1)
	}

	if savePath != "" {
		if err := state.Save(savePath); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to save state: %v\n", err)
		}
	}
}
