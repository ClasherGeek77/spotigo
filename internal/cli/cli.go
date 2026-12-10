// Package cli maps command-line words to actions. The command table is the single source of truth for both the
// dispatch and the usage text.
package cli

import (
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/ClasherGeek77/spotigo/internal/config"
	"github.com/ClasherGeek77/spotigo/internal/player"
	"github.com/ClasherGeek77/spotigo/internal/useragent"
	"github.com/ClasherGeek77/spotigo/internal/version"
)

// Exit codes returned by Execute.
const (
	ExitOK    = 0
	ExitError = 1
	ExitUsage = 2
)

const (
	defaultCheckWait = 15 * time.Second
	defaultShotFile  = "spotigo-shot.png"
)

// environment is what every command gets: the loaded config and where to print.
type environment struct {
	cfg config.Config
	out io.Writer
}

// command is one subcommand. A command with needsConfig false runs before any file is read or written.
type command struct {
	name        string
	arguments   string
	summary     string
	needsConfig bool
	freshUA     bool
	run         func(env *environment, arguments []string) error
}

func commands() []command {
	return []command{
		{name: "run", summary: "start the player (the default)", needsConfig: true, freshUA: true, run: runPlayer},
		{name: "config", summary: "print the config file path and contents", needsConfig: true, run: printConfig},
		{
			name: "check", arguments: "[seconds]", needsConfig: true, freshUA: true, run: runCheck,
			summary: "start, show what the page sees, then exit",
		},
		{
			name: "shot", arguments: "[file.png]", needsConfig: true, run: runShot,
			summary: "screenshot the running player window",
		},
		{name: "ua", summary: "print the user agent that will be presented", needsConfig: true, run: printUserAgent},
		{
			name: "upgrade-ua", arguments: "[-version 160.0.8195.19]", needsConfig: true, run: upgradeUserAgent,
			summary: "set the spoofed Chrome version (default: newest stable from Google)",
		},
		{name: "version", summary: "print the spotigo version", run: printVersion},
		{name: "help", summary: "show this help", run: printHelp},
	}
}

// Execute runs the command named by args (without the program name) and returns the process exit code.
func Execute(args []string, out io.Writer, errOut io.Writer) int {
	name := "run"
	if len(args) > 0 {
		name = args[0]
	}
	chosen, found := findCommand(name)
	if !found {
		fmt.Fprintf(errOut, "spotigo: unknown command %q\n\n%s", name, Usage())
		return ExitUsage
	}
	env := &environment{out: out}
	if chosen.needsConfig {
		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintf(errOut, "spotigo: config: %v\n", err)
			return ExitError
		}
		env.cfg = cfg
	}
	if chosen.freshUA {
		env.cfg = withFreshUserAgent(env.cfg)
	}
	err := chosen.run(env, commandArguments(args))
	if err != nil {
		log.Printf("%s: %v", chosen.name, err)
		fmt.Fprintf(errOut, "spotigo: %s: %v\n", chosen.name, err)
		return ExitError
	}
	return ExitOK
}

// commandArguments returns what follows the command word.
func commandArguments(args []string) []string {
	if len(args) < 2 {
		return nil
	}
	return args[1:]
}

func findCommand(name string) (command, bool) {
	for _, candidate := range commands() {
		if candidate.name == name {
			return candidate, true
		}
	}
	return command{}, false
}

// Usage returns the help text built from the command table.
func Usage() string {
	var builder strings.Builder
	builder.WriteString("spotigo - Spotify web player as a single standalone Chrome window\n\nusage:\n")
	for _, entry := range commands() {
		left := strings.TrimSpace("spotigo " + entry.name + " " + entry.arguments)
		fmt.Fprintf(&builder, "  %-44s %s\n", left, entry.summary)
	}
	return builder.String()
}

func runPlayer(env *environment, _ []string) error {
	return player.Run(env.cfg)
}

func runCheck(env *environment, arguments []string) error {
	return player.Check(env.cfg, checkWait(arguments), env.out)
}

func runShot(env *environment, arguments []string) error {
	path := defaultShotFile
	if len(arguments) > 0 {
		path = arguments[0]
	}
	return player.Shot(env.cfg, path, env.out)
}

func printConfig(env *environment, _ []string) error {
	path, err := config.Path()
	if err != nil {
		return err
	}
	fmt.Fprintln(env.out, path)
	data, err := readFile(path)
	if err != nil {
		return err
	}
	fmt.Fprint(env.out, data)
	return nil
}

func printUserAgent(env *environment, _ []string) error {
	fmt.Fprintln(env.out, useragent.Build(env.cfg.SpoofChromeMajor))
	return nil
}

func printVersion(env *environment, _ []string) error {
	fmt.Fprintln(env.out, version.String())
	return nil
}

func printHelp(env *environment, _ []string) error {
	fmt.Fprint(env.out, Usage())
	return nil
}

// checkWait reads an optional number of seconds to keep the player open before reporting.
func checkWait(arguments []string) time.Duration {
	if len(arguments) == 0 {
		return defaultCheckWait
	}
	seconds, err := strconv.Atoi(arguments[0])
	if err != nil {
		return defaultCheckWait
	}
	return time.Duration(seconds) * time.Second
}

// withFreshUserAgent applies the automatic version refresh and saves it; a network failure is only logged.
func withFreshUserAgent(cfg config.Config) config.Config {
	before := cfg.SpoofChromeMajor
	changed, err := useragent.Refresh(&cfg, time.Now(), useragent.LatestStable)
	if err != nil {
		log.Printf("could not refresh the Chrome version, keeping %d: %v", before, err)
		return cfg
	}
	if !changed {
		return cfg
	}
	err = config.Save(cfg)
	if err != nil {
		log.Printf("could not save the refreshed version: %v", err)
	}
	if cfg.SpoofChromeMajor != before {
		log.Printf("presenting Chrome %d now (was %d)", cfg.SpoofChromeMajor, before)
	}
	return cfg
}
