package mobiledetect

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
)

type fixtureCase struct {
	ID       string
	UA       *string
	Rule     string
	Keys     []string
	Headers  map[string]json.RawMessage
	Device   string
	PHP      string
	Rust     string
	Template string
	Page     string
	Views    map[string]string
	Data     map[string]any
	Calls    [][]string
	Out      json.RawMessage
}

type fixtureFile struct {
	Group   string
	Cases   []fixtureCase
	Devices map[string]string
	By      struct {
		Generator string
		PHP       string
		Locale    string
		Packages  map[string]string
	} `json:"generated_by"`
}

type difference struct {
	PHP json.RawMessage
	Go  json.RawMessage
}

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	decodeJSON(t, raw, into)
}

func decodeJSON(t *testing.T, raw []byte, into any) {
	t.Helper()
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatal(err)
	}
}

func runFixtures(t *testing.T, group string, run func(*testing.T, fixtureCase, map[string]string) any) {
	t.Helper()
	var fixtures, inputs fixtureFile
	readJSON(t, "testdata/conformance/"+group+".json", &fixtures)
	if fixtures.Group != group || fixtures.By.Generator != "conformance/php/generate.php" ||
		fixtures.By.Locale != "C" || !strings.HasPrefix(fixtures.By.PHP, "8.4.") ||
		fixtures.By.Packages["mobiledetect/mobiledetectlib"] != ScriptVersion ||
		fixtures.By.Packages["riverskies/laravel-mobile-detect"] != "1.3" ||
		fixtures.By.Packages["laravel/framework"] != "v13.45.0" {
		t.Fatalf("unexpected fixture provenance for %s", group)
	}
	switch group {
	case "soups", "vendor-agents", "negative-rules":
		inputs = fixtures
	default:
		readJSON(t, "testdata/cases/"+group+".json", &inputs)
	}
	if len(fixtures.Cases) != len(inputs.Cases) {
		t.Fatalf("fixture and input counts differ for %s", group)
	}

	var differences map[string]map[string]difference
	readJSON(t, "testdata/differences.json", &differences)
	pins := differences[group]
	seen := map[string]bool{}
	for i, fixture := range fixtures.Cases {
		input := inputs.Cases[i]
		if fixture.ID == "" || seen[fixture.ID] || fixture.ID != input.ID {
			t.Fatalf("unexpected fixture ID %q at %s/%d", fixture.ID, group, i)
		}
		seen[fixture.ID] = true
		t.Run(fixture.ID, func(t *testing.T) {
			got, err := json.Marshal(run(t, input, inputs.Devices))
			if err != nil {
				t.Fatal(err)
			}
			var wantValue, gotValue any
			decodeJSON(t, fixture.Out, &wantValue)
			decodeJSON(t, got, &gotValue)
			if pin, ok := pins[fixture.ID]; ok {
				var php, goValue any
				decodeJSON(t, pin.PHP, &php)
				decodeJSON(t, pin.Go, &goValue)
				if !reflect.DeepEqual(php, wantValue) || reflect.DeepEqual(php, goValue) {
					t.Fatalf("stale pin for PHP %s", fixture.Out)
				}
				wantValue = goValue
			}
			if !reflect.DeepEqual(gotValue, wantValue) {
				want, _ := json.Marshal(wantValue)
				t.Errorf("Go %s, expected %s", got, want)
			}
		})
	}
	for id := range pins {
		if !seen[id] {
			t.Errorf("unused difference pin %s/%s", group, id)
		}
	}
}

func TestFixtureInventory(t *testing.T) {
	files, err := os.ReadDir("testdata/conformance")
	if err != nil {
		t.Fatal(err)
	}
	groups := map[string]int{
		"differences": 7, "directives": 161, "headers": 65, "is": 15, "library": 1,
		"negative-rules": 193, "soups": 464, "synthetic": 106, "user-agents": 197,
		"vendor-agents": 265,
	}
	total := 0
	for _, file := range files {
		group, jsonFile := strings.CutSuffix(file.Name(), ".json")
		if !jsonFile {
			continue
		}
		var fixture fixtureFile
		readJSON(t, "testdata/conformance/"+file.Name(), &fixture)
		if len(fixture.Cases) != groups[group] {
			t.Errorf("%s contains %d fixtures, expected %d", group, len(fixture.Cases), groups[group])
		}
		total += len(fixture.Cases)
		delete(groups, group)
	}
	if total != 1474 || len(groups) != 0 {
		t.Fatalf("replayed fixture inventory has %d cases, missing %v", total, groups)
	}
	var pins map[string]map[string]difference
	readJSON(t, "testdata/differences.json", &pins)
	for group := range pins {
		if group != "directives" && group != "differences" {
			t.Errorf("unexpected difference group %q", group)
		}
	}
}

func (c fixtureCase) detector() *Detector {
	if c.UA != nil {
		return FromUserAgent(*c.UA)
	}
	return new(Detector)
}

func TestPHPDeviceRules(t *testing.T) {
	positive := make(map[string]bool)
	for _, group := range []string{"user-agents", "synthetic", "soups", "vendor-agents"} {
		t.Run(group, func(t *testing.T) {
			runFixtures(t, group, func(t *testing.T, c fixtureCase, _ map[string]string) any {
				d := c.detector()
				rules := d.MatchingRules()
				for _, rule := range rules {
					positive[strings.ToLower(rule)] = true
				}
				if c.Rule != "" && !d.Is(c.Rule) {
					t.Errorf("synthetic witness misses %s", c.Rule)
				}
				return map[string]any{"mobile": d.IsMobile(), "tablet": d.IsTablet(), "rules": append([]string{}, rules...)}
			})
		})
	}
	if len(positive) != 193 {
		t.Errorf("witnessed %d rules, want 193", len(positive))
	}
}

