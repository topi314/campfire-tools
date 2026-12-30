// Creatures: the evolutions design with a drawn creature on every slide. They were drawn by tatsu.the.cat.

import {staticURL} from "../config.js";
import {alpha} from "../themes.js";
import {clamp01, easeInOut, easeOut, easeOutBack, H, lerp, makeCanvas, rand, star, titleCase, W} from "../draw.js";
import evolutions, {card, portrait} from "./evolutions.js";
import {ELEMENTS} from "./palettes.js";

export const ARTIST = "tatsu.the.cat";
export const FOLDER = staticURL("creatures/");

// Which way every creature looks: -1 is left, 1 is right and 0 is to the front.
export const LOOKS = {normal: 0, fire: -1, water: 0, electric: 0, psychic: -1, dark: -1, grass: -1, ice: 1, fairy: 1};
export const ALL = Object.keys(LOOKS);
// They are all drawn at the same scale. This is the height of the highest one.
const TALLEST = 716;

export const urlOf = (element) => `${FOLDER}${LOOKS[element] === undefined ? "normal" : element}.webp`;

// flying is true while the transition moves the creature, so the slides don't show it a second time.
let flying = false;

// white has the creatures as shapes of light.
const white = new Map();

function lightOf(img) {
    let light = white.get(img);
    if (!light) {
        light = makeCanvas(img.naturalWidth, img.naturalHeight);
        const ctx = light.getContext("2d");
        ctx.drawImage(img, 0, 0);
        ctx.globalCompositeOperation = "source-in";
        ctx.fillStyle = "#ffffff";
        ctx.fillRect(0, 0, light.width, light.height);
        white.set(img, light);
    }
    return light;
}

// creature draws one with its feet at x, y. size is how high the highest one would be, light how white it is.
export function creature(r, ctx, element, x, y, size, {flip = false, light = 0, squash = 0} = {}) {
    const img = r.image(urlOf(element));
    if (!img || size <= 0) {
        return;
    }
    const scale = size / TALLEST;
    const [w, h] = [img.naturalWidth * scale, img.naturalHeight * scale];
    ctx.save();
    ctx.translate(x, y);
    ctx.scale((flip ? -1 : 1) * (1 + squash), 1 - squash);
    if (light < 1) {
        ctx.drawImage(img, -w / 2, -h, w, h);
    }
    if (light > 0) {
        ctx.globalAlpha *= light;
        ctx.drawImage(lightOf(img), -w / 2, -h, w, h);
    }
    ctx.restore();
}

// spotOf returns where the creature of a slide stands. They change sides and look at the middle.
function spotOf(r, index) {
    const element = r.theme.element || "normal";
    const left = index % 2 === 0;
    const size = r.slides[index].kind === "photo" ? 230 : 350;
    return {element, size, x: left ? 250 : W - 250, y: H - 74, flip: LOOKS[element] === (left ? -1 : 1)};
}

// earlierOf returns what a creature was before it evolved: the one of the last slide. When all slides have the same one
// it was an Eevee, which has nothing before it. On the first slide nothing evolves.
function earlierOf(r, index) {
    const {element = "normal"} = r.design.themeFor(r.baseTheme, index, r.slides[index], r.slides);
    if (index === 0) {
        return element;
    }
    const {element: last = "normal"} = r.design.themeFor(r.baseTheme, index - 1, r.slides[index - 1], r.slides);
    return last === element ? "normal" : last;
}

// These have their own place for the creatures, and the spotlight show has the stage for itself.
const alone = (s) => ["intro", "teaser", "member", "fireworks"].includes(s.kind) || !!s.stage;

// ring puts all creatures around x, y.
function ring(r, ctx, x, y, radius, size, lt, delay = 0) {
    ALL.forEach((element, i) => {
        const p = easeOutBack(clamp01((lt - delay - i * 0.09) / 0.6));
        if (p > 0) {
            const a = (i / ALL.length) * Math.PI * 2 - Math.PI / 2 + Math.sin(lt * 0.5) * 0.06;
            const hop = Math.abs(Math.sin(lt * 2.4 + i * 1.3)) * size * 0.06;
            const cx = x + Math.cos(a) * radius * p;
            creature(r, ctx, element, cx, y + Math.sin(a) * radius * p + size * 0.46 - hop, size * p, {flip: LOOKS[element] === (cx < x - 20 ? -1 : 1)});
        }
    });
}

