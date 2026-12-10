// Command spotigo runs the Spotify web player as a single standalone Chrome window.
package main

import (
	"os"

	"github.com/ClasherGeek77/spotigo/internal/cli"
	"github.com/ClasherGeek77/spotigo/internal/config"
	"github.com/ClasherGeek77/spotigo/internal/logging"
)

func main() {
	dir, err := config.Dir()
	if err == nil {
		logging.Setup(dir)
	}
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
