package accounts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A device whose files were first changed under an old image: it has an administrator and a service user whose id a newer image gives to
// another one.
const (
	devicePasswd  = "root:x:0:0:root:/root:/bin/bash\ndnsmasq:x:999:65534::/var/lib/misc:/usr/sbin/nologin\nalec:x:1000:1000::/home/alec:/bin/bash\n"
	deviceGroup   = "root:x:0:\nadm:x:4:\nsudo:x:27:alec\nnogroup:x:65534:\nalec:x:1000:\n"
	deviceShadow  = "root:!*:20000:0:99999:7:::\ndnsmasq:!:20000::::::\nalec:$y$secret:20000:0:99999:7:::\n"
	deviceGshadow = "root:*::\nadm:*::\nsudo:*::alec\nnogroup:*::\nalec:!::\n"

	imagePasswd = "root:x:0:0:root:/root:/bin/bash\n_lldpd:x:999:996::/run/lldpd:/usr/sbin/nologin\ndnsmasq:x:998:65534::/var/lib/misc:/usr/sbin/nologin\n" +
		"helper:x:997:65534:Helper,,,:/nonexistent:/usr/sbin/nologin\nbuilder:x:1001:65534::/home/builder:/bin/sh\n"
	imageGroup = "root:x:0:\nadm:x:4:_lldpd,dnsmasq\nsudo:x:27:\nssl-cert:x:998:dnsmasq,ghost\n_lldpd:x:996:\nnogroup:x:65534:\nbuilder:x:1001:\n"
)

