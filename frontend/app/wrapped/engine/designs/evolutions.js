// Evolutions: every slide evolves into the next element, with its own colors, scenery and a burst of light.

import {t} from "../i18n.js";
import {alpha, mix} from "../themes.js";
import {circle, clamp01, confetti, cycle, easeInOut, easeOut, easeOutBack, flame, H, heart, rand, roundRect, star, titleCase, W} from "../draw.js";
import {ELEMENTS} from "./palettes.js";

const ORDER = ["fire", "water", "electric", "psychic", "dark", "grass", "ice", "fairy"];
// TURNS are the elements the slides go through, starting with normal.
const TURNS = ["normal", ...ORDER];

function leaf(ctx, x, y, size, rotate) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(rotate);
    ctx.beginPath();
    ctx.moveTo(0, -size);
    ctx.bezierCurveTo(size * 0.75, -size * 0.4, size * 0.6, size * 0.6, 0, size);
    ctx.bezierCurveTo(-size * 0.6, size * 0.6, -size * 0.75, -size * 0.4, 0, -size);
    ctx.closePath();
    ctx.restore();
}

function bolt(ctx, x, y, size) {
    ctx.beginPath();
    [[0.25, -1], [-0.5, 0.12], [-0.05, 0.12], [-0.25, 1], [0.5, -0.2], [0.05, -0.2]].forEach(([px, py]) => ctx.lineTo(x + px * size, y + py * size));
    ctx.closePath();
}

function snowflake(ctx, x, y, size, rotate) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(rotate);
    ctx.beginPath();
    for (let i = 0; i < 6; i++) {
        ctx.rotate(Math.PI / 3);
        ctx.moveTo(0, 0);
        ctx.lineTo(0, -size);
        ctx.moveTo(-size * 0.25, -size * 0.85);
        ctx.lineTo(0, -size * 0.55);
        ctx.lineTo(size * 0.25, -size * 0.85);
    }
    ctx.restore();
}

// moon draws a crescent.
function moon(ctx, x, y, size) {
    ctx.beginPath();
    ctx.arc(x, y, size, Math.PI * 0.35, Math.PI * 1.65);
    ctx.arc(x + size * 0.45, y, size * 0.82, Math.PI * 1.58, Math.PI * 0.42, true);
    ctx.closePath();
}

function drop(ctx, x, y, size) {
    ctx.beginPath();
    ctx.moveTo(x, y - size);
    ctx.bezierCurveTo(x + size * 0.3, y - size * 0.4, x + size * 0.75, y, x + size * 0.75, y + size * 0.3);
    ctx.arc(x, y + size * 0.3, size * 0.75, 0, Math.PI);
    ctx.bezierCurveTo(x - size * 0.75, y, x - size * 0.3, y - size * 0.4, x, y - size);
    ctx.closePath();
}

// symbol fills the sign of an element.
function symbol(ctx, element, x, y, size, color) {
    ctx.fillStyle = color;
    ctx.strokeStyle = color;
    switch (element) {
        case "fire":
            flame(ctx, x, y, size * 2);
            break;
        case "water":
            drop(ctx, x, y, size * 0.9);
            break;
        case "electric":
            bolt(ctx, x, y, size);
            break;
        case "psychic":
            star(ctx, x, y, size, size * 0.36, 4);
            break;
        case "dark":
            moon(ctx, x, y, size * 0.85);
            break;
        case "grass":
            leaf(ctx, x, y, size, 0.6);
            break;
        case "ice":
            snowflake(ctx, x, y, size, 0);
            ctx.lineWidth = size * 0.16;
            ctx.lineCap = "round";
            ctx.stroke();
            return;
        case "fairy":
            heart(ctx, x, y, size * 0.8);
            break;
        default:
            star(ctx, x, y, size, size * 0.5, 5);
    }
    ctx.fill();
}

