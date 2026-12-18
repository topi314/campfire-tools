// The abstract designs: waves, shapes, lava lamp, neon grid and pulse lines. They share their slides and differ in
// what moves behind them, how surfaces look and how slides change.

import {t} from "../i18n.js";
import {alpha, inkOn, mix} from "../themes.js";
import {circle, clamp01, confetti, cycle, easeInOut, easeOut, easeOutBack, H, lerp, makeCanvas, rand, roundRect, W} from "../draw.js";

// blob draws a round shape with a soft, moving outline.
function blob(ctx, radius, wobble, time, bumps = 5) {
    ctx.beginPath();
    for (let i = 0; i <= 72; i++) {
        const a = (i / 72) * Math.PI * 2;
        const d = radius + Math.sin(a * bumps + time) * wobble + Math.sin(a * (bumps - 2) - time * 1.4) * wobble * 0.7;
        ctx.lineTo(Math.cos(a) * d, Math.sin(a) * d);
    }
    ctx.closePath();
}

// wave adds the edge of a wave to the path, from left to right.
function wave(ctx, y, height, phase) {
    for (let x = -20; x <= W + 20; x += 25) {
        ctx.lineTo(x, y + Math.sin(x / 190 + phase) * height + Math.sin(x / 83 - phase * 1.6) * height * 0.35);
    }
}

