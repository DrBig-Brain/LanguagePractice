package greetings

import (
	"regexp"
	"testing"
)

func TestHelloName(t *testing.T) {
	name := "Gladsy"
	want := regexp.MustCompile(`\b` + name + `\b`)
	msg, err := Hello("Gladsy")
	if !want.MatchString(msg) || err != nil {
		t.Errorf(`Hello("Gladsy") = %q, %v, want mathc for %#q, nil`, msg, err, want)
	}
}

func TestHelloEmpty(t *testing.T) {
	msg, err := Hello("")
	if msg != "" || err == nil {
		t.Errorf(`Hello("") = %q, %v, want "", error`, msg, err)
	}
}
