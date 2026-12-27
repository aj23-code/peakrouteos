package web

import (
	"io/fs"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func asset(t *testing.T, name string) string {
	t.Helper()
	b, err := Files.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A table whose header has fewer or more cells than its rows leaves the header band and the row lines short of the card's edge. The rows
// the scripts draw are as wide as the "Loading" or "nothing here" row, which spans the table.
func TestATablesPlaceholderRowIsAsWideAsItsHeader(t *testing.T) {
	page := asset(t, "templates/dashboard.html")
	tables := regexp.MustCompile(`(?s)<table\b.*?</table>`).FindAllString(page, -1)
	header := regexp.MustCompile(`<th\b[^>]*>`)
	span := regexp.MustCompile(`colspan="(\d+)"[^>]*class="table-placeholder"`)
	checked := 0
	for _, table := range tables {
		head, body, ok := strings.Cut(table, "</thead>")
		if !ok {
			continue
		}
		for _, m := range span.FindAllStringSubmatch(body, -1) {
			checked++
			if n, _ := strconv.Atoi(m[1]); n != len(header.FindAllString(head, -1)) {
				t.Errorf("a row spans %d columns under %d headers:\n%s", n, len(header.FindAllString(head, -1)), head)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no table was checked")
	}
}

// The scripts draw these tables' rows, so their width is checked against the header here: the cells of the row the script builds.
func TestTheClientTablesHaveACellForEveryHeader(t *testing.T) {
	page := asset(t, "templates/dashboard.html")
	for _, c := range []struct {
		body, script, from, to string
	}{
		{"all-clients-table-body", "static/scripts/leases.js", "redraw(tbody, leases.map(c => `", "`).join(''));"},
		{"top-clients-table-body", "static/scripts/telemetry.js", "tbody.innerHTML = topClients.map(c => `", "`).join('');"},
	} {
		before, _, ok := strings.Cut(page, `<tbody id="`+c.body+`"`)
		if !ok {
			t.Fatalf("no table %s", c.body)
		}
		headers := strings.Count(before[strings.LastIndex(before, "<thead>"):], "<th") - 1 // "<thead" counts as one
		script := asset(t, c.script)
		_, row, ok := strings.Cut(script, c.from)
		row, _, ok2 := strings.Cut(row, c.to)
		if !ok || !ok2 {
			t.Fatalf("%s: the row was not found", c.script)
		}
		// nameCell and removeCell draw a cell of their own
		cells := strings.Count(row, "<td") + strings.Count(row, "${nameCell(c)}") + strings.Count(row, "${removeCell(c)}")
		if cells != headers {
			t.Errorf("%s: %d cells under %d headers", c.body, cells, headers)
		}
	}
}

// The banner stays at the top while the page scrolls under it: a see-through ground lets the page's text print through it. Every look's
// panes are translucent, so the banner stands on --solid, which no look may make see-through.
func TestTheCommitBannerIsNotSeeThrough(t *testing.T) {
	css := asset(t, "static/css/style.css")
	rules := regexp.MustCompile(`(?m)^\.config-bar(--\w+)?\s*\{[^}]*\}`).FindAllString(css, -1)
	if len(rules) < 7 {
		t.Fatalf("the banner and its six states: %d rules found", len(rules))
	}
	for _, rule := range rules {
		bg := regexp.MustCompile(`\bbackground(-color)?:\s*([^;]+);`).FindStringSubmatch(rule)
		if bg != nil && !strings.HasSuffix(bg[2], "var(--solid)") {
			t.Errorf("the banner's ground is not opaque: %s", rule)
		}
		if bg == nil && !strings.Contains(rule, "--bar-tint:") {
			t.Errorf("a banner rule without a ground or a tint: %s", rule)
		}
	}
	solids := regexp.MustCompile(`(?m)^\s*--solid:\s*([^;]+);`).FindAllStringSubmatch(css, -1)
	if len(solids) != 2 {
		t.Fatalf("--solid is set for the dark and the light look: %d found", len(solids))
	}
	for _, m := range solids {
		if !regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(m[1]) {
			t.Errorf("--solid can be seen through: %s", m[1])
		}
	}
}

// The charts are drawn on a canvas with colours the stylesheet names: one that a look lacks is drawn black.
func TestBothLooksNameEveryChartColour(t *testing.T) {
	css := asset(t, "static/css/style.css")
	used := regexp.MustCompile(`of\('([a-z-]+)'\)`).FindAllStringSubmatch(asset(t, "static/scripts/theme.js"), -1)
	if len(used) == 0 {
		t.Fatal("no chart colour was found in theme.js")
	}
	for _, look := range []string{":root {", `:root[data-theme="light"] {`} {
		_, rest, ok := strings.Cut(css, look)
		block, _, ok2 := strings.Cut(rest, "\n}")
		if !ok || !ok2 {
			t.Fatalf("no %s", look)
		}
		for _, m := range used {
			if !strings.Contains(block, "--chart-"+m[1]+":") {
				t.Errorf("%s lacks --chart-%s", look, m[1])
			}
		}
	}
}

// Where the system asks for less transparency the panes are solid. The light look's rules are more specific than a bare :root, so the
// fallback names it too, and comes after it.
func TestLessTransparencyIsAnsweredInBothLooks(t *testing.T) {
	css := asset(t, "static/css/style.css")
	before, fallback, ok := strings.Cut(css, "@media (prefers-reduced-transparency: reduce)")
	if !ok || !strings.Contains(before, `:root[data-theme="light"] {`) {
		t.Fatal("no fallback after the light look")
	}
	for _, want := range []string{":root, :root[data-theme] {", "--card-bg: var(--solid)", "--glass: var(--solid)", "--chrome: var(--solid)",
		"--dialog-bg: var(--solid)", "backdrop-filter: none !important"} {
		if !strings.Contains(fallback, want) {
			t.Errorf("the fallback lacks %q", want)
		}
	}
}

// every text file of the web interface, by name (images are not text: their bytes would match the text checks by chance)
func allAssets(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := fs.WalkDir(Files, ".", func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !strings.HasSuffix(name, ".png") {
			out[name] = asset(t, name)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// People read the new name. What the old one still names (lower case: folders, file names, the tags the scripts read) stays.
func TestThePagesDoNotShowTheOldName(t *testing.T) {
	for name, body := range allAssets(t) {
		if strings.Contains(body, "PeakRoute") {
			t.Errorf("%s still says PeakRoute", name)
		}
	}
}

// The icons are line drawings in the text's colour, not emoji.
func TestThePagesUseNoEmoji(t *testing.T) {
	for name, body := range allAssets(t) {
		if strings.Contains(body, `\u{1F`) || strings.ContainsFunc(body, func(r rune) bool { return r >= 0x1F000 || r == 0xFE0F }) {
			t.Errorf("%s has an emoji", name)
		}
	}
}

// Every page picks its look before it is drawn, offers the switch, and loads scripts of its own only (the content security policy).
func TestEveryPageHasTheLookSwitch(t *testing.T) {
	for _, name := range []string{"templates/dashboard.html", "templates/login.html", "templates/first_run.html"} {
		page := asset(t, name)
		head, body, ok := strings.Cut(page, "</head>")
		if !ok || !strings.Contains(head, `<script src="/static/scripts/theme.js"></script>`) {
			t.Errorf("%s does not load theme.js in its head", name)
		}
		if !strings.Contains(body, `id="theme-toggle"`) {
			t.Errorf("%s has no switch for the look", name)
		}
		for _, tag := range regexp.MustCompile(`<script\b[^>]*>`).FindAllString(page, -1) {
			if !strings.Contains(tag, `src="/static/scripts/`) {
				t.Errorf("%s: %s", name, tag)
			}
		}
	}
}
