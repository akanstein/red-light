package config

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type BackendConfig struct {
	URL    string `json:"url"`
	Weight int    `json:"weight"`
}

type Config struct {
	ListenAddr string          `json:"listen_addr"`
	Strategy   string          `json:"strategy"`
	Backends   []BackendConfig `json:"backends"`
}

// Default returns the built-in fallback configuration: a single local
// backend, round-robin balancing, on port 8000.
func Default() Config {
	return Config{
		ListenAddr: ":8000",
		Strategy:   "RoundRobin",
		Backends: []BackendConfig{
			{
				URL:    "http://localhost:8080",
				Weight: 1,
			},
		},
	}
}

// LoadJson reads a JSON config file and overlays it onto Default(), so any
// field omitted from the file keeps its default value.
func LoadJson(path string) (Config, error) {
	config := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, err
	}

	return config, nil
}

// ApplyEnvConfig overrides cfg from environment variables. A variable that
// is set replaces the corresponding field; unset variables leave it alone.
func ApplyEnvConfig(cfg *Config) error {
	if v := os.Getenv("LISTEN_ADDR"); v != "" {
		cfg.ListenAddr = v
	}
	if v := os.Getenv("STRATEGY"); v != "" {
		cfg.Strategy = v
	}
	if v := os.Getenv("BACKENDS"); v != "" {
		backends, err := ParsedBackends(v)
		if err != nil {
			return fmt.Errorf("BACKENDS: %w", err)
		}
		cfg.Backends = backends
	}
	return nil
}

// ParsedBackends parses a comma-separated backend list. Each entry is
// either "url" or "url|weight"; the weight is optional and defaults to
// 1. A pipe is used as the separator because URLs contain colons.
func ParsedBackends(s string) ([]BackendConfig, error) {
	var backends []BackendConfig
	for _, entry := range strings.Split(s, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		urlPart, weightPart, hasWeight := strings.Cut(entry, "|")
		urlPart = strings.TrimSpace(urlPart)
		if urlPart == "" {
			return nil, errors.New("backend: url required")
		}
		weight := 1
		if hasWeight {
			n, err := strconv.Atoi(strings.TrimSpace(weightPart))
			if err != nil {
				return nil, fmt.Errorf(
					"backend %q: invalid weight %q",
					entry, weightPart,
				)
			}
			weight = n
		}
		backends = append(backends, BackendConfig{
			URL:    urlPart,
			Weight: weight,
		})
	}
	if len(backends) == 0 {
		return nil, errors.New("no backends parsed")
	}
	return backends, nil
}

// ApplyFlags overrides cfg with the flags that were explicitly set on fs.
func ApplyFlags(cfg *Config, fs *flag.FlagSet) error {
	var err error
	fs.Visit(func(f *flag.Flag) {
		if err != nil {
			return
		}
		switch f.Name {
		case "addr":
			cfg.ListenAddr = f.Value.String()
		case "strategy":
			cfg.Strategy = f.Value.String()
		case "backends":
			backends, perr := ParsedBackends(f.Value.String())
			if perr != nil {
				err = fmt.Errorf("-%s: %w", f.Name, perr)
				return
			}
			cfg.Backends = backends
		}
	})
	return err
}

// Validate checks that cfg is usable: a listen address, at least one
// backend, and for each backend a parseable URL with a scheme and host,
// plus a weight of at least 1.
func (c Config) Validate() error {
	if c.ListenAddr == "" {
		return errors.New("listen address is required")
	}
	if len(c.Backends) == 0 {
		return errors.New("at least one backend is required")
	}
	for i, b := range c.Backends {
		if b.URL == "" {
			return fmt.Errorf("backend %d: url required", i)
		}
		u, err := url.Parse(b.URL)
		if err != nil {
			return fmt.Errorf(
				"backend %d: url parse failed: %w",
				i, err,
			)
		}
		if u.Scheme == "" || u.Host == "" {
			return fmt.Errorf(
				"backend %d: url missing scheme or host",
				i,
			)
		}
		if b.Weight <= 0 {
			return fmt.Errorf("backend %d: weight must be >= 1", i)
		}
	}

	return nil
}
