// Drawing helpers shared by the renderer and the designs.

import {isEnglish, number, parseNumber, splitWord} from "./i18n.js";

export const W = 1080;
export const H = 1920;

export const clamp01 = (v) => Math.max(0, Math.min(1, v));
export const lerp = (a, b, t) => a + (b - a) * t;
export const easeIn = (t) => t * t * t;
export const easeOut = (t) => 1 - Math.pow(1 - t, 3);
export const easeInOut = (t) => (t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2);

export function easeOutBack(t) {
    if (t <= 0) {
        return 0;
    }
    const c1 = 1.4;
    return 1 + (c1 + 1) * Math.pow(t - 1, 3) + c1 * Math.pow(t - 1, 2);
}

// plus draws the outline of a direction pad.
export function plus(ctx, x, y, arm, width) {
    const h = width / 2;
    ctx.beginPath();
    [[-h, -arm], [h, -arm], [h, -h], [arm, -h], [arm, h], [h, h], [h, arm], [-h, arm], [-h, h], [-arm, h], [-arm, -h], [-h, -h]]
        .forEach(([px, py]) => ctx.lineTo(x + px, y + py));
    ctx.closePath();
}

// cycle returns where v is in a repeating range from 0 to length. Unlike %, it also works before the start: while a
// transition runs, the time inside the new slide is still negative.
export const cycle = (v, length = 1) => ((v % length) + length) % length;

// rand returns a fixed pseudo random number from 0 to 1 for its arguments, so every frame looks the same.
export function rand(a, b = 0, c = 0) {
    const v = Math.sin(a * 127.1 + b * 311.7 + c * 74.7) * 43758.5453;
    return v - Math.floor(v);
}

export function makeCanvas(w = W, h = H) {
    const c = document.createElement("canvas");
    c.width = w;
    c.height = h;
    return c;
}

export function roundRect(ctx, x, y, w, h, r) {
    r = Math.max(0, Math.min(r, w / 2, h / 2));
    ctx.beginPath();
    ctx.moveTo(x + r, y);
    ctx.arcTo(x + w, y, x + w, y + h, r);
    ctx.arcTo(x + w, y + h, x, y + h, r);
    ctx.arcTo(x, y + h, x, y, r);
    ctx.arcTo(x, y, x + w, y, r);
    ctx.closePath();
}

export function circle(ctx, x, y, r) {
    ctx.beginPath();
    ctx.arc(x, y, Math.max(r, 0), 0, Math.PI * 2);
}

export function star(ctx, cx, cy, outer, inner, points) {
    ctx.beginPath();
    for (let i = 0; i < points * 2; i++) {
        const r = i % 2 === 0 ? outer : inner;
        const a = (Math.PI * i) / points - Math.PI / 2;
        ctx.lineTo(cx + Math.cos(a) * r, cy + Math.sin(a) * r);
    }
    ctx.closePath();
}

// flame is the campfire emblem the designs use as their own symbol, about size pixels high around x, y.
export function flame(ctx, x, y, size) {
    const s = size / 2;
    ctx.beginPath();
    ctx.moveTo(x + s * 0.05, y - s);
    ctx.bezierCurveTo(x + s * 0.15, y - s * 0.45, x + s * 0.8, y - s * 0.2, x + s * 0.68, y + s * 0.42);
    ctx.bezierCurveTo(x + s * 0.6, y + s * 0.85, x + s * 0.3, y + s, x, y + s);
    ctx.bezierCurveTo(x - s * 0.3, y + s, x - s * 0.66, y + s * 0.8, x - s * 0.7, y + s * 0.34);
    ctx.bezierCurveTo(x - s * 0.72, y + s * 0.02, x - s * 0.5, y - s * 0.2, x - s * 0.42, y - s * 0.42);
    ctx.bezierCurveTo(x - s * 0.3, y - s * 0.2, x - s * 0.22, y - s * 0.12, x - s * 0.14, y - s * 0.1);
    ctx.bezierCurveTo(x - s * 0.2, y - s * 0.5, x - s * 0.12, y - s * 0.75, x + s * 0.05, y - s);
    ctx.closePath();
}

