// The spotlight show for two or three members of the year. One after the other is announced: every number turns on a
// spotlight in another color, and all of them meet when it is revealed who it is. Then they share the podium. A single
// member has the show in classic.js.
//
// The show takes place in the design: its scenery gets dark, the lights have its colors and the numbers are on its cards.
// Designs with a screen show it there. Everything is drawn 1080 wide and then made to fit, see viewOf.

import {circle, clamp01, confetti, easeInOut, easeOut, H, lerp, roundRect, titleCase, W} from "./draw.js";
import {place, podium, podiumStart, podiumX, portraitOf, revealAt, statAt} from "./podium.js";
import {alpha, luminance, mix} from "./themes.js";

export const LAMP_Y = 96;
const NIGHT = "#05060f";

// CLASSIC is where things are in the show for a single member, see viewOf.
export const CLASSIC = {x: 0, y: 0, scale: 1, shadow: {x: W / 2, y: 1640}, star: {x: W / 2, y: 680, r: 250}};

// viewOf returns where the stage is: its scale, its corner and how high it is in its own measure.
function viewOf(r) {
    const {screen} = r.design;
    const x = screen?.x ?? 0;
    const width = screen?.w ?? W;
    // Below what the design shows at the top.
    const y = screen ? Math.max(screen.y, r.top - 110) : 26;
    const bottom = screen ? screen.y + screen.h : H;
    const scale = Math.min(width / W, (bottom - y) / 1440);
    const h = (bottom - y) / scale;
    // On a low stage everything moves together.
    const low = h < 1750;
    return {
        scale, h, low, y, x: x + (width - W * scale) / 2,
        // Where the light comes from that leads to the podium.
        shadow: {x: W / 2, y: low ? 440 : 520},
        star: {x: W / 2, y: low ? 440 : 520},
    };
}

export const lampX = (i, n) => W / 2 + (i - (n - 1) / 2) * Math.min(190, 900 / Math.max(n - 1, 1));
// A show without stats still has lights.
export const lampCount = (s) => Math.max(s.stats.length, 4);

// lightsOf returns the colors of a design, bright enough to shine.
function lightsOf({highlight, blobA, blobB}) {
    return [highlight, blobA, blobB, mix(highlight, blobB, 0.5), mix(blobA, "#ffffff", 0.4)].map((color) => {
        const dark = 0.55 - luminance(color);
        return dark > 0 ? mix(color, "#ffffff", Math.min(dark * 1.2, 0.6)) : color;
    });
}

// dim turns the lights of the design off.
function dim(r, ctx, view) {
    // Bright designs need more of it, or they only get gray.
    const bright = luminance(r.theme.background) > 0.5;
    ctx.fillStyle = alpha(mix(r.theme.background, NIGHT, 0.82), bright ? 0.88 : 0.8);
    ctx.fillRect(0, 0, W, H);
    // The floor of the stage.
    ctx.fillStyle = "rgba(255, 255, 255, 0.06)";
    ctx.beginPath();
    ctx.ellipse(W / 2, view.y + view.h * view.scale + 40, 820 * view.scale, 240 * view.scale, 0, 0, Math.PI * 2);
    ctx.fill();
}

