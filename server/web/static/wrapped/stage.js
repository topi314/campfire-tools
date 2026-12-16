// The spotlight show for the member of the year. Every stat turns on a spotlight in another color, then the stage is
// flooded with light, and the member stands in all of them. It fills the whole picture, whatever the design is.
//
// Slides with stage set are drawn here instead of by the design.

import {circle, clamp01, confetti, countUp, easeInOut, easeOut, easeOutBack, H, lerp, roundRect, titleCase, W} from "./draw.js";
import {alpha, fontOf, mix} from "./themes.js";

const LIGHTS = ["#ff5d5d", "#ffd23f", "#4de38a", "#4fc3ff", "#b98cff", "#ff8ad1"];
const GOLD = "#ffd76a";
const LAMP_Y = 96;
// Where the member stands, first as a shadow and then in the light.
const SHADOW = {x: W / 2, y: 1640};
const STAR = {x: W / 2, y: 680, r: 250};

const lampX = (i, n) => W / 2 + (i - (n - 1) / 2) * Math.min(190, 900 / Math.max(n - 1, 1));
// A show without stats still has lights.
const lampCount = (s) => Math.max(s.stats.length, 4);
const light = (i) => LIGHTS[i % LIGHTS.length];

function backdrop(ctx) {
    const g = ctx.createLinearGradient(0, 0, 0, H);
    g.addColorStop(0, "#0a0c1c");
    g.addColorStop(0.75, "#12142b");
    g.addColorStop(1, "#1d1a3a");
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, W, H);
    // The floor of the stage.
    ctx.fillStyle = "rgba(255, 255, 255, 0.05)";
    ctx.beginPath();
    ctx.ellipse(W / 2, H + 60, 820, 260, 0, 0, Math.PI * 2);
    ctx.fill();
}

// beam shines from a lamp to a place. power goes from 0 to 1.
function beam(ctx, x0, y0, x1, y1, width, color, power) {
    if (power <= 0) {
        return;
    }
    const length = Math.hypot(x1 - x0, y1 - y0) || 1;
    const [nx, ny] = [-(y1 - y0) / length, (x1 - x0) / length];
    ctx.save();
    ctx.globalCompositeOperation = "lighter";
    const g = ctx.createLinearGradient(x0, y0, x1, y1);
    g.addColorStop(0, alpha(color, 0.62 * power));
    g.addColorStop(1, alpha(color, 0.12 * power));
    ctx.fillStyle = g;
    ctx.beginPath();
    ctx.moveTo(x0 - nx * 20, y0 - ny * 20);
    ctx.lineTo(x0 + nx * 20, y0 + ny * 20);
    ctx.lineTo(x1 + nx * width, y1 + ny * width);
    ctx.lineTo(x1 - nx * width, y1 - ny * width);
    ctx.closePath();
    ctx.fill();
    const pool = ctx.createRadialGradient(x1, y1, 0, x1, y1, width * 1.25);
    pool.addColorStop(0, alpha(color, 0.4 * power));
    pool.addColorStop(1, alpha(color, 0));
    ctx.fillStyle = pool;
    ctx.fillRect(x1 - width * 1.25, y1 - width * 1.25, width * 2.5, width * 2.5);
    ctx.restore();
}

function lamps(ctx, aims) {
    ctx.fillStyle = "#2a2d47";
    ctx.fillRect(0, LAMP_Y - 34, W, 12);
    for (const {x, tx, ty, color, power} of aims) {
        ctx.save();
        ctx.translate(x, LAMP_Y);
        ctx.fillStyle = "#3a3e5e";
        ctx.fillRect(-5, -30, 10, 22);
        ctx.rotate(Math.atan2(ty - LAMP_Y, tx - x) - Math.PI / 2);
        roundRect(ctx, -26, -24, 52, 46, 10);
        ctx.fill();
        ctx.fillStyle = mix("#1a1c30", mix(color, "#ffffff", 0.55), clamp01(power));
        ctx.beginPath();
        ctx.ellipse(0, 22, 23, 9, 0, 0, Math.PI * 2);
        ctx.fill();
        ctx.restore();
    }
}

// A lamp is a bit too bright for a moment when it turns on.
const turnOn = (time) => (time <= 0 ? 0 : 1 + 0.5 * Math.max(0, 1 - time / 0.35));

// outlined draws text that has to be readable in front of the lights.
function outlined(ctx, draw) {
    ctx.save();
    ctx.shadowColor = "rgba(4, 5, 14, 0.95)";
    ctx.shadowBlur = 34;
    draw();
    draw();
    ctx.restore();
}

// The title is in capitals in English, which only some designs want.
const titleOf = (r, str) => (r.design.upper === false ? titleCase(str) : str);

