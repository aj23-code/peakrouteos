// Package accounts adds to a device the system accounts that a newer image brought.
//
// /etc is an overlay (docs/updates.md, section 2): once an account has been made on a device, its upper layer holds passwd, group, shadow
// and gshadow, and they hide the ones of every later slot. A package that a newer image adds would then have no user to run as. The image
// keeps a copy of its passwd and group outside /etc (ImageDir), and at every start what is missing is added to the device's own files.
//
// It only ever adds: system users and groups the device has no entry for by name, with their passwords locked. An entry the device has is
// never changed or removed, so ids stay what they were; a new account whose id the image wants is taken gets another one.
package accounts

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"peakroute/internal/fsutil"
)

const (
	// ImageDir holds the image's own passwd and group (the build writes them).
	ImageDir = "/usr/lib/peakroute/accounts"
	// EtcDir is where the device's account files are.
	EtcDir = "/etc"

	nobody      = 65534
	systemFirst = 100 // where the search for a free system id ends
	systemLast  = 999
)

// the fields of each file's lines (passwd(5), group(5)); shadow and gshadow are only looked up and added to
const (
	userFields, userID, userGroup      = 7, 2, 3
	groupFields, groupID, groupMembers = 4, 2, 3
)

// Added says which accounts a merge added.
type Added struct {
	Users, Groups []string
}

// table is an account file: its lines as fields split at ':', in the file's order.
type table struct {
	name    string
	lines   [][]string
	present bool
	changed bool
}

