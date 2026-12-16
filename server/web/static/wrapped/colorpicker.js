// A color picker that opens next to a button: a field for brightness and strength, a hue slider, ready colors
// and a hex field. Changes show right away.

import {toRGB} from "./themes.js";

let open = null;

const clamp = (v) => Math.max(0, Math.min(1, v));

export function toHSV(hex) {
    const [r, g, b] = toRGB(hex).map((v) => v / 255);
    const max = Math.max(r, g, b);
    const range = max - Math.min(r, g, b);
    let h = 0;
    if (range > 0) {
        h = max === r ? ((g - b) / range) % 6 : max === g ? (b - r) / range + 2 : (r - g) / range + 4;
    }
    return {h: (h * 60 + 360) % 360, s: max > 0 ? range / max : 0, v: max};
}

export function fromHSV({h, s, v}) {
    const part = (n) => {
        const k = (n + h / 60) % 6;
        return v - v * s * Math.max(0, Math.min(k, 4 - k, 1));
    };
    return "#" + [part(5), part(3), part(1)].map((c) => Math.round(c * 255).toString(16).padStart(2, "0")).join("");
}

// parseHex accepts colors with or without #, short or long, and returns them in full or null.
export function parseHex(text) {
    const match = text.trim().match(/^#?([0-9a-f]{3}|[0-9a-f]{6})$/i);
    if (!match) {
        return null;
    }
    const hex = match[1].length === 3 ? [...match[1]].map((c) => c + c).join("") : match[1];
    return "#" + hex.toLowerCase();
}

function node(tag, className, props = {}) {
    return Object.assign(document.createElement(tag), {className}, props);
}

export function closeColorPicker() {
    if (open) {
        open.close();
    }
}

// openColorPicker shows the picker for a button. onInput gets every color, onClose whether it changed, and note
// returns a short remark about a color, like a warning that it is hard to read.
export function openColorPicker(anchor, {label, color, swatches = [], onInput, onClose, note = () => ""}) {
    closeColorPicker();
    const start = color;
    let current = color;
    let hsv = toHSV(color);

    const box = node("div", "color-picker");
    box.setAttribute("role", "dialog");
    box.setAttribute("aria-label", `Color: ${label}`);

    const field = node("div", "color-picker-field", {tabIndex: 0});
    field.setAttribute("role", "slider");
    field.setAttribute("aria-label", "Strength and brightness, use the arrow keys");
    const knob = node("span", "color-picker-knob");
    field.append(knob);

    const hue = node("input", "color-picker-hue", {type: "range", min: 0, max: 359, step: 1});
    hue.setAttribute("aria-label", "Hue");

    const preview = node("span", "color-picker-preview");
    const hex = node("input", "color-picker-hex", {type: "text", maxLength: 7, spellcheck: false, autocomplete: "off"});
    hex.setAttribute("aria-label", "Hex color");
    const row = node("div", "color-picker-row");
    row.append(preview, hex);
    if ("EyeDropper" in window) {
        const dropper = node("button", "", {type: "button", textContent: "Pick", title: "Pick a color from the screen"});
        dropper.addEventListener("click", async () => {
            try {
                set((await new window.EyeDropper().open()).sRGBHex);
            } catch (e) {
                // The user left the eyedropper without picking.
            }
        });
        row.append(dropper);
    }

    const ready = node("div", "color-picker-swatches");
    for (const swatch of new Set(swatches.map((s) => s.toLowerCase()))) {
        const button = node("button", "color-picker-swatch", {type: "button", title: swatch});
        button.style.backgroundColor = swatch;
        button.setAttribute("aria-label", `Use ${swatch}`);
        button.addEventListener("click", () => set(swatch));
        ready.append(button);
    }

    const remark = node("p", "color-picker-note");
    remark.setAttribute("role", "status");
    const done = node("button", "button-primary", {type: "button", textContent: "Done"});
    const back = node("button", "", {type: "button", textContent: "Undo change"});
    const footer = node("div", "color-picker-row");
    footer.append(done, back);
    box.append(field, hue, row, ready, remark, footer);

    const paint = () => {
        field.style.backgroundColor = fromHSV({h: hsv.h, s: 1, v: 1});
        knob.style.left = hsv.s * 100 + "%";
        knob.style.top = (1 - hsv.v) * 100 + "%";
        knob.style.backgroundColor = current;
        field.setAttribute("aria-valuetext", `${Math.round(hsv.s * 100)}% strength, ${Math.round(hsv.v * 100)}% brightness`);
        hue.value = Math.round(hsv.h);
        preview.style.backgroundColor = current;
        if (document.activeElement !== hex) {
            hex.value = current;
        }
        back.disabled = current === start;
        remark.textContent = note(current);
    };
    const apply = () => {
        current = fromHSV(hsv);
        paint();
        onInput(current);
    };
    // Grays have no hue of their own, so the slider stays where it was.
    const set = (value) => {
        const next = toHSV(value);
        hsv = next.s === 0 ? {...next, h: hsv.h} : next;
        current = value.toLowerCase();
        paint();
        onInput(current);
    };

    const drag = (e) => {
        const rect = field.getBoundingClientRect();
        hsv.s = clamp((e.clientX - rect.left) / rect.width);
        hsv.v = 1 - clamp((e.clientY - rect.top) / rect.height);
        apply();
    };
    field.addEventListener("pointerdown", (e) => {
        e.preventDefault();
        field.focus();
        field.setPointerCapture(e.pointerId);
        drag(e);
    });
    field.addEventListener("pointermove", (e) => {
        if (field.hasPointerCapture(e.pointerId)) {
            drag(e);
        }
    });
    field.addEventListener("keydown", (e) => {
        const step = e.shiftKey ? 0.1 : 0.02;
        const moves = {ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, step], ArrowDown: [0, -step]};
        if (moves[e.key]) {
            e.preventDefault();
            hsv.s = clamp(hsv.s + moves[e.key][0]);
            hsv.v = clamp(hsv.v + moves[e.key][1]);
            apply();
        }
    });
    hue.addEventListener("input", () => {
        hsv.h = Number(hue.value);
        apply();
    });
    hex.addEventListener("input", () => {
        const value = parseHex(hex.value);
        hex.classList.toggle("is-invalid", !value);
        if (value) {
            set(value);
        }
    });
    hex.addEventListener("blur", () => {
        hex.classList.remove("is-invalid");
        hex.value = current;
    });
    back.addEventListener("click", () => set(start));
    done.addEventListener("click", () => close());

    const place = () => {
        const a = anchor.getBoundingClientRect();
        const b = box.getBoundingClientRect();
        const below = a.bottom + 6 + b.height <= window.innerHeight - 8;
        const top = below ? a.bottom + 6 : Math.max(60, Math.min(a.top - b.height - 6, window.innerHeight - b.height - 8));
        box.style.top = top + "px";
        box.style.left = Math.max(8, Math.min(a.left, document.documentElement.clientWidth - b.width - 8)) + "px";
    };
    const outside = (e) => {
        if (!box.contains(e.target) && !anchor.contains(e.target)) {
            close(false);
        }
    };
    const keys = (e) => {
        if (e.key === "Escape" || (e.key === "Enter" && e.target === hex)) {
            e.preventDefault();
            close();
        }
    };
    function close(focus = true) {
        if (!open || open.close !== close) {
            return;
        }
        open = null;
        box.remove();
        document.removeEventListener("pointerdown", outside, true);
        window.removeEventListener("resize", place);
        window.removeEventListener("scroll", place, true);
        anchor.setAttribute("aria-expanded", "false");
        if (focus) {
            anchor.focus();
        }
        onClose(current !== start);
    }

    open = {close};
    anchor.setAttribute("aria-expanded", "true");
    document.body.append(box);
    paint();
    place();
    box.addEventListener("keydown", keys);
    document.addEventListener("pointerdown", outside, true);
    window.addEventListener("resize", place);
    window.addEventListener("scroll", place, true);
    field.focus({preventScroll: true});
}
