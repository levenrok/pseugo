package lexer

import "testing"

func TestVerify(t *testing.T) {
	got := Verify("")
	want := false
	if got != want {
		t.Errorf("Verify(\"\") should fail verification but passed instead.")
	}

	got = Verify("test.go")
	want = false
	if got != want {
		t.Errorf("Verify(\"test.go\") should fail verification but passed instead.")
	}

	got = Verify("test.pseudo")
	want = true
	if got != want {
		t.Errorf("Verify(\"test.pseudo\") should pass verification but failed instead.")
	}
}
