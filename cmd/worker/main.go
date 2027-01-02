// Command worker runs the single-worker offline fixture crawl.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/cpratham16/khooj/internal/crawl"
	"github.com/cpratham16/khooj/internal/local"
	"github.com/cpratham16/khooj/migrations"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func options(args []string) (crawl.Config, error) {
	var cfg crawl.Config
	usage := errors.New("usage: worker fixture [-preset demo|edge] [-seed 42] [-roots fruit,wildlife,go,java] [-max-pages 100] [-max-depth 3]")
	if len(args) == 0 || args[0] != "fixture" {
		return cfg, usage
	}
	flags := flag.NewFlagSet("fixture", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&cfg.Preset, "preset", "demo", "fixture preset")
	flags.Uint64Var(&cfg.Seed, "seed", 42, "generator seed")
	roots := flags.String("roots", "fruit,wildlife,go,java", "ordered fixture root names")
	flags.IntVar(&cfg.MaxPages, "max-pages", 100, "distinct admissions")
	flags.IntVar(&cfg.MaxDepth, "max-depth", 3, "maximum link depth")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 {
		return cfg, usage
	}
	cfg.Roots = strings.Split(*roots, ",")
	return cfg, crawl.Validate(cfg)
}

func run(ctx context.Context, args []string, out io.Writer) error {
	cfg, err := options(args)
	if err != nil {
		return err
	}
	password, err := local.Read("secrets", "database_password")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	db, err := migrations.Connect(ctx, "khooj", password)
	if err != nil {
		return err
	}
	defer db.Close(ctx)
	if err := os.MkdirAll("data/fixtures", 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot("data/fixtures")
	if err != nil {
		return err
	}
	defer root.Close()
	result, err := crawl.Run(ctx, cfg, db, root)
	if err != nil {
		return fmt.Errorf("fixture crawl failed: %w", err)
	}
	return json.NewEncoder(out).Encode(result)
}
