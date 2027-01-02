package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestManifestCommand(t *testing.T) {
	for _, preset := range []string{"edge", "demo"} {
		var previous []byte
		for range 2 {
			var out, diagnostics bytes.Buffer
			if err := run([]string{"manifest", "-preset", preset}, &out, &diagnostics); err != nil {
				t.Fatal(err)
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(out.Bytes()))
			if !json.Valid(out.Bytes()) || !strings.Contains(diagnostics.String(), "sha256="+digest) {
				t.Fatal("inconsistent manifest output")
			}
			if previous != nil && !bytes.Equal(previous, out.Bytes()) {
				t.Fatal("unstable manifest")
			}
			previous = out.Bytes()
		}
	}
}

func TestInvalidArguments(t *testing.T) {
	for _, args := range [][]string{nil, {"serve", "-preset", "live"}, {"verify", "-seed", "-1"}, {"serve", "-addr", "0.0.0.0"}, {"verify", "http://example.invalid/"}, {"manifest", "-url", "http://example.invalid/"}, {"unknown"}} {
		if run(args, io.Discard, io.Discard) == nil {
			t.Errorf("accepted %v", args)
		}
	}
}
