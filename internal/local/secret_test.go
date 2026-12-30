package local

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "secrets")
	if err := Setup(dir); err != nil {
		t.Fatal(err)
	}
	before, err := Read(dir, "control_token")
	if err != nil || len(before) != 64 {
		t.Fatal("missing token")
	}
	if err := Setup(dir); err != nil {
		t.Fatal(err)
	}
	after, err := Read(dir, "control_token")
	if err != nil || before != after {
		t.Fatal("setup rotated token")
	}
	db, err := Read(dir, "database_password")
	if err != nil || db == before {
		t.Fatal("shared or missing secret")
	}
	for _, invalid := range []string{"", "short", strings.Repeat("!", 64)} {
		if err := os.WriteFile(filepath.Join(dir, "control_token"), []byte(invalid), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(dir, "control_token"); err == nil {
			t.Fatal("accepted invalid token")
		}
		if err := Setup(dir); err == nil {
			t.Fatal("silently replaced invalid token")
		}
	}
}
