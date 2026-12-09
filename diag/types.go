package diag

type Diagnostic struct {
	Error    error
	Filename string
	Hint     string
	Line     int
	Column   int
}
