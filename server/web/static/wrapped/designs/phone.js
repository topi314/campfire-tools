// Living phone: a smartphone with a face in its island. The video starts on the lock screen, slides are apps with
// lists, widgets and chats, and the member of the year calls.

import {t} from "../i18n.js";
import {alpha, inkOn, mix} from "../themes.js";
import {circle, clamp01, confetti, countUp, easeInOut, easeOut, easeOutBack, H, roundRect, titleCase, W} from "../draw.js";
import {device, face, say, screenPath, sparks} from "./device.js";

const CASE = {x: 40, y: 96, w: W - 80, h: H - 136, r: 132};
const SCREEN = {x: 62, y: 118, w: W - 124, h: H - 180, r: 112};
const ISLAND = {y: 146, h: 96, small: 290, large: 800};
const RADIUS = 44;
// Where sparks start and their direction.
const SPARKS = [[120, 84, -2.3], [W - 120, 84, -0.8], [30, 700, Math.PI], [W - 30, 820, 0], [28, 1400, Math.PI], [W - 28, 1500, 0]];
// The ears and side fins, as distance from the middle and height.
const FINS = [[[250, 110], [330, 14], [420, 130]], [[490, 560], [538, 520], [538, 640], [490, 680]]];
const GREEN = "#34c759";
const RED = "#ff3b30";
// These show the wallpaper, all others are apps with their own surface.
const WALLPAPER = ["intro", "teaser", "member"];

const lerp = (a, b, p) => a + (b - a) * p;
const readableTitle = (str) => (str === str.toUpperCase() ? titleCase(str) : str);

// True while apps are switched. The status bar then stays where it is instead of moving with them.
let switching = false;

// Every app has the key of its name, the color of its icon and the drawing on it, which is about 1 high and wide.
const APPS = {
    events: ["appEvents", "#ff6b4a", (ctx) => {
        ctx.beginPath();
        ctx.arc(0, -0.14, 0.34, Math.PI * 0.85, Math.PI * 0.15);
        ctx.lineTo(0, 0.52);
        ctx.closePath();
        ctx.fill();
    }],
    contacts: ["appContacts", "#8e8e98", (ctx) => {
        ctx.beginPath();
        ctx.arc(0, -0.2, 0.22, 0, Math.PI * 2);
        ctx.fill();
        ctx.beginPath();
        ctx.ellipse(0, 0.46, 0.42, 0.34, 0, Math.PI, 0);
        ctx.fill();
    }],
    trends: ["appTrends", "#0a9c8f", (ctx) => {
        [[-0.4, 0.35], [-0.11, 0.6], [0.18, 0.9]].forEach(([x, h]) => ctx.fillRect(x, 0.45 - h, 0.22, h));
    }],
    calendar: ["appCalendar", "#ff3b30", (ctx) => {
        ctx.fillRect(-0.42, -0.4, 0.84, 0.2);
        [-0.42, -0.1, 0.22].forEach((x) => [-0.1, 0.2].forEach((y) => ctx.fillRect(x, y, 0.2, 0.2)));
    }],
    activity: ["appActivity", "#111118", (ctx) => {
        [["#ff375f", 0.42, 0.8], ["#a6ff4d", 0.27, 0.65], ["#4de8ff", 0.12, 0.9]].forEach(([color, radius, part]) => {
            ctx.strokeStyle = color;
            ctx.lineWidth = 0.11;
            ctx.lineCap = "round";
            ctx.beginPath();
            ctx.arc(0, 0, radius, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * part);
            ctx.stroke();
        });
    }],
    messages: ["appMessages", GREEN, (ctx) => {
        ctx.beginPath();
        ctx.ellipse(0, -0.04, 0.46, 0.37, 0, 0, Math.PI * 2);
        ctx.fill();
        ctx.beginPath();
        ctx.moveTo(-0.34, 0.1);
        ctx.lineTo(-0.38, 0.46);
        ctx.lineTo(-0.02, 0.3);
        ctx.fill();
    }],
    photos: ["appPhotos", "#3f8cff", (ctx) => {
        ctx.beginPath();
        ctx.arc(0.24, -0.24, 0.13, 0, Math.PI * 2);
        ctx.fill();
        ctx.beginPath();
        [[-0.5, 0.4], [-0.14, -0.2], [0.1, 0.14], [0.24, -0.02], [0.5, 0.4]].forEach(([x, y]) => ctx.lineTo(x, y));
        ctx.fill();
    }],
};

