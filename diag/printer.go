package diag

import (
	"io"
	"os"
)

func Fprint(w io.Writer, diag Diagnostic) {
	renderHeader(w, diag)
}

func Print(diag Diagnostic) {
	Fprint(os.Stderr, diag)
}
