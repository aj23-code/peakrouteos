package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"peakroute/internal/fsutil"
)

// Default directory paths for config files
const (
	DefaultConfigDir     = "/etc/peakroute"
	DefaultAuthFile      = "/etc/peakroute/auth.json"
	DefaultNetworkFile   = "/etc/peakroute/network.json"
	DefaultStagedNetFile = "/etc/peakroute/network.json.staged"
	DefaultSysFile       = "/etc/peakroute/sys.json"
)

// Idle time before a web session expires, and the bounds applied to a configured value
const (
	DefaultSessionTimeoutMinutes = 15
	MinSessionTimeoutMinutes     = 1
	MaxSessionTimeoutMinutes     = 24 * 60
)

// --- Struct Definitions ---

type User struct {
	Username     string `json:"username"`
	PasswordHash string `json:"password_hash"`
	Role         string `json:"role"`
}

type AuthConfig struct {
	SessionTimeoutMinutes int    `json:"session_timeout_minutes,omitempty"`
	Users                 []User `json:"users,omitempty"`
	// ConsoleUser is the account that is also the login of the machine's console (a Linux account of the same name, with the same
	// password): the one made by the first-run wizard. Empty: none.
	ConsoleUser string `json:"console_user,omitempty"`
}

type SystemInterface struct {
	Name   string `json:"name"`
	MAC    string `json:"mac"`
	State  string `json:"state"`  // "up" or "down"
	Speed  string `json:"speed"`  // e.g., "1000Mb/s"
	MTU    int    `json:"mtu"`    // e.g., 1500
	Driver string `json:"driver"` // e.g., "igb", "e1000e"
	// Wireless marks a Wi-Fi adapter. It is never a WAN or LAN port: it is the radio side of a
	// local network and is set up on the Wireless page.
	Wireless bool `json:"wireless,omitempty"`
}

// Unused for now until OS can run on a managed switch
type SwitchPortConfig struct {
	Port   int    `json:"port"`
	VLAN   int    `json:"vlan"`
	PoE    bool   `json:"poe"`
	Link   string `json:"link"`
	Status string `json:"status"`
}

// Also unused for the same reason
type ManagedSwitchConfig struct {
	SwitchID string             `json:"switch_id"`
	Ports    []SwitchPortConfig `json:"ports"`
}

// DHCPConfig is the LAN DHCP server's settings. A nil *DHCPConfig on NetworkConfig means the
// JSON doesn't manage DHCP yet (older installs configured it outside the JSON), which is
// different from "disabled".
type DHCPConfig struct {
	Enabled    bool   `json:"enabled"`
	RangeStart string `json:"range_start,omitempty"`
	RangeEnd   string `json:"range_end,omitempty"`
	LeaseTime  string `json:"lease_time,omitempty"` // dnsmasq format, e.g. "12h", "30m", "1d"
}

// Route is a static IPv4 route: traffic for Destination is sent to Gateway. It lives next to the
// rest of the network settings and goes through the same draft, review and commit steps.
type Route struct {
	Name        string `json:"name,omitempty"` // a label for people; never written to a system file
	Destination string `json:"destination"`    // a network in CIDR form, e.g. "10.20.0.0/16"
	Gateway     string `json:"gateway"`        // the next hop, reachable on the LAN or the WAN
	Metric      int    `json:"metric,omitempty"`
	Disabled    bool   `json:"disabled,omitempty"` // kept in the file but not applied
}

