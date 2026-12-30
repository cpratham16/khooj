package main

import (
	"fmt"
	"log"

	"github.com/cpratham16/khooj/internal/local"
)

func main() {
	if err := local.Setup("secrets"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Local credentials ready in secrets/")
}
