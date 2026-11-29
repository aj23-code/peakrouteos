package translator

import (
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"peakroute/internal/config"
)

func TestBlockedDevicesAreDroppedFirstInTheForwardChainAndNowhereElse(t *testing.T) {
	cfg := routerCfg()
	nft := func() string {
		d, err := Render(cfg, "ROUTER")
		if err != nil {
			t.Fatal(err)
		}
		a, _ := hasArtifact(d, PathNftables)
		return string(a.Content)
	}
	if strings.Contains(nft(), "ether saddr") {
		t.Fatal("something is blocked with nothing blocked")
	}
	cfg.BlockedDevices = []config.BlockedDevice{{MAC: "a8:bb:cc:00:00:01", Name: `"; flush ruleset`}, {MAC: "a8:bb:cc:00:00:02"}}
	out := nft()
	rule := `ether saddr { a8:bb:cc:00:00:01, a8:bb:cc:00:00:02 } counter drop comment "blocked devices"`
	at := strings.Index(out, rule)
	forward := strings.Index(out, "chain forward {")
	if strings.Count(out, rule) != 1 || at < forward || at > forward+strings.Index(out[forward:], "ct state established,related accept") {
		t.Fatalf("the drop must come first in the forward chain:\n%s", out)
	}
	if strings.Contains(out, "flush ruleset\"") || strings.Count(out, "flush ruleset") != 1 {
		t.Error("a device's name reached the firewall file")
	}
}

func TestABlockedDeviceReachesNothingThroughTheRouterInTheRealKernel(t *testing.T) {
	const name = "TestABlockedDeviceReachesNothingThroughTheRouterInTheRealKernel"
	if os.Getenv(envRouter) != "1" {
		for _, tool := range []string{"unshare", "nsenter", "nft", "ip", "ping"} {
			if _, err := exec.LookPath(tool); err != nil {
				t.Skipf("no %s", tool)
			}
		}
		if out, err := exec.Command("unshare", "-rn", "true").CombinedOutput(); err != nil {
			t.Skipf("no user and network namespaces here: %v %s", err, out)
		}
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("unshare", "-rn", exe, "-test.run=^"+name+"$", "-test.v")
		cmd.Env = append(os.Environ(), envRouter+"=1")
		out, err := cmd.CombinedOutput()
		if strings.Contains(string(out), "--- SKIP") && !strings.Contains(string(out), "--- FAIL") {
			t.Skipf("%s", out)
		}
		if err != nil || strings.Contains(string(out), "--- FAIL") {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}

	lab := newFwLab(t)
	lab.listen("server", "tcp 80 udp 53")
	lab.listen("lan", "tcp 5000")
	ln, err := net.Listen("tcp", ":8443") // the router's own web interface
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Write([]byte("hi"))
			c.Close()
		}
	}()
	mac := regexp.MustCompile(`link/ether ([0-9a-f:]{17})`).FindStringSubmatch(lab.in("lan", "ip", "-o", "link", "show", "p1"))
	if mac == nil {
		t.Fatal("no hardware address")
	}
	forward := config.PortForward{ID: "pf1", Name: "in", Protocol: "tcp", ExternalPorts: "5000", ToIP: "192.168.1.50"}
	open := fwConfig(nil, forward)
	blocked := fwConfig(nil, forward)
	blocked.BlockedDevices = []config.BlockedDevice{{MAC: mac[1]}}

	lab.apply(open)
	lab.expect("before: to the internet", lab.dial("lan", "tcp", "203.0.113.2:80"), "ok")
	lab.expect("before: forwarded from the internet", lab.dial("server", "tcp", "203.0.113.1:5000"), "ok")

	// a conversation that is already open when the device is blocked stops too
	ping := exec.Command("nsenter", "-t", strconv.Itoa(lab.pids["lan"]), "-n", "ping", "-i", "0.2", "-c", "20", "-W", "1", "203.0.113.2")
	var got strings.Builder
	ping.Stdout = &got
	if err := ping.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	lab.apply(blocked)
	ping.Wait()
	m := regexp.MustCompile(`(\d+) received`).FindStringSubmatch(got.String())
	if m == nil {
		t.Fatalf("ping: %s", got.String())
	}
	if n, _ := strconv.Atoi(m[1]); n == 0 || n > 10 {
		t.Errorf("a ping that was running when the device was blocked got %d of 20 answers", n)
	}

	lab.expect("blocked: to the internet", lab.dial("lan", "tcp", "203.0.113.2:80"), "timeout")
	lab.expect("blocked: DNS outside", lab.dial("lan", "udp", "203.0.113.2:53"), "timeout")
	lab.expect("blocked: forwarded from the internet", lab.dial("server", "tcp", "203.0.113.1:5000"), "timeout")
	lab.expect("blocked: the router itself, so that it can be unblocked", lab.dial("lan", "tcp", "192.168.1.1:8443"), "ok")
	lab.expect("another device is not touched", lab.dial("guest", "tcp", "203.0.113.2:80"), "ok")

	lab.apply(open)
	lab.expect("unblocked", lab.dial("lan", "tcp", "203.0.113.2:80"), "ok")
}
