package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/cpratham16/khooj/internal/local"
	"github.com/cpratham16/khooj/migrations"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "up" {
		log.Fatal("usage: migrate up [-database khooj]")
	}
	flags := flag.NewFlagSet("up", flag.ExitOnError)
	db := flags.String("database", "khooj", "Khooj database or disposable test database")
	flags.Parse(os.Args[2:])
	if flags.NArg() != 0 {
		log.Fatal("unexpected argument")
	}
	n, err := run(*db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("applied=%d\n", n)
}

func run(db string) (int, error) {
	password, err := local.Read("secrets", "database_password")
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := migrations.Connect(ctx, db, password)
	if err != nil {
		return 0, err
	}
	defer conn.Close(ctx)
	return migrations.Up(ctx, conn)
}
