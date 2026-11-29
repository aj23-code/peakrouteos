package image

import (
	"os"
	"strings"
	"testing"
)

// Both images keep a copy of their accounts after the last package is installed, and start the unit that adds the new ones to a device's.
func TestBothImagesKeepTheirAccountsAndMergeThemAtEveryStart(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	unit := read("overlay/etc/systemd/system/peakroute-accounts.service")
	for _, want := range []string{"ExecStart=/usr/lib/peakroute/peakroute -merge-accounts", "DefaultDependencies=no",
		"Before=systemd-sysusers.service systemd-tmpfiles-setup.service sysinit.target", "WantedBy=sysinit.target"} {
		if !strings.Contains(unit, want) {
			t.Errorf("the unit lacks %q", want)
		}
	}
	for _, script := range []string{"../buildImage.sh", "../buildImageU6Plus.sh"} {
		s := read(script)
		copied := strings.Index(s, `"${ROOTFS_DIR}/usr/lib/peakroute/accounts/passwd"`)
		if copied < 0 || !strings.Contains(s, `"${ROOTFS_DIR}/usr/lib/peakroute/accounts/group"`) {
			t.Errorf("%s keeps no copy of the accounts", script)
		}
		if last := strings.LastIndex(s, "apt-get install"); copied < last {
			t.Errorf("%s copies the accounts before a package is installed", script)
		}
		if !strings.Contains(s, "systemctl enable peakroute.service peakroute-accounts.service ") {
			t.Errorf("%s does not enable the unit", script)
		}
	}
}