function appFor(s) {
    switch (s.kind) {
        case "growth":
            return APPS.trends;
        case "months":
            return s.id === "loyalty" ? APPS.trends : APPS.calendar;
        case "stats":
        case "summary":
            return APPS.activity;
        case "place":
        case "podium":
            return APPS.contacts;
        case "text":
            return APPS.messages;
        case "photo":
            return APPS.photos;
        case "newbies":
            return s.items.length ? APPS.contacts : APPS.activity;
        default:
            return ["columns", "avatars"].includes(s.style) ? APPS.contacts : APPS.events;
    }
}

function appIcon(ctx, [, color, glyph], x, y, size) {
    ctx.save();
    const g = ctx.createLinearGradient(0, y, 0, y + size);
    g.addColorStop(0, mix(color, "#ffffff", 0.22));
    g.addColorStop(1, color);
    ctx.fillStyle = g;
    roundRect(ctx, x, y, size, size, size * 0.25);
    ctx.fill();
    ctx.translate(x + size / 2, y + size / 2);
    ctx.scale(size * 0.62, size * 0.62);
    ctx.fillStyle = "#ffffff";
    glyph(ctx);
    ctx.restore();
}

function card(r, ctx, x, y, w, h, radius = RADIUS) {
    ctx.fillStyle = r.theme.panel;
    roundRect(ctx, x, y, w, h, radius);
    ctx.fill();
}

// glass is the see-through surface of things on the wallpaper.
function glass(r, ctx, x, y, w, h, radius) {
    ctx.fillStyle = alpha(r.theme.panel, 0.8);
    roundRect(ctx, x, y, w, h, radius);
    ctx.fill();
    ctx.strokeStyle = alpha("#ffffff", 0.22);
    ctx.lineWidth = 2;
    ctx.stroke();
}

// handset draws a telephone receiver, turned by angle.
function handset(ctx, x, y, size, angle) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(angle);
    ctx.fillStyle = "#ffffff";
    ctx.strokeStyle = "#ffffff";
    ctx.lineWidth = size * 0.3;
    ctx.beginPath();
    ctx.arc(0, size * 0.75, size, Math.PI * 1.22, Math.PI * 1.78);
    ctx.stroke();
    for (const side of [-1, 1]) {
        ctx.save();
        ctx.translate(side * size * 0.74, size * 0.16);
        ctx.rotate(side * 0.45);
        roundRect(ctx, -size * 0.24, -size * 0.2, size * 0.48, size * 0.5, size * 0.13);
        ctx.fill();
        ctx.restore();
    }
    ctx.restore();
}

function scene(r, ctx) {
    const th = r.theme;
    const back = ctx.createLinearGradient(0, 0, W, H);
    back.addColorStop(0, mix(th.blobA, "#ffffff", 0.45));
    back.addColorStop(1, mix(th.blobB, "#ffffff", 0.25));
    ctx.fillStyle = back;
    ctx.fillRect(0, 0, W, H);
}

