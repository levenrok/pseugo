package diag

import (
	"bytes"
	"fmt"
	"testing"
)

func TestFprint(t *testing.T) {
	diag := Diagnostic{
		Error:    ErrNoExist,
		Filename: "test.pseudo",
	}

	var buffer bytes.Buffer
	Fprint(&buffer, diag)

	got := buffer.String()
	want := fmt.Sprintf("error: %s\n  --> %s\n", diag.Error.Error(), diag.Filename)
	if got != want {
		t.Errorf("\nGOT: %q\nWANT: %q", got, want)
	}

	buffer.Reset()

	diag = Diagnostic{
		Error: ErrNoFileInput,
	}

	Fprint(&buffer, diag)

	got = buffer.String()
	want = fmt.Sprintf("error: %s\n", diag.Error.Error())
	if got != want {
		t.Errorf("\nGOT: %q\nWANT: %q", got, want)
	}
}
