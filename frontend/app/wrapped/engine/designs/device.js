// Shared parts of the designs that show the slides on the screen of a device: both Pokédexes and the phone.

import {t} from "../i18n.js";
import {alpha, inkOn, mix} from "../themes.js";
import {circle, clamp01, confetti, cycle, easeInOut, easeOut, easeOutBack, H, makeCanvas, rand, roundRect, titleCase, W} from "../draw.js";

export function screenPath(ctx, {x, y, w, h, r}) {
    roundRect(ctx, x, y, w, h, r);
}

export function panel(r, ctx, x, y, w, h, radius = 20) {
    const th = r.theme;
    ctx.fillStyle = th.panel;
    roundRect(ctx, x, y, w, h, radius);
    ctx.fill();
    ctx.strokeStyle = alpha(th.muted, 0.18);
    ctx.lineWidth = 3;
    ctx.stroke();
}

// bolt draws the outline of a lightning bolt around x, y.
export function bolt(ctx, x, y, size, rotate = 0) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(rotate);
    ctx.beginPath();
    [[0.3, -1], [-0.5, 0.15], [-0.05, 0.15], [-0.3, 1], [0.5, -0.2], [0.05, -0.2]].forEach(([px, py]) => ctx.lineTo(px * size, py * size));
    ctx.closePath();
    ctx.restore();
}

// How the living devices look and what they say (the keys of the texts) while a slide is shown.
const REACTIONS = {
    intro: ["happy", "sayIntro"],
    growth: ["look", "sayGrowth"],
    ranked: ["look", "sayRanked"],
    months: ["look", "sayMonths"],
    newbies: ["happy", "sayNewbies"],
    stats: ["happy", "sayStats"],
    summary: ["happy", "saySummary"],
    text: ["normal", "sayText"],
    photo: ["happy", "sayPhoto"],
    teaser: ["scan", "sayTeaser"],
    member: ["happy", "sayMember"],
    place: ["scan", "sayTeaser"],
    podium: ["happy", "sayMember"],
};

const reaction = (r, index) => REACTIONS[r.slides[index].kind] || ["normal", "sayRanked"];

// face draws two glowing eyes and a mouth. The eyes blink and look around.
export function face(r, ctx, index, lt, {x, y, size, color}) {
    const [mood] = reaction(r, index);
    const blink = cycle(lt + 0.6, 2.7) < 0.13 ? 0.12 : 1;
    const look = mood === "scan" ? Math.sin(lt * 5) : mood === "look" ? Math.sin(lt * 1.6) * 0.6 : Math.sin(lt * 0.9) * 0.25;
    ctx.save();
    ctx.translate(x + look * size * 0.3, y);
    ctx.shadowColor = color;
    ctx.shadowBlur = 22;
    ctx.fillStyle = color;
    ctx.strokeStyle = color;
    ctx.lineCap = "round";
    ctx.lineWidth = size * 0.2;
    for (const side of [-1, 1]) {
        ctx.beginPath();
        if (mood === "happy") {
            ctx.arc(side * size * 1.5, size * 0.3, size * 0.5, Math.PI * 1.08, Math.PI * 1.92);
            ctx.stroke();
        } else {
            ctx.ellipse(side * size * 1.5, 0, size * 0.36, size * 0.58 * blink, 0, 0, Math.PI * 2);
            ctx.fill();
        }
    }
    ctx.lineWidth = size * 0.14;
    ctx.beginPath();
    if (mood === "scan") {
        ctx.ellipse(0, size * 0.4, size * 0.14, size * 0.17, 0, 0, Math.PI * 2);
    } else {
        ctx.arc(0, size * 0.16, size * 0.36, Math.PI * 0.18, Math.PI * 0.82);
    }
    ctx.stroke();
    ctx.restore();
}

// say types the device's comment on a slide, or another one from opts.
export function say(r, ctx, index, lt, x, y, opts) {
    const comment = t(opts.comment || reaction(r, index)[1]);
    const letters = Math.max(0, Math.floor((lt - 0.3) * 26));
    if (letters > 0) {
        // Centered by its full width, so the text doesn't move while it is typed.
        const width = Math.min(r.textWidth(ctx, comment, opts.size), opts.maxWidth);
        r.text(ctx, comment.slice(0, letters), x - width / 2, y, {baseline: "middle", ...opts});
    }
}