// gem draws a cut stone in the colors of an element with its sign inside.
function gem(ctx, element, x, y, size) {
    const e = ELEMENTS[element] || ELEMENTS.normal;
    const points = Array.from({length: 8}, (_, i) => {
        const a = (i / 8) * Math.PI * 2 + Math.PI / 8;
        return [x + Math.cos(a) * size, y + Math.sin(a) * size];
    });
    for (let i = 0; i < 8; i++) {
        const [ax, ay] = points[i];
        const [bx, by] = points[(i + 1) % 8];
        ctx.beginPath();
        ctx.moveTo(x, y);
        ctx.lineTo(ax, ay);
        ctx.lineTo(bx, by);
        ctx.closePath();
        const light = 0.5 - 0.5 * Math.cos(((i + 3.5) / 8) * Math.PI * 2);
        ctx.fillStyle = mix(mix(e.background, "#000000", 0.28), mix(e.background, "#ffffff", 0.45), light);
        ctx.fill();
    }
    circle(ctx, x, y, size * 0.68);
    ctx.fillStyle = e.background;
    ctx.fill();
    ctx.beginPath();
    points.forEach(([px, py]) => ctx.lineTo(px, py));
    ctx.closePath();
    ctx.strokeStyle = "rgba(255, 255, 255, 0.75)";
    ctx.lineWidth = Math.max(size * 0.06, 2);
    ctx.stroke();
    symbol(ctx, element, x, y, size * 0.42, element === "dark" ? e.highlight : "#ffffff");
}

