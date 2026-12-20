package portal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The plain [dir=rtl] #voucher-code rule only: the :placeholder-shown
// sibling does not match, since it requires the brace right after the id.
var voucherCodeLTRRule = regexp.MustCompile(`\[dir=(?:"rtl"|'rtl'|rtl)\]\s*#voucher-code\s*\{([^}]*)\}`)
var directionLTR = regexp.MustCompile(`(?i)direction\s*:\s*ltr\b`)

// TestRTLPortalCSSKeepsVoucherCodeLTR pins the source rtl.css rule and the
// manifest entry that bundles it, so a typed voucher code reads left to
// right on a right-to-left portal.
func TestRTLPortalCSSKeepsVoucherCodeLTR(t *testing.T) {
	manifestBytes, err := os.ReadFile(filepath.Join("..", "..", "assets", "manifest.portal.json"))
	if err != nil {
		t.Fatalf("reading manifest.portal.json: %v", err)
	}
	var manifest map[string][]string
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("parsing manifest.portal.json: %v", err)
	}
	if !rtlManifestLists(manifest["theme.css"], "./portal/css/rtl.css") {
		t.Errorf("manifest.portal.json: theme.css does not list ./portal/css/rtl.css: %v", manifest["theme.css"])
	}

	cssBytes, err := os.ReadFile(filepath.Join("..", "..", "assets", "portal", "css", "rtl.css"))
	if err != nil {
		t.Fatalf("reading rtl.css: %v", err)
	}
	m := voucherCodeLTRRule.FindStringSubmatch(string(cssBytes))
	if m == nil {
		t.Fatal("rtl.css: no [dir=rtl] #voucher-code rule")
	}
	if !directionLTR.MatchString(m[1]) {
		t.Errorf("rtl.css: [dir=rtl] #voucher-code rule %q does not declare direction: ltr", m[1])
	}
}

func rtlManifestLists(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
