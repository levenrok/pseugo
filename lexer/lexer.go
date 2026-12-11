package lexer

import (
	"path/filepath"

	"github.com/levenrok/pseugo/diag"
)

func Verify(fileName string) bool {
	if fileName == "" {
		diag.Print(diag.Diagnostic{
			Error: diag.ErrNoFileInput,
		})
		return false
	} else if filepath.Ext(fileName) != ".pseudo" {
		diag.Print(diag.Diagnostic{
			Error:    diag.ErrWrongFileFormat,
			Filename: fileName,
		})
		return false
	}

	return true
}
