package portal

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	sdkapi "sdk/api"

	"github.com/a-h/templ"
)

// buttonColorsAPI stubs only what PortalIndexPage renders with: identity
// translation, route URLs, the UI and sounds widgets and a failing config
// read (which keeps the Time Left and device code shown).
type buttonColorsAPI struct{ sdkapi.IPluginApi }

func (buttonColorsAPI) Translate(_ string, msg string, _ ...any) string { return msg }
func (buttonColorsAPI) Http() sdkapi.IHttpApi                           { return buttonColorsHTTP{} }
func (buttonColorsAPI) UI() sdkapi.IUIApi                               { return buttonColorsUI{} }
func (buttonColorsAPI) Sounds() sdkapi.ISoundsApi                       { return buttonColorsSounds{} }
func (buttonColorsAPI) Config() sdkapi.IConfigApi                       { return buttonColorsConfig{} }

type buttonColorsHTTP struct{ sdkapi.IHttpApi }

func (buttonColorsHTTP) Helpers() sdkapi.IHttpHelpers { return buttonColorsHelpers{} }

type buttonColorsHelpers struct{ sdkapi.IHttpHelpers }

func (buttonColorsHelpers) UrlForRoute(name string, _ ...string) string { return "/" + name }

type buttonColorsUI struct{ sdkapi.IUIApi }

func (buttonColorsUI) DeviceCodeForm() templ.Component { return emptyButtonColorsComponent() }
func (buttonColorsUI) LiveSession(sdkapi.IClientDevice) sdkapi.ILiveSessionUI {
	return buttonColorsLive{}
}

type buttonColorsLive struct{ sdkapi.ILiveSessionUI }

func (buttonColorsLive) SubscriptionUntilWithOpts(sdkapi.LiveSessionOpts) templ.Component {
	return emptyButtonColorsComponent()
}

type buttonColorsSounds struct{ sdkapi.ISoundsApi }

func (buttonColorsSounds) RenderPlayer(sdkapi.SoundName) templ.Component {
	return emptyButtonColorsComponent()
}

type buttonColorsConfig struct{ sdkapi.IConfigApi }

func (buttonColorsConfig) Application() sdkapi.IAppCfgApi { return buttonColorsAppCfg{} }

type buttonColorsAppCfg struct{ sdkapi.IAppCfgApi }

func (buttonColorsAppCfg) Get() (sdkapi.AppConfig, error) {
	return sdkapi.AppConfig{}, errors.New("no application config in test")
}

func emptyButtonColorsComponent() templ.Component {
	return templ.ComponentFunc(func(context.Context, io.Writer) error { return nil })
}

func renderButtonColors(t *testing.T, data PortalIndexData) string {
	t.Helper()
	var sb strings.Builder
	if err := PortalIndexPage(buttonColorsAPI{}, data).Render(context.Background(), &sb); err != nil {
		t.Fatalf("PortalIndexPage().Render() error = %v", err)
	}
	return sb.String()
}

func buttonColorsNav(id, label string) sdkapi.PortalNavItem {
	return sdkapi.PortalNavItem{
		ID:         id,
		Label:      label,
		RouteUrl:   "/portal/" + id,
		ExtraAttrs: map[string]any{"id": id},
	}
}

var (
	buttonColorsAnchorRe = regexp.MustCompile(`<a\b[^>]*>`)
	buttonColorsIDRe     = regexp.MustCompile(`\bid="([^"]+)"`)
	buttonColorsClassRe  = regexp.MustCompile(`\bclass="([^"]+)"`)
)

func buttonColorsNavAnchors(html string) [][2]string {
	var out [][2]string
	for _, tag := range buttonColorsAnchorRe.FindAllString(html, -1) {
		id := buttonColorsIDRe.FindStringSubmatch(tag)
		if id == nil {
			continue
		}
		class := buttonColorsClassRe.FindStringSubmatch(tag)
		got := ""
		if class != nil {
			got = class[1]
		}
		out = append(out, [2]string{id[1], got})
	}
	return out
}

