package config

import (
	"flag"
	"os"
)

type Config struct {
	Addr    string
	DataDir string
	Token   string
}

func Parse(args []string) (*Config, error) {
	cfg := &Config{}
	fs := flag.NewFlagSet("my-page", flag.ContinueOnError)
	fs.StringVar(&cfg.Addr, "addr", "127.0.0.1:8080", "listen address")
	fs.StringVar(&cfg.DataDir, "datadir", "data", "directory for bookmarks.json")
	fs.StringVar(&cfg.Token, "token", "", "edit token; empty allows anyone to edit (MY_PAGE_TOKEN env takes precedence)")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if token, ok := os.LookupEnv("MY_PAGE_TOKEN"); ok {
		cfg.Token = token
	}
	return cfg, nil
}
