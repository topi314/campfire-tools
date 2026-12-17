// Fireworks for the goodbye slide and the transition. Everything follows from the time, so every frame of a video
// looks the same in the preview and in the export.

import {easeOut, rand} from "./draw.js";

const RISE = 0.7;
const FADE = 1.6;
const SPARKS = 60;
const GRAVITY = 260;

// rocket draws a rocket on its way up. p goes from 0 at the start to 1 where it bursts.
export function rocket(ctx, x0, y0, x1, y1, p, color) {
    if (p <= 0 || p >= 1) {
        return;
    }
    const e = easeOut(p);
    const tail = easeOut(Math.max(0, p - 0.18));
    const x = x0 + (x1 - x0) * e;
    const y = y0 + (y1 - y0) * e;
    const trail = ctx.createLinearGradient(x0 + (x1 - x0) * tail, y0 + (y1 - y0) * tail, x, y);
    trail.addColorStop(0, "rgba(255, 255, 255, 0)");
    trail.addColorStop(1, color);
    ctx.save();
    ctx.strokeStyle = trail;
    ctx.lineWidth = 6;
    ctx.lineCap = "round";
    ctx.beginPath();
    ctx.moveTo(x0 + (x1 - x0) * tail, y0 + (y1 - y0) * tail);
    ctx.lineTo(x, y);
    ctx.stroke();
    ctx.fillStyle = "#ffffff";
    ctx.beginPath();
    ctx.arc(x, y, 6, 0, Math.PI * 2);
    ctx.fill();
    ctx.restore();
}

// burst draws the sparks of one burst at cx, cy, tau seconds after it went off. shown fades all of it out.
export function burst(ctx, cx, cy, tau, radius, colors, seed, shown = 1) {
    if (tau < 0 || tau > FADE || shown <= 0) {
        return;
    }
    const fade = 1 - tau / FADE;
    ctx.save();
    ctx.globalAlpha *= shown;
    const base = ctx.globalAlpha;
    if (tau < 0.18) {
        // The flash when it goes off.
        const flash = ctx.createRadialGradient(cx, cy, 0, cx, cy, radius * 0.35);
        flash.addColorStop(0, `rgba(255, 255, 255, ${0.7 * (1 - tau / 0.18)})`);
        flash.addColorStop(1, "rgba(255, 255, 255, 0)");
        ctx.fillStyle = flash;
        ctx.fillRect(cx - radius, cy - radius, radius * 2, radius * 2);
    }
    const two = rand(seed, 7) < 0.5;
    ctx.lineCap = "round";
    for (let i = 0; i < SPARKS; i++) {
        const angle = (Math.PI * 2 * i) / SPARKS + rand(seed, i, 1) * 0.12;
        const speed = radius * (0.75 + 0.25 * rand(seed, i, 2)) * (two && i % 2 ? 0.6 : 1);
        const at = (time) => {
            const out = speed * (1 - Math.exp(-3 * time));
            return [cx + Math.cos(angle) * out, cy + Math.sin(angle) * out + 0.5 * GRAVITY * time * time];
        };
        const [x, y] = at(tau);
        const [px, py] = at(Math.max(0, tau - 0.16));
        ctx.globalAlpha = base * fade * (0.75 + 0.25 * Math.sin(tau * 30 + i));
        ctx.strokeStyle = colors[(two && i % 2 ? seed + 1 : seed) % colors.length];
        ctx.lineWidth = 11 * (0.4 + 0.6 * fade);
        ctx.beginPath();
        ctx.moveTo(px, py);
        ctx.lineTo(x, y);
        ctx.stroke();
    }
    ctx.restore();
}

// fireworks fills an area with fireworks, one after the other, for time seconds into a slide.
export function fireworks(ctx, {x, y, w, h, time, colors, seed = 0}) {
    const radius = Math.min(w, h) * 0.36;
    const every = 0.32;
    const first = Math.max(0, Math.floor((time - RISE - FADE) / every));
    for (let k = first; k * every <= time; k++) {
        const start = k * every + rand(seed, k, 3) * 0.15;
        const bx = x + w * (0.18 + 0.64 * rand(seed, k, 4));
        const by = y + h * (0.08 + 0.3 * rand(seed, k, 5));
        const fromX = bx + (rand(seed, k, 6) - 0.5) * w * 0.2;
        const color = colors[k % colors.length];
        rocket(ctx, fromX, y + h, bx, by, (time - start) / RISE, color);
        burst(ctx, bx, by, time - start - RISE, radius * (0.7 + 0.4 * rand(seed, k, 8)), colors, k + seed);
    }
}