// NIGHT are the colors of the fireworks slide: a night sky that belongs to none of the creatures.
const NIGHT = {
    background: "#141a3a", panel: "#232a55", title: "#ffffff", text: "#e8e9f5", highlight: "#ffd84d", muted: "#c3c6e6",
    blobA: "#3a2f7a", blobB: "#ff7ac0", element: "night",
};

// sky paints the night with twinkling stars.
function sky(ctx, lt) {
    const g = ctx.createLinearGradient(0, 0, 0, H);
    g.addColorStop(0, "#0b1030");
    g.addColorStop(0.7, NIGHT.background);
    g.addColorStop(1, "#2a2350");
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, W, H);
    for (let i = 0; i < 90; i++) {
        const twinkle = 0.5 + 0.5 * Math.sin(lt * (1 + rand(i, 4) * 2) + i);
        ctx.fillStyle = `rgba(255, 255, 255, ${0.25 + 0.6 * twinkle * rand(i, 5)})`;
        ctx.beginPath();
        ctx.arc(rand(i, 1) * W, rand(i, 2) * H * 0.8, 1.5 + rand(i, 3) * 2.5, 0, Math.PI * 2);
        ctx.fill();
    }
}

// SPARKS are the colors of all creatures for the fireworks. Umbreon is dark, so it has the color of its rings.
const SPARKS = ALL.map((element) => (element === "dark" ? ELEMENTS.dark.highlight : ELEMENTS[element].background));

// CROWD is where the creatures stand on the fireworks slide: the big ones at the back, Eevee and Sylveon in the middle.
const CROWD = {back: ["fire", "water", "grass", "electric"], front: ["ice", "fairy", "normal", "dark", "psychic"]};

// crowd has all creatures watch the fireworks from below, in two rows. They come up one after the other and cheer.
function crowd(r, ctx, lt) {
    const {back, front} = CROWD;
    // The back row stands in the gaps of the front row, so they hide each other as little as possible.
    const step = W / front.length;
    [[back, H - 270, 185, 0.3, step], [front, H - 120, 215, 0, step / 2]].forEach(([row, y, size, delay, first]) => {
        row.forEach((element, i) => {
            const x = first + step * i;
            const p = easeOutBack(clamp01((lt - 0.4 - delay - i * 0.08) / 0.5));
            if (p <= 0) {
                return;
            }
            const beat = (Math.max(lt, 0) + i * 0.37 + delay * 2) % 1.9;
            const hop = beat < 0.4 ? Math.sin((beat / 0.4) * Math.PI) * 30 : 0;
            creature(r, ctx, element, x, y + (1 - p) * 320 - hop, size, {flip: LOOKS[element] === (x < W / 2 ? -1 : 1)});
        });
    });
}

function artCredit(r, ctx, x, y, color, opacity) {
    ctx.save();
    ctx.globalAlpha *= opacity;
    r.text(ctx, `Art by ${ARTIST}`, x, y, {size: 28, color, align: "center", baseline: "middle", maxWidth: 460});
    ctx.restore();
}

