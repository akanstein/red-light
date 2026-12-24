package config

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repeatableFlag mirrors the backendList flag.Value registered by main().
type repeatableFlag []string

func (f *repeatableFlag) String() string { return strings.Join(*f, ",") }

func (f *repeatableFlag) Set(v string) error {
	*f = append(*f, v)
	return nil
}

func TestDefaultIsValid(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Default().Validate() = %v, want nil", err)
	}
}

func TestLoadJson(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	data := []byte(`{
		"listen_addr": ":9000",
		"strategy": "least-connection",
		"backends": [
			{"url": "http://localhost:8081", "weight": 1},
			{"url": "http://localhost:8082", "weight": 2}
		]
	}`)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := LoadJson(path)
	if err != nil {
		t.Fatalf("LoadJson: %v", err)
	}

	if cfg.ListenAddr != ":9000" {
		t.Errorf("ListenAddr = %q, want %q", cfg.ListenAddr, ":9000")
	}
	if cfg.Strategy != "least-connection" {
		t.Errorf("Strategy = %q, want %q", cfg.Strategy, "least-connection")
	}
	if len(cfg.Backends) != 2 {
		t.Fatalf("len(Backends) = %d, want 2", len(cfg.Backends))
	}
	if cfg.Backends[0].URL != "http://localhost:8081" || cfg.Backends[0].Weight != 1 {
		t.Errorf("Backends[0] = %+v, want {http://localhost:8081 1}", cfg.Backends[0])
	}
	if cfg.Backends[1].URL != "http://localhost:8082" || cfg.Backends[1].Weight != 2 {
		t.Errorf("Backends[1] = %+v, want {http://localhost:8082 2}", cfg.Backends[1])
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestLoadJsonPartialKeepsDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"strategy": "roundrobin"}`), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := LoadJson(path)
	if err != nil {
		t.Fatalf("LoadJson: %v", err)
	}

	// listen_addr and backends were omitted from the file; they must
	// keep their default values.
	if cfg.ListenAddr != ":8000" {
		t.Errorf("ListenAddr = %q, want default %q", cfg.ListenAddr, ":8000")
	}
	if len(cfg.Backends) != 1 || cfg.Backends[0].URL != "http://localhost:8080" {
		t.Errorf("Backends = %+v, want default backend", cfg.Backends)
	}
	if cfg.Strategy != "roundrobin" {
		t.Errorf("Strategy = %q, want %q", cfg.Strategy, "roundrobin")
	}
}

func TestLoadJsonErrors(t *testing.T) {
	if _, err := LoadJson(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("LoadJson(missing): error = nil, want error")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := LoadJson(path); err == nil {
		t.Error("LoadJson(malformed): error = nil, want error")
	}
}

func TestParsedBackends(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []BackendConfig
	}{
		{
			name: "single without weight",
			in:   "http://localhost:8081",
			want: []BackendConfig{{URL: "http://localhost:8081", Weight: 1}},
		},
		{
			name: "multiple with weights",
			in:   "http://a:8081|2,http://b:8082|3",
			want: []BackendConfig{{URL: "http://a:8081", Weight: 2}, {URL: "http://b:8082", Weight: 3}},
		},
		{
			name: "mixed, missing weight defaults to 1",
			in:   "http://a:8081|4,http://b:8082",
			want: []BackendConfig{{URL: "http://a:8081", Weight: 4}, {URL: "http://b:8082", Weight: 1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsedBackends(tt.in)
			if err != nil {
				t.Fatalf("ParsedBackends(%q) error = %v", tt.in, err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("len = %d, want %d (%+v)", len(got), len(tt.want), got)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("got[%d] = %+v, want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestParsedBackendsErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{name: "invalid weight", in: "http://a:8081|abc"},
		{name: "empty url", in: "|2"},
		{name: "no backends", in: ""},
		{name: "only separators", in: " , "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParsedBackends(tt.in); err == nil {
				t.Errorf("ParsedBackends(%q): error = nil, want error", tt.in)
			}
		})
	}
}

func TestApplyEnvConfig(t *testing.T) {
	cfg := Default()

	t.Setenv("LISTEN_ADDR", ":9000")
	t.Setenv("STRATEGY", "least-connection")
	t.Setenv("BACKENDS", "http://a:8081|2,http://b:8082")

	if err := ApplyEnvConfig(&cfg); err != nil {
		t.Fatalf("ApplyEnvConfig: %v", err)
	}

	if cfg.ListenAddr != ":9000" {
		t.Errorf("ListenAddr = %q, want %q", cfg.ListenAddr, ":9000")
	}
	if cfg.Strategy != "least-connection" {
		t.Errorf("Strategy = %q, want %q", cfg.Strategy, "least-connection")
	}
	if len(cfg.Backends) != 2 {
		t.Fatalf("len(Backends) = %d, want 2", len(cfg.Backends))
	}
	if cfg.Backends[0].Weight != 2 || cfg.Backends[1].Weight != 1 {
		t.Errorf("Backends weights = [%d %d], want [2 1]", cfg.Backends[0].Weight, cfg.Backends[1].Weight)
	}
}

func TestApplyEnvConfigError(t *testing.T) {
	cfg := Default()
	t.Setenv("BACKENDS", "http://a:8081|abc")

	if err := ApplyEnvConfig(&cfg); err == nil {
		t.Error("ApplyEnvConfig with invalid BACKENDS: error = nil, want error")
	}
}

func TestApplyFlags(t *testing.T) {
	// Mirror the flags registered by main() in internal/app.go.
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	var backends repeatableFlag
	fs.String("config", "", "")
	fs.String("addr", "", "")
	fs.String("strategy", "", "")
	fs.Var(&backends, "backends", "")

	args := []string{"-addr", ":9000", "-strategy", "roundrobin",
		"-backends", "http://a:8081|2", "-backends", "http://b:8082"}
	if err := fs.Parse(args); err != nil {
		t.Fatalf("Parse: %v", err)
	}

	cfg := Default()
	if err := ApplyFlags(&cfg, fs); err != nil {
		t.Fatalf("ApplyFlags: %v", err)
	}

	if cfg.ListenAddr != ":9000" {
		t.Errorf("ListenAddr = %q, want %q", cfg.ListenAddr, ":9000")
	}
	if cfg.Strategy != "roundrobin" {
		t.Errorf("Strategy = %q, want %q", cfg.Strategy, "roundrobin")
	}
	if len(cfg.Backends) != 2 {
		t.Fatalf("len(Backends) = %d, want 2", len(cfg.Backends))
	}
	if cfg.Backends[0].URL != "http://a:8081" || cfg.Backends[0].Weight != 2 {
		t.Errorf("Backends[0] = %+v, want {http://a:8081 2}", cfg.Backends[0])
	}
	if cfg.Backends[1].URL != "http://b:8082" || cfg.Backends[1].Weight != 1 {
		t.Errorf("Backends[1] = %+v, want {http://b:8082 1}", cfg.Backends[1])
	}
}

func TestApplyFlagsError(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	var backends repeatableFlag
	fs.Var(&backends, "backends", "")

	if err := fs.Parse([]string{"-backends", "http://a:8081|abc"}); err != nil {
		t.Fatalf("Parse: %v", err)
	}

	cfg := Default()
	if err := ApplyFlags(&cfg, fs); err == nil {
		t.Error("ApplyFlags with invalid weight: error = nil, want error")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
	}{
		{
			name: "empty listen address",
			cfg: Config{
				Strategy: "roundrobin",
				Backends: []BackendConfig{{URL: "http://a:8081", Weight: 1}},
			},
		},
		{
			name: "no backends",
			cfg:  Config{ListenAddr: ":8000", Strategy: "roundrobin"},
		},
		{
			name: "empty url",
			cfg: Config{
				ListenAddr: ":8000",
				Backends:   []BackendConfig{{URL: "", Weight: 1}},
			},
		},
		{
			name: "url without scheme and host",
			cfg: Config{
				ListenAddr: ":8000",
				Backends:   []BackendConfig{{URL: "localhost:8081", Weight: 1}},
			},
		},
		{
			name: "unparseable url",
			cfg: Config{
				ListenAddr: ":8000",
				Backends:   []BackendConfig{{URL: "http://[::1", Weight: 1}},
			},
		},
		{
			name: "zero weight",
			cfg: Config{
				ListenAddr: ":8000",
				Backends:   []BackendConfig{{URL: "http://a:8081", Weight: 0}},
			},
		},
		{
			name: "negative weight",
			cfg: Config{
				ListenAddr: ":8000",
				Backends:   []BackendConfig{{URL: "http://a:8081", Weight: -1}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.Validate(); err == nil {
				t.Error("Validate(): error = nil, want error")
			}
		})
	}
}