export function heart(ctx, x, y, size) {
    ctx.beginPath();
    ctx.moveTo(x, y + size * 0.9);
    ctx.bezierCurveTo(x - size * 1.5, y - size * 0.1, x - size * 0.8, y - size * 1.1, x, y - size * 0.35);
    ctx.bezierCurveTo(x + size * 0.8, y - size * 1.1, x + size * 1.5, y - size * 0.1, x, y + size * 0.9);
    ctx.closePath();
}

// confetti only depends on the time, so the preview and the export show the same confetti.
export function confetti(ctx, colors, lt, pixel = 0) {
    for (let i = 0; i < 110; i++) {
        const y = -60 - rand(i, 1) * 1300 + lt * (420 + rand(i, 2) * 380);
        if (y < -40 || y > H + 40) {
            continue;
        }
        ctx.save();
        ctx.translate(rand(i, 3) * W + Math.sin(lt * 2 + i) * 40, y);
        ctx.fillStyle = colors[i % colors.length];
        if (pixel) {
            ctx.fillRect(0, 0, pixel, pixel);
        } else {
            ctx.rotate(lt * (rand(i, 4) * 8 - 4) + i);
            ctx.scale(1, Math.cos(lt * 5 + i));
            ctx.fillRect(-13, -8, 26, 16);
        }
        ctx.restore();
    }
}

const SMALL_WORDS = ["a", "after", "and", "as", "at", "by", "for", "from", "in", "into", "of", "on", "or", "our", "the", "to", "vs", "without"];

// titleCase turns text in all caps into normal words, like MEMBER OF THE YEAR into Member of the Year. Only the English
// texts are in all caps.
export function titleCase(text) {
    if (!isEnglish()) {
        return text;
    }
    return text.toLowerCase()
        .replace(/[\p{L}\d']+/gu, (word, at) => (at > 0 && SMALL_WORDS.includes(word) ? word : word[0].toUpperCase() + word.slice(1)))
        .replace(/-(Ins?|Up)\b/g, (part) => part.toLowerCase())
        .replace(/\bGo\b/g, "GO")
        .replace(/\bCd\b/g, "CD")
        .replace(/\bPvp\b/g, "PvP")
        .replace(/\bRsvp(s?)\b/g, "RSVP$1");
}

export function wrap(ctx, text, maxWidth) {
    const lines = [];
    for (const paragraph of String(text).split("\n")) {
        let line = "";
        // Spaces that don't break stay, for example inside of numbers.
        for (const word of paragraph.split(/[ \t\r]+/).filter(Boolean)) {
            splitWord(word).forEach((part, i) => {
                const next = line && i === 0 ? line + " " + part : line + part;
                if (line && ctx.measureText(next).width > maxWidth) {
                    lines.push(line);
                    line = part;
                } else {
                    line = next;
                }
            });
        }
        lines.push(line);
    }
    return lines;
}

// balanceLines breaks text into the same number of lines, but as evenly long as possible.
export function balanceLines(ctx, text, lines, maxWidth) {
    let best = lines;
    for (let width = maxWidth * 0.95; width > maxWidth * 0.4; width -= maxWidth * 0.05) {
        const next = wrap(ctx, text, width);
        if (next.length !== lines.length || next.some((l) => ctx.measureText(l).width > width)) {
            break;
        }
        best = next;
    }
    return best;
}

export function ellipsize(ctx, text, maxWidth) {
    if (ctx.measureText(text).width <= maxWidth) {
        return text;
    }
    while (text.length > 1 && ctx.measureText(text + "…").width > maxWidth) {
        text = text.slice(0, -1).trimEnd();
    }
    return text + "…";
}

// countUp counts a number up from zero, anything that isn't a number is returned as it is.
export function countUp(value, elapsed) {
    const n = parseNumber(value);
    if (!Number.isFinite(n)) {
        return value;
    }
    return number(Math.round(n * easeOut(clamp01(elapsed / 1.2))));
}

export function makeGrain() {
    const c = makeCanvas(256, 256);
    const ctx = c.getContext("2d");
    const img = ctx.createImageData(256, 256);
    for (let i = 0; i < img.data.length; i += 4) {
        const v = Math.random() * 255;
        img.data[i] = img.data[i + 1] = img.data[i + 2] = v;
        img.data[i + 3] = 255;
    }
    ctx.putImageData(img, 0, 0);
    return c;
}
