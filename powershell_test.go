package main

import (
	"encoding/base64"
	"strings"
	"testing"
)

// A path the client names must reach PowerShell as data, never as script.
func TestPsStringKeepsTextOutOfTheScript(t *testing.T) {
	for _, path := range []string{
		`C:\Users\me\note.txt`,
		`C:\$(Start-Process calc)\x.txt`,
		"C:\\a\"; Remove-Item b; \"`n.txt",
		`C:\it's\\u2019.txt`,
	} {
		expr := psString(path)
		const open, end = "([Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('", "')))"
		if !strings.HasPrefix(expr, open) || !strings.HasSuffix(expr, end) {
			t.Fatalf("unexpected expression for %q: %s", path, expr)
		}
		got, err := base64.StdEncoding.DecodeString(expr[len(open) : len(expr)-len(end)])
		if err != nil || string(got) != path {
			t.Errorf("%q came back as %q (%v)", path, got, err)
		}
	}
}