type NetworkConfig struct {
	WanInterface string   `json:"wan_interface,omitempty"`
	WanMode      string   `json:"wan_mode,omitempty"` // "dhcp", "static" or "pppoe"
	WanIP        string   `json:"wan_ip,omitempty"`
	WanSubnet    string   `json:"wan_subnet,omitempty"`
	WanGateway   string   `json:"wan_gateway,omitempty"`
	WanDNS       []string `json:"wan_dns,omitempty"` // static: the servers to use; DHCP and PPPoE: servers to use instead of the provider's
	// How the connection is carried and presented to the provider
	WanVlan      int           `json:"wan_vlan,omitempty"`      // tagged VLAN the provider wants (0: none)
	WanMTU       int           `json:"wan_mtu,omitempty"`       // 0: the usual 1500 (1492 for PPPoE)
	WanMAC       string        `json:"wan_mac,omitempty"`       // hardware address to present instead of the port's own
	Hostname     string        `json:"hostname,omitempty"`      // the router's host name (System, Settings): written to /etc/hostname
	SendHostname bool          `json:"send_hostname,omitempty"` // tell the provider's DHCP server the name (only a DHCP connection sends it)
	Timezone     string        `json:"timezone,omitempty"`      // an IANA name such as Europe/Berlin; empty: the machine keeps its own
	NTPDisabled  bool          `json:"ntp_disabled,omitempty"`  // do not keep the time with time servers
	NTPServers   []string      `json:"ntp_servers,omitempty"`   // empty: the default (pool.ntp.org)
	Syslog       *SyslogConfig `json:"syslog,omitempty"`        // send the logs to syslog servers
	DDNS         *DDNSConfig   `json:"ddns,omitempty"`          // names kept pointed at the internet connection's address
	SQM          *SQMConfig    `json:"sqm,omitempty"`           // shaping of the internet connection against bufferbloat (sqm.go)
	VPN          *VPNConfig    `json:"vpn,omitempty"`           // tunnels between sites and remote access
	WanPPPoE     *PPPoEConfig  `json:"wan_pppoe,omitempty"`
	// A second internet connection (wan2.go) and which of the two the traffic prefers.
	Wan2          *WanConfig      `json:"wan2,omitempty"`
	WanPreferred  string          `json:"wan_preferred,omitempty"` // "" or "wan": the first connection; "wan2": the second
	WanProbe      *ProbeConfig    `json:"wan_probe,omitempty"`     // how the first connection is watched (probe.go); the second's is in Wan2
	WanFailover   *FailoverConfig `json:"wan_failover,omitempty"`  // how the two connections take over from each other (failover.go)
	uplink        int             // 2 in the view of the second connection (WanView); 0 otherwise
	LanInterfaces []string        `json:"lan_interfaces,omitempty"`
	LanIP         string          `json:"lan_ip,omitempty"`
	LanSubnet     string          `json:"lan_subnet,omitempty"`
	// The default network's own name and VLAN number (networks.go): empty and 0 mean "LAN" and VLAN 1, as before. The number
	// matters where the network is carried tagged on a port (PortNetworks.Tagged); where it is untagged it is only a label.
	LanName string      `json:"lan_name,omitempty"`
	LanVLAN int         `json:"lan_vlan,omitempty"`
	DHCP    *DHCPConfig `json:"dhcp,omitempty"`
	Routes  []Route     `json:"routes,omitempty"`
	// Addresses kept for particular devices: the DHCP server always gives a device (by its hardware address) the same address
	Reservations []Reservation `json:"reservations,omitempty"`
	// Devices the router passes nothing on for (blocked.go)
	BlockedDevices []BlockedDevice `json:"blocked_devices,omitempty"`
	// Further local networks, and which LAN ports carry them. LanIsolated is the default network's
	// own isolation switch (the extra networks carry theirs).
	LanIsolated bool `json:"lan_isolated,omitempty"`
	LanMDNS     bool `json:"lan_mdns,omitempty"`   // the default network's own mDNS switch (Network.MDNS)
	LLDP        bool `json:"lldp,omitempty"`       // listen for, and announce to, the equipment plugged into the LAN ports (translator/lldp.go)
	LanNTP      bool `json:"lan_ntp,omitempty"`    // ... and its switch for serving the time (Network.NTP)
	LanFilter   bool `json:"lan_filter,omitempty"` // ... and its switch for filtering DNS (Network.Filter)
	// ... and its priority and limits on the shaped internet line (Network.QoSPriority and the limits)
	LanQoSPriority      string                  `json:"lan_qos_priority,omitempty"`
	LanQoSLimitDownKbit int                     `json:"lan_qos_limit_down_kbit,omitempty"`
	LanQoSLimitUpKbit   int                     `json:"lan_qos_limit_up_kbit,omitempty"`
	Networks            []Network               `json:"networks,omitempty"`
	PortNetworks        map[string]PortNetworks `json:"port_networks,omitempty"`
	// What a LAN port with no entry in PortNetworks carries: "" (or "default"): the default network, untagged, as always; "none": nothing,
	// so a device plugged into a port nobody set up reaches no network. A setting a person may leave alone (networks.go).
	LanUnsetPorts string `json:"lan_unset_ports,omitempty"`
	// The country this router is used in (ISO 3166-1 code). A router-wide setting: today Wi-Fi uses it to know
	// which channels and powers are allowed.
	Country string `json:"country,omitempty"`
	// The router's local domain (empty until one is set) and its DNS: local names and forwarded domains, and the servers
	// the default network is told to use instead of the router (docs/dns.md).
	Domain        string     `json:"domain,omitempty"`
	DNS           *DNSConfig `json:"dns,omitempty"`
	LanDNSServers []string   `json:"lan_dns_servers,omitempty"`
	// Wi-Fi: which adapters serve as access points and the Wi-Fi networks (SSIDs)
	Wifi *WifiConfig `json:"wifi,omitempty"`
	// Access point mode: when enabled the device is a bridge, not a router (ap.go)
	AP              *APConfig             `json:"ap,omitempty"`
	Firewall        *FirewallConfig       `json:"firewall,omitempty"` // the rules and port forwards (docs/firewall.md)
	Interfaces      []SystemInterface     `json:"interfaces,omitempty"`
	ManagedSwitches []ManagedSwitchConfig `json:"managed_switches,omitempty"`
}

