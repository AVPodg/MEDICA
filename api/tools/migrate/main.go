package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/AVPodg/MEDICA/api/tools/migrate/internal/runner"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := runner.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
