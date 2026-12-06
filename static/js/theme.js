(() => {
    "use strict";

    const storageKey = "ascii-art-web-theme";
    const root = document.documentElement;
    const systemPreference = window.matchMedia?.("(prefers-color-scheme: light)");
    let explicitTheme = readPreference();
    let toggle;

    function readPreference() {
        try {
            const saved = window.localStorage.getItem(storageKey);
            return saved === "light" || saved === "dark" ? saved : null;
        } catch {
            return null;
        }
    }

    function savePreference(theme) {
        try {
            window.localStorage.setItem(storageKey, theme);
        } catch {
            // The in-memory preference still applies to the current page.
        }
    }

    function syncToggle() {
        toggle?.setAttribute("aria-pressed", String(root.dataset.theme === "dark"));
    }

    function applyTheme(theme) {
        root.dataset.theme = theme;
        syncToggle();
    }

    function applyPreferredTheme() {
        applyTheme(explicitTheme ?? (systemPreference?.matches ? "light" : "dark"));
    }

    applyPreferredTheme();
    systemPreference?.addEventListener?.("change", applyPreferredTheme);

    document.addEventListener("DOMContentLoaded", () => {
        toggle = document.getElementById("theme-toggle");
        if (!toggle) {
            return;
        }

        toggle.addEventListener("click", () => {
            explicitTheme = root.dataset.theme === "dark" ? "light" : "dark";
            applyTheme(explicitTheme);
            savePreference(explicitTheme);
        });

        syncToggle();
        toggle.hidden = false;
    }, { once: true });
})();