func TestPHPNegativeRules(t *testing.T) {
	witnesses := map[string]bool{}
	runFixtures(t, "negative-rules", func(t *testing.T, c fixtureCase, _ map[string]string) any {
		key := strings.ToLower(c.Rule)
		if witnesses[key] || rulesByKey[key].key == "" {
			t.Errorf("unexpected negative witness for %s", key)
		}
		witnesses[key] = true
		return map[string]bool{"matches": c.detector().Is(c.Rule)}
	})
	if len(witnesses) != 193 {
		t.Errorf("got %d distinct negative witnesses, want 193", len(witnesses))
	}
}

func TestPHPKeyedDetection(t *testing.T) {
	runFixtures(t, "is", func(_ *testing.T, c fixtureCase, _ map[string]string) any {
		d := c.detector()
		result := make(map[string]bool, len(c.Keys))
		for _, key := range c.Keys {
			result[key] = d.Is(key)
		}
		return map[string]any{"is": result}
	})
}

func expandHeader(t *testing.T, raw []byte) string {
	t.Helper()
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return value
	}
	var encoded struct{ Hex string }
	if json.Unmarshal(raw, &encoded) == nil {
		bytes, err := hex.DecodeString(encoded.Hex)
		if err != nil {
			t.Fatal(err)
		}
		return string(bytes)
	}
	var parts []json.RawMessage
	decodeJSON(t, raw, &parts)
	var out strings.Builder
	for _, part := range parts {
		if len(part) == 0 || part[0] != '[' {
			out.WriteString(expandHeader(t, part))
			continue
		}
		var repeat [2]json.RawMessage
		decodeJSON(t, part, &repeat)
		var count int
		decodeJSON(t, repeat[1], &count)
		out.WriteString(strings.Repeat(expandHeader(t, repeat[0]), count))
	}
	return out.String()
}

func TestPHPHeaders(t *testing.T) {
	runFixtures(t, "headers", func(t *testing.T, c fixtureCase, _ map[string]string) any {
		headers := make([]Header, 0, len(c.Headers))
		for name, value := range c.Headers {
			headers = append(headers, Header{name, expandHeader(t, value)})
		}
		slices.SortFunc(headers, func(a, b Header) int { return strings.Compare(a.Name, b.Name) })
		d := FromHeaders(headers...)
		if c.UA != nil {
			d = FromHeadersAndUserAgent(*c.UA, headers...)
		}
		var ua any
		if bytes, ok := d.UserAgent(); ok {
			ua = hex.EncodeToString([]byte(bytes))
		}
		return map[string]any{
			"mobile": d.IsMobile(), "tablet": d.IsTablet(),
			"check_http_headers_for_mobile": d.CheckHTTPHeadersForMobile(), "user_agent_hex": ua,
		}
	})
}

func TestPHPLibraryFacts(t *testing.T) {
	runFixtures(t, "library", func(_ *testing.T, _ fixtureCase, _ map[string]string) any {
		phpName := func(name string) string {
			return "HTTP_" + strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
		}
		uaNames := UAHeaders()
		for i, name := range uaNames {
			uaNames[i] = phpName(name)
		}
		mobile := map[string]any{}
		var mobileOrder []string
		for _, header := range MobileHeaders() {
			name := phpName(header.Name)
			mobileOrder = append(mobileOrder, name)
			mobile[name] = nil
			if header.Contains != nil {
				mobile[name] = map[string][]string{"matches": header.Contains}
			}
		}
		var directiveTags [][3]string
		for _, d := range directives {
			directiveTags = append(directiveTags, [3]string{d.name, "else" + d.name, "end" + d.name})
		}
		return map[string]any{
			"script_version": ScriptVersion, "version": ScriptVersion, "ua_http_headers": uaNames,
			"mobile_headers": mobile, "mobile_headers_order": mobileOrder, "directive_tags": directiveTags,
		}
	})
}

func renderFixture(t *testing.T, c fixtureCase, detector *Detector) any {
	t.Helper()
	ctx := WithDetector(t.Context(), detector)
	option := goblade.WithContext(ctx)
	source := c.PHP
	if c.Rust != "" {
		source = strings.ReplaceAll(c.Rust, "mobile_detect::", "mobile_detect.")
	}
	if c.Template != "" {
		source = c.Template
	}
	var html string
	var err error
	if c.Views == nil {
		html, err = goblade.New(Option()).RenderString(source, c.Data, option)
	} else {
		views := fstest.MapFS{}
		for name, text := range c.Views {
			views[name+".blade.html"] = &fstest.MapFile{Data: []byte(text)}
		}
		html, err = goblade.New(Option(), goblade.WithLoader(goblade.FSLoader(views))).Render(c.Page, c.Data, option)
	}
	if err != nil {
		return map[string]string{"error": err.Error()}
	}
	return map[string]string{"html": html}
}

func TestPHPDirectives(t *testing.T) {
	runFixtures(t, "directives", func(t *testing.T, c fixtureCase, devices map[string]string) any {
		ua, ok := devices[c.Device]
		if !ok {
			t.Fatalf("unknown fixture device %q", c.Device)
		}
		return renderFixture(t, c, FromUserAgent(ua))
	})
}

func TestPHPDifferences(t *testing.T) {
	runFixtures(t, "differences", func(t *testing.T, c fixtureCase, _ map[string]string) any {
		d := c.detector()
		if c.Template != "" {
			return renderFixture(t, c, d)
		}
		var answers []bool
		for _, call := range c.Calls {
			if len(call) < 2 || call[0] != "is" && call[0] != "magic" {
				t.Fatalf("unexpected call %v", call)
			}
			answers = append(answers, d.Is(call[1]))
		}
		return map[string][]bool{"answers": answers}
	})
}