// abstract makes a design. scenery(r, ctx, index, lt) is the moving background and medal(r, ctx, lt, radius) what is
// behind the round pictures.
function abstract({scenery, medal, round = 36, solid = 0.88, ...design}) {
    const surface = (r, ctx, x, y, w, h, radius = round) => {
        ctx.fillStyle = alpha(r.theme.panel, solid);
        roundRect(ctx, x, y, w, h, Math.min(radius, h / 2));
        ctx.fill();
    };
    // Text on a surface of its own, as wide as it needs to be.
    const plate = (r, ctx, str, y, opts) => {
        if (!str) {
            return y;
        }
        const h = r.text(ctx, str, 0, 0, {...opts, dry: true});
        const w = Math.min(opts.maxWidth || r.width - 80, r.textWidth(ctx, str, opts.size)) + 90;
        surface(r, ctx, W / 2 - w / 2, y, w, h + 48);
        r.text(ctx, str, W / 2, y, {align: "center", maxWidth: r.width - 80, ...opts, within: h + 48});
        return y + h + 48;
    };

    return {
        rowGap: 16,
        rowPad: 28,
        valueRight: true,
        tiles: true,
        tileGap: 20,
        grain: false,
        radius: round,
        background: scenery,
        panel: surface,

        row(r, ctx, {x, y, w, h}) {
            surface(r, ctx, x, y, w, h);
        },

        rank(r, ctx, {x, cy, h, i}) {
            const th = r.theme;
            const size = Math.min(h * 0.5, 76);
            const color = [th.highlight, th.blobA, th.blobB][i] || mix(th.panel, th.muted, 0.2);
            ctx.fillStyle = color;
            roundRect(ctx, x, cy - size / 2, size, size, Math.min(round, size / 2));
            ctx.fill();
            r.text(ctx, i + 1, x + size / 2, cy + 2, {size: size * 0.56, color: inkOn(color), align: "center", baseline: "middle"});
            return size + 24;
        },

        tile(r, ctx, {x, y, w, h, i}) {
            const th = r.theme;
            surface(r, ctx, x, y, w, h);
            ctx.fillStyle = [th.blobA, th.blobB, th.highlight][i % 3];
            roundRect(ctx, x + w / 2 - 30, y + h - 12, 60, 6, Math.min(round, 3));
            ctx.fill();
        },

        frame() {},

        bar(r, ctx, {x, y, w, h, best, i}) {
            const th = r.theme;
            ctx.fillStyle = best ? th.highlight : i % 2 ? mix(th.panel, th.blobA, 0.8) : mix(th.panel, th.blobB, 0.8);
            roundRect(ctx, x, y, w, h, Math.min(round, w / 2, h / 2));
            ctx.fill();
        },

        ...design,

        slides: {
            intro(r, ctx, s, lt) {
                const th = r.theme;
                // One below the other by their real height, because some fonts are very tall.
                const year = {size: 320, color: th.title, align: "center", minSize: 180, lineHeight: 1};
                const yearH = r.text(ctx, s.year, 0, 0, {...year, dry: true});
                let top = 130;
                r.appear(ctx, lt, 0, () => {
                    top = r.text(ctx, s.kicker, W / 2, top, {size: 72, color: th.muted, align: "center"}) + 12;
                });
                const pop = easeOutBack(clamp01((lt - 0.15) / 0.8));
                ctx.save();
                ctx.translate(W / 2, top + yearH / 2);
                ctx.scale(pop, pop);
                r.text(ctx, s.year, 0, -yearH / 2, year);
                ctx.restore();
                r.appear(ctx, lt, 0.4, () => r.text(ctx, s.title, W / 2, top + yearH + 8, {size: 120, color: th.text, align: "center"}));
                const grow = easeOutBack(clamp01((lt - 0.6) / 0.9));
                ctx.save();
                ctx.translate(W / 2, 1170);
                ctx.scale(grow, grow);
                ctx.save();
                medal(r, ctx, lt, 360);
                ctx.restore();
                if (s.photo) {
                    r.drawImage(ctx, s.photo, -270, -270, 540, 540);
                } else if (s.avatar) {
                    r.drawImage(ctx, s.avatar, -250, -250, 500, 500, {circle: true});
                }
                ctx.restore();
                r.appear(ctx, lt, 1.1, () => plate(r, ctx, s.clubName, 1620, {size: 72, color: th.text, maxLines: 2, align: "center"}));
            },

            teaser(r, ctx, s, lt) {
                const th = r.theme;
                r.appear(ctx, lt, 0.2, () => plate(r, ctx, s.before, 540, {size: 64, color: th.muted}));
                const pop = easeOutBack(clamp01((lt - 0.8) / 0.7));
                const opts = {size: 140, color: th.title, align: "center", maxLines: 3, minSize: 80, maxWidth: r.width - 90};
                const h = r.text(ctx, s.title, 0, 0, {...opts, dry: true});
                ctx.save();
                ctx.translate(W / 2, 930);
                ctx.scale(pop, pop);
                surface(r, ctx, -r.width / 2, -h / 2 - 60, r.width, h + 110);
                r.text(ctx, s.title, 0, -h / 2, opts);
                ctx.restore();
                r.appear(ctx, lt, 1.6, () => plate(r, ctx, s.after, 930 + h / 2 + 130, {size: 90, color: th.muted}));
                for (let i = 0; i < 3; i++) {
                    r.appear(ctx, lt, 2 + i * 0.3, () => {
                        ctx.fillStyle = [th.blobA, th.highlight, th.blobB][i];
                        const size = 34 * (1 + 0.35 * Math.max(0, Math.sin(lt * 9 - i * 0.9)));
                        roundRect(ctx, W / 2 + (i - 1) * 120 - size, 1540 - size, size * 2, size * 2, Math.min(round, size));
                        ctx.fill();
                    });
                }
            },

            member(r, ctx, s, lt) {
                const th = r.theme;
                confetti(ctx, [th.title, th.text, th.highlight, th.blobA, th.blobB], lt);
                const top = r.title(ctx, s.title, lt, 100, {size: 76, maxLines: 2});
                const grow = easeOutBack(clamp01((lt - 0.1) / 0.8));
                ctx.save();
                ctx.translate(W / 2, top + 300);
                ctx.scale(grow, grow);
                ctx.save();
                medal(r, ctx, lt, 250);
                ctx.restore();
                r.drawImage(ctx, s.photo || s.avatar, -190, -190, 380, 380, {circle: true});
                ctx.restore();

                let y = top + 590;
                const name = {size: 116, color: th.highlight, align: "center", minSize: 44, maxWidth: r.width - 80};
                const message = {size: 42, color: th.text, align: "center", maxLines: 4, minSize: 30, lineHeight: 1.15, maxWidth: r.width - 80};
                const nameH = r.text(ctx, s.name, 0, 0, {...name, dry: true});
                const messageH = s.message ? r.text(ctx, s.message, 0, 0, {...message, dry: true}) + 16 : 0;
                r.appear(ctx, lt, 0.5, () => {
                    surface(r, ctx, r.pad, y, r.width, nameH + messageH + 60);
                    r.text(ctx, s.name, W / 2, y + 32, name);
                    if (s.message) {
                        r.text(ctx, s.message, W / 2, y + 44 + nameH, message);
                    }
                });
                y += nameH + messageH + 60;
                r.tiles(ctx, s.stats, y + 24, lt, {delay: 1, bottom: H - 80});
            },
        },
    };
}