// Scenery for each element. lt is the time inside the slide.
const SCENES = {
    normal(ctx, e, lt) {
        for (let i = 0; i < 26; i++) {
            const size = 30 + rand(i, 1) * 90;
            circle(ctx, rand(i, 2) * W + Math.sin(lt + i) * 30, rand(i, 3) * H + Math.cos(lt * 0.8 + i) * 30, size);
            ctx.fillStyle = alpha(e.blobB, 0.16);
            ctx.fill();
        }
    },

    fire(ctx, e, lt) {
        for (let layer = 0; layer < 3; layer++) {
            for (let i = 0; i < 8; i++) {
                const size = 420 - layer * 90 + Math.sin(lt * 5 + i * 2 + layer) * 46;
                flame(ctx, i * 160 + layer * 60 - 60, H - size * 0.28 + layer * 30, size);
                ctx.fillStyle = [alpha(e.blobA, 0.75), alpha(e.blobB, 0.8), alpha("#fff3c4", 0.75)][layer];
                ctx.fill();
            }
        }
        for (let i = 0; i < 44; i++) {
            const rise = cycle(rand(i, 4) + lt * (0.1 + rand(i, 5) * 0.16));
            circle(ctx, rand(i, 6) * W + Math.sin(lt * 2 + i) * 40, H * (1 - rise), (4 + rand(i, 7) * 9) * (1 - rise * 0.6));
            ctx.fillStyle = alpha(e.blobB, 0.9 * (1 - rise));
            ctx.fill();
        }
    },

    water(ctx, e, lt) {
        for (let layer = 0; layer < 4; layer++) {
            ctx.beginPath();
            ctx.moveTo(0, H);
            for (let x = 0; x <= W; x += 20) {
                ctx.lineTo(x, H - 430 + layer * 100 + Math.sin(x / (150 + layer * 30) + lt * (1.4 - layer * 0.2) + layer * 2) * 34);
            }
            ctx.lineTo(W, H);
            ctx.closePath();
            ctx.fillStyle = alpha(layer % 2 ? e.blobA : e.blobB, 0.4);
            ctx.fill();
        }
        for (let i = 0; i < 34; i++) {
            const rise = cycle(rand(i, 4) + lt * (0.06 + rand(i, 5) * 0.1));
            const size = 10 + rand(i, 7) * 34;
            const x = rand(i, 6) * W + Math.sin(lt * 1.6 + i) * 24;
            circle(ctx, x, H * (1 - rise), size);
            ctx.strokeStyle = "rgba(255, 255, 255, 0.6)";
            ctx.lineWidth = 4;
            ctx.stroke();
            circle(ctx, x - size * 0.35, H * (1 - rise) - size * 0.35, size * 0.18);
            ctx.fillStyle = "rgba(255, 255, 255, 0.8)";
            ctx.fill();
        }
    },

    electric(ctx, e, lt) {
        ctx.save();
        ctx.translate(W / 2, H / 2);
        ctx.rotate(lt * 0.06);
        for (let i = 0; i < 20; i++) {
            ctx.rotate(Math.PI / 10);
            ctx.beginPath();
            ctx.moveTo(0, 0);
            ctx.lineTo(-120, -1500);
            ctx.lineTo(120, -1500);
            ctx.closePath();
            ctx.fillStyle = alpha(i % 2 ? e.blobB : e.blobA, 0.32);
            ctx.fill();
        }
        ctx.restore();
        for (let i = 0; i < 16; i++) {
            const flash = Math.max(0, Math.sin(lt * 4 + i * 1.7));
            bolt(ctx, rand(i, 1) * W, rand(i, 2) * H, 60 + rand(i, 3) * 120);
            ctx.fillStyle = alpha(flash > 0.6 ? "#ffffff" : e.blobA, 0.35 + 0.55 * flash);
            ctx.fill();
        }
    },

    psychic(ctx, e, lt) {
        for (let i = 9; i > 0; i--) {
            ctx.save();
            ctx.translate(W / 2, H * 0.45);
            ctx.rotate(lt * 0.12 * (i % 2 ? 1 : -1) + i * 0.2);
            const size = ((i + cycle(lt * 0.35)) / 9) * 1500;
            ctx.strokeStyle = alpha(i % 2 ? e.blobB : "#ffffff", 0.3);
            ctx.lineWidth = 16;
            ctx.strokeRect(-size / 2, -size / 2, size, size);
            ctx.restore();
        }
        for (let i = 0; i < 34; i++) {
            const size = (18 + rand(i, 3) * 34) * (0.5 + 0.5 * Math.abs(Math.sin(lt * 2 + i)));
            star(ctx, rand(i, 1) * W, rand(i, 2) * H, size, size * 0.28, 4);
            ctx.fillStyle = "rgba(255, 255, 255, 0.75)";
            ctx.fill();
        }
    },

    dark(ctx, e, lt) {
        for (let i = 0; i < 90; i++) {
            circle(ctx, rand(i, 1) * W, rand(i, 2) * H, 1.5 + rand(i, 3) * 3.5);
            ctx.fillStyle = `rgba(255, 255, 255, ${0.25 + 0.5 * Math.abs(Math.sin(lt * 1.5 + i))})`;
            ctx.fill();
        }
        const glow = 0.65 + 0.35 * Math.sin(lt * 2);
        ctx.shadowColor = e.blobB;
        ctx.shadowBlur = 60;
        moon(ctx, W - 190, 260, 150);
        ctx.fillStyle = e.blobB;
        ctx.fill();
        // Glowing rings, brighter and dimmer like breathing.
        for (const [x, y, size] of [[90, 1700, 150], [960, 1480, 110], [300, 1860, 90], [60, 620, 80]]) {
            ctx.beginPath();
            ctx.ellipse(x, y, size, size * 0.8, 0.2, 0, Math.PI * 2);
            ctx.strokeStyle = alpha(e.blobB, 0.35 + 0.55 * glow);
            ctx.lineWidth = size * 0.2;
            ctx.stroke();
        }
        ctx.shadowColor = "transparent";
    },

    grass(ctx, e, lt) {
        for (let i = 0; i < 12; i++) {
            const left = i % 2 === 0;
            leaf(ctx, left ? -10 : W + 10, 260 + i * 150, 230, (left ? 1 : -1) * (1.1 + 0.08 * Math.sin(lt * 1.4 + i)));
            ctx.fillStyle = alpha(i % 4 < 2 ? e.blobA : mix(e.blobA, e.blobB, 0.4), 0.8);
            ctx.fill();
        }
        for (let i = 0; i < 26; i++) {
            const fall = cycle(rand(i, 4) + lt * (0.05 + rand(i, 5) * 0.07));
            leaf(ctx, rand(i, 6) * W + Math.sin(lt * 1.5 + i) * 80, fall * (H + 100) - 50, 18 + rand(i, 7) * 24, lt * (1 + rand(i, 8)) + i);
            ctx.fillStyle = alpha(i % 3 ? e.blobB : "#ffffff", 0.75);
            ctx.fill();
        }
    },

    ice(ctx, e, lt) {
        for (let i = 0; i < 15; i++) {
            const x = i * 80 - 20;
            const h = 180 + rand(i, 1) * 330;
            const w = 60 + rand(i, 2) * 60;
            const lean = (rand(i, 3) - 0.5) * 120;
            ctx.beginPath();
            ctx.moveTo(x - w, H);
            ctx.lineTo(x + lean, H - h);
            ctx.lineTo(x + w, H);
            ctx.closePath();
            ctx.fillStyle = alpha(i % 2 ? e.blobA : e.blobB, 0.6);
            ctx.fill();
            ctx.beginPath();
            ctx.moveTo(x, H);
            ctx.lineTo(x + lean, H - h);
            ctx.lineTo(x + w, H);
            ctx.closePath();
            ctx.fillStyle = "rgba(255, 255, 255, 0.3)";
            ctx.fill();
        }
        ctx.lineCap = "round";
        for (let i = 0; i < 34; i++) {
            const fall = cycle(rand(i, 4) + lt * (0.04 + rand(i, 5) * 0.06));
            const size = 12 + rand(i, 7) * 34;
            snowflake(ctx, rand(i, 6) * W + Math.sin(lt + i) * 50, fall * (H + 100) - 50, size, lt * 0.5 + i);
            ctx.strokeStyle = "rgba(255, 255, 255, 0.85)";
            ctx.lineWidth = Math.max(2, size * 0.1);
            ctx.stroke();
        }
    },

    fairy(ctx, e, lt) {
        // Ribbons that wave across the slide.
        [[380, e.blobA], [900, "#ffffff"], [1480, e.blobA], [1720, e.blobB]].forEach(([y, color], k) => {
            for (const [width, tone] of [[92, color], [26, mix(color, "#ff7fa8", 0.35)]]) {
                ctx.beginPath();
                for (let x = -60; x <= W + 60; x += 24) {
                    ctx.lineTo(x, y + Math.sin(x / 210 + lt * 1.3 + k * 1.8) * 110 + x * (k % 2 ? 0.16 : -0.16));
                }
                ctx.strokeStyle = alpha(tone, 0.55);
                ctx.lineWidth = width;
                ctx.lineCap = "round";
                ctx.lineJoin = "round";
                ctx.stroke();
            }
        });
        for (let i = 0; i < 24; i++) {
            const rise = cycle(rand(i, 4) + lt * (0.05 + rand(i, 5) * 0.07));
            heart(ctx, rand(i, 6) * W + Math.sin(lt * 1.4 + i) * 40, H * (1 - rise), 14 + rand(i, 7) * 22);
            ctx.fillStyle = alpha(i % 2 ? "#ffffff" : "#ff6f9f", 0.7);
            ctx.fill();
        }
    },
};

