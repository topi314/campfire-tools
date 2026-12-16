// The Wrapped page: picks a club and plays saved Wrappeds in a dialog.

import {isExporting, load, reset} from "./player.js";

const $ = (id) => document.getElementById(id);
const dialog = $("wv-dialog");

document.querySelectorAll("[data-watch]").forEach((b) => b.addEventListener("click", () => {
    $("wv-title").textContent = `${b.dataset.name} ${b.dataset.year}`;
    dialog.showModal();
    load(b.dataset);
}));
$("wv-close").addEventListener("click", () => dialog.close());
dialog.addEventListener("close", () => {
    // The event comes a bit later, another Wrapped may already be open by then.
    if (!dialog.open) {
        reset();
    }
});
// A click next to the dialog closes it, but not by accident while a video is created.
dialog.addEventListener("click", (e) => {
    if (e.target === dialog && !isExporting()) {
        dialog.close();
    }
});

$("wrapped-pick")?.addEventListener("submit", (e) => {
    e.preventDefault();
    window.location.href = $("wrapped-club").value;
});