// Waves: calm water in many shades. The next slide rises like the tide.
export const waves = abstract({
    round: 44,

    scenery(r, ctx, index, lt) {
        const th = r.theme;
        const sky = ctx.createLinearGradient(0, 0, 0, H);
        sky.addColorStop(0, th.background);
        sky.addColorStop(1, mix(th.background, th.blobA, 0.35));
        ctx.fillStyle = sky;
        ctx.fillRect(0, 0, W, H);
        const layers = 6;
        for (let k = 0; k < layers; k++) {
            const p = k / (layers - 1);
            const way = k % 2 ? 1 : -1;
            ctx.fillStyle = mix(th.background, mix(th.blobA, th.blobB, p), 0.22 + 0.68 * p);
            ctx.beginPath();
            ctx.lineTo(-20, H);
            wave(ctx, 900 + 80 * Math.sin(index * 1.9) + k * 165, 62 - k * 5, lt * (0.5 + k * 0.1) * way + index * 1.3 + k * 2);
            ctx.lineTo(W + 20, H);
            ctx.fill();
        }
        // A small wave hangs from the top.
        ctx.fillStyle = mix(th.background, th.blobB, 0.45);
        ctx.beginPath();
        ctx.lineTo(-20, -10);
        wave(ctx, 24, 18, lt * 0.8 + index);
        ctx.lineTo(W + 20, -10);
        ctx.fill();
    },

    medal(r, ctx, lt, radius) {
        const th = r.theme;
        [[1.12, alpha(th.blobB, 0.45)], [1, th.blobA], [0.86, th.highlight]].forEach(([scale, color], i) => {
            ctx.fillStyle = color;
            blob(ctx, radius * scale, radius * 0.045, lt * (1.4 + i * 0.3) + i * 2, 5 + i);
            ctx.fill();
        });
    },

    transitionTime: 0.9,
    transitionLead: 0.35,
    transition(r, ctx, index, lt, t) {
        ctx.drawImage(r.lastFrame(index - 1), 0, 0);
        const p = easeInOut(t);
        const th = r.theme;
        [[0, th.blobB], [0.06, th.blobA]].forEach(([late, color]) => {
            ctx.fillStyle = color;
            ctx.beginPath();
            ctx.lineTo(-20, H + 10);
            wave(ctx, lerp(H + 120, -420, p) + late * 1600, 60, t * 7 + late * 30);
            ctx.lineTo(W + 20, H + 10);
            ctx.fill();
        });
        ctx.beginPath();
        ctx.lineTo(-20, H + 10);
        wave(ctx, lerp(H + 320, -120, p), 60, t * 7 + 4);
        ctx.lineTo(W + 20, H + 10);
        ctx.clip();
        r.drawSlide(ctx, index, lt);
    },
});

