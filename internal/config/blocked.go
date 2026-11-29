package config

import (
	"fmt"
	"strings"
	"unicode"
)

// BlockedDevice is a device, by its hardware address, that the router passes nothing on for: not to the internet and not to another local
// network (docs/firewall.md, "Blocked devices"). The address is matched, so a new IP address changes nothing. It can still reach the
// router itself and the devices on its own network, whose traffic never passes the router.
type BlockedDevice struct {
	MAC  string `json:"mac"`            // lower case, colon separated
	Name string `json:"name,omitempty"` // what the device was called when it was blocked: for people only, never written to the system
}

const (
	maxBlocked     = 256
	maxBlockedName = 64
)

// IsBlocked says whether the device with this hardware address is blocked.
func (c NetworkConfig) IsBlocked(mac string) bool {
	for _, b := range c.BlockedDevices {
		if strings.EqualFold(b.MAC, mac) {
			return true
		}
	}
	return false
}

// validateBlocked checks the list. Errors are on "blocked_devices[i].field", or "blocked_devices" for the list as a whole.
func (c NetworkConfig) validateBlocked(add func(field, format string, args ...any)) {
	if len(c.BlockedDevices) > maxBlocked {
		add("blocked_devices", "at most %d devices can be blocked", maxBlocked)
	}
	seen := map[string]bool{}
	for i, b := range c.BlockedDevices {
		field := func(name string) string { return fmt.Sprintf("blocked_devices[%d].%s", i, name) }
		mac, ok := NormalizeMAC(b.MAC)
		switch {
		case !ok:
			add(field("mac"), "%q is not a device hardware address such as 02:11:22:33:44:55", b.MAC)
		case mac != b.MAC:
			add(field("mac"), "must be written as %s", mac)
		case seen[mac]:
			add(field("mac"), "%s is blocked more than once", mac)
		}
		seen[mac] = true
		if len([]rune(b.Name)) > maxBlockedName || strings.IndexFunc(b.Name, unicode.IsControl) >= 0 {
			add(field("name"), "use up to %d characters", maxBlockedName)
		}
	}
}

// diffBlocked reports each device that was blocked or unblocked.
func diffBlocked(active, candidate []BlockedDevice) []Change {
	label := func(b BlockedDevice) string {
		if b.Name != "" {
			return "Block " + b.Name + " (" + b.MAC + ")"
		}
		return "Block " + b.MAC
	}
	was := map[string]bool{}
	for _, b := range active {
		was[b.MAC] = true
	}
	is := map[string]bool{}
	var changes []Change
	for _, b := range candidate {
		is[b.MAC] = true
		if !was[b.MAC] {
			changes = append(changes, Change{Field: "blocked_devices", Label: label(b), Old: "not blocked", New: "blocked"})
		}
	}
	for _, b := range active {
		if !is[b.MAC] {
			changes = append(changes, Change{Field: "blocked_devices", Label: label(b), Old: "blocked", New: "not blocked"})
		}
	}
	return changes
}
