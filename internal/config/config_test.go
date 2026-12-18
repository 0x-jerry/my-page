package config

import "testing"

func TestParseDefaults(t *testing.T) {
	t.Setenv("MY_PAGE_TOKEN", "")
	cfg, err := Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:8080" || cfg.File != "data/bookmarks.json" || cfg.Token != "" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestParseFlagsAndEnvToken(t *testing.T) {
	t.Setenv("MY_PAGE_TOKEN", "from-env")
	cfg, err := Parse([]string{"-addr", ":9000", "-file", "/tmp/b.json", "-token", "from-flag"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":9000" || cfg.File != "/tmp/b.json" || cfg.Token != "from-env" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestParseFlagTokenWhenEnvEmpty(t *testing.T) {
	t.Setenv("MY_PAGE_TOKEN", "")
	cfg, err := Parse([]string{"-token", "from-flag"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "from-flag" {
		t.Fatalf("token = %q", cfg.Token)
	}
}
