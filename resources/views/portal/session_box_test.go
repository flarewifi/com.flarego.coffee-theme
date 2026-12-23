package portal

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The session-box accent variables: --div paints the hairline between the
// two figures and --glow the soft halo behind the digits.
var sessionBoxDivVar = regexp.MustCompile(`--div\s*:\s*rgba\(\s*200,\s*162,\s*122,\s*0\.55\s*\)`)
var sessionBoxGlowVar = regexp.MustCompile(`--glow\s*:\s*rgba\(\s*200,\s*162,\s*122,\s*0\.32\s*\)`)

// CSS comments are stripped before matching, so commenting out an
// asserted declaration disables it here too instead of still passing.
var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

// The divider rule only: the sibling selector matches a metric that follows
// another one. hideTime gates the time metric (index.templ) while the data
// metric is not gated, so a lone data figure has no preceding sibling and
// must get no divider above it. The sibling selector alone does not
// guarantee that: a border on the plain rule below would put a divider
// above a lone figure too, which is why the plain rule is asserted too.
var sessionDividerRule = regexp.MustCompile(`\.session-metric\s*\+\s*\.session-metric\s*\{([^}]*)\}`)
var sessionDividerMargin = regexp.MustCompile(`margin-block-start\s*:\s*10px\b`)
var sessionDividerPadding = regexp.MustCompile(`padding-block-start\s*:\s*8px\b`)
var sessionDividerBorder = regexp.MustCompile(`border-block-start\s*:\s*2px\s+solid\s+var\(\s*--div\s*\)`)

// The plain .session-metric rule only: the brace directly after the
// selector excludes the sibling rule and the .session-value rule.
var plainSessionMetricRule = regexp.MustCompile(`\.session-metric\s*\{([^}]*)\}`)

// Any top-edge border on the plain rule draws a line above a lone figure:
// border-block-start, border-top, the border-block shorthand and the
// border shorthand alike. The trailing colon keeps border-color and
// border-block-end (the bottom edge) from matching.
var anyTopBorder = regexp.MustCompile(`border(?:-block(?:-start)?|-top)?\s*:`)

// The figures' sizing and glow, scoped to .session-metric so the
// subscription expiry above keeps its shared 1rem look.
var sessionValueRule = regexp.MustCompile(`\.session-metric\s+\.session-value\s*\{([^}]*)\}`)
var sessionValueClamp = regexp.MustCompile(`font-size\s*:\s*clamp\(\s*1\.8rem\s*,\s*9\.5vw\s*,\s*2\.6rem\s*\)`)
var sessionValueGlow = regexp.MustCompile(`text-shadow\s*:\s*0\s+0\s+22px\s+var\(\s*--glow\s*\)`)

// TestSessionBoxCSSRules pins the portal.css session-box rules: the --div
// and --glow variables, the sibling-only divider between the two figures,
// and the .session-metric .session-value clamp sizing with its glow.
func TestSessionBoxCSSRules(t *testing.T) {
	cssBytes, err := os.ReadFile(filepath.Join("..", "..", "assets", "portal", "css", "portal.css"))
	if err != nil {
		t.Fatalf("reading portal.css: %v", err)
	}
	css := cssComment.ReplaceAllString(string(cssBytes), "")

	if !sessionBoxDivVar.MatchString(css) {
		t.Errorf("portal.css: no --div: rgba(200, 162, 122, 0.55) definition")
	}
	if !sessionBoxGlowVar.MatchString(css) {
		t.Errorf("portal.css: no --glow: rgba(200, 162, 122, 0.32) definition")
	}

	p := plainSessionMetricRule.FindStringSubmatch(css)
	if p == nil {
		t.Fatal("portal.css: no plain .session-metric rule")
	}
	if anyTopBorder.MatchString(p[1]) {
		t.Errorf("portal.css: plain .session-metric rule %q declares a top border (border, border-top, border-block or border-block-start), which would put a divider above a lone figure", p[1])
	}

	m := sessionDividerRule.FindStringSubmatch(css)
	if m == nil {
		t.Fatal(`portal.css: no .session-metric + .session-metric divider rule`)
	}
	if !sessionDividerMargin.MatchString(m[1]) {
		t.Errorf("portal.css: divider rule %q does not declare margin-block-start: 10px", m[1])
	}
	if !sessionDividerPadding.MatchString(m[1]) {
		t.Errorf("portal.css: divider rule %q does not declare padding-block-start: 8px", m[1])
	}
	if !sessionDividerBorder.MatchString(m[1]) {
		t.Errorf("portal.css: divider rule %q does not declare border-block-start: 2px solid var(--div)", m[1])
	}

	v := sessionValueRule.FindStringSubmatch(css)
	if v == nil {
		t.Fatal("portal.css: no .session-metric .session-value rule")
	}
	if !sessionValueClamp.MatchString(v[1]) {
		t.Errorf("portal.css: .session-metric .session-value rule %q does not declare font-size: clamp(1.8rem, 9.5vw, 2.6rem)", v[1])
	}
	if !sessionValueGlow.MatchString(v[1]) {
		t.Errorf("portal.css: .session-metric .session-value rule %q does not declare text-shadow: 0 0 22px var(--glow)", v[1])
	}
}
