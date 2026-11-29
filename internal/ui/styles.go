package ui

import "github.com/charmbracelet/lipgloss"

var (
	colorPrimary = lipgloss.Color("39")  // Cyan-blue
	colorAccent  = lipgloss.Color("214") // Amber
	colorMuted   = lipgloss.Color("242") // Dim gray
	colorSuccess = lipgloss.Color("42")  // Green
	colorWarning = lipgloss.Color("203") // Coral red
	colorBorder  = lipgloss.Color("238") // Subtle slate
	colorRock    = lipgloss.Color("248") // Light stone gray

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(0, 1)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent)

	brandStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary)

	mutedStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	creditStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorSuccess)

	warnStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorWarning)

	rareStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary)

	rockArtStyle = lipgloss.NewStyle().
			Foreground(colorRock)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Padding(0, 1)
)
