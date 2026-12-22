package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartPausedLoad(t *testing.T) {
	tests := []struct {
		name string
		toml string
		want bool
	}{
		{name: "missing key keeps autoplay", toml: "channel = 0\n", want: false},
		{name: "enabled", toml: "start_paused = true\n", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.path = filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(cfg.path, []byte(tt.toml), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := cfg.Load(); err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.StartPaused != tt.want {
				t.Errorf("StartPaused = %v, want %v", cfg.StartPaused, tt.want)
			}
		})
	}
}