// The forms of the shapes design, all inside of a circle with the radius s.
const FORMS = [
    (ctx, s) => ctx.arc(0, 0, s, 0, Math.PI * 2),
    (ctx, s) => ctx.rect(-s * 0.8, -s * 0.8, s * 1.6, s * 1.6),
    (ctx, s) => ctx.arc(0, -s * 0.4, s, 0, Math.PI),
    (ctx, s) => [0, 1, 2].forEach((i) => ctx.lineTo(Math.cos(i * Math.PI * 2 / 3) * s, Math.sin(i * Math.PI * 2 / 3) * s)),
    (ctx, s) => {
        ctx.moveTo(-s * 0.7, -s * 0.7);
        ctx.arc(-s * 0.7, -s * 0.7, s * 1.5, 0, Math.PI / 2);
    },
    (ctx, s) => {
        ctx.arc(0, 0, s, 0, Math.PI * 2);
        ctx.arc(0, 0, s * 0.5, 0, Math.PI * 2, true);
    },
];
// They stay at the edges, so titles keep their space.
const SPOTS = [
    [30, 30, 100], [1050, 50, 130], [-10, 470, 110], [1085, 640, 130], [-20, 900, 120], [1090, 1090, 110], [0, 1330, 130],
    [1070, 1500, 140], [70, 1770, 150], [330, 1880, 110], [590, 1900, 120], [830, 1850, 130], [1040, 1840, 110],
];

// Shapes: flat circles, squares and triangles like on an old poster. Growing circles open the next slide.
export const shapes = abstract({
    round: 0,
    solid: 0.96,

    scenery(r, ctx, index, lt) {
        const th = r.theme;
        const colors = [th.blobA, th.blobB, th.highlight, th.title];
        // One huge shape that is almost invisible.
        ctx.save();
        ctx.translate(W / 2, H / 2);
        ctx.rotate(lt * 0.05 + index);
        ctx.fillStyle = alpha(colors[index % 2], 0.12);
        ctx.beginPath();
        FORMS[(index * 2 + 1) % FORMS.length](ctx, 560);
        ctx.fill();
        ctx.restore();
        SPOTS.forEach(([x, y, size], i) => {
            const pick = Math.floor(rand(i, index, 1) * FORMS.length);
            const pop = easeOutBack(clamp01((lt + 0.5 - i * 0.03) / 0.6));
            ctx.save();
            ctx.translate(x, y + Math.sin(lt * 1.1 + i * 2) * 10);
            ctx.rotate(Math.floor(rand(i, index, 2) * 4) * (Math.PI / 2) + Math.sin(lt * 0.7 + i) * 0.16);
            ctx.scale(pop, pop);
            ctx.fillStyle = colors[(i + index) % colors.length];
            ctx.beginPath();
            FORMS[pick](ctx, size);
            ctx.fill();
            ctx.restore();
        });
    },

    medal(r, ctx, lt, radius) {
        const th = r.theme;
        ctx.rotate(lt * 0.18);
        ctx.fillStyle = th.blobB;
        ctx.fillRect(-radius * 0.84, -radius * 0.84, radius * 1.68, radius * 1.68);
        ctx.rotate(Math.PI / 4 - lt * 0.36);
        ctx.fillStyle = th.blobA;
        ctx.fillRect(-radius * 0.84, -radius * 0.84, radius * 1.68, radius * 1.68);
        circle(ctx, 0, 0, radius * 0.84);
        ctx.fillStyle = th.highlight;
        ctx.fill();
    },

    transitionTime: 0.9,
    transitionLead: 0.45,
    transition(r, ctx, index, lt, t) {
        const th = r.theme;
        ctx.drawImage(r.lastFrame(index - 1), 0, 0);
        const x = index % 2 ? 0 : W;
        const y = index % 3 ? H : 0;
        const reach = Math.hypot(W, H) + 10;
        [th.blobA, th.highlight, th.blobB].forEach((color, i) => {
            circle(ctx, x, y, reach * easeInOut(clamp01((t - i * 0.1) / 0.6)));
            ctx.fillStyle = color;
            ctx.fill();
        });
        circle(ctx, x, y, reach * easeInOut(clamp01((t - 0.36) / 0.64)));
        ctx.clip();
        r.drawSlide(ctx, index, lt);
    },
});

// The lava is calculated small and scaled up, which also makes its edges soft.
const LAVA = {w: 90, h: 160, canvas: null, pixels: null, mask: null, buffer: null};

const rgb = (hex) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));