type SysConfig struct {
	Hostname       string `json:"hostname"`        // Device Hostname
	OperationMode  string `json:"operation_mode"`  // "ROUTER" or "AP"
	Configured     bool   `json:"configured"`      // Initial setup flag
	PeakRouteBuild string `json:"peakroute_build"` // e.g. "v0.1.0-dev"
	Arch           string `json:"arch"`            // e.g. "amd64"
	Kernel         string `json:"kernel"`          // e.g. "Linux 7.2.6-1-cachyos"
}

// --- Combined State Manager ---

// Files managed inside the config directory
const (
	authFile        = "auth.json"
	networkFile     = "network.json"
	stagedNetFile   = "network.json.staged"
	sysFile         = "sys.json"
	configuredFlag  = "configured" // exists once first-run setup has completed
	hostnameDefault = "frostline-gateway"
)

// ErrAlreadyConfigured is returned by SetupAdmin once first-run setup has completed.
var ErrAlreadyConfigured = errors.New("system is already configured")

// Manager is the single owner of the daemon's configuration. The state lives in memory,
// is read through accessors that return copies, and changes only through methods that save to
// disk first and update memory second, so memory and disk never disagree after a failed write.
type Manager struct {
	mu          sync.RWMutex
	baseDir     string
	auth        AuthConfig
	network     NetworkConfig // active live state
	staged      NetworkConfig // candidate state
	hasStaged   bool          // uncommitted changes exist
	sys         SysConfig
	configured  bool
	onNetworkCh chan *NetworkConfig // emits ONLY on commit
	onAuthCh    chan *AuthConfig
	onSysCh     chan *SysConfig
}

func NewManager(baseDir string) (*Manager, error) {
	if baseDir == "" {
		baseDir = DefaultConfigDir
	}

	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config dir: %w", err)
	}

	m := &Manager{
		baseDir:     baseDir,
		onNetworkCh: make(chan *NetworkConfig, 10),
		onAuthCh:    make(chan *AuthConfig, 10),
		onSysCh:     make(chan *SysConfig, 10),
	}

	if err := m.ReloadAll(); err != nil {
		return nil, err
	}

	return m, nil
}

func (m *Manager) path(name string) string { return filepath.Join(m.baseDir, name) }

// --- Copies: callers must never share slices with the live state ---

func (c AuthConfig) clone() AuthConfig {
	c.Users = append([]User(nil), c.Users...)
	return c
}

