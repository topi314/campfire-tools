// Pokédex: a red encyclopedia with a big lens. Shutters close over its screen while it opens the next entry.

import {alpha, mix} from "../themes.js";
import {circle, clamp01, easeOut, H, plus, roundRect, W} from "../draw.js";
import {closing, device, screenPath, shutters} from "./device.js";

const SCREEN = {x: 84, y: 300, w: 912, h: 1276, r: 26};
const LENS = {x: 152, y: 126, r: 90};
const DISPLAY = {x: 226, y: 1714, w: 430, h: 130};
const PAD = {x: 868, y: 1752};
const LIGHTS = ["#ff5a4f", "#ffd23f", "#4fd06a"];
const DARK = "#2b3038";

// lid draws the edge of the lid, with a step.
function lid(ctx, y) {
    ctx.beginPath();
    ctx.moveTo(0, y);
    ctx.lineTo(500, y);
    ctx.lineTo(600, y - 86);
    ctx.lineTo(W, y - 86);
}

function body(r, ctx) {
    const th = r.theme;
    const shell = ctx.createLinearGradient(0, 0, W * 0.5, H);
    shell.addColorStop(0, mix(th.blobA, "#ffffff", 0.14));
    shell.addColorStop(0.4, th.blobA);
    shell.addColorStop(1, mix(th.blobA, "#000000", 0.22));
    ctx.fillStyle = shell;
    ctx.fillRect(0, 0, W, H);
    lid(ctx, 248);
    ctx.lineTo(W, 0);
    ctx.lineTo(0, 0);
    ctx.closePath();
    ctx.fillStyle = "rgba(255, 255, 255, 0.07)";
    ctx.fill();
    ctx.lineWidth = 10;
    ctx.strokeStyle = mix(th.blobA, "#000000", 0.42);
    lid(ctx, 248);
    ctx.stroke();
    ctx.lineWidth = 4;
    ctx.strokeStyle = mix(th.blobA, "#ffffff", 0.35);
    lid(ctx, 257);
    ctx.stroke();

    // The frame of the screen has one corner cut off.
    ctx.beginPath();
    [[56, 278], [W - 56, 278], [W - 56, 1614], [140, 1614], [56, 1540]].forEach(([x, y]) => ctx.lineTo(x, y));
    ctx.closePath();
    ctx.lineJoin = "round";
    ctx.fillStyle = "#e3e7ea";
    ctx.strokeStyle = "#e3e7ea";
    ctx.lineWidth = 24;
    ctx.save();
    ctx.shadowColor = "rgba(0, 0, 0, 0.35)";
    ctx.shadowBlur = 24;
    ctx.shadowOffsetY = 8;
    ctx.stroke();
    ctx.restore();
    ctx.fill();
    ctx.fillStyle = th.background;
    screenPath(ctx, SCREEN);
    ctx.fill();
    ctx.strokeStyle = "#39414a";
    ctx.lineWidth = 8;
    ctx.stroke();
    for (let i = 0; i < 4; i++) {
        ctx.fillStyle = "#8d969e";
        roundRect(ctx, 820 + i * 42, 1597, 28, 9, 4);
        ctx.fill();
    }

    // Buttons and the small display.
    ctx.fillStyle = "rgba(0, 0, 0, 0.3)";
    circle(ctx, 128, 1762, 56);
    ctx.fill();
    ctx.fillStyle = DARK;
    circle(ctx, 128, 1752, 56);
    ctx.fill();
    [th.highlight, th.blobB].forEach((color, i) => {
        ctx.fillStyle = color;
        roundRect(ctx, DISPLAY.x + i * 224, 1662, 206, 26, 13);
        ctx.fill();
        ctx.strokeStyle = "rgba(0, 0, 0, 0.3)";
        ctx.lineWidth = 4;
        ctx.stroke();
    });
    ctx.fillStyle = "#9bd68b";
    roundRect(ctx, DISPLAY.x, DISPLAY.y, DISPLAY.w, DISPLAY.h, 18);
    ctx.fill();
    ctx.strokeStyle = DARK;
    ctx.lineWidth = 8;
    ctx.stroke();
    ctx.fillStyle = "rgba(0, 0, 0, 0.3)";
    plus(ctx, PAD.x, PAD.y + 12, 104, 72);
    ctx.fill();
    ctx.fillStyle = DARK;
    plus(ctx, PAD.x, PAD.y, 104, 72);
    ctx.fill();
    ctx.strokeStyle = "rgba(255, 255, 255, 0.16)";
    ctx.lineWidth = 4;
    ctx.stroke();
}