export function card(r, ctx, x, y, w, h, radius = 44) {
    const th = r.theme;
    ctx.shadowColor = alpha(mix(th.background, "#000000", 0.6), 0.35);
    ctx.shadowBlur = 24;
    ctx.shadowOffsetY = 8;
    ctx.fillStyle = alpha(th.panel, 0.95);
    roundRect(ctx, x, y, w, h, radius);
    ctx.fill();
    ctx.shadowColor = "transparent";
}

// orbit draws all eight stones circling around x, y.
function orbit(ctx, x, y, radius, size, lt, delay = 0) {
    ORDER.forEach((element, i) => {
        const p = easeOutBack(clamp01((lt - delay - i * 0.08) / 0.6));
        if (p > 0) {
            const a = (i / 8) * Math.PI * 2 + lt * 0.35 - Math.PI / 2;
            gem(ctx, element, x + Math.cos(a) * radius * p, y + Math.sin(a) * radius * p, size * p);
        }
    });
}

export function portrait(r, ctx, ref, x, y, radius) {
    r.drawImage(ctx, ref, x - radius, y - radius, radius * 2, radius * 2, {circle: true, frame: false});
    r.outline(ctx, x, y, radius, ref);
    ctx.strokeStyle = "#ffffff";
    ctx.lineWidth = 14;
    ctx.stroke();
}

