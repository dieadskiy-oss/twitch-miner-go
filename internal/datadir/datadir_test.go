package datadir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareCopiesLegacyWithoutOverwrite(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATA_DIR", "")
	if err := os.Mkdir("cookies", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("cookies/alice.json", []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Prepare(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(Root(), "cookies", "alice.json")
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "original" {
		t.Fatal("cookie not copied", err)
	}
	if err := os.WriteFile(path, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Prepare(); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	source, _ := os.ReadFile("cookies/alice.json")
	if string(data) != "new" || string(source) != "original" {
		t.Fatal("migration overwrote a file")
	}
}