// lava fills the small picture with melting drops. more makes them grow until they cover everything.
function lava(colors, time, seed, more = 0) {
    if (!LAVA.canvas) {
        LAVA.canvas = makeCanvas(LAVA.w, LAVA.h);
        LAVA.pixels = LAVA.canvas.getContext("2d").createImageData(LAVA.w, LAVA.h);
    }
    const drops = [];
    for (let i = 0; i < 9; i++) {
        drops.push({
            x: LAVA.w * (0.5 + 0.48 * Math.sin(i * 2.4 + seed + time * 0.11)),
            y: LAVA.h * (0.5 + 0.56 * Math.sin(i * 1.7 + seed * 2 + time * (0.22 + rand(i, 3) * 0.2))),
            s: (9 + rand(i, 4) * 11) ** 2,
            c: rgb(colors[i % colors.length]),
        });
    }
    const {data} = LAVA.pixels;
    for (let y = 0, at = 0; y < LAVA.h; y++) {
        for (let x = 0; x < LAVA.w; x++, at += 4) {
            let sum = 0;
            let all = 0;
            let [red, green, blue] = [0, 0, 0];
            for (const d of drops) {
                const f = d.s / ((x - d.x) ** 2 + (y - d.y) ** 2 + 1);
                // Squared, so every drop keeps its own color until it melts into another.
                const f2 = f * f;
                sum += f;
                all += f2;
                red += d.c[0] * f2;
                green += d.c[1] * f2;
                blue += d.c[2] * f2;
            }
            data[at] = red / all;
            data[at + 1] = green / all;
            data[at + 2] = blue / all;
            data[at + 3] = 255 * clamp01((sum + more - 1) / 0.16);
        }
    }
    LAVA.canvas.getContext("2d").putImageData(LAVA.pixels, 0, 0);
    return LAVA.canvas;
}

// Lava lamp: warm drops rise, sink and melt together. They also melt one slide into the next.
export const lavalamp = abstract({
    round: 56,
    solid: 0.86,

    scenery(r, ctx, index, lt) {
        const th = r.theme;
        const g = ctx.createLinearGradient(0, 0, 0, H);
        g.addColorStop(0, th.background);
        g.addColorStop(1, mix(th.background, th.blobA, 0.22));
        ctx.fillStyle = g;
        ctx.fillRect(0, 0, W, H);
        // Darker at the top, where the title is.
        const colors = [th.blobA, th.blobB, mix(th.blobA, th.blobB, 0.5)];
        ctx.imageSmoothingQuality = "high";
        ctx.drawImage(lava(colors, lt + index * 5, index * 1.7), 0, 0, W, H);
        const shade = ctx.createLinearGradient(0, 0, 0, 760);
        shade.addColorStop(0, alpha(th.background, 0.8));
        shade.addColorStop(0.6, alpha(th.background, 0.62));
        shade.addColorStop(1, alpha(th.background, 0));
        ctx.fillStyle = shade;
        ctx.fillRect(0, 0, W, 760);
    },

    medal(r, ctx, lt, radius) {
        const th = r.theme;
        ctx.fillStyle = th.blobB;
        blob(ctx, radius, radius * 0.1, lt * 1.1, 4);
        ctx.fill();
        ctx.fillStyle = th.highlight;
        blob(ctx, radius * 0.84, radius * 0.05, -lt * 1.3, 5);
        ctx.fill();
    },

    transitionTime: 0.9,
    transitionLead: 0.4,
    transition(r, ctx, index, lt, t) {
        ctx.drawImage(r.lastFrame(index - 1), 0, 0);
        LAVA.buffer ||= makeCanvas();
        const c = LAVA.buffer.getContext("2d");
        r.drawSlide(c, index, lt);
        // Only the part inside of the growing drops is kept.
        const mask = lava(["#ffffff"], t * 4, index * 2.3, lerp(-1.6, 1.1, easeInOut(t)));
        c.save();
        c.globalCompositeOperation = "destination-in";
        c.drawImage(mask, 0, 0, W, H);
        c.restore();
        ctx.drawImage(LAVA.buffer, 0, 0);
    },
});

const HORIZON = 1290;

