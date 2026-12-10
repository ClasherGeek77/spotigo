package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/ClasherGeek77/spotigo/internal/config"
	"github.com/ClasherGeek77/spotigo/internal/useragent"
)

// readFile returns a file's content as text.
func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// upgradeUserAgent sets the spoofed Chrome version, from -version or from Google's newest stable.
func upgradeUserAgent(env *environment, arguments []string) error {
	flags := flag.NewFlagSet("upgrade-ua", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	version := flags.String("version", "", "full Chrome version to present, default newest stable")
	err := flags.Parse(arguments)
	if err != nil {
		return err
	}
	chosen := *version
	if chosen == "" {
		chosen, err = useragent.LatestStable()
		if err != nil {
			return err
		}
	}
	before := env.cfg.SpoofChromeMajor
	err = useragent.Apply(&env.cfg, chosen, time.Now())
	if err != nil {
		return err
	}
	err = config.Save(env.cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(env.out, "spoofed Chrome major %d -> %d (restart spotigo to apply)\n", before, env.cfg.SpoofChromeMajor)
	return nil
}
