package storage

import (
	"bytes"
	"os"
	"testing"
)

func TestObjects(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	data := bytes.Repeat([]byte("hello"), 200)
	obj, err := Put(root, data)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := Put(root, data); err != nil || again != obj {
		t.Fatal("unsafe reuse", err)
	}
	if err := root.WriteFile(obj.Path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Put(root, data); err == nil {
		t.Fatal("accepted corrupt object")
	}
	if err := root.Remove(obj.Path); err != nil {
		t.Fatal(err)
	}
	if again, err := Put(root, data); err != nil || again != obj {
		t.Fatal("failed recovery", err)
	}
}