// The creature leaves the old slide, turns into light, evolves and takes its place on the new one.
function evolve(r, ctx, index, lt, t) {
    const middle = {x: W / 2, y: H / 2 + 330, size: 720};
    const spot = (i) => {
        r.useTheme(i);
        // Without a place on the slide they come and go in the middle.
        return alone(r.slides[i]) ? {...spotOf(r, i), ...middle, size: 0} : spotOf(r, i);
    };
    const from = spot(index - 1);
    const to = spot(index);
    const rise = easeInOut(clamp01(t / 0.34));
    const fall = easeInOut(clamp01((t - 0.66) / 0.34));
    flying = true;
    try {
        if (t < 0.5) {
            r.drawSlide(ctx, index - 1, r.endOf(index - 1));
        } else {
            r.drawSlide(ctx, index, lt);
        }
    } finally {
        flying = false;
    }

    // It gets dark around it, with rays of light behind.
    const night = Math.min(rise, 1 - fall);
    ctx.fillStyle = `rgba(20, 16, 40, ${0.82 * night})`;
    ctx.fillRect(0, 0, W, H);
    ctx.save();
    ctx.translate(W / 2, H / 2);
    ctx.rotate(t * 1.2);
    ctx.fillStyle = `rgba(255, 255, 255, ${0.12 * night})`;
    for (let i = 0; i < 12; i++) {
        ctx.rotate(Math.PI / 6);
        ctx.beginPath();
        ctx.moveTo(0, 0);
        ctx.lineTo(-110, -1300);
        ctx.lineTo(110, -1300);
        ctx.closePath();
        ctx.fill();
    }
    ctx.restore();

    const second = t >= 0.5;
    const [a, b, p] = second ? [middle, to, fall] : [from, middle, rise];
    // Between both shapes it flickers, like it can't decide yet.
    const unsure = t > 0.36 && t < 0.62 && Math.sin((t - 0.36) * 95) > 0;
    const other = from.element === to.element ? {...from, element: "normal"} : second ? from : to;
    const shown = unsure ? other : second ? to : from;
    ctx.save();
    ctx.shadowColor = "#ffffff";
    ctx.shadowBlur = 70 * night;
    creature(r, ctx, shown.element, lerp(a.x, b.x, p), lerp(a.y, b.y, p), lerp(a.size, b.size, p), {
        flip: shown.flip, light: second ? 1 - clamp01((t - 0.62) / 0.2) : clamp01((t - 0.14) / 0.2),
    });
    ctx.restore();

    const burst = clamp01((t - 0.6) / 0.4);
    r.useTheme(index);
    for (let i = 0; burst > 0 && burst < 1 && i < 30; i++) {
        const angle = rand(i, 1) * Math.PI * 2;
        const far = (260 + rand(i, 2) * 900) * easeOut(burst);
        const size = (20 + rand(i, 3) * 42) * (1 - burst);
        star(ctx, W / 2 + Math.cos(angle) * far, H / 2 + Math.sin(angle) * far, size, size * 0.3, 4);
        ctx.fillStyle = i % 2 ? "#ffffff" : r.theme.blobB;
        ctx.fill();
    }
}

// arrive returns where a creature is while it comes onto the slide, p goes from 0 to 1: x, and how high above its spot
// its feet are. It jumps up from below, runs in from its side of the slide or falls from above.
function arrive(spot, p, from) {
    if (from === "side") {
        const edge = spot.x < W / 2 ? -spot.size : W + spot.size;
        return {x: lerp(edge, spot.x, easeOut(p)), up: Math.abs(Math.sin(p * Math.PI * 4)) * 46 * (1 - p)};
    }
    if (from === "above") {
        // It lands at three quarters and bounces once.
        const fall = clamp01(p / 0.75);
        const bounce = p > 0.75 ? Math.sin(((p - 0.75) / 0.25) * Math.PI) * 50 : 0;
        return {x: spot.x, up: (1 - fall * fall) * (spot.y + 40) + bounce};
    }
    return {x: spot.x, up: Math.max(Math.sin(p * Math.PI) * 130 + (1 - easeOut(p)) * -420, -420)};
}

// shadow is the one below a creature at x.
function shadow(ctx, spot, x) {
    ctx.fillStyle = alpha("#000000", 0.2);
    ctx.beginPath();
    ctx.ellipse(x, spot.y - 6, spot.size * 0.36, spot.size * 0.055, 0, 0, Math.PI * 2);
    ctx.fill();
}

// WAYS are how creatures come in. With the mix every slide has the next one.
const WAYS = ["below", "side", "above"];
const wayOf = (r, index) => (r.theme.creatureEnter === "mix" ? WAYS[index % WAYS.length] : r.theme.creatureEnter);

