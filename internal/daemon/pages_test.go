package daemon

import (
	"html/template"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"peakroute/web"
)

func render(t *testing.T, page string, data map[string]any) string {
	t.Helper()
	tmpl, err := template.ParseFS(web.Files, "templates/*")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := tmpl.ExecuteTemplate(&b, page, data); err != nil {
		t.Fatalf("%s: %v", page, err)
	}
	return b.String()
}

// apViews are the views an access point's menu reaches.
var apViews = []string{"ap-home", "wireless", "settings", "ap", "admins", "certificates", "backup", "updates", "logs", "diagnostics"}

// routerViews are the views a router's menu reaches: every address (#dhcp-server) that ever opened a page still does.
var routerViews = []string{"overview", "dhcp", "dhcp-server", "wireless", "internet", "ddns", "networks", "network-physical", "dns", "routes",
	"netdevices", "firewall-rules", "firewall-forwards", "firewall-connections", "firewall-log", "vpn", "settings", "admins", "certificates",
	"backup", "updates", "ap", "diagnostics", "logs"}

// view is the part of the dashboard that is one view (up to the next one).
func view(t *testing.T, page, name string) string {
	t.Helper()
	start := strings.Index(page, `<div id="view-`+name+`"`)
	if start < 0 {
		t.Fatalf("no view %s", name)
	}
	rest := page[start+1:]
	if end := strings.Index(rest, `<div id="view-`); end >= 0 {
		rest = rest[:end]
	}
	return rest
}

// dashboard is the dashboard as a build in a mode serves it, under the name that build really shows.
func dashboard(t *testing.T, mode string, apOnly bool) string {
	t.Helper()
	product := (&Core{APOnly: apOnly}).product()
	return render(t, "dashboard.html", map[string]any{"SystemMode": mode, "CSRFToken": "x", "Username": "u", "Product": product, "APOnly": apOnly})
}

var pageLink = regexp.MustCompile(`<a href="#([a-z/-]+)"[^>]*\bdata-view="([a-z-]+)"[^>]*>(?s:(.*?))</a>`)

// links are the "address label" of every page link in a part of the page.
func links(part string) []string {
	var out []string
	for _, m := range pageLink.FindAllStringSubmatch(part, -1) {
		out = append(out, m[1]+" "+strings.TrimSpace(m[3]))
	}
	return out
}