// shadow is the member nobody knows yet.
function shadow(r, ctx, lt, lit) {
    const {x, y} = SHADOW;
    ctx.save();
    ctx.fillStyle = "#04050b";
    ctx.strokeStyle = alpha("#ffffff", 0.12 + 0.4 * lit);
    ctx.lineWidth = 5;
    ctx.beginPath();
    ctx.ellipse(x, H + 20, 250, 190, 0, Math.PI, 0);
    ctx.fill();
    ctx.stroke();
    circle(ctx, x, y - 40, 128);
    ctx.fill();
    ctx.stroke();
    ctx.restore();
    r.text(ctx, "?", x, y - 30, {size: 150 * (1 + 0.05 * Math.sin(lt * 6)), color: alpha(GOLD, 0.35 + 0.65 * lit), align: "center", baseline: "middle"});
}

function teaser(r, ctx, s, lt, end) {
    const n = s.stats.length;
    const lights = lampCount(s);
    // All stats are on before the lights swing to the member.
    const step = Math.min(0.8, Math.max(end - 1.9, 0.6) / lights);
    const start = (i) => 0.9 + i * step;
    const swing = easeInOut(clamp01((lt - end + 0.7) / 0.6));
    const columns = n > 1 ? 2 : 1;
    const cards = s.stats.map((stat, i) => {
        const last = i === n - 1 && n % 2 === 1;
        return {...stat, x: last || columns === 1 ? W / 2 : W / 2 + (i % 2 ? 232 : -232), y: 800 + Math.floor(i / 2) * 222};
    });

    const aims = Array.from({length: lights}, (_, i) => {
        const to = cards[i] || {x: lerp(W / 2, lampX(i, lights), 1.25), y: H - 60};
        const sway = Math.sin(lt * 1.3 + i * 1.7) * 14;
        return {
            x: lampX(i, lights), color: light(i), power: turnOn(lt - start(i)),
            tx: lerp(to.x + sway, SHADOW.x, swing), ty: lerp(to.y, SHADOW.y, swing),
        };
    });
    aims.forEach((a) => beam(ctx, a.x, LAMP_Y, a.tx, a.ty, 190, a.color, a.power));
    lamps(ctx, aims);
    shadow(r, ctx, lt, aims.filter((a) => a.power > 0).length / lights);

    let bottom = 0;
    r.appear(ctx, lt, 0.05, () => outlined(ctx, () => {
        bottom = r.text(ctx, titleOf(r, s.title), W / 2, 170, {size: 100, color: "#ffffff", align: "center", maxWidth: 940, maxLines: 2, minSize: 54});
    }));
    for (let i = 0; i < 4; i++) {
        const p = easeOutBack(clamp01((lt - 0.35 - i * 0.12) / 0.4));
        if (p > 0) {
            ctx.save();
            ctx.translate(W / 2 + (i - 1.5) * 140, Math.min(Math.max(530, bottom + 112), 600) + Math.sin(lt * 3 + i * 0.8) * 12);
            ctx.scale(p, p);
            outlined(ctx, () => r.text(ctx, "?", 0, 0, {size: 180, color: GOLD, align: "center", baseline: "middle"}));
            ctx.restore();
        }
    }
    cards.forEach((card, i) => {
        const p = easeOutBack(clamp01((lt - start(i)) / 0.4));
        if (p <= 0) {
            return;
        }
        ctx.save();
        ctx.translate(card.x, card.y);
        ctx.scale(p, p);
        tile(r, ctx, card, light(i), -215, -96, 430, 192, lt - start(i));
        ctx.restore();
    });
}

function tile(r, ctx, stat, color, x, y, w, h, elapsed) {
    ctx.fillStyle = "rgba(8, 10, 24, 0.72)";
    roundRect(ctx, x, y, w, h, 22);
    ctx.fill();
    ctx.strokeStyle = color;
    ctx.lineWidth = 4;
    ctx.stroke();
    const text = {align: "center", baseline: "middle", maxWidth: w - 36, minSize: 18};
    r.text(ctx, countUp(stat.value, elapsed), x + w / 2, y + h * 0.4, {...text, size: h * 0.42, color: "#ffffff"});
    const label = titleOf(r, stat.label);
    const long = r.isTooLong(ctx, label, 22, text.maxWidth);
    const opts = {...text, baseline: "top", size: Math.min(36, h * 0.19) * (long ? 0.8 : 1), color: mix(color, "#ffffff", 0.35), maxLines: long ? 2 : 1, lineHeight: 1};
    const labelH = r.text(ctx, label, 0, 0, {...opts, dry: true});
    r.text(ctx, label, x + w / 2, y + h * 0.79 - labelH / 2, opts);
}

