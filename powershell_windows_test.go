package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The whole way through a real PowerShell: a $(...) in the output path is part
// of the file's name and does not run.
func TestOutputPathIsTakenLiterally(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if out, err := exec.Command("powershell", "-NoProfile", "-Command", "Set-Clipboard -Value 'hello'").CombinedOutput(); err != nil {
		t.Fatalf("could not fill the clipboard: %v: %s", err, out)
	}

	path := filepath.Join(dir, "note $(New-Item ran.txt) end.txt")
	result, err := NewClipboardServer().handleWindowsFileOutput(path)
	if err != nil || result.IsError {
		t.Fatalf("saving the clipboard failed: %v %+v", err, result)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Errorf("want only %q, found %v", filepath.Base(path), entries)
	}
}
