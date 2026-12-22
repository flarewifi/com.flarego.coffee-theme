package portal

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The paused-dot rule only: the pill keeps the disconnected classes but
// carries data-session-status="paused" (index.templ), and this rule turns
// just its dot amber.
var pausedDotRule = regexp.MustCompile(`\.status-pill\[data-session-status=(?:"paused"|'paused'|paused)\]\s+\.dot\s*\{([^}]*)\}`)
var pausedDotAmber = regexp.MustCompile(`(?i)background\s*:\s*#d97706\b`)

// The connected dot keeps the leaf green; the paused rule must not touch it.
var connectedDotRule = regexp.MustCompile(`\.status-connected\s+\.dot\s*\{([^}]*)\}`)
var connectedDotLeaf = regexp.MustCompile(`background\s*:\s*var\(\s*--coffee-leaf\s*\)`)

// TestPausedDotColour pins the portal.css paused-dot colour rule: the paused
// pill's dot is amber (#d97706) via a selector that outranks
// .status-disconnected .dot, while the connected dot stays leaf green.
func TestPausedDotColour(t *testing.T) {
	cssBytes, err := os.ReadFile(filepath.Join("..", "..", "assets", "portal", "css", "portal.css"))
	if err != nil {
		t.Fatalf("reading portal.css: %v", err)
	}
	css := string(cssBytes)

	m := pausedDotRule.FindStringSubmatch(css)
	if m == nil {
		t.Fatal(`portal.css: no .status-pill[data-session-status="paused"] .dot rule`)
	}
	if !pausedDotAmber.MatchString(m[1]) {
		t.Errorf("portal.css: paused dot rule %q does not declare background: #d97706", m[1])
	}

	cm := connectedDotRule.FindStringSubmatch(css)
	if cm == nil {
		t.Fatal("portal.css: no .status-connected .dot rule")
	}
	if !connectedDotLeaf.MatchString(cm[1]) {
		t.Errorf("portal.css: connected dot rule %q does not declare background: var(--coffee-leaf)", cm[1])
	}
}
