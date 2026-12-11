package diag

import "errors"

var (
	ErrNoFileInput     = errors.New("no input file provided")
	ErrWrongFileFormat = errors.New("file format not recognized")
)

type Diagnostic struct {
	Error    error
	Filename string
	Hint     string
	Line     int
	Column   int
}