func TestPortalIndexNavButtonColors(t *testing.T) {
	cases := []struct {
		name   string
		navs   []sdkapi.PortalNavItem
		wantID []string
		want   map[string]map[string]bool
	}{
		{
			name: "running Pause",
			navs: []sdkapi.PortalNavItem{
				buttonColorsNav("insert-coin-btn", "Insert Coin"),
				buttonColorsNav("buy-voucher-btn", "Buy Voucher"),
				buttonColorsNav("pause-session-btn", "Pause"),
			},
			wantID: []string{"insert-coin-btn", "buy-voucher-btn", "pause-session-btn"},
			want: map[string]map[string]bool{
				"insert-coin-btn":   {"btn": true, "btn-coffee": true},
				"buy-voucher-btn":   {"btn": true, "btn-outline-coffee": true},
				"pause-session-btn": {"btn": true, "btn-outline-coffee": true, "btn-pause": true},
			},
		},
		{
			name: "paused Resume",
			navs: []sdkapi.PortalNavItem{
				buttonColorsNav("insert-coin-btn", "Insert Coin"),
				buttonColorsNav("buy-voucher-btn", "Buy Voucher"),
				buttonColorsNav("resume-session-btn", "Resume"),
			},
			wantID: []string{"insert-coin-btn", "buy-voucher-btn", "resume-session-btn"},
			want: map[string]map[string]bool{
				"insert-coin-btn":    {"btn": true, "btn-coffee": true},
				"buy-voucher-btn":    {"btn": true, "btn-outline-coffee": true},
				"resume-session-btn": {"btn": true, "btn-outline-coffee": true, "btn-go": true},
			},
		},
		{
			name: "not connected Connect",
			navs: []sdkapi.PortalNavItem{
				buttonColorsNav("insert-coin-btn", "Insert Coin"),
				buttonColorsNav("buy-voucher-btn", "Buy Voucher"),
				buttonColorsNav("start-session-btn", "Connect"),
			},
			wantID: []string{"insert-coin-btn", "buy-voucher-btn", "start-session-btn"},
			want: map[string]map[string]bool{
				"insert-coin-btn":   {"btn": true, "btn-coffee": true},
				"buy-voucher-btn":   {"btn": true, "btn-outline-coffee": true},
				"start-session-btn": {"btn": true, "btn-outline-coffee": true, "btn-go": true},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			anchors := buttonColorsNavAnchors(renderButtonColors(t, PortalIndexData{Navs: tc.navs}))
			if len(anchors) != len(tc.wantID) {
				t.Fatalf("nav anchors = %v, want ids %v", anchors, tc.wantID)
			}
			for i, wantID := range tc.wantID {
				if anchors[i][0] != wantID {
					t.Errorf("nav anchor %d id = %q, want %q (anchors %v)", i, anchors[i][0], wantID, anchors)
				}
				got := map[string]bool{}
				for _, c := range strings.Fields(anchors[i][1]) {
					got[c] = true
				}
				want := tc.want[wantID]
				if len(got) != len(want) {
					t.Errorf("%s class = %q, want class set %v", wantID, anchors[i][1], want)
					continue
				}
				for class := range want {
					if !got[class] {
						t.Errorf("%s class = %q, want class set %v", wantID, anchors[i][1], want)
						break
					}
				}
			}
		})
	}
}

type cssDecl struct {
	name  string
	value string // regexp for the declaration value
}

var (
	cssCommentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssBlockRe   = regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`)
)

func cssSelectorHas(fragment, selector string) bool {
	for start := 0; start <= len(fragment)-len(selector); {
		idx := strings.Index(fragment[start:], selector)
		if idx < 0 {
			return false
		}
		at := start + idx
		if after := at + len(selector); after == len(fragment) || !isCSSNameChar(fragment[after]) {
			return true
		}
		start = at + 1
	}
	return false
}

func isCSSNameChar(c byte) bool {
	return c == '-' || c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

func cssServesRule(css, selector string, decls []cssDecl) bool {
	css = cssCommentRe.ReplaceAllString(css, "")
	for _, block := range cssBlockRe.FindAllStringSubmatch(css, -1) {
		matched := false
		for _, fragment := range strings.Split(block[1], ",") {
			if cssSelectorHas(fragment, selector) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		all := true
		for _, decl := range decls {
			pattern := `(?:^|[\s;])` + regexp.QuoteMeta(decl.name) + `\s*:\s*` + decl.value + `\s*!\s*important\b`
			if !regexp.MustCompile(pattern).MatchString(block[2]) {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}

func TestPortalCSSButtonColors(t *testing.T) {
	raw, err := os.ReadFile("../../assets/manifest.portal.json")
	if err != nil {
		t.Fatalf("ReadFile(manifest.portal.json) error = %v", err)
	}
	var manifest map[string][]string
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("json.Unmarshal(manifest.portal.json) error = %v", err)
	}
	listed := false
	for _, files := range manifest {
		for _, file := range files {
			if file == "./portal/css/portal.css" {
				listed = true
			}
		}
	}
	if !listed {
		t.Errorf("manifest.portal.json = %s, want it to list ./portal/css/portal.css", raw)
	}

	css, err := os.ReadFile("../../assets/portal/css/portal.css")
	if err != nil {
		t.Fatalf("ReadFile(portal.css) error = %v", err)
	}
	for _, tc := range []struct {
		name     string
		selector string
		decls    []cssDecl
	}{
		{
			name:     "Pause amber",
			selector: ".btn-pause",
			decls: []cssDecl{
				{"color", `#1a1a1a`},
				{"background", `#ffc107`},
				{"background-image", `none`},
				{"border-color", `#ffc107`},
				{"box-shadow", `none`},
			},
		},
		{
			name:     "Resume and Connect green",
			selector: ".btn-go",
			decls: []cssDecl{
				{"color", `(?:#ffffff|#fff)`},
				{"background", `#198754`},
				{"background-image", `none`},
				{"border-color", `#198754`},
				{"box-shadow", `none`},
			},
		},
	} {
		if !cssServesRule(string(css), tc.selector, tc.decls) {
			t.Errorf("portal.css has no %s rule %s with every declaration !important", tc.name, tc.selector)
		}
	}
}
