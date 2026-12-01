// web/static/scripts/device.js
// A device's own page (#device/<hardware address>), reached from the Clients list: who it is, how it is connected, what it has used over
// time, when it was here and what it is doing now (docs/device-pages.md, phase 1).

window.DevicePage = (function () {
    const RANGE_MS = { '1h': 3600e3, '24h': 24 * 3600e3, '30d': 30 * 24 * 3600e3 };
    const REFRESH_MS = { '1h': 15000, '24h': 30000, '30d': 60000 };
    const COLOR = { down: '0, 114, 206', up: '0, 168, 107' };
    const PAD = { top: 16, right: 20, bottom: 32, left: 70 };
    const FONT = 'Inter, system-ui, sans-serif';

    let mac = null;
    let detail = null;
    let hist = null;
    let range = '24h';
    let timers = [];
    let wired = false;
    let resizeHandler = null;
    let gone = false;

    const $ = (id) => document.getElementById(id);

    // ---------------------------------------------------------------- formatting

    function rateText(bps) {
        if (bps < 1) return '0 bit/s';
        if (bps < 1e3) return bps.toFixed(0) + ' bit/s';
        if (bps < 1e6) return (bps / 1e3).toFixed(bps < 1e4 ? 1 : 0) + ' kbit/s';
        if (bps < 1e9) return (bps / 1e6).toFixed(bps < 1e7 ? 1 : 0) + ' Mbit/s';
        return (bps / 1e9).toFixed(2) + ' Gbit/s';
    }
    function whenText(sec) {
        if (!sec) return 'never';
        const d = new Date(sec * 1000);
        const hm = d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
        const ago = Date.now() / 1000 - sec;
        if (ago < 86400 * 1.5 && new Date().getDate() === d.getDate()) return 'today ' + hm;
        return d.toLocaleDateString([], { month: 'short', day: 'numeric' }) + ' ' + hm;
    }
    function niceCeil(v) {
        if (v <= 0) return 1;
        const p = Math.pow(10, Math.floor(Math.log10(v)));
        const n = v / p;
        return (n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10) * p;
    }
    // where the router's bridge has found the device: its own port, and the switch or access point plugged into it when that has said who it is
    function portText(at) {
        if (!at) return '<span class="form-hint">the switch port is not known yet</span>';
        let t = `<code>${escapeHtml(at.port)}</code>` + (at.vlan > 1 ? ` <span class="form-hint">VLAN ${at.vlan}</span>` : '');
        const n = at.neighbour;
        if (at.direct) return t;
        if (n) {
            const who = n.name || n.chassis_id || 'a switch';
            t += `<br><span class="form-hint">behind ${escapeHtml(who)}${n.port_id ? ', its port ' + escapeHtml(n.port_id) : ''}${n.port_desc ? ' (' + escapeHtml(n.port_desc) + ')' : ''}</span>`;
        } else {
            t += '<br><span class="form-hint">the router sees it on this port: a switch beyond it is not known yet</span>';
        }
        return t;
    }
    const row = (k, v) => v === '' || v == null ? '' : `<div><dt>${k}</dt><dd>${v}</dd></div>`;

    // ---------------------------------------------------------------- the device

    function showMessage(text) {
        const box = $('dev-message');
        box.textContent = text || '';
        box.classList.toggle('hidden', !text);
        box.classList.toggle('form-message--error', !!text);
    }

    function renderDetail() {
        const d = detail;
        if (!d) return;
        $('dev-title').textContent = d.name;
        $('dev-subtitle').textContent = [d.vendor, d.private_address ? 'private hardware address' : '', d.network].filter(Boolean).join(' · ');
        const st = $('dev-status');
        st.textContent = d.status === 'online' ? 'Online' : d.status === 'offline' ? 'Offline' : 'Not known';
        st.className = 'tag ' + (d.status === 'online' ? 'tag-ok' : d.status === 'offline' ? 'tag-warn' : '');
        if (d.blocked) { st.textContent += ' · Blocked'; st.className = 'tag tag-warn'; }
        renderBlock();

        let mac = `<code class="code-mac">${escapeHtml(d.mac)}</code>`;
        if (d.private_address) mac += ' <span class="form-hint" title="The device made up this address itself, to be harder to follow from network to network. It may change, and it names no maker.">private address</span>';
        else if (d.vendor) mac += ` <span class="form-hint">${escapeHtml(d.vendor)}</span>`;
        let ip = escapeHtml(d.ip || '–');
        if (d.static) ip += ' <span class="tag" title="The device has an address of its own: it did not ask this router for one">Static</span>';
        if (d.seen_on) ip += ` <span class="tag tag-draft" title="The router sees this device on ${escapeHtml(d.seen_on)}, but its address belongs to ${escapeHtml(d.network)}">Seen on ${escapeHtml(d.seen_on)}</span>`;
        $('dev-identity').innerHTML = [
            row('Name', escapeHtml(d.name)),
            d.nickname ? row('Host name', escapeHtml(d.hostname || '–')) : row('Nickname', '<span class="form-hint">none: name it on the Clients page</span>'),
            row('Hardware address', mac),
            row('Address', ip),
            row('Network', escapeHtml(d.network || '–')),
            row('Reserved address', d.reserved ? escapeHtml(d.reservation || 'yes') : 'no'),
            d.lease_text ? row('Lease', escapeHtml(d.lease_text)) : '',
        ].join('');

        const rows = [];
        if (d.status === 'online') rows.push(row('Status', 'Online now'));
        else rows.push(row('Status', d.status === 'offline' ? `Offline, last seen ${whenText(d.last_seen)}` : 'Not known (this system cannot ask)'));
        // a watched access point or switch that has the device (docs/device-pages.md, phase 3)
        const ap = d.edge && d.edge.kind === 'peakroute-ap' ? d.edge : null;
        const sw = d.edge && !ap ? d.edge : null;
        if (d.connection === 'wifi') {
            rows.push(row('Connected by', 'Wi-Fi'));
            if (d.wifi) rows.push(row('Access point', 'This router'));
            else if (ap) rows.push(row('Access point', escapeHtml(ap.device_name) + staleTag(ap)));
            rows.push(row('Wi-Fi network', escapeHtml(d.ssid || '–') + (d.band ? ' · ' + escapeHtml(d.band) : '')));
        } else if (d.connection === 'wired') {
            rows.push(row('Connected by', 'Cable'));
            // a watched switch says exactly where; without one, all the router knows is which of its own ports leads there
            if (sw) rows.push(...switchRows(sw));
            else {
                rows.push(row('Router port', portText(d.attached)));
                // plugged straight in: the router's own port is the device's link
                const at = d.attached;
                if (at && at.speed_mbps) rows.push(row('Port link', `Up · ${speedText(at.speed_mbps)}`));
            }
        } else {
            rows.push(row('Connected by', 'Not known'));
            if (sw) rows.push(...switchRows(sw));
        }
        rows.push(row('Used through the router', `${formatBytes(d.total_bytes)} since it was first counted`));
        $('dev-connection').innerHTML = rows.join('');
        renderEvents();
    }

    const staleTag = (e) => e.stale ? ' <span class="tag tag-warn" title="That device is not answering now: this is where it last saw this one">last known</span>' : '';
    const speedText = (m) => m >= 1000 ? `${m / 1000} Gbit/s` : `${m} Mbit/s`;

    function switchRows(e) {
        let port = escapeHtml(e.port) + (e.alias ? ` <span class="form-hint">${escapeHtml(e.alias)}</span>` : '');
        if (e.uplink) port += ` <br><span class="form-hint">leads on to ${escapeHtml((e.neighbour && (e.neighbour.name || e.neighbour.chassis_id)) || 'more equipment')}: the device is further along</span>`;
        const link = [e.up ? 'Up' : 'Down', e.up && e.speed_mbps ? speedText(e.speed_mbps) : '', e.vlan ? `VLAN ${e.vlan}` : ''].filter(Boolean).join(' · ');
        return [row('Switch', escapeHtml(e.device_name) + staleTag(e)), row('Switch port', port), row('Port link', link)];
    }

    function eventText(e) {
        const how = e.connection === 'wifi' ? `on Wi-Fi ${escapeHtml(e.ssid || '')}${e.band ? ' ' + escapeHtml(e.band) : ''}` : e.connection === 'wired' ? 'by cable' : '';
        if (!e.online) return 'Went offline';
        return `Online ${how}${e.network ? ' on ' + escapeHtml(e.network) : ''}`.replace(/\s+/g, ' ').trim();
    }

    function renderEvents() {
        const ul = $('dev-events');
        const ev = (detail && detail.events) || [];
        if (detail && !detail.history_kept) { redraw(ul, '<li class="form-hint">The history is not kept on this system.</li>'); return; }
        redraw(ul, ev.length
            ? ev.slice(0, 12).map(e => `<li>${escapeHtml(whenText(e.at))} <span class="form-hint">${eventText(e)}</span></li>`).join('')
            : '<li class="form-hint">Nothing has been recorded for this device yet: changes are written from now on.</li>');
    }

    // what says how the device is now, or belongs to the chart's window: nothing of it may stay for a device that is not there
    function clearNotes() {
        $('dev-status').textContent = '';
        $('dev-status').className = 'tag';
        ['dev-presence-note', 'dev-strip-from', 'dev-strip-to', 'dev-conn-note', 'dev-dns-note', 'dev-fw-note'].forEach(id => { $(id).textContent = ''; });
        $('dev-hover').innerHTML = '&nbsp;';
    }

    async function loadDetail() {
        const m = mac;
        const res = await apiFetch('/api/v1/clients/' + encodeURIComponent(m));
        if (!res || m !== mac) return;
        if (res.status === 404) {
            gone = true;
            clearNotes();
            $('dev-block').innerHTML = '';
            drawChart();
            showMessage('This device is not in the list any more (it was removed, or it has not been seen). Go back to the Clients page.');
            return;
        }
        if (!res.ok) { showMessage('The device could not be read.'); return; }
        gone = false;
        showMessage('');
        const body = await res.json();
        if (m !== mac) return;
        detail = body;
        renderDetail();
        renderPresence();
    }

    // ---------------------------------------------------------------- usage

    async function loadHistory() {
        const r = range, m = mac;
        const res = await apiFetch(`/api/v1/clients/${encodeURIComponent(m)}/history?range=${r}`);
        if (!res || !res.ok) { if (res && res.status === 501) { hist = null; drawChart(); } return; }
        const data = await res.json();
        if (r !== range || m !== mac) return;
        hist = data;
        renderStats();
        drawChart();
        renderPresence();
    }

    function renderStats() {
        if (!hist) { $('dev-stats').innerHTML = ''; return; }
        $('dev-stats').innerHTML = [
            row('Received', formatBytes(hist.total_down)),
            row('Sent', formatBytes(hist.total_up)),
            row('Busiest download', hist.peak_down_bps ? rateText(hist.peak_down_bps) : '–'),
            row('Busiest upload', hist.peak_up_bps ? rateText(hist.peak_up_bps) : '–'),
        ].join('');
    }

    function drawChart() {
        const canvas = $('dev-canvas');
        if (!canvas) return;
        const holder = canvas.parentElement.getBoundingClientRect();
        if (!holder.width) return;
        const dpr = window.devicePixelRatio || 1;
        const width = holder.width, height = 220;
        canvas.width = Math.round(width * dpr);
        canvas.height = Math.round(height * dpr);
        canvas.style.width = width + 'px';
        canvas.style.height = height + 'px';
        const ctx = canvas.getContext('2d');
        ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
        ctx.clearRect(0, 0, width, height);
        ctx.font = `11px ${FONT}`;
        const ink = chartColors();

        if (!hist || !hist.points.length) {
            ctx.fillStyle = ink.muted;
            ctx.textAlign = 'center';
            canvas._geo = null; // nothing to point at: not the figures of what was drawn before
            ctx.fillText(!hist ? (gone ? 'Nothing is known of this device.' : detail && detail.history_kept === false ? 'The history is not kept on this system.' : 'Loading…')
                : 'Nothing was sent or received in this window yet.', width / 2, height / 2);
            return;
        }
        const gw = width - PAD.left - PAD.right, gh = height - PAD.top - PAD.bottom;
        const bucket = hist.bucket_seconds;
        const minT = hist.to - RANGE_MS[range] / 1000, span = RANGE_MS[range] / 1000;
        const rates = hist.points.map(p => ({ t: p.t, up: p.up * 8 / bucket, down: p.down * 8 / bucket }));
        const top = niceCeil(Math.max(1, ...rates.map(p => Math.max(p.up, p.down))) * 1.1);
        const x = (t) => PAD.left + ((t - minT) / span) * gw;
        const y = (v) => PAD.top + gh - (v / top) * gh;

        ctx.strokeStyle = ink.grid; ctx.lineWidth = 1; ctx.fillStyle = ink.text; ctx.textAlign = 'right';
        for (let i = 0; i <= 4; i++) {
            const gy = PAD.top + (gh / 4) * i;
            ctx.beginPath(); ctx.moveTo(PAD.left, gy); ctx.lineTo(width - PAD.right, gy); ctx.stroke();
            ctx.fillText(rateText(top - (top / 4) * i), PAD.left - 8, gy + 4);
        }
        ctx.textAlign = 'center';
        for (let i = 0; i < 5; i++) {
            const tx = PAD.left + (gw / 4) * i, t = minT + (span / 4) * i;
            const d = new Date(t * 1000);
            const label = range === '30d' ? `${d.getMonth() + 1}/${d.getDate()}` : d.toLocaleTimeString([], { hour12: false, hour: '2-digit', minute: '2-digit' });
            ctx.fillText(label, tx, height - 10);
        }
        // a bar for every bucket that had traffic: what was received behind, what was sent in front
        const barW = Math.max(2, (bucket / span) * gw - 1);
        rates.forEach(p => {
            const bx = x(p.t);
            ctx.fillStyle = `rgba(${COLOR.down}, 0.6)`;
            ctx.fillRect(bx, y(p.down), barW, PAD.top + gh - y(p.down));
            ctx.fillStyle = `rgba(${COLOR.up}, 0.85)`;
            ctx.fillRect(bx, y(p.up), barW, PAD.top + gh - y(p.up));
        });
        canvas._geo = { minT, span, gw, bucket, rates };
    }

    function hoverMove(e) {
        const canvas = $('dev-canvas'), g = canvas._geo;
        if (!g) return;
        const rect = canvas.getBoundingClientRect();
        const mx = e.clientX - rect.left;
        if (mx < PAD.left || mx > rect.width - PAD.right) { $('dev-hover').innerHTML = '&nbsp;'; return; }
        const t = g.minT + ((mx - PAD.left) / g.gw) * g.span;
        const p = g.rates.find(r => t >= r.t && t < r.t + g.bucket);
        const when = new Date(t * 1000).toLocaleString([], { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
        $('dev-hover').textContent = p ? `${when}: received ${rateText(p.down)}, sent ${rateText(p.up)}` : `${when}: nothing`;
    }

    // ---------------------------------------------------------------- presence

    function renderPresence() {
        const strip = $('dev-strip');
        if (!hist) { strip.innerHTML = ''; return; }
        const from = hist.from, to = hist.to, span = Math.max(1, to - from);
        strip.innerHTML = (hist.segments || []).map(s => {
            const l = Math.max(0, (s.from - from) / span * 100), w = Math.max(0.2, (s.to - Math.max(s.from, from)) / span * 100);
            const title = `${s.online ? 'Online' : 'Offline'} ${whenText(Math.max(s.from, from))} – ${whenText(s.to)}`;
            return `<div class="seg ${s.online ? 'on' : 'off'}" style="left:${l}%;width:${w}%" title="${escapeHtml(title)}"></div>`;
        }).join('');
        $('dev-strip-from').textContent = whenText(from);
        $('dev-strip-to').textContent = 'now';
        const known = (hist.segments || []).length > 0;
        $('dev-presence-note').textContent = known ? 'Green: online. Grey: offline.' : 'Nothing is known for this window yet.';
    }

    // ---------------------------------------------------------------- connections now

    async function loadConnections() {
        if (!detail || !detail.ip) return;
        const res = await apiFetch('/api/v1/firewall/connections?limit=25&ip=' + encodeURIComponent(detail.ip));
        if (!res || !res.ok) return;
        const rep = await res.json();
        const body = $('dev-conns');
        if (!rep.known) { redraw(body, '<tr><td colspan="5" class="table-placeholder">The connection table cannot be read on this system.</td></tr>'); $('dev-conn-note').textContent = ''; return; }
        $('dev-conn-note').textContent = rep.total > rep.shown ? `the busiest ${rep.shown} of ${rep.total}` : `${rep.total} open`;
        if (!rep.connections.length) { redraw(body, '<tr><td colspan="5" class="table-placeholder">Nothing is open right now.</td></tr>'); return; }
        redraw(body, rep.connections.map(c => {
            const out = c.src === detail.ip; // the device started it; else it was forwarded to the device
            const remote = out ? `${c.dst}:${c.dport}` : `${c.src}:${c.sport}`;
            const sent = out ? c.bytes : c.reply_bytes, got = out ? c.reply_bytes : c.bytes;
            return `<tr><td>${escapeHtml(c.proto.toUpperCase())}</td><td><code>${escapeHtml(remote)}</code>${out ? '' : ' <span class="form-hint">came in</span>'}</td>
                <td>${escapeHtml(c.state || (c.unreplied ? 'no answer' : ''))}</td><td>${formatBytes(sent)}</td><td>${formatBytes(got)}</td></tr>`;
        }).join(''));
    }

    // ---------------------------------------------------------------- DNS and firewall (docs/device-pages.md, sections 5 and 6)

    const clock = (ms) => whenText(Math.floor(ms / 1000));

    function domainList(list) {
        return list.length ? `<ol class="dev-top">${list.map(d => `<li><code>${escapeHtml(d.name)}</code> <span class="form-hint">${d.count}</span></li>`).join('')}</ol>` : '<p class="form-hint">None.</p>';
    }

    async function loadDNS() {
        if (!detail) return;
        const box = $('dev-dns'), note = $('dev-dns-note');
        const res = await apiFetch(`/api/v1/clients/${encodeURIComponent(mac)}/dns`);
        if (!res || !res.ok) { redraw(box, '<p class="form-hint">Could not be read.</p>'); return; }
        const r = await res.json();
        note.textContent = '';
        if (!r.filtering) { redraw(box, '<p class="form-hint">DNS filtering is off, so the router does not keep what devices ask for. Turn it on for a network under DNS to see this.</p>'); return; }
        if (!r.filtered) { redraw(box, `<p class="form-hint">DNS filtering is not on for ${escapeHtml(r.network || 'this device\'s network')}: its questions are not kept.</p>`); return; }
        if (r.error) { redraw(box, `<p class="form-hint">${escapeHtml(r.error)}</p>`); return; }
        if (!r.seen) { redraw(box, '<p class="form-hint">AdGuard Home has no questions from this device yet.</p>'); return; }
        note.textContent = `${r.seen} lately, ${r.blocked} blocked`;
        const rows = (r.queries || []).map(q => `<tr><td>${escapeHtml(clock(q.time))}</td><td><code>${escapeHtml(q.name)}</code></td><td>${escapeHtml(q.type || '')}</td>
            <td>${q.blocked ? `<span class="tag tag-warn" title="${escapeHtml(q.rule || q.reason || '')}">Blocked</span>` : escapeHtml(q.cached ? 'cached' : (q.status || ''))}</td></tr>`).join('');
        redraw(box, `<div class="dev-two">
                <div><h3>Asked most</h3>${domainList(r.top || [])}</div>
                <div><h3>Blocked most</h3>${domainList(r.top_blocked || [])}</div></div>
            <div class="table-container"><table class="data-table"><thead><tr><th>When</th><th>Name</th><th>Type</th><th>Answer</th></tr></thead><tbody>${rows}</tbody></table></div>
            <p class="form-hint">The newest questions AdGuard Home has of this device. Its own page has the full log and the filters.</p>`);
    }

    function actionTag(a) {
        return a ? `<span class="tag ${a === 'allow' ? 'tag-ok' : 'tag-warn'}">${a === 'allow' ? 'Allow' : a === 'block' ? 'Block' : 'Reject'}</span>` : '';
    }

    async function loadFirewall() {
        if (!detail) return;
        const box = $('dev-fw'), note = $('dev-fw-note');
        const res = await apiFetch(`/api/v1/clients/${encodeURIComponent(mac)}/firewall`);
        if (!res || !res.ok) { redraw(box, '<p class="form-hint">Could not be read.</p>'); return; }
        const r = await res.json();
        const own = (r.rules || []).filter(x => x.scope === 'device'), wide = (r.rules || []).filter(x => x.scope === 'network');
        const ruleRow = (x) => `<li>${actionTag(x.action)} <a href="#" data-goto="firewall-rules">${escapeHtml(x.name)}</a>
            <span class="form-hint">${escapeHtml(x.text)}</span></li>`;
        const parts = [];
        if (r.forwards && r.forwards.length) {
            parts.push(`<h3>Port forwards to this device</h3><ul class="dev-rules">${r.forwards.map(f => `<li><a href="#" data-goto="firewall-forwards">${escapeHtml(f.name)}</a> <span class="form-hint">${escapeHtml(f.text)}</span></li>`).join('')}</ul>`);
        }
        if (own.length) parts.push(`<h3>Rules that name this device</h3><ul class="dev-rules">${own.map(ruleRow).join('')}</ul>`);
        if (wide.length) parts.push(`<details data-keep="wide-rules"><summary>${wide.length} rule${wide.length === 1 ? '' : 's'} for everything on ${escapeHtml(r.network_name || 'its network')}</summary><ul class="dev-rules">${wide.map(ruleRow).join('')}</ul></details>`);
        if (!parts.length) parts.push('<p class="form-hint">No rule or port forward names this device or its network.</p>');
        if (!r.log_known) {
            parts.push('<p class="form-hint">The firewall log cannot be read on this system.</p>');
        } else if (!(r.log || []).length) {
            parts.push(`<h3>Logged packets</h3><p class="form-hint">Nothing in the last ${r.log_days} days. Only rules with logging on are recorded.</p>`);
        } else {
            // the port logged is the destination's: the other end's for what the device sent, the device's own for what came to it
            const traffic = (l) => l.direction === 'from'
                ? `to <code>${escapeHtml(l.peer)}${l.port ? ':' + l.port : ''}</code> ${escapeHtml((l.proto || '').toUpperCase())}`
                : `from <code>${escapeHtml(l.peer)}</code> ${escapeHtml((l.proto || '').toUpperCase())}${l.port ? ' to its port ' + l.port : ''}`;
            const rows = r.log.map(l => `<tr><td>${escapeHtml(clock(l.last))}</td><td>${actionTag(l.action)} ${escapeHtml(l.name)}</td>
                <td>${traffic(l)}</td><td>${l.count > 1 ? l.count + '×' : ''}</td></tr>`).join('');
            parts.push(`<h3>Logged packets, last ${r.log_days} days</h3><div class="table-container"><table class="data-table"><thead><tr><th>Last seen</th><th>Rule</th><th>Traffic</th><th>Times</th></tr></thead><tbody>${rows}</tbody></table></div>`);
        }
        note.textContent = '';
        redraw(box, parts.join(''));
    }

    // ---------------------------------------------------------------- blocking (docs/firewall.md, "Blocked devices")

    let blockBusy = false;
    let blockError = '';

    function renderBlock() {
        const box = $('dev-block');
        const d = detail;
        if (!d) { redraw(box, ''); return; }
        const willBeBlocked = d.block_change === 'added' || (d.blocked && d.block_change !== 'removed');
        let label = 'Block this device', note = 'Stops it reaching the internet and your other networks. It stays connected to its own network.';
        if (d.block_change === 'added') { label = 'Cancel blocking'; note = 'It will be blocked when you commit the change from the bar at the top.'; }
        else if (d.block_change === 'removed') { label = 'Keep it blocked'; note = 'It will be unblocked when you commit the change from the bar at the top.'; }
        else if (d.blocked) { label = 'Unblock this device'; note = 'It cannot reach the internet or your other networks.'; }
        redraw(box, `<div class="dev-block">
            <button type="button" class="cfg-btn ${willBeBlocked ? 'cfg-btn--ghost' : 'cfg-btn--danger'}" id="dev-block-btn" data-to="${willBeBlocked ? '' : '1'}"${blockBusy ? ' disabled' : ''}>${label}</button>
            <span class="form-hint">${note}</span>
            ${blockError ? `<p class="field-error" role="alert">${escapeHtml(blockError)}</p>` : ''}</div>`);
    }

    async function setBlocked(on) {
        blockBusy = true; blockError = ''; renderBlock();
        const res = await apiFetch(`/api/v1/clients/${encodeURIComponent(mac)}/block`, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ blocked: on, name: detail ? detail.name : '' }) });
        blockBusy = false;
        if (!res || !res.ok) {
            let err = {};
            try { err = res ? await res.json() : {}; } catch (e) { /* not JSON */ }
            blockError = err.error || 'The change could not be saved.';
            renderBlock();
            return;
        }
        if (window.ConfigBanner) window.ConfigBanner.refresh();
        await loadDetail();
    }

    // ---------------------------------------------------------------- lifecycle

    function pickRange(r) {
        range = r;
        document.querySelectorAll('#dev-picker .time-btn').forEach(b => b.classList.toggle('active', b.dataset.range === r));
        hist = null;
        drawChart();
        loadHistory();
        schedule();
    }

    function schedule() {
        timers.forEach(clearInterval);
        timers = [
            setInterval(() => { if (!gone) loadDetail().then(loadConnections); }, 10000),
            setInterval(() => { if (!gone) { loadDNS(); loadFirewall(); } }, 30000),
            setInterval(() => { if (!gone) loadHistory(); }, REFRESH_MS[range]),
        ];
    }

    function wire() {
        if (wired) return;
        wired = true;
        $('dev-picker').addEventListener('click', (e) => {
            const b = e.target.closest('.time-btn');
            if (b) pickRange(b.dataset.range);
        });
        $('dev-block').addEventListener('click', (e) => {
            const b = e.target.closest('#dev-block-btn');
            if (b && !blockBusy) setBlocked(!!b.dataset.to);
        });
        $('dev-canvas').addEventListener('mousemove', hoverMove);
        $('dev-canvas').addEventListener('mouseleave', () => { $('dev-hover').innerHTML = '&nbsp;'; });
    }

    function init(address) {
        wire();
        mac = String(address || '').toLowerCase();
        detail = null; hist = null; gone = false; blockBusy = false; blockError = '';
        showMessage('');
        $('dev-title').textContent = 'Device';
        $('dev-subtitle').textContent = '';
        ['dev-identity', 'dev-connection', 'dev-stats', 'dev-events', 'dev-strip', 'dev-conns', 'dev-dns', 'dev-fw', 'dev-block'].forEach(id => { $(id).innerHTML = ''; });
        clearNotes();
        document.querySelectorAll('#dev-picker .time-btn').forEach(b => b.classList.toggle('active', b.dataset.range === range));
        drawChart();
        loadDetail().then(() => { loadConnections(); loadDNS(); loadFirewall(); });
        loadHistory();
        schedule();
        resizeHandler = () => drawChart();
        window.addEventListener('resize', resizeHandler);
        return () => {
            timers.forEach(clearInterval);
            timers = [];
            window.removeEventListener('resize', resizeHandler);
        };
    }

    window.addEventListener('themechange', () => drawChart());

    return { init };
})();