// arrival is how long a creature needs to come in.
const arrival = (from) => (from === "side" ? 0.8 : from === "above" ? 0.7 : 0.55);

// evolveHere lets a creature evolve at its place on the slide. p is how far it has come in, e how far it has evolved.
function evolveHere(r, ctx, spot, earlier, p, e, from) {
    const glow = Math.min(clamp01(e / 0.25), 1 - clamp01((e - 0.7) / 0.3));
    const [x, y] = [spot.x, spot.y - spot.size * 0.42];
    if (glow > 0) {
        ctx.save();
        ctx.translate(x, y);
        ctx.rotate(e * 2);
        const light = ctx.createRadialGradient(0, 0, 0, 0, 0, 420);
        light.addColorStop(0, `rgba(255, 255, 255, ${0.75 * glow})`);
        light.addColorStop(1, "rgba(255, 255, 255, 0)");
        ctx.fillStyle = light;
        for (let i = 0; i < 12; i++) {
            ctx.rotate(Math.PI / 6);
            ctx.beginPath();
            ctx.moveTo(0, 0);
            ctx.lineTo(-62, -420);
            ctx.lineTo(62, -420);
            ctx.closePath();
            ctx.fill();
        }
        ctx.restore();
    }
    const {x: at, up} = arrive(spot, p, from);
    shadow(ctx, spot, at);
    // Both shapes take turns until it has decided.
    const second = e >= 0.5;
    const unsure = e > 0.28 && e < 0.66 && Math.sin((e - 0.28) * 70) > 0;
    const element = second !== unsure ? spot.element : earlier;
    ctx.save();
    ctx.shadowColor = "#ffffff";
    ctx.shadowBlur = 60 * glow;
    creature(r, ctx, element, at, spot.y - up, spot.size * (1 + 0.14 * glow), {
        flip: LOOKS[element] === (spot.x < W / 2 ? -1 : 1), light: second ? 1 - clamp01((e - 0.68) / 0.22) : clamp01(e / 0.25),
    });
    ctx.restore();
    const burst = clamp01((e - 0.62) / 0.38);
    for (let i = 0; burst > 0 && burst < 1 && i < 20; i++) {
        const angle = rand(i, 1) * Math.PI * 2;
        const far = (110 + rand(i, 2) * 330) * easeOut(burst);
        const size = (16 + rand(i, 3) * 26) * (1 - burst);
        star(ctx, x + Math.cos(angle) * far, y + Math.sin(angle) * far, size, size * 0.3, 4);
        ctx.fillStyle = i % 2 ? "#ffffff" : r.theme.blobB;
        ctx.fill();
    }
}

