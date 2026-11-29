package devices

import (
	"context"
	"strings"
	"time"
)

// Runner runs a program and returns what it printed.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (string, error)
}

// Cutter ends the connections a device already has open when it is blocked. The firewall drops what the device sends from the moment the
// block is applied, but answers to its open connections would still reach it until they time out, so those are taken out of the kernel's
// connection table. It does so for the first few rounds a device is seen blocked (the rules may be a moment behind the configuration), and
// not afterwards: the device may still be talking to the router itself.
type Cutter struct {
	Blocked   func() []string // the hardware addresses blocked now
	Addresses func(ctx context.Context) map[string][]string
	Exec      Runner
	Every     time.Duration // 5 s when 0

	left map[string]int // rounds still to do, by hardware address
}

const cutRounds = 3

// Round looks at what is blocked and ends the open connections of the devices newly blocked.
func (c *Cutter) Round(ctx context.Context) {
	if c.left == nil {
		c.left = map[string]int{}
	}
	now := map[string]bool{}
	var todo []string
	for _, mac := range c.Blocked() {
		mac = strings.ToLower(mac)
		now[mac] = true
		if _, seen := c.left[mac]; !seen {
			c.left[mac] = cutRounds
		}
		if c.left[mac] > 0 {
			todo = append(todo, mac)
		}
	}
	for mac := range c.left {
		if !now[mac] {
			delete(c.left, mac) // unblocked: blocked again later, it is cut again
		}
	}
	if len(todo) == 0 {
		return
	}
	addrs := c.Addresses(ctx)
	for _, mac := range todo {
		for _, ip := range addrs[mac] {
			if !strings.Contains(ip, ".") {
				continue
			}
			// the connections it opened, and those opened to it (a forwarded port). The program fails when there are none: not an error.
			_, _ = c.Exec.Run(ctx, "conntrack", "-D", "-s", ip)
			_, _ = c.Exec.Run(ctx, "conntrack", "-D", "--reply-src", ip)
		}
		c.left[mac]--
	}
}

// Run does a round now and then every Every, until ctx ends.
func (c *Cutter) Run(ctx context.Context) {
	every := c.Every
	if every <= 0 {
		every = 5 * time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		c.Round(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
