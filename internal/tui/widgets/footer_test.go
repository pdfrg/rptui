package widgets

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

// TestFooterStationLineCenteredWithIndicators verifies that the station line is
// centered including the trailing status indicators, so they stay within the
// footer width instead of spilling off the right edge.
func TestFooterStationLineCenteredWithIndicators(t *testing.T) {
	style := lipgloss.NewStyle()
	f := NewFooter(style, style)
	f.SetScrobbleServices([]string{"fm", "lf", "lb"})
	f.SetLidarrConfigured(true)
	f.AddChannel99()

	const width = 130
	f.SetWidth(width)
	view := f.View()

	for _, line := range strings.Split(view, "\n") {
		if w := lipgloss.Width(line); w > width {
			t.Fatalf("line %q width %d exceeds footer width %d", line, w, width)
		}
	}

	stationLine := strings.Split(view, "\n")[0]
	if !strings.HasPrefix(stationLine, " ") {
		t.Errorf("station line is not centered (no left padding): %q", stationLine)
	}
	for _, indicator := range []string{"[fm][lf][lb]", "[L]"} {
		if !strings.Contains(stationLine, indicator) {
			t.Errorf("station line missing indicator %q: %q", indicator, stationLine)
		}
	}
}

// TestFooterStationLineUnsetWidth verifies that no padding is added when width
// is unknown.
func TestFooterStationLineUnsetWidth(t *testing.T) {
	style := lipgloss.NewStyle()
	f := NewFooter(style, style)

	f.SetWidth(0)
	stationLine := strings.Split(f.View(), "\n")[0]
	if strings.HasPrefix(stationLine, " ") {
		t.Errorf("station line unexpectedly padded with width 0: %q", stationLine)
	}
}
