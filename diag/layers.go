package diag

import (
	"io"

	"charm.land/lipgloss/v2"
)

func renderHeader(w io.Writer, diag Diagnostic) {
	style := lipgloss.NewStyle().Bold(true)

	style = style.Foreground(lipgloss.Red).SetString("error: ")
	lipgloss.Fprint(w, style)

	style = style.UnsetForeground().SetString(diag.Error.Error())
	lipgloss.Fprintln(w, style)
}
