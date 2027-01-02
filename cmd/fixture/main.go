// Command fixture serves and verifies isolated synthetic websites.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/cpratham16/khooj/internal/fixture"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out, diagnostics io.Writer) error {
	usage := errors.New("usage: fixture manifest|serve|verify [-preset demo|edge] [-seed 42]")
	if len(args) == 0 {
		return usage
	}
	flags := flag.NewFlagSet("fixture", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	preset := flags.String("preset", "demo", "demo or edge")
	seed := flags.Uint64("seed", 42, "deterministic seed")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return usage
	}
	corpus, err := fixture.Generate(*preset, *seed)
	if err != nil {
		return err
	}
	summary := fmt.Sprintf("version=%s preset=%s seed=%d sha256=%s", fixture.Version, *preset, *seed, corpus.Digest())
	switch args[0] {
	case "manifest":
		fmt.Fprintln(diagnostics, summary)
		_, err = out.Write(corpus.JSON())
		return err
	case "serve":
		s := &http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", fixture.Port), Handler: corpus, MaxHeaderBytes: 16 << 10, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 10 * time.Second}
		fmt.Fprintln(diagnostics, "Serving", s.Addr, summary)
		return s.ListenAndServe()
	case "verify":
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if err := corpus.Verify(ctx); err != nil {
			return err
		}
		fmt.Fprintln(out, "Verified GET and HEAD", summary)
		return nil
	default:
		return usage
	}
}