// live lights up the lens when an entry opens. The small lights take turns.
function live(r, ctx, index, lt) {
    const th = r.theme;
    const flash = 1 - clamp01(Math.abs(lt) / 0.6);
    ctx.save();
    ctx.shadowColor = flash > 0 ? mix(th.blobB, "#ffffff", 0.5) : "rgba(0, 0, 0, 0.4)";
    ctx.shadowBlur = 20 + 70 * flash;
    ctx.fillStyle = "#f4f7f9";
    circle(ctx, LENS.x, LENS.y, LENS.r);
    ctx.fill();
    ctx.restore();
    const g = ctx.createRadialGradient(LENS.x - 26, LENS.y - 30, 6, LENS.x, LENS.y, LENS.r - 14);
    g.addColorStop(0, mix(th.blobB, "#ffffff", 0.55 + 0.4 * flash));
    g.addColorStop(0.55, mix(th.blobB, "#ffffff", 0.5 * flash));
    g.addColorStop(1, mix(th.blobB, "#000000", 0.35 * (1 - flash)));
    ctx.fillStyle = g;
    circle(ctx, LENS.x, LENS.y, LENS.r - 14);
    ctx.fill();
    ctx.fillStyle = "rgba(255, 255, 255, 0.75)";
    ctx.beginPath();
    ctx.ellipse(LENS.x - 28, LENS.y - 34, 22, 13, -0.6, 0, Math.PI * 2);
    ctx.fill();
    LIGHTS.forEach((color, i) => {
        const on = Math.max(0, Math.sin(lt * 4 - i * 1.3));
        ctx.save();
        ctx.shadowColor = color;
        ctx.shadowBlur = 30 * on;
        ctx.fillStyle = mix(color, "#000000", 0.3 * (1 - on));
        circle(ctx, 304 + i * 66, 76, 22);
        ctx.fill();
        ctx.strokeStyle = "rgba(0, 0, 0, 0.35)";
        ctx.lineWidth = 4;
        ctx.stroke();
        ctx.restore();
    });
}

export default device({
    screen: SCREEN,
    body,
    live,
    pad: 118,
    top: 344,
    bottom: 1508,
    credit: {y: 1545, size: 22},
    transitionTime: 0.9,
    transitionLead: 0.45,

    // A fine grid like on a measuring device.
    underlay(r, ctx) {
        screenPath(ctx, SCREEN);
        ctx.clip();
        ctx.fillStyle = alpha(r.theme.blobB, 0.1);
        for (let x = SCREEN.x + 48; x < SCREEN.x + SCREEN.w; x += 48) {
            ctx.fillRect(x, SCREEN.y, 2, SCREEN.h);
        }
        for (let y = SCREEN.y + 48; y < SCREEN.y + SCREEN.h; y += 48) {
            ctx.fillRect(SCREEN.x, y, SCREEN.w, 2);
        }
    },

    overlay(r, ctx, index, lt) {
        if (index === 0 && lt < 0.6) {
            shutters(r, ctx, SCREEN, 1 - easeOut(clamp01((lt - 0.05) / 0.5)));
        }
    },

    transition(r, ctx, index, lt, t) {
        const next = t >= 0.5;
        r.drawBackground(ctx, index, lt);
        r.drawContent(ctx, next ? index : index - 1, next ? lt : r.endOf(index - 1));
        shutters(r, ctx, SCREEN, closing(t));
    },

    // The small display shows the number of the entry.
    progress(r, ctx, index, p) {
        const ink = "#1f3d1c";
        const x = DISPLAY.x + 28;
        const w = DISPLAY.w - 56;
        r.text(ctx, `No. ${String(index + 1).padStart(3, "0")}`, x, DISPLAY.y + 48, {size: 58, color: ink, baseline: "middle", maxWidth: w});
        ctx.fillStyle = alpha(ink, 0.25);
        roundRect(ctx, x, DISPLAY.y + 92, w, 16, 8);
        ctx.fill();
        ctx.fillStyle = ink;
        roundRect(ctx, x, DISPLAY.y + 92, Math.max(w * clamp01((index + p) / r.slides.length), 16), 16, 8);
        ctx.fill();
    },
});