// beam shines from a lamp to a place. power goes from 0 to 1.
export function beam(ctx, x0, y0, x1, y1, width, color, power) {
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

export function lamps(ctx, aims) {
    ctx.fillStyle = "#2a2d47";
    ctx.fillRect(-W, LAMP_Y - 34, 3 * W, 12);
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
export const turnOn = (time) => (time <= 0 ? 0 : 1 + 0.5 * Math.max(0, 1 - time / 0.35));

// outlined draws text that has to be readable in front of the lights.
export function outlined(ctx, draw) {
    ctx.save();
    ctx.shadowColor = "rgba(4, 5, 14, 0.95)";
    ctx.shadowBlur = 34;
    draw();
    draw();
    ctx.restore();
}

// The title is in capitals in English, which only some designs want.
export const titleOf = (r, str) => (r.design.upper === false ? titleCase(str) : str);

// heading writes the title and returns the y below it. Designs that put titles on a sign keep it.
function heading(r, ctx, str, lt, size) {
    const y = 152;
    if (r.design.sign) {
        return r.title(ctx, str, lt, y, {size});
    }
    const opts = {size, color: "#ffffff", align: "center", maxWidth: 940, maxLines: 2, minSize: 44};
    r.appear(ctx, lt, 0.05, () => outlined(ctx, () => r.text(ctx, titleOf(r, str), W / 2, y, opts)));
    return r.text(ctx, titleOf(r, str), 0, y, {...opts, dry: true});
}

// card is a surface of the design. It isn't see-through, because it is dark behind it, and shines in the color of a light.
function card(r, ctx, x, y, w, h, color) {
    ctx.save();
    ctx.fillStyle = r.theme.panel;
    if (color) {
        ctx.shadowColor = color;
        ctx.shadowBlur = 46;
    }
    roundRect(ctx, x + 3, y + 3, w - 6, h - 6, r.design.radius ?? 14);
    ctx.fill();
    ctx.restore();
    r.panel(ctx, x, y, w, h);
}

// contender shows one of the members. Every number turns on a spotlight, and all of them meet when it is revealed who it is.
function contender(r, ctx, s, lt, end, view) {
    const colors = lightsOf(r.theme);
    const lights = lampCount(s);
    const [left, width] = [70, W - 140];
    // The title is in front of the lights, but the picture is below it.
    ctx.save();
    ctx.globalAlpha = 0;
    const top = heading(r, ctx, s.title, lt, 76) + 20;
    ctx.restore();
    const bottom = view.h - 80;
    const {y, radius} = portraitOf(top, bottom);
    const reveal = revealAt(end);
    const known = lt >= reveal;
    const swing = easeInOut(clamp01((lt - reveal + 0.5) / 0.5));
    const aims = Array.from({length: lights}, (_, i) => {
        const x = lampX(i, lights);
        const sway = Math.sin(lt * 1.3 + i * 1.7) * 16;
        const on = turnOn(lt - statAt(i, lights, end));
        return {
            x, color: colors[i % colors.length], power: known ? Math.max(on, 0.9) : on * 0.8,
            tx: lerp(lerp(W / 2, x, 1.15) + sway, W / 2 + sway, swing), ty: lerp(view.h * 0.72, y, swing),
        };
    });
    aims.forEach((a) => beam(ctx, a.x, LAMP_Y, a.tx, a.ty, lerp(150, radius * 1.15, swing), a.color, a.power));
    lamps(ctx, aims);
    heading(r, ctx, s.title, lt, 76);
    place(r, ctx, {...s, stats: s.stats.map((stat) => ({...stat, label: titleOf(r, stat.label)}))}, lt, {
        top, bottom, left, width, surface: (x, at, w, h) => card(r, ctx, x, at, w, h),
    });
}

// winners shows two or three members on a podium, each one in lights of their own.
function winners(r, ctx, s, lt, view) {
    const n = s.members.length;
    const [left, width] = [70, W - 140];
    const places = podiumX(n, left, width);
    const fromLeft = [...places.keys()].sort((a, b) => places[a] - places[b]);
    const colors = lightsOf(r.theme);
    const aims = Array.from({length: 2 * n}, (_, i) => {
        const place = fromLeft[Math.floor(i / 2)];
        return {
            x: lampX(i, 2 * n), color: colors[i % colors.length], power: turnOn(lt - podiumStart(place, n)) * 0.85,
            tx: places[place] + Math.sin(lt * 1.1 + i * 2) * 14, ty: (view.low ? 440 : 520) + (s.ranks?.[place] ?? place) * 60,
        };
    });
    aims.forEach((a) => beam(ctx, a.x, LAMP_Y, a.tx, a.ty, 170, a.color, a.power));
    lamps(ctx, aims);
    confetti(ctx, colors, lt - podiumStart(0, n), r.design.radius === 0 ? 16 : 0);
    const y = heading(r, ctx, s.title, lt, 76);
    podium(r, ctx, {...s, stats: s.stats.map((stat) => ({...stat, label: titleOf(r, stat.label)}))}, lt, {
        top: y + 30, bottom: view.h - 80, left, width, surface: (x, top, w, h) => card(r, ctx, x, top, w, h),
    });
}

// drawStage paints a slide of the show on top of the design.
export function drawStage(r, ctx, s, lt) {
    const view = viewOf(r);
    ctx.save();
    inside(r, ctx);
    dim(r, ctx, view);
    ctx.translate(view.x, view.y);
    ctx.scale(view.scale, view.scale);
    if (s.kind === "place") {
        contender(r, ctx, s, lt, r.endOf(r.index), view);
    } else {
        winners(r, ctx, s, lt, view);
    }
    ctx.restore();
}

// inside keeps light on the screen of designs that have one. The classic show is larger than that.
function inside(r, ctx, stage) {
    const {screen} = r.design;
    if (screen && stage !== "classic") {
        roundRect(ctx, screen.x, screen.y, screen.w, screen.h, screen.r);
        ctx.clip();
    }
}

// LIGHTS_OUT leads to the show: a last light gets smaller on the old slide until the stage is dark.
export const LIGHTS_OUT = {
    time: 0.9,
    lead: 0.6,
    draw(r, ctx, index, lt, t) {
        const last = r.lastFrame(index - 1);
        r.drawSlide(ctx, index, lt);
        const p = easeInOut(clamp01(t / 0.75));
        ctx.save();
        inside(r, ctx, r.slides[index].stage);
        circle(ctx, W / 2, H / 2, 1150 * (1 - p));
        ctx.clip();
        ctx.drawImage(last, 0, 0);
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
        const {stage} = r.slides[index];
        const view = stage === "classic" ? CLASSIC : viewOf(r);
        const from = t < 0.5 ? view.shadow : view.star;
        const [x, y] = [view.x + from.x * view.scale, view.y + from.y * view.scale];
        const g = ctx.createRadialGradient(x, y, 0, x, y, 300 + 2300 * bright);
        g.addColorStop(0, `rgba(255, 255, 255, ${bright})`);
        g.addColorStop(0.55, `rgba(255, 250, 230, ${bright})`);
        g.addColorStop(1, `rgba(255, 244, 205, ${bright * bright})`);
        ctx.save();
        inside(r, ctx, stage);
        ctx.fillStyle = g;
        ctx.fillRect(0, 0, W, H);
        ctx.restore();
    },
};
