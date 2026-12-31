package main

import (
	"os"

	"github.com/whxwfx/hxgoai-scaffold/internal/app/migrates"
)

func main() {
	os.Exit(migrates.RunCLI())
}