export default {
    ...evolutions,
    // The creatures need room below the content.
    bottom: H - 400,
    transitionTime: 1.7,
    transitionLead: 1.15,
    evolves: true,

    pictures: () => ALL.map(urlOf),

    // The fireworks go off in the night, whatever creature the other slides have. Only slides with a creature of their
    // own take a turn, so none is left out. The others have the colors of the creature that comes next.
    themeFor(theme, index, slide, slides = []) {
        if (slide?.kind === "fireworks") {
            return {...theme, ...NIGHT};
        }
        const turns = index === 0 ? 0 : 1 + slides.slice(1, index).filter((s) => !alone(s)).length;
        return evolutions.themeFor(theme, slides.length ? turns : index);
    },

    background(r, ctx, index, lt) {
        if (r.theme.element === "night") {
            sky(ctx, lt);
            return;
        }
        evolutions.background(r, ctx, index, lt);
    },

    underlay(r, ctx, index, lt) {
        const s = r.slides[index];
        if (index === r.slides.length - 1) {
            const x = alone(s) ? W / 2 : index % 2 === 0 ? W - 270 : 270;
            artCredit(r, ctx, x, alone(s) ? H - 80 : H - 150, "#ffffff", easeOut(clamp01((lt - 1) / 0.6)));
        }
        if (flying || alone(s)) {
            return;
        }
        const spot = spotOf(r, index);
        // After the transition of this design it has already evolved, otherwise the last one jumps in and evolves here.
        // It can also only hop, when the evolving takes too much attention away from the numbers.
        const evolved = r.transitionFor(index).evolves;
        const from = wayOf(r, index);
        const p = evolved ? 1 : clamp01((lt - 0.25) / arrival(from));
        if (p <= 0) {
            return;
        }
        const earlier = evolved || r.theme.creatureMoves !== "evolve" ? spot.element : earlierOf(r, index);
        if (earlier !== spot.element) {
            // Short slides have less time for it.
            const start = 1;
            const e = (lt - start) / Math.min(1.5, Math.max(r.endOf(index) - start - 0.4, 0.5));
            if (e < 1) {
                evolveHere(r, ctx, spot, earlier, p, e, from);
                return;
            }
        }
        const {x, up} = arrive(spot, p, from);
        // A small hop now and then.
        const beat = (Math.max(lt, 0) + 0.6) % 2.6;
        const hop = p === 1 && beat < 0.42 ? Math.sin((beat / 0.42) * Math.PI) * 26 : 0;
        shadow(ctx, spot, x);
        creature(r, ctx, spot.element, x, spot.y - up - hop, spot.size, {
            flip: spot.flip, squash: p === 1 && !hop ? 0.012 * Math.sin(lt * 3.2) : 0,
        });
    },

    transition: evolve,

    slides: {
        ...evolutions.slides,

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
                portrait(r, ctx, s.photo || s.avatar, W / 2, 1180, 215 * p);
            }
            ring(r, ctx, W / 2, 1180, 365, 220, lt, 0.7);
            r.appear(ctx, lt, 1.2, () => {
                const opts = {size: 74, color: th.title, align: "center", maxLines: 2, maxWidth: r.width - 100};
                const h = r.text(ctx, s.clubName, 0, 0, {...opts, dry: true}) + 54;
                card(r, ctx, r.pad, 1674, r.width, h, 70);
                r.text(ctx, s.clubName, W / 2, 1674, {...opts, within: h});
                artCredit(r, ctx, W / 2, 1674 + h + 30, "#ffffff", 0.95);
            });
        },

        // A creature of light that is about to show who it is.
        teaser(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0.2, () => {
                card(r, ctx, r.pad, 260, r.width, 470, 80);
                r.text(ctx, s.before, W / 2, 310, {size: 62, color: th.muted, align: "center"});
                r.text(ctx, titleCase(s.title), W / 2, 390, {size: 136, color: th.title, align: "center", maxLines: 2, maxWidth: r.width - 100});
            });
            r.appear(ctx, lt, 1.2, () => {
                if (s.after) {
                    card(r, ctx, W / 2 - 140, 770, 280, 120, 60);
                    r.text(ctx, s.after, W / 2, 770, {size: 72, color: th.highlight, align: "center", within: 120});
                }
            });
            const grow = easeOut(clamp01((lt - 0.6) / 3));
            const beat = 1 + 0.04 * Math.sin(lt * (6 + lt * 2));
            // It changes its shape faster and faster.
            const element = ALL[Math.floor(Math.max(lt, 0) ** 1.8 * 1.4) % ALL.length];
            ctx.save();
            ctx.shadowColor = "#ffffff";
            ctx.shadowBlur = 50 + 80 * grow;
            creature(r, ctx, element, W / 2, 1760, (560 + 160 * grow) * beat, {light: 1});
            ctx.restore();
            r.text(ctx, "?", W / 2, 1530, {size: 230, color: th.background, align: "center", baseline: "middle"});
        },

        fireworks(r, ctx, s, lt) {
            r.layouts.fireworks(r, ctx, s, lt, SPARKS);
            crowd(r, ctx, lt);
        },

        member(r, ctx, s, lt) {
            // The shared slide has the stones of the elements around the picture, here it is everybody.
            evolutions.slides.member(r, ctx, s, lt, (x, y, radius, size, delay) => ring(r, ctx, x, y, radius + 14, size * 2.9, lt, delay));
        },
    },
};