func (c NetworkConfig) clone() NetworkConfig {
	if c.DHCP != nil {
		d := *c.DHCP
		c.DHCP = &d
	}
	c.WanDNS = append([]string(nil), c.WanDNS...)
	c.NTPServers = append([]string(nil), c.NTPServers...)
	if c.Syslog != nil {
		s := c.Syslog.clone()
		c.Syslog = &s
	}
	if c.DDNS != nil {
		d := c.DDNS.clone()
		c.DDNS = &d
	}
	if c.SQM != nil {
		s := c.SQM.clone()
		c.SQM = &s
	}
	if c.VPN != nil {
		v := c.VPN.clone()
		c.VPN = &v
	}
	if c.WanPPPoE != nil {
		p := *c.WanPPPoE
		c.WanPPPoE = &p
	}
	if c.Wan2 != nil {
		w := c.Wan2.clone()
		c.Wan2 = &w
	}
	if c.WanProbe != nil {
		p := c.WanProbe.clone()
		c.WanProbe = &p
	}
	if c.WanFailover != nil {
		f := c.WanFailover.clone()
		c.WanFailover = &f
	}
	c.LanInterfaces = append([]string(nil), c.LanInterfaces...)
	c.Routes = append([]Route(nil), c.Routes...)
	c.Reservations = append([]Reservation(nil), c.Reservations...)
	if len(c.Reservations) == 0 {
		c.Reservations = nil
	}
	c.BlockedDevices = append([]BlockedDevice(nil), c.BlockedDevices...)
	if len(c.BlockedDevices) == 0 {
		c.BlockedDevices = nil
	}
	if len(c.Networks) > 0 {
		nets := make([]Network, len(c.Networks))
		for i, n := range c.Networks {
			nets[i] = n.clone()
		}
		c.Networks = nets
	} else {
		c.Networks = nil
	}
	c.PortNetworks = clonePortNetworks(c.PortNetworks)
	if c.Wifi != nil {
		w := c.Wifi.clone()
		c.Wifi = &w
	}
	if c.AP != nil {
		a := c.AP.clone()
		c.AP = &a
	}
	if c.Firewall != nil {
		f := c.Firewall.clone()
		c.Firewall = &f
	}
	if c.DNS != nil {
		d := c.DNS.clone()
		c.DNS = &d
	}
	c.LanDNSServers = append([]string(nil), c.LanDNSServers...)
	if len(c.LanDNSServers) == 0 {
		c.LanDNSServers = nil
	}
	c.Interfaces = append([]SystemInterface(nil), c.Interfaces...)

	if len(c.ManagedSwitches) > 0 {
		switches := make([]ManagedSwitchConfig, len(c.ManagedSwitches))
		for i, sw := range c.ManagedSwitches {
			sw.Ports = append([]SwitchPortConfig(nil), sw.Ports...)
			switches[i] = sw
		}
		c.ManagedSwitches = switches
	} else {
		c.ManagedSwitches = nil
	}
	return c
}

// --- Read accessors (all return copies) ---

// Users returns the configured accounts.
func (m *Manager) Users() []User {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.auth.clone().Users
}

// ConsoleUser is the account that is also the console login ("" if there is none).
func (m *Manager) ConsoleUser() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.auth.ConsoleUser
}

// SysConfig returns the system settings (hostname, operation mode, build info).
func (m *Manager) SysConfig() SysConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sys
}

// NetworkConfig returns the active (committed) network configuration.
func (m *Manager) NetworkConfig() NetworkConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.network.clone()
}

// StagedNetworkConfig returns the candidate network configuration and whether it has
// uncommitted changes. Without staged changes it is a copy of the active configuration.
func (m *Manager) StagedNetworkConfig() (NetworkConfig, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if !m.hasStaged {
		return m.network.clone(), false
	}
	return m.staged.clone(), true
}

// IsConfigured reports whether first-run setup has completed.
func (m *Manager) IsConfigured() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.configured
}

// defaultBuildVersion is what a binary calls itself when nobody named the build (go run, go build, tests).
const defaultBuildVersion = "v0.1.0-dev"

// BuildVersion is the version of this build. full_build.sh sets it with -ldflags (from the git tag, or VERSION=); it is the only place
// the version comes from: the Overview, the Updates page and the backups all show this.
var BuildVersion = defaultBuildVersion

// DefaultUpdateRepo is the GitHub repository ("owner/name") that updates come from; set at build time (full_build.sh, UPDATE_REPO)
// and not changeable by the administrator.
var DefaultUpdateRepo = ""

