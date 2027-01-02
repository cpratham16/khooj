package main

import (
	"strings"
	"testing"
)

func TestOptions(t *testing.T) {
	cfg, err := options([]string{"fixture"})
	if err != nil || cfg.Seed != 42 || cfg.Preset != "demo" || cfg.MaxPages != 100 || cfg.MaxDepth != 3 || len(cfg.Roots) != 4 {
		t.Fatal(cfg, err)
	}
	for _, args := range [][]string{nil, {"live"}, {"fixture", "https://public.invalid/"}, {"fixture", "-preset", "live"}, {"fixture", "-roots", "https://example.org/?secret"}, {"fixture", "-max-pages", "1"}, {"fixture", "-max-depth", "bad"}, {"fixture", "-seed", "-1"}, {"fixture", "-url", "secret"}} {
		if _, err := options(args); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatal("invalid input accepted or leaked", err)
		}
	}
}
