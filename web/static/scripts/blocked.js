// web/static/scripts/blocked.js
// The blocked devices, on the Firewall rules page: the one place that lists them all, also those that are no longer on the Clients list. A
// device is blocked on its own page; here it can be unblocked. Changes are a draft until they are committed. docs/firewall.md.

window.BlockedModule = (function () {
    let data = null;     // GET /api/v1/blocked
    let busy = false;
    let error = '';
    let timer = null;
    let wired = false;

    const $ = (id) => document.getElementById(id);

    function render() {
        const box = $('blocked-body');
        if (!box) return;
        if (!data || !data.devices.length) { box.innerHTML = ''; return; }
        const lock = busy || !data.editable;
        const rows = data.devices.map(d => {
            const state = d.pending === 'added' ? '<span class="tag tag-draft">Block in draft</span>' : d.pending === 'removed' ? '<span class="tag tag-draft">Unblock in draft</span>' : '<span class="tag tag-warn">Blocked</span>';
            const to = d.pending === 'removed';
            return `<div class="fw-row fw-rule">
                <div class="fw-main"><div class="fw-name"><strong>${escapeHtml(d.name || d.mac)}</strong> ${state}</div><div class="form-hint fw-text"><code>${escapeHtml(d.mac)}</code></div></div>
                <div class="fw-actions"><button type="button" class="cfg-btn cfg-btn--ghost blocked-set" data-mac="${escapeHtml(d.mac)}" data-to="${to ? '1' : ''}"${lock ? ' disabled' : ''}>${to ? 'Keep it blocked' : d.pending === 'added' ? 'Cancel' : 'Unblock'}</button></div></div>`;
        }).join('');
        box.innerHTML = `<section class="card">
            <div class="net-card-head"><h2>Blocked devices</h2><span class="tag">${data.devices.length}</span></div>
            <p class="form-hint">These cannot reach the internet or your other networks, whatever the rules above say. They stay connected to their own network. Block a device on its page (Clients).</p>
            ${error ? `<div class="form-message" role="alert">${escapeHtml(error)}</div>` : ''}
            <div class="fw-list">${rows}</div></section>`;
    }

    async function load() {
        const res = await apiFetch('/api/v1/blocked');
        if (res && res.ok) data = await res.json();
        render();
    }

    async function set(mac, on) {
        busy = true; error = ''; render();
        const res = await apiFetch(`/api/v1/clients/${encodeURIComponent(mac)}/block`, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ blocked: on }) });
        busy = false;
        if (res && res.ok) {
            data = await res.json();
            if (window.ConfigBanner) window.ConfigBanner.refresh();
        } else {
            let err = {};
            try { err = res ? await res.json() : {}; } catch (e) { /* not JSON */ }
            error = err.error || 'The change could not be saved.';
        }
        render();
    }

    function wire() {
        if (wired) return;
        wired = true;
        $('blocked-body').addEventListener('click', (e) => {
            const b = e.target.closest('.blocked-set');
            if (b && !busy) set(b.dataset.mac, !!b.dataset.to);
        });
    }

    function init() {
        wire();
        data = null; busy = false; error = '';
        render();
        load();
        timer = setInterval(() => { if (!busy) load(); }, 10000); // a commit from the bar changes what is pending
        return () => { clearInterval(timer); timer = null; };
    }

    return { init };
})();