// elementTheme returns the colors of a slide. A slide can have an element of its own. Otherwise the intro has the
// chosen element, normal at first, after that all take turns, normal first. When the intro is normal, the turns start
// with the next one, so it doesn't come twice in a row. Only slides for which takesTurn is true take one, the others
// have the element of the next turn, so none is left out. A single element keeps its (editable) colors.
export function elementTheme(theme, index, slides = [], takesTurn = () => true) {
    const own = slides[index]?.element;
    if (ELEMENTS[own]) {
        const {label, ...colors} = ELEMENTS[own];
        return {...theme, ...colors, element: own};
    }
    if (theme.element !== "all") {
        return theme;
    }
    const intro = ELEMENTS[theme.intro] ? theme.intro : "normal";
    const skip = intro === TURNS[0] ? 1 : 0;
    const turns = slides.length ? slides.slice(1, index).filter(takesTurn).length : index - 1;
    const element = index === 0 ? intro : TURNS[(turns + skip) % TURNS.length];
    const {label, ...colors} = ELEMENTS[element];
    return {...theme, ...colors, element};
}

export default {
    pad: 68,
    sign: true,
    top: 126,
    bottom: H - 90,
    upper: false,
    rowGap: 20,
    rowPad: 30,
    valueRight: true,
    tiles: true,
    grain: false,
    transitionTime: 1.1,
    transitionLead: 0.55,

    themeFor(theme, index, slide, slides) {
        return elementTheme(theme, index, slides, (s) => !s.element);
    },

    background(r, ctx, index, lt) {
        const th = r.theme;
        const g = ctx.createLinearGradient(0, 0, 0, H);
        g.addColorStop(0, mix(th.background, "#ffffff", th.element === "dark" ? 0.05 : 0.22));
        g.addColorStop(1, mix(th.background, "#000000", 0.12));
        ctx.fillStyle = g;
        ctx.fillRect(0, 0, W, H);
        (SCENES[th.element] || SCENES.normal)(ctx, th, lt);
    },

    // The old slide turns into pure light, the light bursts, and the next element is there.
    transition(r, ctx, index, lt, t) {
        const turning = t < 0.5;
        const p = turning ? easeInOut(t / 0.5) : easeOut((t - 0.5) / 0.5);
        if (!turning) {
            r.drawSlide(ctx, index, lt);
            ctx.fillStyle = `rgba(255, 255, 255, ${1 - p})`;
            ctx.fillRect(0, 0, W, H);
            for (let i = 0; i < 36; i++) {
                const a = rand(i, 1) * Math.PI * 2;
                const far = (200 + rand(i, 2) * 1100) * p;
                const size = (20 + rand(i, 3) * 46) * (1 - p);
                star(ctx, W / 2 + Math.cos(a) * far, H / 2 + Math.sin(a) * far, size, size * 0.3, 4);
                ctx.fillStyle = i % 2 ? "#ffffff" : r.theme.blobB;
                ctx.fill();
            }
            return;
        }
        const end = r.endOf(index - 1);
        r.drawBackground(ctx, index - 1, end + t);
        ctx.fillStyle = `rgba(20, 16, 40, ${0.55 * p})`;
        ctx.fillRect(0, 0, W, H);
        const buffer = r.bufA.getContext("2d");
        buffer.setTransform(1, 0, 0, 1, 0, 0);
        buffer.globalAlpha = 1;
        buffer.globalCompositeOperation = "source-over";
        buffer.clearRect(0, 0, W, H);
        r.drawContent(buffer, index - 1, end);
        buffer.globalCompositeOperation = "source-atop";
        buffer.fillStyle = `rgba(255, 255, 255, ${p})`;
        buffer.fillRect(0, 0, W, H);
        buffer.globalCompositeOperation = "source-over";
        const pulse = 1 - 0.5 * p * p + 0.05 * Math.sin(t * 60) * p;
        ctx.save();
        ctx.translate(W / 2, H / 2);
        ctx.scale(pulse, pulse);
        ctx.shadowColor = "#ffffff";
        ctx.shadowBlur = 80 * p;
        ctx.drawImage(r.bufA, -W / 2, -H / 2);
        ctx.restore();
        const light = ctx.createRadialGradient(W / 2, H / 2, 0, W / 2, H / 2, 1300 * p + 1);
        light.addColorStop(0, `rgba(255, 255, 255, ${p * p})`);
        light.addColorStop(1, `rgba(255, 255, 255, ${p * p * p})`);
        ctx.fillStyle = light;
        ctx.fillRect(0, 0, W, H);
    },

    enter(r, ctx, p) {
        ctx.globalAlpha *= p;
        const scale = 0.92 + 0.08 * p;
        ctx.translate(W / 2, H / 2);
        ctx.scale(scale, scale);
        ctx.translate(-W / 2, -H / 2);
    },

    title(r, ctx, str, y, opts) {
        const th = r.theme;
        const text = {size: Math.min(opts.size || 74, 80), maxLines: 2, align: "center", color: th.title, maxWidth: r.width - 230, minSize: 46};
        const h = r.text(ctx, str, 0, 0, {...text, dry: true});
        card(r, ctx, r.pad, y, r.width, h + 60, 70);
        gem(ctx, th.element || "normal", r.pad + 74, y + (h + 60) / 2, 50);
        r.text(ctx, str, W / 2 + 44, y, {...text, within: h + 60});
        return y + h + 60;
    },

    subtitle(r, ctx, str, y) {
        const opts = {size: 34, align: "center", color: r.theme.muted, maxWidth: r.width - 160, maxLines: 2};
        const h = r.text(ctx, str, 0, 0, {...opts, dry: true});
        const w = Math.min(r.textWidth(ctx, str, 34) + 90, r.width - 60);
        card(r, ctx, W / 2 - w / 2, y + 16, w, h + 30, 34);
        r.text(ctx, str, W / 2, y + 32, opts);
        return y + h + 46;
    },

    row(r, ctx, {x, y, w, h, small}) {
        card(r, ctx, x, y, w, h, small ? 34 : Math.min(h / 2, 70));
    },

    rank(r, ctx, {x, cy, h, i}) {
        const size = Math.min(h * 0.62, 100);
        const th = r.theme;
        circle(ctx, x + size / 2, cy, size / 2);
        ctx.fillStyle = i === 0 ? th.highlight : mix(th.panel, th.background, th.element === "dark" ? 0.6 : 0.4);
        ctx.fill();
        const color = i === 0 ? (th.element === "dark" ? "#1d1f33" : "#ffffff") : th.title;
        r.text(ctx, i + 1, x + size / 2, cy + 3, {size: size * 0.58, color, align: "center", baseline: "middle"});
        return size + 26;
    },

    tile(r, ctx, {x, y, w, h}) {
        card(r, ctx, x, y, w, h);
        const th = r.theme;
        ctx.globalAlpha *= 0.12;
        symbol(ctx, th.element, x + w - h * 0.28, y + h * 0.36, h * 0.3, th.title);
    },

    panel: card,

    frame(r, ctx, {shape, w}) {
        shape();
        ctx.strokeStyle = "#ffffff";
        ctx.lineWidth = w < 200 ? 7 : 12;
        ctx.stroke();
    },

    bar(r, ctx, {x, y, w, h, best}) {
        const th = r.theme;
        const g = ctx.createLinearGradient(0, y, 0, y + h);
        g.addColorStop(0, best ? th.highlight : mix(th.background, th.panel, 0.15));
        g.addColorStop(1, best ? mix(th.highlight, "#000000", 0.2) : mix(th.blobA, th.panel, 0.1));
        ctx.fillStyle = g;
        roundRect(ctx, x, y, w, h, w / 2);
        ctx.fill();
    },

    progress(r, ctx, index, p) {
        const n = r.slides.length;
        const gap = (W - 120) / n;
        for (let i = 0; i < n; i++) {
            const x = 60 + (i + 0.5) * gap;
            const here = i === index;
            circle(ctx, x, 58, here ? 17 : 12);
            ctx.fillStyle = i <= index ? "#ffffff" : "rgba(255, 255, 255, 0.4)";
            ctx.fill();
            if (here) {
                ctx.beginPath();
                ctx.arc(x, 58, 25, -Math.PI / 2, -Math.PI / 2 + p * Math.PI * 2);
                ctx.strokeStyle = "#ffffff";
                ctx.lineWidth = 6;
                ctx.stroke();
            }
        }
    },

    slides: {
        intro(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0.1, () => {
                card(r, ctx, r.pad, 140, r.width, 540, 80);
                r.text(ctx, s.kicker, W / 2, 186, {size: 62, color: th.muted, align: "center"});
                r.text(ctx, s.year, W / 2, 244, {size: 280, color: th.highlight, align: "center"});
                r.text(ctx, s.title, W / 2, 520, {size: 116, color: th.title, align: "center"});
            });
            const p = easeOutBack(clamp01((lt - 0.4) / 0.7));
            if (p > 0) {
                portrait(r, ctx, s.photo || s.avatar, W / 2, 1160, 225 * p);
            }
            orbit(ctx, W / 2, 1160, 365, 74, lt, 0.7);
            r.appear(ctx, lt, 1.2, () => {
                const opts = {size: 78, color: th.title, align: "center", maxLines: 2, maxWidth: r.width - 100};
                const h = r.text(ctx, s.clubName, 0, 0, {...opts, dry: true});
                card(r, ctx, r.pad, 1640, r.width, h + 64, 70);
                r.text(ctx, s.clubName, W / 2, 1674, opts);
            });
        },

        teaser(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0.2, () => {
                card(r, ctx, r.pad, 260, r.width, 470, 80);
                r.text(ctx, s.before, W / 2, 310, {size: 62, color: th.muted, align: "center"});
                r.text(ctx, titleCase(s.title), W / 2, 390, {size: 136, color: th.title, align: "center", maxLines: 2, maxWidth: r.width - 100});
            });
            r.appear(ctx, lt, 1.2, () => {
                if (!s.after) {
                    return;
                }
                card(r, ctx, W / 2 - 140, 770, 280, 120, 60);
                r.text(ctx, s.after, W / 2, 832, {size: 72, color: th.highlight, align: "center", baseline: "middle"});
            });
            // A glowing egg of light that is about to evolve.
            const grow = easeOut(clamp01((lt - 1) / 3));
            const beat = 1 + 0.05 * Math.sin(lt * (6 + lt * 2));
            ctx.save();
            ctx.shadowColor = "#ffffff";
            ctx.shadowBlur = 60 + 90 * grow;
            circle(ctx, W / 2, 1390, (110 + 90 * grow) * beat);
            ctx.fillStyle = "#ffffff";
            ctx.fill();
            ctx.restore();
            r.text(ctx, "?", W / 2, 1400, {size: 210, color: th.background, align: "center", baseline: "middle"});
            orbit(ctx, W / 2, 1390, 350 - 60 * grow, 60, lt * 1.6, 0.6);
        },

        // around draws what circles around the picture.
        member(r, ctx, s, lt, around = (x, y, radius, size, delay) => orbit(ctx, x, y, radius, size, lt, delay)) {
            const th = r.theme;
            confetti(ctx, ORDER.map((e) => ELEMENTS[e].background), lt);
            r.title(ctx, s.title, lt, 112, {size: 64});
            const p = easeOutBack(clamp01((lt - 0.1) / 0.7));
            around(W / 2, 580, 268, 50, 0.4);
            if (p > 0) {
                portrait(r, ctx, s.photo || s.avatar, W / 2, 580, 190 * p);
            }
            let y = 918;
            r.appear(ctx, lt, 0.5, () => {
                const name = {size: 112, color: th.highlight, align: "center", maxWidth: r.width - 90, minSize: 44};
                const message = {size: 42, color: th.muted, align: "center", maxLines: 4, maxWidth: r.width - 110, minSize: 30, lineHeight: 1.15};
                const nameH = r.text(ctx, s.name, 0, 0, {...name, dry: true});
                const messageH = s.message ? r.text(ctx, s.message, 0, 0, {...message, dry: true}) + 16 : 0;
                card(r, ctx, r.pad, y, r.width, nameH + messageH + 60, 60);
                r.text(ctx, s.name, W / 2, y + 32, name);
                if (s.message) {
                    r.text(ctx, s.message, W / 2, y + 40 + nameH, message);
                }
                y += nameH + messageH + 60;
            });
            r.tiles(ctx, s.stats, y + 24, lt, {delay: 1, bottom: H - 70});
        },
    },
};