// Neon grid: a glowing floor that never ends, with a striped sun behind it.
export const neongrid = abstract({
    round: 10,
    solid: 0.84,

    scenery(r, ctx, index, lt) {
        const th = r.theme;
        const sky = ctx.createLinearGradient(0, 0, 0, HORIZON);
        sky.addColorStop(0, th.background);
        sky.addColorStop(0.55, mix(th.background, th.blobA, 0.12));
        sky.addColorStop(1, mix(th.background, th.blobA, 0.6));
        ctx.fillStyle = sky;
        ctx.fillRect(0, 0, W, HORIZON);
        for (let i = 0; i < 70; i++) {
            ctx.fillStyle = alpha(th.muted, 0.25 + 0.5 * Math.abs(Math.sin(lt * 1.5 + i * 2)));
            const size = 2 + rand(i, 2) * 4;
            ctx.fillRect(rand(i, 1) * W, rand(i, 3) * 1000, size, size);
        }

        // The sun has more and wider gaps towards the bottom.
        const sun = {y: HORIZON - 120, r: 400};
        ctx.save();
        ctx.globalAlpha *= r.slides[index].kind === "intro" ? 1 : 0.75;
        ctx.beginPath();
        let y = sun.y - sun.r;
        for (let i = 0; i < 9; i++) {
            const gap = 5 + i * 4;
            const next = i === 0 ? sun.y - 90 : y + 46;
            ctx.rect(0, y, W, next - y);
            y = next + gap;
        }
        ctx.clip();
        const fire = ctx.createLinearGradient(0, sun.y - sun.r, 0, HORIZON);
        fire.addColorStop(0, th.highlight);
        fire.addColorStop(1, th.blobA);
        ctx.fillStyle = fire;
        circle(ctx, W / 2, sun.y, sun.r);
        ctx.fill();
        ctx.restore();

        ctx.fillStyle = mix(th.background, "#000000", 0.25);
        ctx.fillRect(0, HORIZON, W, H - HORIZON);
        ctx.save();
        ctx.beginPath();
        ctx.rect(0, HORIZON, W, H - HORIZON);
        ctx.clip();
        ctx.strokeStyle = th.blobB;
        ctx.lineWidth = 4;
        ctx.beginPath();
        for (let i = -14; i <= 14; i++) {
            ctx.moveTo(W / 2 + i * 34, HORIZON);
            ctx.lineTo(W / 2 + i * 230, H);
        }
        for (let i = 0; i < 12; i++) {
            const ly = HORIZON + (H - HORIZON) * ((i + cycle(lt * 1.2)) / 12) ** 2.2;
            ctx.moveTo(0, ly);
            ctx.lineTo(W, ly);
        }
        // Drawn twice for the glow, which is faster than a shadow.
        ctx.stroke();
        ctx.globalAlpha *= 0.22;
        ctx.lineWidth = 16;
        ctx.stroke();
        ctx.restore();
        ctx.fillStyle = mix(th.blobB, "#ffffff", 0.4);
        ctx.fillRect(0, HORIZON - 3, W, 6);
    },

    medal(r, ctx, lt, radius) {
        const th = r.theme;
        ctx.fillStyle = th.background;
        circle(ctx, 0, 0, radius * 0.9);
        ctx.fill();
        [[0.9, th.blobB, 1], [1.02, th.blobA, -1]].forEach(([scale, color, way]) => {
            ctx.save();
            ctx.rotate(lt * 0.5 * way);
            ctx.setLineDash(way > 0 ? [] : [radius * 0.5, radius * 0.16]);
            ctx.strokeStyle = color;
            ctx.shadowColor = color;
            ctx.shadowBlur = 40;
            ctx.lineWidth = 12;
            circle(ctx, 0, 0, radius * scale);
            ctx.stroke();
            ctx.restore();
        });
    },

    // Bars of light race over the screen.
    transitionTime: 0.8,
    transitionLead: 0.35,
    transition(r, ctx, index, lt, t) {
        const th = r.theme;
        ctx.drawImage(r.lastFrame(index - 1), 0, 0);
        const edge = lerp(-420, W + 420, easeInOut(t));
        const slant = 260;
        ctx.save();
        ctx.beginPath();
        [[-10, -10], [edge + slant, -10], [edge - slant, H + 10], [-10, H + 10]].forEach(([x, y]) => ctx.lineTo(x, y));
        ctx.clip();
        r.drawSlide(ctx, index, lt);
        ctx.restore();
        [[0, 34, th.highlight], [-70, 16, th.blobA], [66, 22, th.blobB], [130, 8, th.blobB]].forEach(([dx, width, color]) => {
            for (const [w, a] of [[width * 3, 0.25], [width, 1]]) {
                ctx.strokeStyle = alpha(color, a);
                ctx.lineWidth = w;
                ctx.beginPath();
                ctx.moveTo(edge + dx + slant, -10);
                ctx.lineTo(edge + dx - slant, H + 10);
                ctx.stroke();
            }
        });
    },
});

