package diag

import (
	"io"
	"os"

	"charm.land/lipgloss/v2"
)

func Fprint(w io.Writer, diag Diagnostic) {
	renderHeader(w, diag)

	if diag.Filename == "" {
		return
	}

	style := lipgloss.NewStyle().TabWidth(2)
	style = style.Foreground(lipgloss.Blue).SetString("\t--> ")
	lipgloss.Fprint(w, style)

	style = style.UnsetForeground().SetString(diag.Filename)
	lipgloss.Fprintln(w, style)
}

func Print(diag Diagnostic) {
	Fprint(os.Stderr, diag)
}
