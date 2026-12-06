(() => {
    "use strict";

    const button = document.getElementById("copy-art");
    const source = document.getElementById("copy-source");
    const status = document.getElementById("copy-status");
    if (!button || !source || !status) {
        return;
    }

    async function copyArt() {
        if (button.getAttribute("aria-disabled") === "true") {
            return;
        }

        if (!navigator.clipboard?.writeText) {
            status.textContent = "Clipboard access is unavailable. Use a secure connection in a browser that supports copying.";
            return;
        }

        status.textContent = "";
        button.setAttribute("aria-disabled", "true");
        try {
            await navigator.clipboard.writeText(source.textContent);
            status.textContent = "ASCII art copied.";
        } catch {
            status.textContent = "Could not copy ASCII art. Check your browser’s clipboard permissions and try again.";
        } finally {
            button.removeAttribute("aria-disabled");
        }
    }

    button.addEventListener("click", copyArt);
    button.hidden = false;
})();