function body(r, ctx) {
    const th = r.theme;
    ctx.lineJoin = "round";
    ctx.fillStyle = th.blobA;
    ctx.strokeStyle = mix(th.blobA, "#000000", 0.3);
    ctx.lineWidth = 6;
    for (const side of [-1, 1]) {
        for (const points of FINS) {
            ctx.beginPath();
            points.forEach(([x, y]) => ctx.lineTo(W / 2 + side * x, y));
            ctx.closePath();
            ctx.fill();
            ctx.stroke();
        }
    }

    const shell = ctx.createLinearGradient(0, 0, W, H);
    shell.addColorStop(0, mix(th.blobA, "#ffffff", 0.2));
    shell.addColorStop(1, mix(th.blobA, "#000000", 0.15));
    ctx.save();
    ctx.shadowColor = "rgba(0, 0, 0, 0.45)";
    ctx.shadowBlur = 36;
    ctx.shadowOffsetY = 12;
    ctx.fillStyle = shell;
    screenPath(ctx, CASE);
    ctx.fill();
    ctx.restore();

    // The wallpaper: soft waves in the colors of the case.
    ctx.save();
    screenPath(ctx, SCREEN);
    ctx.strokeStyle = "#0b0d14";
    ctx.lineWidth = 14;
    ctx.stroke();
    ctx.clip();
    const sky = ctx.createLinearGradient(0, SCREEN.y, W * 0.4, H);
    sky.addColorStop(0, mix(th.background, th.blobB, 0.12));
    sky.addColorStop(1, mix(th.background, th.blobA, 0.22));
    ctx.fillStyle = sky;
    ctx.fillRect(0, 0, W, H);
    [[1060, th.blobB, 0.2], [1270, th.blobA, 0.26], [1500, mix(th.blobA, th.blobB, 0.5), 0.3]].forEach(([y, color, strength], i) => {
        const g = ctx.createLinearGradient(0, y - 160, 0, y + 620);
        g.addColorStop(0, alpha(color, strength));
        g.addColorStop(1, alpha(color, 0.04));
        ctx.fillStyle = g;
        ctx.beginPath();
        ctx.moveTo(0, y + 60 - i * 60);
        ctx.bezierCurveTo(W * 0.3, y - 260 + i * 40, W * 0.6, y + 260 - i * 60, W, y - 140 + i * 70);
        ctx.lineTo(W, H);
        ctx.lineTo(0, H);
        ctx.fill();
    });
    ctx.restore();
}

// statusBar draws the time, signal and a battery that charges while the video plays.
function statusBar(r, ctx, index, lt) {
    const th = r.theme;
    const y = ISLAND.y + ISLAND.h / 2;
    const color = th.text;
    r.text(ctx, "20:26", 190, y + 2, {size: 42, color, align: "center", baseline: "middle", maxWidth: 170});
    ctx.fillStyle = color;
    ctx.strokeStyle = color;
    for (let i = 0; i < 4; i++) {
        const h = 11 + i * 7;
        roundRect(ctx, 762 + i * 12, y + 16 - h, 8, h, 3);
        ctx.fill();
    }
    ctx.lineWidth = 6;
    ctx.lineCap = "round";
    [10, 21, 32].forEach((radius) => {
        ctx.beginPath();
        ctx.arc(846, y + 17, radius, Math.PI * 1.27, Math.PI * 1.73);
        ctx.stroke();
    });
    ctx.lineWidth = 4;
    ctx.strokeStyle = alpha(color, 0.5);
    roundRect(ctx, 888, y - 16, 70, 33, 11);
    ctx.stroke();
    ctx.fillStyle = alpha(color, 0.5);
    roundRect(ctx, 962, y - 6, 5, 13, 2);
    ctx.fill();
    const charge = clamp01((index + (lt + r.transitionFor(index).lead) / r.seconds) / r.slides.length);
    ctx.fillStyle = GREEN;
    roundRect(ctx, 893, y - 11, Math.max(60 * charge, 9), 23, 7);
    ctx.fill();
}

// chrome draws what is above every app: the status bar, the living island and the bar for going home.
function chrome(r, ctx, index, lt) {
    const th = r.theme;
    // The island opens to say something and closes before the slide is over.
    const closes = Math.min(2.7, r.endOf(index) - 0.7);
    const open = easeOutBack(clamp01((lt - 0.15) / 0.45)) * (1 - easeInOut(clamp01((lt - closes) / 0.4)));
    const shown = clamp01(open);
    ctx.save();
    ctx.globalAlpha *= 1 - shown;
    statusBar(r, ctx, index, lt);
    ctx.restore();

    const w = lerp(ISLAND.small, ISLAND.large, open);
    const left = W / 2 - w / 2;
    const middle = ISLAND.y + ISLAND.h / 2;
    ctx.fillStyle = "#050508";
    roundRect(ctx, left, ISLAND.y, w, ISLAND.h, ISLAND.h / 2);
    ctx.fill();
    const glow = mix(th.blobB, "#ffffff", 0.3);
    face(r, ctx, index, lt, {x: lerp(W / 2, left + 128, shown), y: middle, size: 44, color: glow});
    if (shown > 0.5) {
        ctx.save();
        ctx.globalAlpha *= (shown - 0.5) * 2;
        const comment = r.slides[index].kind === "teaser" ? "sayCall" : undefined;
        say(r, ctx, index, lt, left + 232 + (w - 280) / 2, middle + 2, {size: 38, color: "#ffffff", maxWidth: w - 290, minSize: 22, comment});
        ctx.restore();
    }

    ctx.fillStyle = alpha(th.text, 0.75);
    roundRect(ctx, W / 2 - 150, SCREEN.y + SCREEN.h - 24, 300, 10, 5);
    ctx.fill();
}

