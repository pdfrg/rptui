package mpv

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestBuildArgs(t *testing.T) {
	urls := []string{"https://example.com/a.m4a", "https://example.com/b.m4a"}

	tests := []struct {
		name        string
		pulseOutput bool
		paused      bool
		wantPause   bool
		wantPulse   bool
	}{
		{name: "default", wantPause: false, wantPulse: false},
		{name: "paused", paused: true, wantPause: true, wantPulse: false},
		{name: "pulse output", pulseOutput: true, wantPause: false, wantPulse: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := buildArgs("/tmp/rptui-socket", tt.pulseOutput, tt.paused, urls)

			if got := slices.Contains(args, "--pause"); got != tt.wantPause {
				t.Errorf("--pause present = %v, want %v (args: %v)", got, tt.wantPause, args)
			}
			if got := slices.Contains(args, "--ao=pulse"); got != tt.wantPulse {
				t.Errorf("--ao=pulse present = %v, want %v (args: %v)", got, tt.wantPulse, args)
			}
			if !slices.Contains(args, "--input-ipc-server=/tmp/rptui-socket") {
				t.Errorf("missing IPC server argument (args: %v)", args)
			}
			if tail := args[len(args)-len(urls):]; !slices.Equal(tail, urls) {
				t.Errorf("URLs must come last, got tail %v", tail)
			}
		})
	}
}

// TestStartPausedAppliesOnce runs Start against a fake mpv binary and checks
// that only the first launch after PauseNextStart is paused.
func TestPauseNextStartAppliesOnce(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake mpv binary is a shell script")
	}

	binDir := t.TempDir()
	runtimeDir := t.TempDir()
	argsFile := filepath.Join(binDir, "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"" + argsFile + "\"\nexec sleep 30\n"
	if err := os.WriteFile(filepath.Join(binDir, "mpv"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	m := NewMPVBackend()
	if want := filepath.Join(runtimeDir, "mpv", "rptui-socket"); m.socketPath != want {
		t.Fatalf("socket path = %q, want %q", m.socketPath, want)
	}
	m.PauseNextStart()
	t.Cleanup(func() { _ = m.Stop() })

	urls := []string{"https://example.com/a.m4a"}

	if err := m.Start(urls); err != nil {
		t.Fatalf("first Start: %v", err)
	}
	if !m.IsPaused() {
		t.Error("first Start after PauseNextStart should be paused")
	}

	if err := m.Start(urls); err != nil {
		t.Fatalf("second Start: %v", err)
	}
	if m.IsPaused() {
		t.Error("second Start should not be paused")
	}

	data, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	launches := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(launches) != 2 {
		t.Fatalf("expected 2 mpv launches, got %d: %q", len(launches), launches)
	}
	if !strings.Contains(launches[0], "--pause") {
		t.Errorf("first launch should pass --pause, got %q", launches[0])
	}
	if strings.Contains(launches[1], "--pause") {
		t.Errorf("second launch should not pass --pause, got %q", launches[1])
	}
}