function reveal(r, ctx, s, lt) {
    const n = lampCount(s);
    const aims = Array.from({length: n}, (_, i) => ({
        x: lampX(i, n), color: light(i), power: 0.85 + 0.15 * Math.sin(lt * 2 + i),
        tx: STAR.x + Math.sin(lt * 1.1 + i * 2) * 22, ty: STAR.y + Math.cos(lt * 0.9 + i) * 16,
    }));
    aims.forEach((a) => beam(ctx, a.x, LAMP_Y, a.tx, a.ty, STAR.r * 1.2, a.color, a.power));
    lamps(ctx, aims);
    confetti(ctx, LIGHTS, lt);

    const p = easeOutBack(clamp01((lt + 0.3) / 0.7));
    if (p > 0) {
        ctx.save();
        ctx.translate(STAR.x, STAR.y);
        ctx.scale(p, p);
        ctx.shadowColor = "#ffffff";
        ctx.shadowBlur = 70;
        ctx.fillStyle = GOLD;
        circle(ctx, 0, 0, STAR.r + 14);
        ctx.fill();
        ctx.shadowBlur = 0;
        r.drawImage(ctx, s.photo || s.avatar, -STAR.r, -STAR.r, STAR.r * 2, STAR.r * 2, {circle: true, frame: false});
        ctx.restore();
    }

    const text = {align: "center", maxWidth: 940};
    r.appear(ctx, lt, 0.2, () => outlined(ctx, () => {
        r.text(ctx, titleOf(r, s.title), W / 2, 190, {...text, size: 76, color: "#ffffff", maxLines: 2, minSize: 44});
    }));
    let y = STAR.y + STAR.r + 50;
    r.appear(ctx, lt, 0.4, () => {
        y = r.text(ctx, s.name, W / 2, y, {...text, size: 132, color: "#ffffff", minSize: 46}) + 14;
    });
    if (s.message) {
        r.appear(ctx, lt, 0.7, () => {
            y = r.text(ctx, s.message, W / 2, y, {...text, size: 44, color: "#dfe3f5", maxLines: 4, minSize: 28, lineHeight: 1.16}) + 10;
        });
    }
    // Pixel letters are too wide for three columns.
    const columns = fontOf(r.theme).grid ? 2 : 3;
    const w = columns === 2 ? 450 : 300;
    const rows = Math.ceil(s.stats.length / columns);
    const gap = 20;
    const bottom = 1830;
    const h = Math.min(190, (bottom - y - 30 - gap * (rows - 1)) / Math.max(rows, 1));
    const top = Math.max(y + 30, Math.min(y + 80, bottom - rows * h - (rows - 1) * gap));
    s.stats.forEach((stat, i) => {
        const row = Math.floor(i / columns);
        const inRow = Math.min(columns, s.stats.length - row * columns);
        const x = W / 2 + (i % columns - (inRow - 1) / 2) * (w + gap) - w / 2;
        r.appear(ctx, lt, 1 + i * 0.1, () => tile(r, ctx, stat, light(i), x, top + row * (h + gap), w, h, Infinity));
    });
}

// drawStage paints a slide of the show.
export function drawStage(r, ctx, s, lt, end) {
    ctx.save();
    backdrop(ctx);
    (s.kind === "teaser" ? teaser : reveal)(r, ctx, s, lt, end);
    ctx.restore();
}

// LIGHTS_OUT leads to the show: a last light gets smaller on the old slide until the stage is dark.
export const LIGHTS_OUT = {
    time: 0.9,
    lead: 0.6,
    draw(r, ctx, index, lt, t) {
        r.drawSlide(ctx, index, lt);
        const p = easeInOut(clamp01(t / 0.75));
        ctx.save();
        circle(ctx, W / 2, H / 2, 1150 * (1 - p));
        ctx.clip();
        ctx.drawImage(r.lastFrame(index - 1), 0, 0);
        ctx.restore();
    },
};

// FLASH floods the stage with light before it shows the member. It gets bright once and slowly enough for the eyes.
export const FLASH = {
    time: 1.5,
    lead: 0.95,
    draw(r, ctx, index, lt, t) {
        const bright = t < 0.45 ? easeOut(clamp01(t / 0.42)) : 1 - easeInOut(clamp01((t - 0.58) / 0.42));
        if (t < 0.5) {
            ctx.drawImage(r.lastFrame(index - 1), 0, 0);
        } else {
            r.drawSlide(ctx, index, lt);
        }
        const from = t < 0.5 ? SHADOW : STAR;
        const reach = 300 + 2300 * bright;
        const g = ctx.createRadialGradient(from.x, from.y, 0, from.x, from.y, reach);
        g.addColorStop(0, `rgba(255, 255, 255, ${bright})`);
        g.addColorStop(0.55, `rgba(255, 250, 230, ${bright})`);
        g.addColorStop(1, `rgba(255, 244, 205, ${bright * bright})`);
        ctx.fillStyle = g;
        ctx.fillRect(0, 0, W, H);
    },
};
