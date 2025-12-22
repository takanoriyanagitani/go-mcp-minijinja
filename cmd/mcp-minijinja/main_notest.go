//go:build !test

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
)

func main() {
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := run(ctx); err != nil {
		log.Fatalf("Application error: %v", err)
	}
}
