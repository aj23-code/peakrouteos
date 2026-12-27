// web/static/scripts/app.js

/**
 * Universal API Fetch Wrapper
 * Intercepts 401 Unauthorized responses to bounce expired sessions directly to /login.
 */
async function apiFetch(url, options = {}) {
    try {
        // State-changing requests must carry this session's CSRF token (see the page's <meta>)
        const method = (options.method || 'GET').toUpperCase();
        if (!['GET', 'HEAD', 'OPTIONS'].includes(method)) {
            const token = document.querySelector('meta[name="csrf-token"]');
            const headers = new Headers(options.headers || {});
            if (token) headers.set('X-CSRF-Token', token.content);
            options = { ...options, headers };
        }

        const res = await fetch(url, options);

        if (res.status === 401) {
            window.location.href = '/login';
            return null;
        }

        if (res.status === 403) {
            console.warn(`[API] ${method} ${url} was rejected (403): missing or invalid CSRF token. Reload the page.`);
        }

        return res;
    } catch (err) {
        console.error('[API Error] Request failed for %s:', url, err); // the address as an argument: a % in it is not read as a format
        return null;
    }
}

/**
 * Formatting Utilities
 */
function formatBytes(bytes) {
    if (!bytes || bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

/**
 * Latency, percentage and bit-rate formatters shared by the Overview and Internet pages.
 */
function formatMs(v) {
    if (v === null || v === undefined) return '\u2013';
    return (v >= 100 ? v.toFixed(0) : v.toFixed(1)) + ' ms';
}

function formatPercent(v) {
    if (v === null || v === undefined) return '\u2013';
    if (v === 100) return '100%';
    // 99.996 must not read as 100 while minutes were lost
    const shown = v > 99.99 ? 99.99 : v;
    return shown.toFixed(shown >= 99 ? 2 : 1) + '%';
}

// Bytes per second shown as the bits per second people expect from a network
function formatRate(bytesPerSec) {
    const bps = (bytesPerSec || 0) * 8;
    if (bps < 1000) return bps.toFixed(0) + ' bps';
    if (bps < 1e6) return (bps / 1e3).toFixed(1) + ' Kbps';
    if (bps < 1e9) return (bps / 1e6).toFixed(1) + ' Mbps';
    return (bps / 1e9).toFixed(2) + ' Gbps';
}

/**
 * Escape a value for safe use in HTML text or a quoted attribute value.
 * Use for anything that ends up in innerHTML and did not come from this codebase
 * (DHCP hostnames in particular are chosen by whatever device is on the LAN).
 */
function escapeHtml(value) {
    return String(value ?? '')
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#039;');
}

function formatUptime(seconds) {
    if (!seconds) return '0s';
    const days = Math.floor(seconds / (3600 * 24));
    const hrs = Math.floor((seconds % (3600 * 24)) / 3600);
    const mins = Math.floor((seconds % 3600) / 60);
    const secs = seconds % 60;

    let parts = [];
    if (days > 0) parts.push(`${days}d`);
    if (hrs > 0) parts.push(`${hrs}h`);
    if (mins > 0) parts.push(`${mins}m`);
    parts.push(`${secs}s`);
    return parts.join(' ');
}

// What to call a device on the Clients list: its nickname, else the name it gives itself ('' when it has neither)
function deviceName(l) {
    return l.nickname || (l.hostname && l.hostname !== 'Unknown Device' ? l.hostname : '');
}

/**
 * Redraws a box that is drawn again while someone may be using it. Nothing is touched when nothing changed; otherwise the control that
 * had the keyboard focus gets it back, and the <details> that were open stay open. A control is found again by its id, or by what else
 * names it (data- attributes, name, link, class), so the controls of a row must carry the row's own id; a <details> needs data-keep.
 */
const drawnBoxes = new WeakMap(); // box -> what it was last given

function controlName(el) {
    if (el.id) return el.tagName + '#' + el.id;
    const parts = [el.tagName];
    for (const a of el.attributes) if (a.name.startsWith('data-') || a.name === 'name' || a.name === 'href') parts.push(a.name, a.value);
    if (el.type === 'radio' || el.type === 'checkbox') parts.push(el.value);
    if (el.tagName === 'SUMMARY') parts.push((el.parentElement && el.parentElement.dataset.keep) || '');
    // a modifier class (--on, --danger) says how it looks now, not which one it is
    parts.push([...el.classList].filter(c => !c.includes('--') && c !== 'active').join('.'));
    return JSON.stringify(parts);
}

// whether someone changed a field in the box since it was drawn (then drawing the same again puts it back, as innerHTML would)
function fieldsTouched(box) {
    return [...box.querySelectorAll('input, textarea, select')].some(el => {
        if (el.tagName === 'SELECT') return el.selectedIndex !== Math.max(0, [...el.options].findIndex(o => o.defaultSelected));
        if (el.type === 'checkbox' || el.type === 'radio') return el.checked !== el.defaultChecked;
        return el.type === 'file' ? !!el.value : el.value !== el.defaultValue;
    });
}

function redraw(box, html) {
    const was = drawnBoxes.get(box);
    // (the first child tells whether something else has written into the box since)
    if (was && was.html === html && was.first === box.firstChild && !fieldsTouched(box)) return;
    const active = document.activeElement;
    let focus = null;
    if (active && active !== box && box.contains(active)) {
        const name = controlName(active);
        const index = [...box.querySelectorAll(active.tagName)].filter(el => controlName(el) === name).indexOf(active);
        focus = { tag: active.tagName, name, index, visible: active.matches(':focus-visible') };
    }
    const open = new Set([...box.querySelectorAll('details[open][data-keep]')].map(d => d.dataset.keep));
    box.innerHTML = html;
    drawnBoxes.set(box, { html, first: box.firstChild });
    box.querySelectorAll('details[data-keep]').forEach(d => { if (open.has(d.dataset.keep)) d.open = true; });
    if (!focus) return;
    const again = [...box.querySelectorAll(focus.tag)].filter(el => controlName(el) === focus.name)[focus.index];
    if (again) again.focus({ preventScroll: true, focusVisible: focus.visible });
}

// A page's message line is at its top: bring it into view when it speaks about something done further down
function revealMessage(box) { box.scrollIntoView({ block: 'nearest' }); }

/**
 * Subpage Router & View Lifecycle Manager
 */
let activeViewCleanup = null;

// The page being shown is kept in the address (#dhcp-server), so a refresh, a bookmark and the browser's Back button all come back to it.
// Only pages that are in the menu (or reached from one that is) count: a typed-in or stale name falls back to the home page.
function pageMode() {
    const mode = document.querySelector('meta[name="peakroute-mode"]');
    return mode ? mode.content : '';
}

function homeView() { return pageMode() === 'AP' ? 'ap-home' : 'overview'; }

// What the pages call this device: a router, or an access point (Frostline AP, or a router in access point mode).
function thisDevice() { return pageMode() === 'AP' ? 'access point' : 'router'; }

// A page shown as several tabs, each with an address of its own (#internet/queue); the first tab has the page's own (#internet).
const SUB_PAGES = { internet: ['connection', 'queue'] };
// Pages without a menu entry, and the page whose entry stays lit while they show
const BELONGS_TO = { device: 'dhcp', traffic: 'overview' };

function allowedView(name) {
    if (!name || !document.getElementById(`view-${name}`)) return false;
    // a device's own page is reached from the Clients list (#device/<hardware address>), not from the menu
    if (name === 'device') return pageMode() === 'ROUTER';
    // the Traffic page has no menu entry of its own: it is reached from the Overview and the Ports page, which only a router has
    return !!document.querySelector(`#sidebar-nav a[data-view="${CSS.escape(name)}"]`) || (name === 'traffic' && pageMode() === 'ROUTER');
}

function addressName() {
    try { return decodeURIComponent(location.hash.replace(/^#\/?/, '')); } catch (e) { return ''; }
}

// The hardware address in #device/aa:bb:cc:dd:ee:ff ("" when the address is not one of a device's page)
function deviceFromAddress() {
    const m = /^device\/([0-9a-fA-F]{2}(?::[0-9a-fA-F]{2}){5})$/.exec(addressName());
    return m ? m[1].toLowerCase() : '';
}

// The page the address names ("dhcp", "internet/queue", "device"), or "" when it names none of this device's pages
function pageFromAddress() {
    if (deviceFromAddress()) return allowedView('device') ? 'device' : '';
    const [view, ...rest] = addressName().split('/');
    if (!allowedView(view)) return '';
    if (!rest.length) return view;
    return rest.length === 1 && (SUB_PAGES[view] || []).includes(rest[0]) ? `${view}/${rest[0]}` : '';
}

let currentPage = '';   // the page being shown, as the address names it
let currentView = '';   // ... its view
let currentDevice = ''; // ... and, on a device's page, which device

// Lights the menu entry the page belongs to, marks its tab, and names the tab beside the entry (the tabs themselves scroll away)
function markPage(page) {
    const view = page.split('/')[0];
    const lit = BELONGS_TO[view] || view;
    const href = '#' + page;
    const current = (el, on) => (on ? el.setAttribute('aria-current', 'page') : el.removeAttribute('aria-current'));
    document.querySelectorAll('.tabs a, .nav-pages a').forEach(a => current(a, a.getAttribute('href') === href));
    document.querySelectorAll('#sidebar-nav .nav-section').forEach(section => {
        const entry = section.querySelector('.nav-item');
        const on = !!section.querySelector(`a[data-view="${lit}"]`);
        entry.classList.toggle('active', on);
        current(entry, on);
        const where = entry.querySelector('.nav-where');
        if (where) where.textContent = section.querySelector(`.nav-pages a[href="${href}"]`)?.textContent || '';
    });
}

// What a tab says about the part of a page it hides: changes that are in the draft (a dot), or typed ones that are not saved yet
function markTab(page, draft, unsaved) {
    const tab = document.querySelector(`#view-${page.split('/')[0]} .tabs a[href="#${page}"]`);
    if (!tab) return;
    tab.classList.toggle('has-dot', !!draft);
    tab.classList.toggle('unsaved', !!unsaved);
    tab.title = unsaved ? 'Has changes that are not saved yet' : (draft ? 'Has changes in the draft' : '');
}

function loadView(page, fromHistory) {
    const [viewName, sub = ''] = page.split('/');
    // another tab of the page that shows: nothing is read again, so what was typed stays
    const anotherTab = viewName === currentView && viewName in SUB_PAGES;
    currentPage = page;
    currentView = viewName;
    currentDevice = viewName === 'device' ? deviceFromAddress() : '';
    // each page the person goes to is a step for the Back button (going Back itself, or the first page on load, is not)
    if (!fromHistory && viewName !== 'device' && allowedView(viewName) && pageFromAddress() !== page) {
        history.pushState(null, '', '#' + page);
    }

    // Clean up timers/listeners from the previous view
    if (!anotherTab && typeof activeViewCleanup === 'function') {
        activeViewCleanup();
        activeViewCleanup = null;
    }

    markPage(page);

    // Toggle main view section visibility
    document.querySelectorAll('.view-section').forEach(section => {
        section.classList.add('hidden');
    });
    const targetSection = document.getElementById(`view-${viewName}`);
    if (targetSection) {
        targetSection.classList.remove('hidden');

        // On narrow screens the top bar names the page you are on, and the tab of a page that has tabs
        const title = targetSection.querySelector('h1');
        const appbarTitle = document.getElementById('appbar-title');
        const tab = document.querySelector('#sidebar-nav .nav-item.active .nav-where')?.textContent;
        if (title && appbarTitle) appbarTitle.textContent = tab ? `${title.textContent} \u00b7 ${tab}` : title.textContent;
    }

    if (viewName === 'internet' && window.InternetModule) window.InternetModule.show(sub || 'status');
    if (anotherTab) return;

    // Trigger view initialization module
    switch (viewName) {
        case 'overview':
            if (window.TelemetryModule) {
                activeViewCleanup = window.TelemetryModule.init();
            }
            break;
        case 'traffic':
            if (window.TrafficModule) {
                activeViewCleanup = window.TrafficModule.init();
            }
            break;
        case 'logs':
            if (window.SysLogsModule) {
                activeViewCleanup = window.SysLogsModule.init();
            }
            break;
        case 'dhcp':
            if (window.DHCPModule) {
                activeViewCleanup = window.DHCPModule.init();
            }
            break;
        case 'device':
            if (window.DevicePage) {
                activeViewCleanup = window.DevicePage.init(currentDevice);
            }
            break;
        case 'internet': {
            const cleanups = [];
            if (window.InternetModule) cleanups.push(window.InternetModule.init());
            if (window.SQMModule) cleanups.push(window.SQMModule.init());
            activeViewCleanup = () => cleanups.forEach(f => { if (typeof f === 'function') f(); });
            break;
        }
        case 'network-physical':
            if (window.PortsModule) {
                activeViewCleanup = window.PortsModule.init();
            }
            break;
        case 'wireless':
            if (window.WirelessModule) {
                activeViewCleanup = window.WirelessModule.init();
            }
            break;
        case 'routes':
            if (window.RoutesModule) {
                activeViewCleanup = window.RoutesModule.init();
            }
            break;
        case 'firewall-rules': {
            const cleanups = [];
            if (window.FirewallRulesModule) cleanups.push(window.FirewallRulesModule.init());
            if (window.BlockedModule) cleanups.push(window.BlockedModule.init());
            activeViewCleanup = () => cleanups.forEach(f => { if (typeof f === 'function') f(); });
            break;
        }
        case 'firewall-forwards':
            if (window.FirewallForwardsModule) {
                activeViewCleanup = window.FirewallForwardsModule.init();
            }
            break;
        case 'firewall-connections':
            if (window.FirewallConnectionsModule) {
                activeViewCleanup = window.FirewallConnectionsModule.init();
            }
            break;
        case 'firewall-log':
            if (window.FirewallLogModule) {
                activeViewCleanup = window.FirewallLogModule.init();
            }
            break;
        case 'dns':
            if (window.DNSModule) {
                activeViewCleanup = window.DNSModule.init();
            }
            break;
        case 'admins':
            if (window.AdminsModule) {
                activeViewCleanup = window.AdminsModule.init();
            }
            break;
        case 'vpn':
            if (window.VPNModule) {
                activeViewCleanup = window.VPNModule.init();
            }
            break;
        case 'netdevices':
            if (window.NetDevicesModule) {
                activeViewCleanup = window.NetDevicesModule.init();
            }
            break;
        case 'ddns':
            if (window.DDNSModule) {
                activeViewCleanup = window.DDNSModule.init();
            }
            break;
        case 'ap-home':
            if (window.APHomeModule) {
                activeViewCleanup = window.APHomeModule.init();
            }
            break;
        case 'ap':
            {
                const cleanups = [];
                if (window.APModule) cleanups.push(window.APModule.init());
                if (window.APMonitorModule) cleanups.push(window.APMonitorModule.init());
                activeViewCleanup = () => cleanups.forEach(f => { if (typeof f === 'function') f(); });
            }
            break;
        case 'diagnostics':
            if (window.DiagnosticsModule) {
                activeViewCleanup = window.DiagnosticsModule.init();
            }
            break;
        case 'backup':
            if (window.BackupModule) {
                activeViewCleanup = window.BackupModule.init();
            }
            break;
        case 'updates':
            if (window.UpdatesModule) {
                activeViewCleanup = window.UpdatesModule.init();
            }
            break;
        case 'certificates':
            if (window.CertificatesModule) {
                activeViewCleanup = window.CertificatesModule.init();
            }
            break;
        case 'settings':
            if (window.SettingsModule) {
                activeViewCleanup = window.SettingsModule.init();
            }
            break;
        case 'networks':
            if (window.NetworksModule) {
                activeViewCleanup = window.NetworksModule.init();
            }
            break;
        case 'dhcp-server':
            if (window.DHCPServerModule) {
                activeViewCleanup = window.DHCPServerModule.init();
            }
            break;
        default:
            console.warn(`No view module configured for: ${viewName}`);
    }
}

/**
 * The slide-out menu used on narrow screens (the stylesheet decides when it is a drawer; on a wide
 * screen these controls are hidden and the sidebar is always visible).
 */
const NARROW_SCREEN = window.matchMedia('(max-width: 900px)');

function setMobileNav(open) {
    const toggle = document.getElementById('nav-toggle');
    const sidebar = document.getElementById('sidebar');
    if (!toggle || !sidebar) return;

    const wasOpen = document.body.classList.contains('nav-open');
    document.body.classList.toggle('nav-open', open);
    toggle.setAttribute('aria-expanded', String(open));
    toggle.setAttribute('aria-label', open ? 'Close menu' : 'Open menu');

    // Keyboard users land in the menu when it opens and back on the button when it closes
    if (open && !wasOpen) sidebar.focus();
    if (!open && wasOpen) toggle.focus();
}

function closeMobileNav() {
    if (NARROW_SCREEN.matches) setMobileNav(false);
}

function initMobileNav() {
    const toggle = document.getElementById('nav-toggle');
    if (!toggle) return;

    toggle.addEventListener('click', () => setMobileNav(!document.body.classList.contains('nav-open')));
    document.getElementById('nav-close').addEventListener('click', () => setMobileNav(false));
    document.getElementById('nav-backdrop').addEventListener('click', () => setMobileNav(false));
    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape' && document.body.classList.contains('nav-open')) setMobileNav(false);
    });

    // Growing the window past the breakpoint shows the normal sidebar: drop the open state
    NARROW_SCREEN.addEventListener('change', (e) => {
        if (!e.matches) {
            document.body.classList.remove('nav-open');
            toggle.setAttribute('aria-expanded', 'false');
        }
    });
}

/**
 * Quick search above the menu: lists the pages that match under their menu entry (the entry's own name matches all of its pages), and
 * puts the menu back the way it was when the box is cleared.
 */
function initNavSearch(nav) {
    const input = document.getElementById('nav-search');
    if (!input) return;

    function apply() {
        const term = input.value.trim().toLowerCase();
        nav.classList.toggle('searching', !!term);
        let any = false;
        nav.querySelectorAll('.nav-section').forEach(section => {
            const name = section.querySelector('.nav-label').textContent;
            let hit = !term || name.toLowerCase().includes(term);
            // a page is found by its own name, or by its entry's and its own ("firewall logs")
            section.querySelectorAll('.nav-pages a').forEach(a => {
                const match = !!term && `${name} ${a.textContent}`.toLowerCase().includes(term);
                a.classList.toggle('hidden', !match);
                hit = hit || match;
            });
            section.classList.toggle('hidden', !hit);
            any = any || hit;
        });
        // Nothing matched: say so instead of leaving an empty menu
        const empty = document.getElementById('nav-empty');
        if (empty) empty.classList.toggle('hidden', !term || any);
    }

    input.addEventListener('input', apply);
    input.addEventListener('keydown', (e) => {
        if (e.key === 'Escape') {
            input.value = '';
            apply();
        }
    });
}

// The links to pages: the menu's entries and results, the tabs, and a few links in the pages
document.addEventListener('click', (e) => {
    const link = e.target.closest('a[data-view]');
    // opening a page in a new tab or window is the browser's job
    if (!link || e.button || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    const inMenu = !!link.closest('#sidebar-nav');
    loadView(link.getAttribute('href').slice(1));
    if (!inMenu) {
        // the link that was pressed went away with its page or tab: the keyboard stays on the tab of the page now shown
        document.querySelector('.view-section:not(.hidden) .tabs a[aria-current="page"]')?.focus({ preventScroll: true });
        return;
    }
    closeMobileNav();
    const search = document.getElementById('nav-search');
    if (search && search.value) {
        // a result was picked: the search is over, and the menu shows where you are again
        search.value = '';
        search.dispatchEvent(new Event('input'));
        if (!NARROW_SCREEN.matches) document.querySelector('#sidebar-nav .nav-item.active')?.focus({ preventScroll: true });
    }
});

// Links inside pages that jump to another page: <a href="#" data-goto="network-physical">
document.addEventListener('click', (e) => {
    const link = e.target.closest('[data-goto]');
    if (!link) return;
    e.preventDefault();
    loadView(link.dataset.goto);
});

// App Shell Initialization
document.addEventListener('DOMContentLoaded', () => {
    const sidebarNav = document.getElementById('sidebar-nav');

    // the mark on the Updates entry, and the bar while a new version is on trial
    if (window.UpdatesModule && sidebarNav) window.UpdatesModule.watch();

    if (sidebarNav) initNavSearch(sidebarNav);

    initMobileNav();

    // The page the address names (a refresh, a bookmark), else the home page of the device: the overview of a router, the access
    // point's page for an access point
    loadView(pageFromAddress() || homeView(), true);

    // the Back and Forward buttons, and an address typed over the current one (browsers send popstate, hashchange or both). A bare "#"
    // (a link that does nothing) is not a place to go to, and the page that is already showing is left alone.
    const followAddress = () => {
        if (location.hash === '#') return;
        const page = pageFromAddress() || homeView();
        if (page !== currentPage || (page === 'device' && deviceFromAddress() !== currentDevice)) loadView(page, true);
    };
    window.addEventListener('popstate', followAddress);
    window.addEventListener('hashchange', followAddress);
});
