package bootstrap

import (
	"errors"
	"fmt"
	"os"

	"github.com/jessevdk/go-flags"
	_ "github.com/joho/godotenv/autoload"
)

// ParseConfig parses T from flags and environment (with .env autoloaded).
func ParseConfig[T any]() (*T, error) {
	var config T
	if _, err := flags.NewParser(&config, flags.Default).Parse(); err != nil {
		return nil, err
	}
	return &config, nil
}

// MustParseConfig parses T or exits the process with a helpful message.
func MustParseConfig[T any]() *T {
	config, err := ParseConfig[T]()
	if err != nil {
		out, code := os.Stderr, 2
		var flagsErr *flags.Error
		if errors.As(err, &flagsErr) && errors.Is(flagsErr.Type, flags.ErrHelp) {
			out, code = os.Stdout, 0
		}
		_, _ = fmt.Fprintln(out, err)
		os.Exit(code)
	}
	return config
}
