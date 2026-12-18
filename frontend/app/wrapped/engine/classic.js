// The spotlight show for a single member of the year. It has a dark stage of its own and fills the whole picture, whatever
// the design is. Two or three members have their show in the design, see stage.js.

import {circle, clamp01, confetti, countUp, easeInOut, easeOutBack, H, lerp, roundRect, W} from "./draw.js";
import {beam, CLASSIC, lampCount, LAMP_Y, lamps, lampX, outlined, titleOf, turnOn} from "./stage.js";
import {alpha, fontOf, mix} from "./themes.js";

const LIGHTS = ["#ff5d5d", "#ffd23f", "#4de38a", "#4fc3ff", "#b98cff", "#ff8ad1"];
const GOLD = "#ffd76a";
const {shadow: SHADOW, star: STAR} = CLASSIC;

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
        r.outline(ctx, 0, 0, STAR.r + 14);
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

// drawClassic paints a slide of the show.
export function drawClassic(r, ctx, s, lt, end) {
    ctx.save();
    backdrop(ctx);
    (s.kind === "teaser" ? teaser : reveal)(r, ctx, s, lt, end);
    ctx.restore();
}
