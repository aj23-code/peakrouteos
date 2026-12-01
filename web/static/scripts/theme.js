// web/static/scripts/theme.js
// Light or dark: the system's choice, until the switch is used (kept in this browser only). Loaded in the head of every page, so that
// nothing is drawn in the wrong look first.

(function () {
    const KEY = 'theme';
    const root = document.documentElement;
    const system = window.matchMedia('(prefers-color-scheme: light)');
    const systemLook = () => (system.matches ? 'light' : 'dark');

    // browser storage can be switched off or throw: the page then follows the system
    let chosen = null;
    try { chosen = localStorage.getItem(KEY); } catch (e) { /* optional */ }
    if (chosen !== 'light' && chosen !== 'dark') chosen = null;

    function apply() {
        const look = chosen || systemLook();
        root.dataset.theme = look;
        const button = document.getElementById('theme-toggle');
        if (button) button.textContent = look === 'dark' ? 'Light look' : 'Dark look'; // what pressing it gives
        window.dispatchEvent(new Event('themechange')); // the charts are drawn on a canvas: they draw themselves again
    }

    function toggle() {
        const next = root.dataset.theme === 'dark' ? 'light' : 'dark';
        // choosing what the system shows is going back to following it
        chosen = next === systemLook() ? null : next;
        try {
            if (chosen) localStorage.setItem(KEY, chosen);
            else localStorage.removeItem(KEY);
        } catch (e) { /* optional */ }
        apply();
    }

    apply();
    system.addEventListener('change', apply);
    document.addEventListener('DOMContentLoaded', () => {
        const button = document.getElementById('theme-toggle');
        if (button) button.addEventListener('click', toggle);
        apply();
    });
})();

// The colours of what the charts draw around their lines, from the stylesheet (it has them for both looks)
function chartColors() {
    const style = getComputedStyle(document.documentElement);
    const of = (name) => style.getPropertyValue('--chart-' + name).trim();
    return {
        grid: of('grid'), text: of('text'), muted: of('muted'), crosshair: of('crosshair'), ring: of('ring'),
        tipBg: of('tip-bg'), tipBorder: of('tip-border'), tipText: of('tip-text'), bad: of('bad'), line: of('line'),
    };
}
