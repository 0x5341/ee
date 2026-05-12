package main

import (
	"context"
	"fmt"
	"os"

	"github.com/0x5341/ee/internal/app"
)

func main() {
	if err := app.Run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ee:", err)
		os.Exit(1)
	}
}