func lab(t *testing.T, files map[string]string) (image, etc string) {
	t.Helper()
	image, etc = t.TempDir(), t.TempDir()
	for name, content := range files {
		dir, base := etc, name
		if rest, ok := strings.CutPrefix(name, "image/"); ok {
			dir, base = image, rest
		}
		mode := os.FileMode(0644)
		if strings.HasSuffix(base, "shadow") {
			mode = 0640
		}
		p := filepath.Join(dir, base)
		if err := os.WriteFile(p, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		os.Chmod(p, mode)
	}
	return image, etc
}

func full() map[string]string {
	return map[string]string{"passwd": devicePasswd, "group": deviceGroup, "shadow": deviceShadow, "gshadow": deviceGshadow,
		"image/passwd": imagePasswd, "image/group": imageGroup}
}

func content(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTheImagesNewSystemAccountsAreAddedAndNothingElseChanges(t *testing.T) {
	image, etc := lab(t, full())
	added, err := Merge(image, etc)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(added.Users, " ") != "_lldpd helper" || strings.Join(added.Groups, " ") != "ssl-cert _lldpd" {
		t.Fatalf("%+v", added)
	}
	// _lldpd's id is dnsmasq's here, so it gets another one, not the one helper keeps; its group is found by name
	want := map[string]string{
		"passwd":  devicePasswd + "_lldpd:x:998:996::/run/lldpd:/usr/sbin/nologin\nhelper:x:997:65534:Helper,,,:/nonexistent:/usr/sbin/nologin\n",
		"group":   "root:x:0:\nadm:x:4:_lldpd\nsudo:x:27:alec\nnogroup:x:65534:\nalec:x:1000:\nssl-cert:x:998:dnsmasq\n_lldpd:x:996:\n",
		"shadow":  deviceShadow + "_lldpd:!*:::::::\nhelper:!*:::::::\n",
		"gshadow": "root:*::\nadm:*::_lldpd\nsudo:*::alec\nnogroup:*::\nalec:!::\nssl-cert:!::dnsmasq\n_lldpd:!::\n",
	}
	for name, w := range want {
		if got := content(t, etc, name); got != w {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got, w)
		}
	}
	for name, mode := range map[string]os.FileMode{"passwd": 0644, "group": 0644, "shadow": 0640, "gshadow": 0640} {
		if info, _ := os.Stat(filepath.Join(etc, name)); info.Mode().Perm() != mode {
			t.Errorf("%s: mode %o", name, info.Mode().Perm())
		}
	}
	if left, _ := filepath.Glob(filepath.Join(etc, ".*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}

	before, _ := os.Stat(filepath.Join(etc, "passwd"))
	again, err := Merge(image, etc)
	after, _ := os.Stat(filepath.Join(etc, "passwd"))
	if err != nil || len(again.Users)+len(again.Groups) != 0 || !os.SameFile(before, after) {
		t.Errorf("a second start changes something: %+v %v", again, err)
	}
}

// A device that has made no account of its own sees the new image's files themselves: nothing is written, so its /etc stays untouched.
func TestNothingIsWrittenWhenNothingIsMissing(t *testing.T) {
	files := full()
	files["passwd"], files["group"] = imagePasswd, imageGroup
	image, etc := lab(t, files)
	before, _ := os.Stat(filepath.Join(etc, "group"))
	added, err := Merge(image, etc)
	after, _ := os.Stat(filepath.Join(etc, "group"))
	if err != nil || len(added.Users)+len(added.Groups) != 0 || !os.SameFile(before, after) || content(t, etc, "shadow") != deviceShadow {
		t.Fatalf("%+v %v", added, err)
	}
}

func TestAStartCutShortIsFinishedAtTheNextOne(t *testing.T) {
	image, etc := lab(t, full())
	if _, err := Merge(image, etc); err != nil {
		t.Fatal(err)
	}
	group, shadow := content(t, etc, "group"), content(t, etc, "shadow")
	os.WriteFile(filepath.Join(etc, "passwd"), []byte(devicePasswd), 0644) // the last file was never replaced
	added, err := Merge(image, etc)
	if err != nil || strings.Join(added.Users, " ") != "_lldpd helper" || len(added.Groups) != 0 {
		t.Fatalf("%+v %v", added, err)
	}
	if content(t, etc, "group") != group || content(t, etc, "shadow") != shadow {
		t.Errorf("lines were added twice:\n%s%s", content(t, etc, "group"), content(t, etc, "shadow"))
	}
}

func TestAnOlderImageWithNoCopyOfItsAccountsIsLeftAlone(t *testing.T) {
	files := full()
	delete(files, "image/passwd")
	delete(files, "image/group")
	image, etc := lab(t, files)
	if added, err := Merge(image, etc); err != nil || len(added.Users)+len(added.Groups) != 0 || content(t, etc, "passwd") != devicePasswd {
		t.Fatalf("%+v %v", added, err)
	}
}

func TestMissingShadowFilesAreNotMade(t *testing.T) {
	files := full()
	delete(files, "shadow")
	delete(files, "gshadow")
	image, etc := lab(t, files)
	if _, err := Merge(image, etc); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"shadow", "gshadow"} {
		if _, err := os.Stat(filepath.Join(etc, name)); err == nil {
			t.Errorf("%s was made", name)
		}
	}
}

func TestAUserWhoseGroupNameIsAPersonsIsNotPutInIt(t *testing.T) {
	files := full()
	files["passwd"] += "_lldpd2:x:1002:1002::/home/x:/bin/sh\n"
	files["group"] += "_lldpd:x:1002:\n" // a person's group has the name the image's service wants
	image, etc := lab(t, files)
	added, err := Merge(image, etc)
	if err == nil || !strings.Contains(err.Error(), "_lldpd") || strings.Join(added.Users, " ") != "helper" {
		t.Fatalf("%+v %v", added, err)
	}
	if strings.Contains(content(t, etc, "passwd"), "\n_lldpd:") {
		t.Error("the user was added")
	}
}

func TestBrokenDeviceFilesAreNotTouched(t *testing.T) {
	files := full()
	files["passwd"] = ""
	image, etc := lab(t, files)
	if _, err := Merge(image, etc); err == nil || content(t, etc, "group") != deviceGroup {
		t.Fatalf("%v", err)
	}
}
