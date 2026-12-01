window.SysLogsModule = (() => {
    let logTimerId = null;
    let isAutoScrollEnabled = true;

    // apiFetch sends a session that has ended to the sign-in page
    async function fetchLogs() {
        const res = await apiFetch('/api/v1/system/logs?limit=150');
        let logs;
        try {
            if (res && res.ok) logs = await res.json();
        } catch (e) {
            console.error('Failed to sync system logs:', e);
        }
        // the server answers null when there is nothing
        if (logs === undefined) failed(); else renderLogs(logs || []);
    }

    // said on the badge, so that old lines are not taken for what is happening now
    function failed() {
        setStatus('Not answering, trying again');
        const container = document.getElementById('syslog-entries-container');
        if (container && !container.querySelector('.syslog-row')) container.innerHTML = '<div class="table-placeholder">The system log cannot be read.</div>';
    }

    function setStatus(text) {
        const badge = document.getElementById('syslog-status');
        if (badge) badge.textContent = text;
    }

    function renderLogs(logs) {
        const container = document.getElementById('syslog-entries-container');
        if (!container || !Array.isArray(logs)) return;
        setStatus('Polling (5s)');
        if (!logs.length) { container.innerHTML = '<div class="table-placeholder">The system log has no entries.</div>'; return; }

        container.innerHTML = logs.map(log => {
            let dateStr = '';
            if (log.timestamp) {
                const ms = parseInt(log.timestamp, 10) / 1000;
                if (!isNaN(ms)) {
                    dateStr = new Date(ms).toLocaleTimeString();
                }
            }

            return `
            <div class="syslog-row priority-${log.priority || '6'}">
            <span class="syslog-time">${dateStr}</span>
            <span class="syslog-ident">[${escapeHtml(log.identifier || 'kernel')}]</span>
            <span class="syslog-msg">${escapeHtml(log.message)}</span>
            </div>
            `;
        }).join('');

        if (isAutoScrollEnabled) {
            container.scrollTop = container.scrollHeight;
        }
    }


    function handleScroll(e) {
        const container = e.target;
        const atBottom = container.scrollHeight - container.scrollTop - container.clientHeight < 40;
        isAutoScrollEnabled = atBottom;
    }

    return {
        init: () => {
            fetchLogs();
            logTimerId = setInterval(fetchLogs, 5000); // Poll every 5s

            const container = document.getElementById('syslog-entries-container');
            if (container) {
                container.addEventListener('scroll', handleScroll);
            }

            // Return cleanup teardown method for app.js router
            return () => {
                if (logTimerId) clearInterval(logTimerId);
                if (container) {
                    container.removeEventListener('scroll', handleScroll);
                }
            };
        }
    };
})();