// GetBinaryVersion returns the version to show. A named build (full_build.sh) is shown exactly as named, so that every page says the
// same as the update bundle does; an unnamed one (go run, go build) gets the git commit it was built from, if the build knows it.
func GetBinaryVersion() string {
	baseVersion := BuildVersion
	if baseVersion == "" {
		baseVersion = "Unknown Version Info"
	}
	if baseVersion != defaultBuildVersion {
		return baseVersion
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return baseVersion
	}

	// Read embedded VCS settings from go build (Go 1.18+)
	var rev string
	var modified bool
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			rev = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}

	// Append git commit hash if present
	if rev != "" {
		if len(rev) > 7 {
			rev = rev[:7]
		}
		if modified {
			rev += "-dirty"
		}
		return fmt.Sprintf("%s-g%s", baseVersion, rev)
	}

	return baseVersion
}

// GetKernelRelease reads ostype and osrelease from /proc/sys/kernel
func GetKernelRelease() string {
	osTypeBytes, err1 := os.ReadFile("/proc/sys/kernel/ostype")
	osReleaseBytes, err2 := os.ReadFile("/proc/sys/kernel/osrelease")

	if err1 == nil && err2 == nil {
		sysName := strings.TrimSpace(string(osTypeBytes))
		release := strings.TrimSpace(string(osReleaseBytes))
		return fmt.Sprintf("%s %s", sysName, release)
	}

	return "Linux (Unknown)"
}

// PopulateBuildMetadata updates PeakRouteBuild, Arch, and Kernel inside SysConfig with live system data
func (s *SysConfig) PopulateBuildMetadata() {
	s.PeakRouteBuild = GetBinaryVersion()
	s.Arch = runtime.GOARCH // "amd64", "arm64", "arm", etc.
	s.Kernel = GetKernelRelease()
}

func defaultSysConfig() SysConfig {
	return SysConfig{Hostname: hostnameDefault, OperationMode: "ROUTER"}
}

// warnUnlessMissing logs a load failure that isn't simply "file not there yet"
func warnUnlessMissing(name string, err error) {
	if err != nil && !os.IsNotExist(err) {
		log.Printf("[config] could not read %s, using defaults: %v", name, err)
	}
}

// ReloadAll reads all config files from disk into memory, replacing the current state.
func (m *Manager) ReloadAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Auth
	if authCfg, err := LoadAuthConfig(m.path(authFile)); err == nil {
		m.auth = authCfg.clone()
	} else {
		warnUnlessMissing(authFile, err)
		m.auth = AuthConfig{SessionTimeoutMinutes: DefaultSessionTimeoutMinutes, Users: []User{}}
	}

	// Live network
	if netCfg, err := LoadNetworkConfig(m.path(networkFile)); err == nil {
		m.network = netCfg.clone()
	} else {
		warnUnlessMissing(networkFile, err)
		m.network = NetworkConfig{}
	}

	// Staged network, if a candidate file exists. One that matches the active config (an edit
	// that was reverted, or left over from an interrupted run) is not a pending change: drop it.
	if stagedCfg, err := LoadNetworkConfig(m.path(stagedNetFile)); err == nil && len(DiffNetwork(m.network, *stagedCfg)) > 0 {
		m.staged = stagedCfg.clone()
		m.hasStaged = true
	} else if err == nil {
		_ = os.Remove(m.path(stagedNetFile))
		m.staged = m.network.clone()
		m.hasStaged = false
	} else {
		warnUnlessMissing(stagedNetFile, err)
		m.staged = m.network.clone()
		m.hasStaged = false
	}

	// Sys
	if sysCfg, err := LoadSysConfig(m.path(sysFile)); err == nil {
		m.sys = *sysCfg
	} else {
		warnUnlessMissing(sysFile, err)
		m.sys = defaultSysConfig()
	}

	// First-run flag
	_, err := os.Stat(m.path(configuredFlag))
	m.configured = err == nil

	return nil
}

