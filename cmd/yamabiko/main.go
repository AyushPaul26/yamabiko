// Yamabiko connects to MCP servers, and shows every word that goes both ways.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Joaopedroaquino/yamabiko/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Run(ctx, os.Args[1:], cli.Streams{In: os.Stdin, Out: os.Stdout, Err: os.Stderr})
	stop()
	os.Exit(code)
}