// The menu reaches the pages the device has and no others, and a page of a section shows that section's pages as its tabs, under the
// section's name: the same list the menu searches.
func TestTheMenuAndTheTabs(t *testing.T) {
	for _, c := range []struct {
		mode   string
		apOnly bool
		views  []string
	}{{"ROUTER", false, routerViews}, {"AP", true, apViews}, {"AP", false, apViews}} {
		page := dashboard(t, c.mode, c.apOnly)
		_, menu, ok := strings.Cut(page, `<nav class="nav-menu" id="sidebar-nav"`)
		menu, _, ok2 := strings.Cut(menu, `<div class="sidebar-bottom">`)
		if !ok || !ok2 {
			t.Fatal("no menu")
		}
		reached := map[string]bool{}
		for _, m := range pageLink.FindAllStringSubmatch(menu, -1) {
			reached[m[2]] = true
			if address, _, _ := strings.Cut(m[1], "/"); address != m[2] {
				t.Errorf("%s: the link #%s says it opens %s", c.mode, m[1], m[2])
			}
		}
		want := slices.Clone(c.views)
		slices.Sort(want)
		if got := slices.Sorted(maps.Keys(reached)); !slices.Equal(got, want) {
			t.Errorf("%s: the menu reaches %v, not %v", c.mode, got, want)
		}

		tabbed := map[string]bool{}
		for _, section := range strings.Split(menu, `<div class="nav-section">`)[1:] {
			name := regexp.MustCompile(`<span class="nav-label">([^<]+)</span>`).FindStringSubmatch(section)
			if name == nil {
				t.Fatalf("%s: a section without a name", c.mode)
			}
			_, pages, ok := strings.Cut(section, `<div class="nav-pages">`)
			if !ok {
				continue
			}
			listed := links(pages)
			for _, m := range pageLink.FindAllStringSubmatch(pages, -1) {
				v := view(t, page, m[2])
				tabbed[m[2]] = true
				_, tabs, ok := strings.Cut(v, `<nav class="tabs"`)
				tabs, _, ok2 := strings.Cut(tabs, "</nav>")
				if !ok || !ok2 {
					t.Errorf("%s: view %s has no tabs", c.mode, m[2])
					continue
				}
				if got := links(tabs); !slices.Equal(got, listed) {
					t.Errorf("%s: view %s has the tabs %v, the menu lists %v", c.mode, m[2], got, listed)
				}
				if !strings.Contains(v, "<h1>"+name[1]+"</h1>") {
					t.Errorf("%s: view %s is not headed %q", c.mode, m[2], name[1])
				}
			}
		}
		for _, v := range c.views {
			if !tabbed[v] && strings.Contains(view(t, page, v), `<nav class="tabs"`) {
				t.Errorf("%s: view %s has tabs but is not listed under a menu entry", c.mode, v)
			}
		}
		for _, m := range regexp.MustCompile(`data-goto="([a-z-]+)"`).FindAllStringSubmatch(page, -1) {
			view(t, page, m[1])
		}
	}

	router := dashboard(t, "ROUTER", false)
	if !strings.Contains(router, `<a href="#netdevices" data-view="netdevices">SNMP/Watched Devices</a>`) || strings.Contains(router, "Network devices") {
		t.Error("the watched devices' page is not named SNMP/Watched Devices")
	}
	// the Internet page's tabs: each card says on which of them it is
	for _, tab := range []string{"status", "connection", "queue"} {
		if !regexp.MustCompile(`data-tab="[a-z ]*\b` + tab + `\b`).MatchString(view(t, router, "internet")) {
			t.Errorf("nothing is on the Internet page's %s tab", tab)
		}
	}
}

// The pages call the device what it is: Frostline AP and an access point in the access point build (and an access point in the
// router's access point mode), a router otherwise.
func TestThePagesNameTheDevice(t *testing.T) {
	ap := dashboard(t, "AP", true)
	for _, want := range []string{"<title>Frostline AP — Dashboard</title>", `class="brand-title">Frostline AP<`, "this access point&rsquo;s web interface",
		"set this access point up again", "the network this access point is part of", "how it joins the network that another router runs"} {
		if !strings.Contains(ap, want) {
			t.Errorf("the AP build's dashboard lacks %q", want)
		}
	}
	// the router's own views are in the page too, unreachable from an access point's menu: only the views it has are read
	var shown strings.Builder
	for _, v := range apViews {
		shown.WriteString(view(t, ap, v))
	}
	for _, not := range []string{"this router", "the router", "your Local Networks", "Whether this device is a router", "certificates of the VPN", "Firewall, Logs"} {
		if strings.Contains(shown.String(), not) {
			t.Errorf("the AP build's dashboard says %q", not)
		}
	}
	if modeAP := dashboard(t, "AP", false); !strings.Contains(modeAP, "set this access point up again") || !strings.Contains(modeAP, "Whether this device is a router") {
		t.Error("the router in access point mode: the device is an access point and the mode can still be switched")
	}
	router := dashboard(t, "ROUTER", false)
	for _, want := range []string{`class="brand-title">Frostline OS<`, "this router&rsquo;s web interface", "your Local Networks", "certificates of the VPN"} {
		if !strings.Contains(router, want) {
			t.Errorf("the router's dashboard lacks %q", want)
		}
	}

	if w := render(t, "first_run.html", map[string]any{"Product": "Frostline AP", "APOnly": true}); !strings.Contains(w, "Set up this access point") || strings.Contains(w, "router") {
		t.Error("the AP build's wizard page still names a router")
	}
	if w := render(t, "login.html", map[string]any{"Product": (&Core{APOnly: true}).product()}); !strings.Contains(w, "<h1>Frostline AP</h1>") {
		t.Error("the AP build's login page is not named Frostline AP")
	}
}