// SetupAdmin completes first-run setup: it stores the initial admin account and marks the
// system configured, atomically with respect to other callers. Only the first caller succeeds;
// later (or concurrent) attempts get ErrAlreadyConfigured and change nothing.
func (m *Manager) SetupAdmin(user User) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.configured {
		return ErrAlreadyConfigured
	}

	next := m.auth.clone()
	next.Users = []User{user}
	next.ConsoleUser = user.Username
	if err := SaveAuthConfig(m.path(authFile), &next); err != nil {
		return fmt.Errorf("failed to save auth config: %w", err)
	}

	// The flag is the commit point: it is written last, and durably, so a power cut can never
	// leave a box that has an admin account but offers first-run setup again
	if err := fsutil.WriteFileAtomic(m.path(configuredFlag), []byte("1"), 0644); err != nil {
		return fmt.Errorf("failed to write configured flag: %w", err)
	}

	m.auth = next
	m.configured = true
	notifyAuth(m.onAuthCh, next)
	return nil
}

// MarkConfigured marks the system configured without creating an account (first-run setup by restoring a backup, whose
// administrators have been put in place). Like SetupAdmin it is the last step and is written durably; it changes nothing when the
// system already is configured.
func (m *Manager) MarkConfigured() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.configured {
		return nil
	}
	if err := fsutil.WriteFileAtomic(m.path(configuredFlag), []byte("1"), 0644); err != nil {
		return fmt.Errorf("failed to write configured flag: %w", err)
	}
	m.configured = true
	return nil
}

// SyncBuildMetadata records the running binary's version, architecture and kernel in sys.json.
// It writes only when something changed (or the file is missing) so a restart doesn't rewrite
// the file for no reason.
func (m *Manager) SyncBuildMetadata() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	next := m.sys
	next.PopulateBuildMetadata()

	path := m.path(sysFile)
	_, statErr := os.Stat(path)
	if next == m.sys && statErr == nil {
		return nil
	}

	if err := SaveSysConfig(path, &next); err != nil {
		return err
	}
	m.sys = next
	return nil
}

// ErrConfigChanged is returned by AdoptNetwork when the configuration changed while it was
// working out its edit; nothing is written and the caller can simply try again.
var ErrConfigChanged = errors.New("network configuration changed while adopting settings")

