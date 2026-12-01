package web

import (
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

// The banner stays at the top while the page scrolls under it: a see-through ground lets the page's text print through it.
func TestTheCommitBannerIsNotSeeThrough(t *testing.T) {
	css := asset(t, "static/css/style.css")
	for _, rule := range regexp.MustCompile(`(?m)^\.config-bar(--\w+)?\s*\{[^}]*\}`).FindAllString(css, -1) {
		bg := regexp.MustCompile(`\bbackground(-color)?:\s*([^;]+);`).FindStringSubmatch(rule)
		if bg != nil && !strings.HasSuffix(bg[2], "var(--card-bg)") {
			t.Errorf("the banner's ground is not opaque: %s", rule)
		}
		if bg == nil && !strings.Contains(rule, "--bar-tint:") {
			t.Errorf("a banner rule without a ground or a tint: %s", rule)
		}
	}
}
