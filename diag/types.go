package diag

import "errors"

var (
	ErrNoExist         = errors.New("no such file or directory")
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
