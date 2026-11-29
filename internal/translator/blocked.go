package translator

import (
	"fmt"
	"strings"

	"peakroute/internal/config"
)

// nftablesBlocked drops what a blocked device sends through the router (docs/firewall.md, "Blocked devices"). It comes first in the
// forward chain, before established connections are accepted, so that connections already open stop too: nothing the device sends leaves
// its network. What it sends to the router itself is not touched, so the person who blocks their own computer can still unblock it.
func nftablesBlocked(cfg config.NetworkConfig) string {
	var macs []string
	for _, b := range cfg.BlockedDevices {
		// validated already; written to the system only in the one safe form
		if mac, ok := config.NormalizeMAC(b.MAC); ok {
			macs = append(macs, mac)
		}
	}
	if len(macs) == 0 {
		return ""
	}
	return fmt.Sprintf("        ether saddr { %s } counter drop comment \"blocked devices\"\n", strings.Join(macs, ", "))
}
