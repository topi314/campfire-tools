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
    const tail = easeOut(Math.max(0, p - 0.22));
    const x = x0 + (x1 - x0) * e;
    const y = y0 + (y1 - y0) * e;
    const tx = x0 + (x1 - x0) * tail;
    const ty = y0 + (y1 - y0) * tail;
    const trail = ctx.createLinearGradient(tx, ty, x, y);
    trail.addColorStop(0, "rgba(255, 255, 255, 0)");
    trail.addColorStop(1, color);
    ctx.save();
    ctx.strokeStyle = trail;
    ctx.lineCap = "round";
    ctx.beginPath();
    ctx.moveTo(tx, ty);
    ctx.lineTo(x, y);
    ctx.globalAlpha *= 0.3;
    ctx.lineWidth = 22;
    ctx.stroke();
    ctx.globalAlpha /= 0.3;
    ctx.lineWidth = 7;
    ctx.stroke();
    glow(ctx, x, y, 34, color, 0.8);
    ctx.fillStyle = "#ffffff";
    ctx.beginPath();
    ctx.arc(x, y, 7, 0, Math.PI * 2);
    ctx.fill();
    ctx.restore();
}

// glow draws a soft light of a color around x, y.
function glow(ctx, x, y, size, color, strength) {
    const light = ctx.createRadialGradient(x, y, 0, x, y, size);
    light.addColorStop(0, color);
    light.addColorStop(1, "rgba(255, 255, 255, 0)");
    ctx.save();
    ctx.globalAlpha *= strength;
    ctx.fillStyle = light;
    ctx.fillRect(x - size, y - size, size * 2, size * 2);
    ctx.restore();
}

// burst draws the sparks of one burst at cx, cy, tau seconds after it went off. shown fades all of it out.
// Sparks of one color are drawn together, so many bursts at once stay fast.
export function burst(ctx, cx, cy, tau, radius, colors, seed, shown = 1) {
    if (tau < 0 || tau > FADE || shown <= 0) {
        return;
    }
    const fade = 1 - tau / FADE;
    const main = seed % colors.length;
    const second = (seed + 1) % colors.length;
    ctx.save();
    ctx.globalAlpha *= shown;
    const base = ctx.globalAlpha;
    // The light it gives off, brightest when it goes off.
    glow(ctx, cx, cy, radius * (0.6 + 0.6 * Math.min(tau / 0.3, 1)), colors[main], 0.45 * Math.pow(fade, 2));
    if (tau < 0.2) {
        glow(ctx, cx, cy, radius * 0.4, "#ffffff", 0.9 * (1 - tau / 0.2));
    }
    const two = rand(seed, 7) < 0.5;
    const paths = {[main]: new Path2D(), [second]: new Path2D()};
    const tips = new Path2D();
    for (let i = 0; i < SPARKS; i++) {
        const angle = (Math.PI * 2 * i) / SPARKS + rand(seed, i, 1) * 0.12;
        const inner = two && i % 2;
        const speed = radius * (0.75 + 0.25 * rand(seed, i, 2)) * (inner ? 0.6 : 1);
        const at = (time) => {
            const out = speed * (1 - Math.exp(-3 * time));
            return [cx + Math.cos(angle) * out, cy + Math.sin(angle) * out + 0.5 * GRAVITY * time * time];
        };
        const [x, y] = at(tau);
        const [px, py] = at(Math.max(0, tau - 0.2));
        const path = paths[inner ? second : main];
        path.moveTo(px, py);
        path.lineTo(x, y);
        // Bright tips, and later some glitter that twinkles behind them.
        tips.moveTo(x + 4, y);
        tips.arc(x, y, 4, 0, Math.PI * 2);
        if (tau > 0.45 && i % 2 === 0 && Math.sin(tau * 24 + i * 1.7) > 0.2) {
            const [gx, gy] = at(tau - 0.35);
            tips.moveTo(gx + 3, gy);
            tips.arc(gx, gy, 3, 0, Math.PI * 2);
        }
    }
    ctx.lineCap = "round";
    for (const [color, path] of Object.entries(paths)) {
        ctx.strokeStyle = colors[color];
        ctx.globalAlpha = base * fade * 0.28;
        ctx.lineWidth = 28 * (0.5 + 0.5 * fade);
        ctx.stroke(path);
        ctx.globalAlpha = base * fade;
        ctx.lineWidth = 9 * (0.4 + 0.6 * fade);
        ctx.stroke(path);
    }
    ctx.globalAlpha = base * Math.min(1, fade * 1.4);
    ctx.fillStyle = "#ffffff";
    ctx.fill(tips);
    ctx.restore();
}

// fireworks fills an area with fireworks, one after the other, for time seconds into a slide. Some are already going
// when the slide starts.
export function fireworks(ctx, {x, y, w, h, time, colors, seed = 0}) {
    const radius = Math.min(w, h) * 0.32;
    const every = 0.17;
    const first = Math.floor((time - RISE - FADE) / every);
    for (let k = Math.max(first, -8); k * every <= time; k++) {
        const start = k * every + rand(seed, k, 3) * 0.12;
        const bx = x + w * (0.12 + 0.76 * rand(seed, k, 4));
        const by = y + h * (0.05 + 0.36 * rand(seed, k, 5));
        const fromX = bx + (rand(seed, k, 6) - 0.5) * w * 0.2;
        const color = colors[(k + 8) % colors.length];
        rocket(ctx, fromX, y + h, bx, by, (time - start) / RISE, color);
        burst(ctx, bx, by, time - start - RISE, radius * (0.55 + 0.6 * rand(seed, k, 8)), colors, k + 8 + seed);
    }
}