// widgets draws label and value pairs like on a home screen, the first one in the color of the case.
function widgets(r, ctx, stats, y, lt, {delay = 0.3, maxHeight = 320} = {}) {
    const th = r.theme;
    const gap = 22;
    const rows = Math.max(Math.ceil(stats.length / 2), 1);
    const w = (r.width - gap) / 2;
    const h = Math.min(maxHeight, (r.bottom - y - gap * (rows - 1)) / rows);
    stats.forEach(({label, value}, i) => {
        const start = delay + i * 0.1;
        const p = clamp01((lt - start) / 0.5);
        if (p <= 0) {
            return;
        }
        const tw = i === stats.length - 1 && i % 2 === 0 ? r.width : w;
        const x = r.pad + (i % 2) * (w + gap);
        const top = y + Math.floor(i / 2) * (h + gap);
        const scale = 0.7 + 0.3 * easeOutBack(p);
        ctx.save();
        ctx.globalAlpha *= clamp01(p * 2);
        ctx.translate(x + tw / 2, top + h / 2);
        ctx.scale(scale, scale);
        ctx.translate(-x - tw / 2, -top - h / 2);
        const first = i === 0;
        ctx.fillStyle = first ? th.blobA : th.panel;
        roundRect(ctx, x, top, tw, h, Math.min(RADIUS, h * 0.3));
        ctx.fill();
        const ink = first ? inkOn(th.blobA) : null;
        const inset = 32;
        const size = Math.min(32, h * 0.19);
        r.text(ctx, readableTitle(label), x + inset, top + h * 0.15, {
            size, color: ink ? alpha(ink, 0.9) : th.muted, maxWidth: tw - 2 * inset, maxLines: h > 190 ? 2 : 1, minSize: 20,
        });
        r.text(ctx, countUp(value, lt - start), x + inset, top + h * 0.69, {
            size: Math.min(h * 0.42, 108), color: ink || th.title, baseline: "middle", maxWidth: tw - 2 * inset, minSize: 26,
        });
        ctx.restore();
    });
}

