package main

import (
	"fmt"
	"log"
	"os"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/app"
)

func main() {
	// distroless のイメージには curl などがないので、docker のヘルスチェックはこのバイナリ自身で行う
	//   /external-api -healthcheck
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		if err := app.HealthCheck(os.Getenv); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if err := run(); err != nil {
		log.Fatalf("Failed to run app %v", err)
	}
}

func run() error {
	a, err := app.New(os.Getenv)
	if err != nil {
		return err
	}
	return a.Run()
}
