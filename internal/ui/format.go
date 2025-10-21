package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

var (
	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("9")).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10")).
			Bold(true)
)

// FormatError formats an error message with simple styling
func FormatError(err error) string {
	if err == nil {
		return ""
	}

	return fmt.Sprintf("\n%s %s\n", errorStyle.Render("Error:"), err.Error())
}

// FormatSuccess formats a success message with styling
func FormatSuccess(message string) string {
	return successStyle.Render("✓ " + message)
}