func read(dir, name string) (*table, error) {
	t := &table{name: name}
	b, err := os.ReadFile(filepath.Join(dir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return t, nil
	}
	if err != nil {
		return nil, err
	}
	t.present = true
	if s := strings.TrimSuffix(string(b), "\n"); s != "" {
		for _, l := range strings.Split(s, "\n") {
			t.lines = append(t.lines, strings.Split(l, ":"))
		}
	}
	return t, nil
}

func (t *table) find(name string) []string {
	for _, l := range t.lines {
		if l[0] == name {
			return l
		}
	}
	return nil
}

func (t *table) add(fields ...string) {
	t.lines = append(t.lines, fields)
	t.changed = true
}

func (t *table) bytes() []byte {
	var b strings.Builder
	for _, l := range t.lines {
		b.WriteString(strings.Join(l, ":"))
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

func (t *table) used(field int) map[int]bool {
	m := map[int]bool{}
	for _, l := range t.lines {
		if len(l) > field {
			if n, err := strconv.Atoi(l[field]); err == nil {
				m[n] = true
			}
		}
	}
	return m
}

// systemEntries are the image's lines that are system accounts, with their ids.
func (t *table) systemEntries(fields, idField int) (out [][]string) {
	for _, l := range t.lines {
		if len(l) != fields || l[0] == "" || strings.ContainsAny(l[0][:1], "#+-") {
			continue
		}
		if n, err := strconv.Atoi(l[idField]); err == nil && ((n >= 0 && n <= systemLast) || n == nobody) {
			out = append(out, l)
		}
	}
	return out
}

// assign gives every new entry an id: the image's where it is free, otherwise the highest free system id. The ones that can keep theirs
// are settled first, so that a replacement never takes an id another new entry is about to use.
func assign(missing [][]string, idField int, used map[int]bool) (map[string]string, error) {
	ids := map[string]string{}
	var moved []string
	for _, l := range missing {
		n, _ := strconv.Atoi(l[idField])
		if used[n] {
			moved = append(moved, l[0])
			continue
		}
		used[n] = true
		ids[l[0]] = l[idField]
	}
	next := systemLast
	for _, name := range moved {
		for next >= systemFirst && used[next] {
			next--
		}
		if next < systemFirst {
			return nil, fmt.Errorf("no system id is free for %s", name)
		}
		used[next] = true
		ids[name] = strconv.Itoa(next)
	}
	return ids, nil
}

// addMember lists user among the members in the line's field, once.
func addMember(t *table, line []string, field int, user string) {
	if len(line) <= field {
		return
	}
	members := splitMembers(line[field])
	if !slices.Contains(members, user) {
		line[field] = strings.Join(append(members, user), ",")
		t.changed = true
	}
}

func splitMembers(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// Merge adds to the account files in etcDir the system users and groups that the image's in imageDir have and they lack. A system with no
// copy of the image's files (an older image, development) is left alone.
func Merge(imageDir, etcDir string) (Added, error) {
	var added Added
	files := map[string]*table{}
	for key, at := range map[string][2]string{
		"imagePasswd": {imageDir, "passwd"}, "imageGroup": {imageDir, "group"},
		"passwd": {etcDir, "passwd"}, "group": {etcDir, "group"}, "shadow": {etcDir, "shadow"}, "gshadow": {etcDir, "gshadow"},
	} {
		t, err := read(at[0], at[1])
		if err != nil {
			return added, err
		}
		files[key] = t
	}
	imagePasswd, imageGroup := files["imagePasswd"], files["imageGroup"]
	passwd, group, shadow, gshadow := files["passwd"], files["group"], files["shadow"], files["gshadow"]
	if !imagePasswd.present || !imageGroup.present {
		return added, nil
	}
	if passwd.find("root") == nil || group.find("root") == nil {
		return added, fmt.Errorf("%s has no usable passwd and group files: nothing is changed", etcDir)
	}

	var newGroups [][]string
	for _, g := range imageGroup.systemEntries(groupFields, groupID) {
		if group.find(g[0]) == nil {
			newGroups = append(newGroups, g)
		}
	}
	gids, err := assign(newGroups, groupID, group.used(groupID))
	if err != nil {
		return added, err
	}
	for _, g := range newGroups {
		group.add(g[0], g[1], gids[g[0]], "")
		if gshadow.present && gshadow.find(g[0]) == nil {
			gshadow.add(g[0], "!", "", "")
		}
		added.Groups = append(added.Groups, g[0])
	}

	// a user's own group, by the name the image knows its id under, then the device's id for that name
	deviceGroupOf := func(u []string) (string, bool) {
		for _, g := range imageGroup.lines {
			if len(g) == groupFields && g[groupID] == u[userGroup] {
				if d := group.find(g[0]); d != nil && len(d) == groupFields {
					n, err := strconv.Atoi(d[groupID])
					return d[groupID], err == nil && (n <= systemLast || n == nobody)
				}
			}
		}
		return "", false
	}
	var newUsers [][]string
	var unplaced []string
	for _, u := range imagePasswd.systemEntries(userFields, userID) {
		if passwd.find(u[0]) != nil {
			continue
		}
		if _, ok := deviceGroupOf(u); !ok {
			unplaced = append(unplaced, u[0])
			continue
		}
		newUsers = append(newUsers, u)
	}
	uids, err := assign(newUsers, userID, passwd.used(userID))
	if err != nil {
		return added, err
	}
	isNew := map[string]bool{}
	for _, u := range newUsers {
		gid, _ := deviceGroupOf(u)
		line := slices.Clone(u)
		line[1], line[userID], line[userGroup] = "x", uids[u[0]], gid
		passwd.add(line...)
		if shadow.present && shadow.find(u[0]) == nil {
			shadow.add(u[0], "!*", "", "", "", "", "", "", "")
		}
		isNew[u[0]] = true
		added.Users = append(added.Users, u[0])
	}

	// memberships: a new user joins the groups the image has it in, and a new group gets those of its members the device has
	for _, g := range imageGroup.systemEntries(groupFields, groupID) {
		for _, m := range splitMembers(g[groupMembers]) {
			if !isNew[m] && !(slices.Contains(added.Groups, g[0]) && passwd.find(m) != nil) {
				continue
			}
			if d := group.find(g[0]); d != nil {
				addMember(group, d, groupMembers, m)
			}
			if d := gshadow.find(g[0]); d != nil {
				addMember(gshadow, d, 3, m)
			}
		}
	}

	// passwd goes last: a start that is cut short finds the user still missing and finishes the job the next time
	if err := write(etcDir, group, gshadow, shadow, passwd); err != nil {
		return Added{}, err
	}
	if len(unplaced) > 0 {
		return added, fmt.Errorf("not added, their group is missing or belongs to a person: %s", strings.Join(unplaced, ", "))
	}
	return added, nil
}

// write replaces the changed files, each in one step and with the owner and mode it had. All are written out before any is replaced, so
// that a full disk changes nothing.
func write(dir string, tables ...*table) (err error) {
	var staged, paths []string
	defer func() {
		for _, s := range staged {
			os.Remove(s) // gone already when it was put in place
		}
	}()
	for _, t := range tables {
		if !t.changed {
			continue
		}
		path := filepath.Join(dir, t.name)
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		s, err := fsutil.StageFile(path, t.bytes(), info.Mode().Perm())
		if err != nil {
			return err
		}
		staged, paths = append(staged, s), append(paths, path)
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			if err := os.Chown(s, int(st.Uid), int(st.Gid)); err != nil {
				return err
			}
		}
	}
	for i, s := range staged {
		if err := fsutil.CommitFile(s, paths[i]); err != nil {
			return err
		}
	}
	return nil
}