// sparks lets electricity crackle at points of [x, y, direction].
export function sparks(ctx, points, lt, color) {
    const beat = Math.floor(lt * 9);
    ctx.save();
    ctx.strokeStyle = color;
    ctx.shadowColor = color;
    ctx.shadowBlur = 18;
    ctx.lineWidth = 5;
    ctx.lineJoin = "round";
    points.forEach(([x, y, angle], i) => {
        if (rand(i, beat, 2) > 0.4) {
            return;
        }
        ctx.beginPath();
        ctx.moveTo(x, y);
        for (let k = 1; k <= 4; k++) {
            const side = (k % 2 ? 1 : -1) * (8 + rand(i, beat, k) * 14);
            ctx.lineTo(x + Math.cos(angle) * k * 15 - Math.sin(angle) * side, y + Math.sin(angle) * k * 15 + Math.cos(angle) * side);
        }
        ctx.stroke();
    });
    ctx.restore();
}

// keep returns a function that paints something once and then only copies it, until the colors change.
function keep(paint) {
    let canvas = null;
    let kept = "";
    return (r, ctx) => {
        const th = r.theme;
        const key = [th.background, th.panel, th.highlight, th.blobA, th.blobB].join();
        if (kept !== key) {
            canvas ||= makeCanvas();
            kept = key;
            const c = canvas.getContext("2d");
            c.clearRect(0, 0, W, H);
            paint(r, c);
        }
        ctx.drawImage(canvas, 0, 0);
    };
}