// AdoptNetwork lets the daemon fill in or import settings on the *active* configuration at
// startup (router defaults, an existing DHCP range). fn edits a copy and reports whether it
// changed anything; only then is network.json rewritten. This is not a commit: no translator
// run is triggered, and nothing is written when nothing changed. A pending candidate gets the
// same edit, so the adoption never appears as a user change.
//
// fn runs without the Manager's lock held, so it may freely call the Manager's own accessors
// (calling them under the lock would deadlock). If the configuration changes while fn runs, the
// result is discarded and ErrConfigChanged is returned.
func (m *Manager) AdoptNetwork(fn func(cfg *NetworkConfig) bool) error {
	m.mu.RLock()
	baseActive := m.network.clone()
	baseStaged, hadStaged := m.staged.clone(), m.hasStaged
	m.mu.RUnlock()

	nextActive := baseActive.clone()
	activeChanged := fn(&nextActive)

	nextStaged := baseStaged.clone()
	stagedChanged := false
	if hadStaged {
		stagedChanged = fn(&nextStaged)
	}

	if !activeChanged && !stagedChanged {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.hasStaged != hadStaged ||
		!reflect.DeepEqual(m.network.clone(), baseActive) ||
		(hadStaged && !reflect.DeepEqual(m.staged.clone(), baseStaged)) {
		return ErrConfigChanged
	}

	if activeChanged {
		if err := SaveNetworkConfig(m.path(networkFile), &nextActive); err != nil {
			return fmt.Errorf("failed to save adopted network config: %w", err)
		}
		m.network = nextActive
	}
	if stagedChanged {
		if err := SaveNetworkConfig(m.path(stagedNetFile), &nextStaged); err != nil {
			return fmt.Errorf("failed to save adopted staged config: %w", err)
		}
		m.staged = nextStaged
	}
	if !m.hasStaged {
		m.staged = m.network.clone()
	}
	return nil
}

// --- Staging & Commit Handlers ---

// StageNetwork modifies candidate network settings without affecting live operations. If fn
// fails, or the candidate can't be saved, the previous candidate is left untouched.
func (m *Manager) StageNetwork(fn func(cfg *NetworkConfig) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Edit a copy: the first change starts from the active state, later ones from the candidate
	next := m.network.clone()
	if m.hasStaged {
		next = m.staged.clone()
	}

	if err := fn(&next); err != nil {
		return err
	}

	// An edit that puts everything back to the active values leaves nothing to commit, so the
	// candidate disappears instead of lingering as an empty "pending change"
	if len(DiffNetwork(m.network, next)) == 0 {
		m.staged = m.network.clone()
		m.hasStaged = false
		if err := os.Remove(m.path(stagedNetFile)); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}

	if err := SaveNetworkConfig(m.path(stagedNetFile), &next); err != nil {
		return err
	}

	m.staged = next
	m.hasStaged = true
	return nil
}

// RevertNetwork makes prev the active network configuration again (saving network.json) and, if
// restage is not nil, puts that configuration back as the pending candidate so a rejected or
// unconfirmed edit is not lost. It is how a failed or reverted commit is undone. If the save
// fails nothing changes.
func (m *Manager) RevertNetwork(prev NetworkConfig, restage *NetworkConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	active := prev.clone()
	if err := SaveNetworkConfig(m.path(networkFile), &active); err != nil {
		return fmt.Errorf("failed to restore the previous network config: %w", err)
	}

	if restage != nil {
		candidate := restage.clone()
		if len(DiffNetwork(active, candidate)) > 0 {
			if err := SaveNetworkConfig(m.path(stagedNetFile), &candidate); err != nil {
				return fmt.Errorf("failed to keep the rejected change as a candidate: %w", err)
			}
			m.network, m.staged, m.hasStaged = active, candidate, true
			return nil
		}
	}

	m.network, m.staged, m.hasStaged = active, active.clone(), false
	if err := os.Remove(m.path(stagedNetFile)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// DiscardNetwork clears candidate changes and restores active state
func (m *Manager) DiscardNetwork() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.staged = m.network.clone()
	m.hasStaged = false

	_ = os.Remove(m.path(stagedNetFile))
	return nil
}

// CommitNetwork applies the candidate state to the live network state, saves network.json and
// notifies listeners. If the save fails, nothing changes in memory or on disk.
func (m *Manager) CommitNetwork() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.hasStaged {
		return nil // Nothing to commit
	}

	next := m.staged.clone()
	if err := SaveNetworkConfig(m.path(networkFile), &next); err != nil {
		return fmt.Errorf("failed to save live network config: %w", err)
	}

	// Promote staged to active and drop the candidate file
	m.network = next
	m.hasStaged = false
	m.staged = m.network.clone()
	_ = os.Remove(m.path(stagedNetFile))

	notifyNetwork(m.onNetworkCh, m.network.clone())
	return nil
}

// UpdateAuth changes the auth settings. If fn fails or the save fails, nothing changes.
func (m *Manager) UpdateAuth(fn func(cfg *AuthConfig) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	next := m.auth.clone()
	if err := fn(&next); err != nil {
		return err
	}

	if err := SaveAuthConfig(m.path(authFile), &next); err != nil {
		return err
	}

	m.auth = next
	notifyAuth(m.onAuthCh, next)
	return nil
}

// UpdateSys changes the system settings. If fn fails or the save fails, nothing changes.
func (m *Manager) UpdateSys(fn func(cfg *SysConfig) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	next := m.sys
	if err := fn(&next); err != nil {
		return err
	}

	if err := SaveSysConfig(m.path(sysFile), &next); err != nil {
		return err
	}

	m.sys = next
	snapshot := next
	select {
	case m.onSysCh <- &snapshot:
	default:
	}
	return nil
}

// Change notifications carry a private copy, never a pointer into the Manager's own state
func notifyNetwork(ch chan *NetworkConfig, cfg NetworkConfig) {
	select {
	case ch <- &cfg:
	default:
	}
}

func notifyAuth(ch chan *AuthConfig, cfg AuthConfig) {
	c := cfg.clone()
	select {
	case ch <- &c:
	default:
	}
}

// SessionTimeout returns the idle time before a web session expires: the configured value
// (session_timeout_minutes in auth.json) clamped to a sane range, or the default if unset.
func (m *Manager) SessionTimeout() time.Duration {
	m.mu.RLock()
	minutes := m.auth.SessionTimeoutMinutes
	m.mu.RUnlock()

	switch {
	case minutes <= 0:
		minutes = DefaultSessionTimeoutMinutes
	case minutes < MinSessionTimeoutMinutes:
		minutes = MinSessionTimeoutMinutes
	case minutes > MaxSessionTimeoutMinutes:
		minutes = MaxSessionTimeoutMinutes
	}
	return time.Duration(minutes) * time.Minute
}

// Event notification channels for reactive engines
func (m *Manager) OnNetworkChange() <-chan *NetworkConfig { return m.onNetworkCh }
func (m *Manager) OnAuthChange() <-chan *AuthConfig       { return m.onAuthCh }
func (m *Manager) OnSysChange() <-chan *SysConfig         { return m.onSysCh }

// --- File I/O Helpers ---

func SaveAuthConfig(filepath string, cfg *AuthConfig) error {
	data, err := json.MarshalIndent(cfg, "", " ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(filepath, data, 0600)
}

func LoadAuthConfig(filepath string) (*AuthConfig, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	var cfg AuthConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// NetworkSchemaVersion is the newest shape of network.json this build reads. A file without a "version" is version 1 (every
// file written before the field existed). A build refuses a file with a higher version rather than misread it (NOTES.md,
// "network.json versions").
//
// A file is written as version 2 only when it uses what version 1 cannot say (requiredSchema), so a router that never uses the new
// features keeps a file every build reads.
const NetworkSchemaVersion = 2

// ErrNewerNetworkFile is returned when network.json was written by a newer build than this one.
var ErrNewerNetworkFile = errors.New("network.json was written by a newer version of this software")

// networkVersion is the one field Load looks at before reading the rest.
type networkVersion struct {
	Version int `json:"version"`
}

func SaveNetworkConfig(filepath string, cfg *NetworkConfig) error {
	data, err := json.MarshalIndent(cfg, "", " ")
	if err != nil {
		return err
	}
	data, err = withNetworkVersion(data, cfg.requiredSchema())
	if err != nil {
		return err
	}
	// 0600: the file can hold Wi-Fi passphrases
	return fsutil.WriteFileAtomic(filepath, data, 0600)
}

// requiredSchema is the lowest version of network.json that can say everything in the config: 2 once the default network has its
// own name or VLAN, a port carries nothing untagged, or the default network is carried tagged; 1 otherwise.
func (c NetworkConfig) requiredSchema() int {
	if c.LanName != "" || c.LanVLAN != 0 || c.LanUnsetPorts == UnsetPortsNone || len(c.NativeNonePorts()) > 0 || len(c.DefaultTaggedPorts()) > 0 {
		return 2
	}
	return 1
}

// withNetworkVersion puts "version" first in the marshalled object. It is not a NetworkConfig field, so
// comparing two configs never sees it.
func withNetworkVersion(data []byte, version int) ([]byte, error) {
	if len(data) < 2 || data[0] != '{' {
		return nil, fmt.Errorf("network config did not marshal to an object")
	}
	head := fmt.Sprintf("{\n \"version\": %d", version)
	if string(data[1:]) == "\n}" || string(data[1:]) == "}" {
		return []byte(head + "\n}"), nil
	}
	return append([]byte(head+","), data[1:]...), nil
}

func LoadNetworkConfig(filepath string) (*NetworkConfig, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	var v networkVersion
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	if v.Version > NetworkSchemaVersion {
		return nil, fmt.Errorf("%w (file version %d, this build reads up to %d)", ErrNewerNetworkFile, v.Version, NetworkSchemaVersion)
	}
	var cfg NetworkConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func LoadSysConfig(filepath string) (*SysConfig, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return &SysConfig{OperationMode: "ROUTER"}, err
	}
	cfg := &SysConfig{OperationMode: "ROUTER"}
	if err := json.Unmarshal(data, cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func SaveSysConfig(filepath string, cfg *SysConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal sysconfig to json: %w", err)
	}

	err = fsutil.WriteFileAtomic(filepath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write config file %s: %w", filepath, err)
	}

	return nil
}

// Password helpers
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