export default device({
    screen: SCREEN,
    scene,
    body,
    box: {x: 0, y: 10, w: W, h: H - 40},
    live(r, ctx, index, lt) {
        sparks(ctx, SPARKS, lt, mix(r.theme.blobB, "#ffffff", 0.5));
    },
    pad: 104,
    top: 296,
    bottom: 1768,
    radius: 32,
    rowGap: 0,
    rowPad: 30,
    heroHeight: 400,
    credit: {y: 1803, size: 22},
    transitionTime: 0.8,
    transitionLead: 0.4,

    // The surface of an app.
    underlay(r, ctx, index) {
        if (!WALLPAPER.includes(r.slides[index].kind)) {
            screenPath(ctx, SCREEN);
            ctx.fillStyle = r.theme.background;
            ctx.fill();
        }
    },

    overlay(r, ctx, index, lt) {
        if (!switching) {
            chrome(r, ctx, index, lt);
        }
    },

    // The app switcher: both apps become cards, the next one slides in and fills the screen.
    transition(r, ctx, index, lt, t) {
        r.drawBackground(ctx, index, lt);
        const p = easeInOut(clamp01((t - 0.12) / 0.76));
        const scale = 1 - 0.2 * Math.sin(t * Math.PI) ** 0.8;
        const middle = SCREEN.y + SCREEN.h / 2;
        ctx.save();
        screenPath(ctx, SCREEN);
        ctx.clip();
        switching = true;
        try {
            for (const [i, time, offset] of [[index - 1, r.endOf(index - 1), -p], [index, lt, 1 - p]]) {
                ctx.save();
                ctx.translate(W / 2 + offset * (SCREEN.w + 50) * scale, middle);
                ctx.scale(scale, scale);
                ctx.translate(-W / 2, -middle);
                r.drawContent(ctx, i, time);
                ctx.restore();
            }
        } finally {
            switching = false;
        }
        chrome(r, ctx, index, lt);
        ctx.restore();
    },

    // The battery shows the progress.
    progressInside: false,
    progress() {},

    // Apps have their icon and name above a large title.
    title(r, ctx, str, y) {
        const th = r.theme;
        const app = appFor(r.slides[r.index]);
        appIcon(ctx, app, r.pad, y, 60);
        r.text(ctx, t(app[0]), r.pad + 78, y + 32, {size: 36, color: th.muted, baseline: "middle"});
        return r.text(ctx, readableTitle(str), r.pad, y + 84, {size: 84, maxLines: 2, color: th.title, minSize: 52}) + 2;
    },

    subtitle(r, ctx, str, y) {
        return r.text(ctx, str, r.pad, y + 10, {size: 36, color: r.theme.muted, maxLines: 2});
    },

    // Rows share one surface and have lines between them, like in the settings of a phone.
    row(r, ctx, {x, y, w, h, i, small}) {
        const th = r.theme;
        if (small) {
            card(r, ctx, x, y + 7, w, h - 14, 32);
            return;
        }
        const last = i === (r.slides[r.index].items || []).length - 1;
        const top = i === 0 ? RADIUS : 0;
        const bottom = last ? RADIUS : 0;
        ctx.fillStyle = th.panel;
        ctx.beginPath();
        ctx.roundRect(x, y, w, h + (last ? 0 : 1), [top, top, bottom, bottom]);
        ctx.fill();
        if (i > 0) {
            ctx.fillStyle = alpha(th.muted, 0.22);
            ctx.fillRect(x + 100, y, w - 100, 2);
        }
    },

    rank(r, ctx, {x, cy, h, i}) {
        const th = r.theme;
        const size = Math.min(h * 0.36, 58);
        r.text(ctx, i + 1, x + 24, cy + 2, {size, color: i === 0 ? th.highlight : th.muted, align: "center", baseline: "middle", maxWidth: 60});
        return 70;
    },

    panel: card,

    // Pictures have round corners and no border.
    frame() {},

    bar(r, ctx, {x, y, w, h, best}) {
        ctx.fillStyle = best ? r.theme.highlight : alpha(r.theme.blobB, 0.55);
        roundRect(ctx, x, y, w, h, Math.min(w / 2, h / 2));
        ctx.fill();
    },

    slides: {
        // The lock screen. Its clock shows the year and the club has sent a notification.
        intro(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0.3, () => r.text(ctx, s.kicker, W / 2, 306, {size: 50, color: th.text, align: "center"}));
            r.appear(ctx, lt, 0.4, () => {
                r.text(ctx, s.year, W / 2, 498, {size: 350, color: th.highlight, align: "center", baseline: "middle", minSize: 180, maxWidth: r.width - 40});
            });
            r.appear(ctx, lt, 0.7, () => r.text(ctx, readableTitle(s.title), W / 2, 654, {size: 124, color: th.title, align: "center"}));

            const pop = easeOutBack(clamp01((lt - 0.8) / 0.6));
            const size = 500;
            ctx.save();
            ctx.translate(W / 2, 836 + size / 2);
            ctx.scale(pop, pop);
            ctx.save();
            ctx.shadowColor = "rgba(0, 0, 0, 0.35)";
            ctx.shadowBlur = 40;
            ctx.shadowOffsetY = 14;
            ctx.fillStyle = th.panel;
            roundRect(ctx, -size / 2, -size / 2, size, size, 32);
            ctx.fill();
            ctx.restore();
            r.drawImage(ctx, s.photo || s.avatar, -size / 2, -size / 2, size, size);
            ctx.restore();

            // The notification drops in.
            const p = easeOutBack(clamp01((lt - 1.2) / 0.5));
            if (p > 0) {
                const y = 1390;
                const h = 176;
                ctx.save();
                ctx.globalAlpha *= clamp01(p);
                ctx.translate(0, (1 - p) * -70);
                glass(r, ctx, r.pad, y, r.width, h, RADIUS);
                r.drawImage(ctx, s.avatar, r.pad + 28, y + 33, 110, 110);
                const x = r.pad + 166;
                r.text(ctx, t("now"), W - r.pad - 32, y + 34, {size: 30, color: th.muted, align: "right"});
                r.text(ctx, s.clubName, x, y + 68, {size: 54, color: th.text, baseline: "middle", maxWidth: r.width - 290, minSize: 28});
                r.text(ctx, t("yearReady"), x, y + 126, {size: 34, color: th.muted, baseline: "middle", maxWidth: r.width - 200});
                ctx.restore();
            }

            // Torch and camera.
            r.appear(ctx, lt, 0.5, () => {
                for (const x of [r.pad + 88, W - r.pad - 88]) {
                    ctx.fillStyle = alpha(th.panel, 0.85);
                    circle(ctx, x, 1686, 58);
                    ctx.fill();
                }
                ctx.fillStyle = th.text;
                const left = r.pad + 88;
                ctx.beginPath();
                [[-18, -30], [18, -30], [18, -18], [9, -4], [9, 32], [-9, 32], [-9, -4], [-18, -18]].forEach(([x, y]) => ctx.lineTo(left + x, 1686 + y));
                ctx.fill();
                const right = W - r.pad - 88;
                roundRect(ctx, right - 30, 1668, 60, 42, 11);
                ctx.fill();
                ctx.fillRect(right - 11, 1660, 22, 12);
                ctx.fillStyle = th.panel;
                circle(ctx, right, 1689, 12);
                ctx.fill();
                r.text(ctx, t("swipeUp"), W / 2, 1688, {size: 36, color: alpha(th.text, 0.65 + 0.35 * Math.sin(lt * 3)), align: "center", baseline: "middle"});
            });
        },

        growth(r, ctx, s, lt) {
            const th = r.theme;
            let y = r.title(ctx, s.title, lt);
            y = r.photo(ctx, s, lt, y + 40, 380) + (s.photo ? 0 : 40);
            const n = Math.max(s.rows.length, 1);
            const gap = 24;
            const h = Math.min(330, (r.bottom - y - gap * (n - 1)) / n);
            const number = (v) => Number(String(v).replace(/[^\d]/g, "")) || 0;
            s.rows.forEach((row, i) => {
                const delay = 0.3 + i * 0.16;
                r.appear(ctx, lt, delay, () => {
                    const top = y + i * (h + gap);
                    const p = easeOut(clamp01((lt - delay) / 1.2));
                    const x = r.pad + 40;
                    card(r, ctx, r.pad, top, r.width, h);
                    r.text(ctx, readableTitle(row.label), x, top + h * 0.2, {size: Math.min(42, h * 0.15), color: th.muted, baseline: "middle", maxWidth: 520});
                    r.text(ctx, `${row.pct >= 0 ? "+" : "-"}${Math.abs(Math.round(row.pct * p))}%`, x, top + h * 0.51, {
                        size: Math.min(130, h * 0.42), color: row.pct >= 0 ? th.highlight : th.text, baseline: "middle", maxWidth: 500,
                    });
                    r.text(ctx, `${row.from} → ${row.to}`, x, top + h * 0.82, {size: Math.min(38, h * 0.13), color: th.muted, baseline: "middle", maxWidth: 520});

                    // Both years as a small chart.
                    const values = [number(row.from), number(row.to)];
                    const most = Math.max(...values, 1);
                    const full = h - 76;
                    values.forEach((value, k) => {
                        const bx = W - r.pad - 220 + k * 98;
                        ctx.fillStyle = alpha(th.muted, 0.12);
                        roundRect(ctx, bx, top + 38, 78, full, 24);
                        ctx.fill();
                        const bh = Math.max(full * (value / most) * p, 10);
                        ctx.fillStyle = k ? th.highlight : alpha(th.blobB, 0.55);
                        roundRect(ctx, bx, top + 38 + full - bh, 78, bh, Math.min(24, bh / 2));
                        ctx.fill();
                    });
                });
            });
        },

        stats(r, ctx, s, lt) {
            let y = r.title(ctx, s.title, lt);
            y = r.subtitle(ctx, s.clubName, lt, y) + 40;
            y = r.photo(ctx, s, lt, y, 340);
            widgets(r, ctx, s.rows.map(([label, value]) => ({label, value})), y, lt);
        },

        // A chat: every paragraph is a message.
        text(r, ctx, s, lt) {
            const th = r.theme;
            let y = r.title(ctx, s.title, lt);
            y = r.photo(ctx, s, lt, y + 40, 460) + (s.photo ? 0 : 40);
            const paragraphs = s.paragraphs.length ? s.paragraphs : ["…"];
            const inset = 40;
            const gap = 20;
            const opts = {color: th.text, maxLines: 40, lineHeight: 1.18, maxWidth: r.width - 90 - 2 * inset, balance: false};
            // Shrink the text until every message fits on the slide.
            let size = 58;
            let heights = [];
            for (; size > 20; size -= 2) {
                heights = paragraphs.map((p) => r.text(ctx, p, 0, 0, {...opts, size, minSize: size, dry: true}) + 2 * inset - size * 0.2);
                if (y + heights.reduce((sum, h) => sum + h + gap, -gap) <= r.bottom) {
                    break;
                }
            }
            paragraphs.forEach((p, i) => {
                const start = 0.35 + i * 0.5;
                const top = y;
                const h = heights[i];
                y += h + gap;
                const pop = easeOutBack(clamp01((lt - start) / 0.45));
                if (pop <= 0) {
                    return;
                }
                const w = Math.min(r.textWidth(ctx, p, size), opts.maxWidth) + 2 * inset;
                ctx.save();
                // Messages grow out of their lower left corner.
                ctx.globalAlpha *= clamp01(pop);
                ctx.translate(r.pad, top + h);
                ctx.scale(0.6 + 0.4 * pop, 0.6 + 0.4 * pop);
                ctx.translate(-r.pad, -top - h);
                ctx.fillStyle = th.panel;
                ctx.beginPath();
                const round = Math.min(RADIUS, h / 2);
                ctx.roundRect(r.pad, top, w, h, [round, round, round, i === paragraphs.length - 1 ? 10 : round]);
                ctx.fill();
                r.text(ctx, p, r.pad + inset, top + inset, {...opts, size, minSize: size});
                ctx.restore();
            });
        },

        photo(r, ctx, s, lt) {
            const th = r.theme;
            const photos = [s.photo, ...s.photos].filter(Boolean).slice(0, 4);
            let y = r.title(ctx, s.title, lt) + 40;
            const caption = {size: 44, color: th.text, maxLines: 4, maxWidth: r.width - 80};
            const captionH = s.caption ? r.text(ctx, s.caption, 0, 0, {...caption, dry: true}) + 64 : 0;
            const room = r.bottom - y - (captionH ? captionH + 24 : 0);
            const gap = 16;
            const half = (r.width - gap) / 2;
            const full = Math.min(room, 1100);
            const low = Math.min((room - gap) / 2, 560);
            // x, y, width and height of every picture.
            const grid = {
                0: [],
                1: [[0, 0, r.width, full]],
                2: [[0, 0, r.width, low], [0, low + gap, r.width, low]],
                3: [[0, 0, r.width, low], [0, low + gap, half, low], [half + gap, low + gap, half, low]],
                4: [[0, 0, half, low], [half + gap, 0, half, low], [0, low + gap, half, low], [half + gap, low + gap, half, low]],
            }[photos.length];
            grid.forEach(([dx, dy, w, h], i) => {
                r.appear(ctx, lt, 0.15 + i * 0.12, () => r.drawImage(ctx, photos[i], r.pad + dx, y + dy, w, h));
            });
            if (grid.length) {
                y += (grid.length === 1 ? full : 2 * low + gap) + 24;
            }
            if (s.caption) {
                r.appear(ctx, lt, 0.6, () => {
                    card(r, ctx, r.pad, y, r.width, captionH);
                    r.text(ctx, s.caption, r.pad + 40, y + 34, caption);
                });
            }
        },

        // An incoming call that is answered at the end.
        teaser(r, ctx, s, lt) {
            const th = r.theme;
            const y = 790;
            r.appear(ctx, lt, 0.2, () => r.text(ctx, t("incomingCall"), W / 2, 400, {size: 50, color: th.muted, align: "center"}));
            for (let i = 0; i < 3; i++) {
                const wave = (Math.max(lt, 0) * 0.6 + i / 3) % 1;
                ctx.strokeStyle = alpha(th.highlight, 0.5 * (1 - wave) * clamp01(lt * 2));
                ctx.lineWidth = 6;
                circle(ctx, W / 2, y, 190 + wave * 170);
                ctx.stroke();
            }
            const pop = easeOutBack(clamp01((lt - 0.2) / 0.5));
            ctx.save();
            ctx.translate(W / 2, y);
            ctx.scale(pop, pop);
            ctx.fillStyle = th.panel;
            circle(ctx, 0, 0, 190);
            ctx.fill();
            r.text(ctx, "?", 0, 8, {size: 230, color: th.highlight, align: "center", baseline: "middle"});
            ctx.restore();
            r.appear(ctx, lt, 0.7, () => r.text(ctx, titleCase(s.title), W / 2, 1070, {size: 122, color: th.title, align: "center", maxLines: 2}));
            r.appear(ctx, lt, 1.1, () => r.text(ctx, t("whoCouldItBe"), W / 2, 1350, {size: 52, color: th.text, align: "center"}));

            const answer = clamp01((lt - r.endOf(r.index) + 0.55) / 0.3);
            r.appear(ctx, lt, 0.5, () => {
                for (const [x, color, angle, label] of [[W / 2 - 250, RED, Math.PI * 0.0, t("decline")], [W / 2 + 250, GREEN, -Math.PI * 0.62, t("accept")]]) {
                    const accept = color === GREEN;
                    ctx.save();
                    ctx.translate(x, 1590);
                    // It rings until somebody answers.
                    const scale = accept ? 1 - 0.14 * Math.sin(answer * Math.PI) + 0.05 * Math.sin(lt * 8) * (1 - answer) : 1;
                    ctx.scale(scale, scale);
                    ctx.rotate(accept ? Math.sin(lt * 26) * 0.08 * (1 - answer) * (Math.sin(lt * 5) > 0 ? 1 : 0) : 0);
                    ctx.fillStyle = accept ? mix(GREEN, "#ffffff", 0.35 * answer) : color;
                    circle(ctx, 0, 0, 84);
                    ctx.fill();
                    handset(ctx, 0, accept ? 4 : -4, 46, angle);
                    ctx.restore();
                    r.text(ctx, label, x, 1696, {size: 34, color: th.text, align: "center"});
                }
            });
        },

        // The contact card of the member.
        member(r, ctx, s, lt) {
            const th = r.theme;
            confetti(ctx, [th.highlight, th.blobA, th.blobB, th.title, "#ffffff"], lt);
            let y = 290;
            r.appear(ctx, lt, 0, () => {
                y = r.text(ctx, readableTitle(s.title), W / 2, y, {size: 52, color: th.title, align: "center", maxLines: 2}) + 28;
            });
            const size = 330;
            const pop = easeOutBack(clamp01((lt - 0.1) / 0.6));
            ctx.save();
            ctx.translate(W / 2, y + size / 2);
            ctx.scale(pop, pop);
            ctx.fillStyle = th.highlight;
            r.outline(ctx, 0, 0, size / 2 + 10);
            ctx.fill();
            r.drawImage(ctx, s.photo || s.avatar, -size / 2, -size / 2, size, size, {circle: true});
            ctx.restore();
            y += size + 26;
            r.appear(ctx, lt, 0.4, () => {
                y = r.text(ctx, s.name, W / 2, y, {size: 108, color: th.text, align: "center", minSize: 44}) + 8;
            });
            if (s.message) {
                const opts = {size: 38, color: th.text, align: "center", maxLines: 4, minSize: 28, lineHeight: 1.15, maxWidth: r.width - 90};
                const h = r.text(ctx, s.message, 0, 0, {...opts, dry: true}) + 56;
                r.appear(ctx, lt, 0.6, () => {
                    glass(r, ctx, r.pad, y + 8, r.width, h, RADIUS);
                    r.text(ctx, s.message, W / 2, y + 38, opts);
                });
                y += h + 8;
            }
            widgets(r, ctx, s.stats, y + 22, lt, {delay: 0.9, maxHeight: 210});
        },
    },
});