// device makes a design. screen is where the slides are, body(r, ctx) paints what never moves and live(r, ctx,
// index, lt) what does. scene(r, ctx) paints what is behind the device, for those that don't fill the picture.
// Everything else replaces the shared look.
export function device({screen, scene, body, live, slides = {}, ...design}) {
    const keptBody = keep(body);
    const middle = screen.y + screen.h / 2;

    return {
        upper: false,
        rowGap: 14,
        rowPad: 24,
        valueRight: true,
        tiles: true,
        tileGap: 16,
        grain: false,
        circles: false,
        progressInside: true,
        screen,
        heroHeight: 250,

        ...(scene && {scene: keep(scene)}),

        object(r, ctx, index, lt) {
            keptBody(r, ctx);
            ctx.save();
            live(r, ctx, index, lt);
            ctx.restore();
        },

        clip(ctx) {
            screenPath(ctx, screen);
            ctx.clip();
        },

        enter(r, ctx, p) {
            ctx.globalAlpha *= p;
            ctx.translate(0, (1 - p) * 50);
        },

        title(r, ctx, str, y, opts) {
            const text = {size: Math.min(opts.size || 66, 70), maxLines: 2, color: r.theme.title, maxWidth: r.width - 30, minSize: 42, align: "center"};
            return r.text(ctx, str, W / 2, y, text) + 6;
        },

        subtitle(r, ctx, str, y) {
            return r.text(ctx, str, W / 2, y + 12, {size: 32, color: r.theme.muted, align: "center", maxLines: 2});
        },

        row(r, ctx, {x, y, w, h}) {
            panel(r, ctx, x, y, w, h);
        },

        rank(r, ctx, {x, cy, h, i}) {
            const th = r.theme;
            const size = Math.min(h * 0.6, 82);
            const color = i === 0 ? th.highlight : mix(th.panel, th.muted, 0.2);
            ctx.fillStyle = color;
            circle(ctx, x + size / 2, cy, size / 2);
            ctx.fill();
            r.text(ctx, i + 1, x + size / 2, cy + 2, {size: size * 0.58, color: i === 0 ? inkOn(color) : th.text, align: "center", baseline: "middle"});
            return size + 20;
        },

        tile(r, ctx, {x, y, w, h}) {
            panel(r, ctx, x, y, w, h);
        },

        panel,

        frame(r, ctx, {shape, w}) {
            shape();
            ctx.strokeStyle = mix(r.theme.panel, r.theme.muted, 0.3);
            ctx.lineWidth = w < 200 ? 4 : 6;
            ctx.stroke();
        },

        bar(r, ctx, {x, y, w, h, best}) {
            ctx.fillStyle = best ? r.theme.highlight : r.theme.blobB;
            roundRect(ctx, x, y, w, h, Math.max(Math.min(w / 2, 16, h / 2), 0));
            ctx.fill();
        },

        ...design,

        slides: {
            intro(r, ctx, s, lt) {
                const th = r.theme;
                const top = r.top;
                const picture = Math.min(580, r.bottom - top - 720);
                r.appear(ctx, lt, 0.4, () => r.text(ctx, s.kicker, W / 2, top + 10, {size: 56, color: th.muted, align: "center"}));
                const pop = easeOutBack(clamp01((lt - 0.5) / 0.6));
                ctx.save();
                ctx.translate(W / 2, top + 200);
                ctx.scale(pop, pop);
                r.text(ctx, s.year, 0, 0, {size: 260, color: th.highlight, align: "center", baseline: "middle", minSize: 150});
                ctx.restore();
                r.appear(ctx, lt, 0.8, () => r.text(ctx, s.title, W / 2, top + 316, {size: 104, color: th.title, align: "center"}));
                r.appear(ctx, lt, 1, () => {
                    panel(r, ctx, W / 2 - picture / 2 - 22, top + 472, picture + 44, picture + 44, 56);
                    r.drawImage(ctx, s.photo || s.avatar, W / 2 - picture / 2, top + 494, picture, picture, {radius: 40, frame: false});
                });
                r.appear(ctx, lt, 1.2, () => r.text(ctx, s.clubName, W / 2, top + picture + 546, {size: 66, color: th.text, align: "center", maxLines: 2, maxWidth: r.width - 20}));
            },

            // An unknown entry that is being scanned.
            teaser(r, ctx, s, lt) {
                const th = r.theme;
                const size = 420;
                const x = W / 2 - size / 2;
                const y = middle - 430;
                r.appear(ctx, lt, 0.2, () => {
                    panel(r, ctx, x, y, size, size, 48);
                    r.text(ctx, "?", W / 2, y + size / 2 + 8, {size: 300, color: alpha(th.muted, 0.35 + 0.15 * Math.sin(lt * 6)), align: "center", baseline: "middle"});
                    ctx.save();
                    roundRect(ctx, x, y, size, size, 48);
                    ctx.clip();
                    const line = y + size * (0.5 + 0.5 * Math.sin(lt * 3));
                    ctx.fillStyle = alpha(th.blobB, 0.22);
                    ctx.fillRect(x, line - 46, size, 92);
                    ctx.fillStyle = th.blobB;
                    ctx.fillRect(x, line - 4, size, 8);
                    ctx.restore();
                });
                r.appear(ctx, lt, 0.7, () => r.text(ctx, s.before, W / 2, y + size + 50, {size: 56, color: th.muted, align: "center"}));
                r.appear(ctx, lt, 1, () => r.text(ctx, titleCase(s.title), W / 2, y + size + 130, {size: 116, color: th.title, align: "center", maxLines: 2}));
                r.appear(ctx, lt, 1.6, () => r.text(ctx, s.after, W / 2, y + size + 390, {size: 76, color: th.highlight, align: "center"}));
            },

            member(r, ctx, s, lt) {
                const th = r.theme;
                confetti(ctx, [th.highlight, th.blobA, th.blobB, th.title, "#ffffff"], lt);
                let y = r.title(ctx, s.title, lt, r.top - 6, {size: 58}) + 26;
                const pop = easeOutBack(clamp01((lt - 0.1) / 0.6));
                const size = 280;
                ctx.save();
                ctx.translate(W / 2, y + size / 2);
                ctx.scale(pop, pop);
                panel(r, ctx, -size / 2, -size / 2, size, size, 48);
                r.drawImage(ctx, s.photo || s.avatar, -size / 2 + 14, -size / 2 + 14, size - 28, size - 28, {radius: 36, frame: false});
                ctx.restore();
                y += size + 20;
                r.appear(ctx, lt, 0.5, () => {
                    y = r.text(ctx, s.name, W / 2, y, {size: 92, color: th.highlight, align: "center", minSize: 40});
                    if (s.message) {
                        y = r.text(ctx, s.message, W / 2, y + 10, {size: 38, color: th.muted, align: "center", maxLines: 4, minSize: 28, lineHeight: 1.15});
                    }
                });
                r.tiles(ctx, s.stats, y + 24, lt, {delay: 0.9, maxHeight: 190});
            },

            // Photos are laid out for the whole picture, so they are made to fit the screen.
            photo(r, ctx, s, lt) {
                const scale = Math.min((r.bottom - r.top + 70) / (H - 110), screen.w / W);
                ctx.translate(W / 2, r.top - 20);
                ctx.scale(scale, scale);
                ctx.translate(-W / 2, -90);
                r.layouts.photo(r, ctx, s, lt);
            },
            ...slides,
        },
    };
}

// shutters close over a screen. closed goes from 0 to 1.
export function shutters(r, ctx, screen, closed) {
    if (closed <= 0) {
        return;
    }
    const th = r.theme;
    const h = (screen.h / 2) * closed;
    const bottom = screen.y + screen.h;
    ctx.save();
    screenPath(ctx, screen);
    ctx.clip();
    for (const [y, edge] of [[screen.y, screen.y + h - 14], [bottom - h, bottom - h]]) {
        ctx.fillStyle = mix(th.blobA, "#000000", 0.14);
        ctx.fillRect(screen.x, y, screen.w, h);
        ctx.fillStyle = mix(th.blobA, "#ffffff", 0.3);
        ctx.fillRect(screen.x, edge, screen.w, 14);
    }
    ctx.restore();
}

// closing returns how far the shutters are closed during a transition.
export const closing = (t) => (t < 0.5 ? easeInOut(clamp01(t / 0.42)) : 1 - easeOut(clamp01((t - 0.55) / 0.45)));