// Pulse lines: a landscape of fine lines that moves like music. Slides change in strips from both sides.
export const pulse = abstract({
    round: 20,
    solid: 0.9,

    scenery(r, ctx, index, lt) {
        const th = r.theme;
        const first = r.slides[index].kind === "intro" ? 860 : 420;
        const count = 34;
        const step = (H + 90 - first) / count;
        ctx.lineWidth = 4;
        ctx.lineJoin = "round";
        for (let i = 0; i < count; i++) {
            const y = first + i * step;
            ctx.beginPath();
            for (let x = -10; x <= W + 10; x += 15) {
                // High in the middle, flat at the edges.
                const middle = Math.exp(-(((x - W / 2 - 120 * Math.sin(index * 2 + lt * 0.3)) / 270) ** 2));
                const bumps = Math.sin(x / 34 + i * 1.9 + lt * 1.6) + Math.sin(x / 19 - i * 2.7 - lt * 2.1) * 0.6 + Math.sin(x / 61 + i + lt) * 0.9;
                ctx.lineTo(x, y - (Math.abs(bumps) * 44 * middle + bumps * 2));
            }
            ctx.strokeStyle = mix(th.background, mix(th.blobA, th.blobB, i / count), 0.85);
            ctx.save();
            // Every line hides the ones behind it.
            ctx.lineTo(W + 20, H + 100);
            ctx.lineTo(-20, H + 100);
            ctx.fillStyle = mix(th.background, th.blobA, (i / count) * 0.12);
            ctx.fill();
            ctx.restore();
            ctx.stroke();
        }
    },

    medal(r, ctx, lt, radius) {
        const th = r.theme;
        circle(ctx, 0, 0, radius * 1.06);
        ctx.fillStyle = th.background;
        ctx.fill();
        // A round equalizer.
        ctx.lineWidth = radius * 0.035;
        ctx.lineCap = "round";
        for (let i = 0; i < 60; i++) {
            const a = (i / 60) * Math.PI * 2;
            const level = 0.07 + 0.2 * Math.abs(Math.sin(i * 1.3 + lt * 3) * Math.sin(i * 0.4 - lt * 1.7));
            ctx.strokeStyle = mix(th.blobA, th.blobB, Math.abs(1 - i / 30));
            ctx.beginPath();
            ctx.moveTo(Math.cos(a) * radius * 0.78, Math.sin(a) * radius * 0.78);
            ctx.lineTo(Math.cos(a) * radius * (0.78 + level), Math.sin(a) * radius * (0.78 + level));
            ctx.stroke();
        }
    },

    transitionTime: 0.8,
    transitionLead: 0.4,
    transition(r, ctx, index, lt, t) {
        ctx.drawImage(r.lastFrame(index - 1), 0, 0);
        r.drawSlide(r.bufB.getContext("2d"), index, lt);
        const strips = 16;
        const h = H / strips;
        for (let i = 0; i < strips; i++) {
            const p = easeOut(clamp01((t - (i / strips) * 0.4) / 0.6));
            if (p > 0) {
                ctx.drawImage(r.bufB, 0, i * h, W, h, (1 - p) * W * (i % 2 ? 1 : -1), i * h, W, h);
            }
        }
    },
});
