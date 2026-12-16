// Transitions with drawn guests: the creatures of the "Eevee & friends" design that pull in the next slide, and the Bug
// Hexe from the event manager, who cleans up the old one. They work like those in transitions.js. pictures are the ones
// a transition needs, artist is who gets a credit for them on the last slide.

import {clamp01, cycle, easeIn, easeInOut, easeOut, easeOutBack, H, lerp, rand, roundRect, star, W} from "./draw.js";
import {ALL, ARTIST, creature, FOLDER, LOOKS, urlOf} from "./designs/creatures.js";
import {ELEMENTS} from "./designs/palettes.js";
import {FOXES} from "./playful.js";

const HEXE = FOLDER + "bug-hexe.webp";

// What every creature leaves behind: the sparks of the fox with the same element.
const [fire, water, electric, grass, ice, dark, fairy] = FOXES;
const SPARKS = {
    fire, water, electric, grass, ice, dark, fairy,
    normal: {glow: "#f6e3c5", light: "#d9a066", spark: dark.spark},
    psychic: {glow: "#f7b7dc", light: "#e9d5ff", spark: ice.spark},
};

const BUGS = [["#7ac143", "#2f5d1e"], ["#e2574c", "#5e1a17"], ["#4aa3df", "#17466b"], ["#f2b233", "#6d4a08"]];

// bug draws a beetle that looks to the right, about size long.
function bug(ctx, size, [shell, dark], step) {
    ctx.save();
    ctx.scale(size, size);
    ctx.strokeStyle = dark;
    ctx.lineWidth = 0.07;
    ctx.lineCap = "round";
    for (const side of [-1, 1]) {
        for (let k = -1; k <= 1; k++) {
            const swing = Math.sin(step + k * 2.1 + (side > 0 ? Math.PI : 0)) * 0.12;
            ctx.beginPath();
            ctx.moveTo(k * 0.22, side * 0.2);
            ctx.lineTo(k * 0.3 + swing, side * 0.44);
            ctx.lineTo(k * 0.36 + swing * 1.6, side * 0.58);
            ctx.stroke();
        }
        ctx.beginPath();
        ctx.moveTo(0.48, side * 0.08);
        ctx.quadraticCurveTo(0.66, side * 0.12, 0.74, side * 0.28);
        ctx.stroke();
    }
    ctx.fillStyle = dark;
    ctx.beginPath();
    ctx.ellipse(0.42, 0, 0.17, 0.19, 0, 0, Math.PI * 2);
    ctx.fill();
    ctx.fillStyle = shell;
    ctx.beginPath();
    ctx.ellipse(-0.04, 0, 0.42, 0.31, 0, 0, Math.PI * 2);
    ctx.fill();
    ctx.stroke();
    ctx.beginPath();
    ctx.moveTo(-0.46, 0);
    ctx.lineTo(0.36, 0);
    ctx.stroke();
    ctx.fillStyle = dark;
    for (const [x, y] of [[-0.2, 0.15], [0.1, 0.16], [-0.2, -0.15], [0.1, -0.16]]) {
        ctx.beginPath();
        ctx.arc(x, y, 0.06, 0, Math.PI * 2);
        ctx.fill();
    }
    ctx.fillStyle = "#ffffff";
    for (const side of [-1, 1]) {
        ctx.beginPath();
        ctx.arc(0.5, side * 0.09, 0.055, 0, Math.PI * 2);
        ctx.fill();
    }
    ctx.restore();
}

// trail is what a creature leaves behind while it pulls. distance counts its hops.
function trail(ctx, {glow, light, spark}, x, floor, distance) {
    for (let i = 0; i < 26; i++) {
        const age = cycle(distance * 1.1 + rand(i, 1));
        ctx.save();
        ctx.globalAlpha *= 0.9 * (1 - age);
        ctx.translate(x + 180 + age * 460 + rand(i, 3) * 90, floor - 60 - rand(i, 4) * 260 - age * 60);
        ctx.rotate(rand(i, 5) * 2 - 1 + age * 2);
        ctx.fillStyle = i % 3 ? glow : light;
        ctx.beginPath();
        spark(ctx, (18 + 28 * rand(i, 2)) * (1 - age));
        ctx.fill();
        ctx.restore();
    }
}

// ropes go from a creature at x, y to the edge of the slide at hook.
function ropes(ctx, x, y, hook, middle, distance, opacity) {
    if (opacity <= 0) {
        return;
    }
    ctx.save();
    ctx.globalAlpha *= opacity;
    ctx.strokeStyle = "#6b4a2f";
    ctx.fillStyle = "#6b4a2f";
    ctx.lineWidth = 9;
    for (const end of [-150, 170]) {
        ctx.beginPath();
        ctx.moveTo(x + 20, y);
        ctx.quadraticCurveTo(lerp(x, hook, 0.45), middle + end * 0.8 + Math.sin(distance * 6) * 14, hook, middle + end);
        ctx.stroke();
        ctx.beginPath();
        ctx.arc(hook, middle + end, 15, 0, Math.PI * 2);
        ctx.fill();
    }
    ctx.restore();
}

// pulled makes the transition with the creatures. With only it is always the same one, otherwise they take turns.
const pulled = ({slides, backdrop, colors, left}, label, only) => ({
    label,
    moves: true,
    time: 2.1,
    lead: 1.35,
    artist: ARTIST,
    pictures: (index) => [urlOf(only || ALL[index % ALL.length])],
    draw(r, ctx, index, lt, t) {
        const [from, to] = slides(r, index, lt);
        const element = only || ALL[index % ALL.length];
        backdrop(ctx, colors(r, index)[0]);
        // The creature comes in first, the slide it pulls pushes the old one out.
        const edge = lerp(W + 860, 0, easeInOut(clamp01(t / 0.9)) * 0.75 + clamp01(t / 0.9) * 0.25);
        ctx.drawImage(from, Math.min(0, edge - W), 0);
        ctx.drawImage(to, edge, 0);

        const size = 640;
        // In the end it lets go and runs out of the picture.
        const ahead = lerp(0, 560, easeIn(clamp01((t - 0.7) / 0.3)));
        const x = edge - 500 - ahead;
        const floor = H * 0.76;
        const distance = (W + 860 - edge + ahead) / 330;
        const hop = Math.abs(Math.sin(distance * Math.PI));
        const y = floor - hop * 96;

        trail(ctx, SPARKS[element], x, floor, distance);
        ropes(ctx, x, y - 230, edge + left(r) + 4, floor - 240, distance, 1 - clamp01((t - 0.72) / 0.08));
        ctx.save();
        ctx.fillStyle = `rgba(0, 0, 0, ${0.24 - 0.12 * hop})`;
        ctx.beginPath();
        ctx.ellipse(x, floor - 8, size * (0.36 - 0.08 * hop), size * 0.045, 0, 0, Math.PI * 2);
        ctx.fill();
        ctx.translate(x, y);
        // It leans into the pull, and gets flat for a moment when it lands.
        ctx.rotate(-0.07 + Math.cos(distance * Math.PI * 2) * 0.05);
        creature(r, ctx, element, 0, 0, size, {flip: LOOKS[element] > 0, squash: 0.09 * (1 - clamp01(hop / 0.35))});
        ctx.restore();
    },
});

export const guests = (tools) => ({
    friends: pulled(tools, "Eevee & friends (taking turns)"),
    // Their names are in the labels of the elements, like "Fire (Flareon)".
    ...Object.fromEntries(ALL.map((element) => ["friends-" + element, {...pulled(tools, ELEMENTS[element].label.match(/\((.+)\)/)[1], element), single: true}])),

    hexe: {
        label: "Bug Hexe",
        time: 2.5,
        lead: 1.25,
        pictures: () => [HEXE],
        draw(r, ctx, index, lt, t) {
            const [from, to] = tools.slides(r, index, lt);
            const fly = clamp01((t - 0.2) / 0.8);
            // She comes in from the left and flies in a wave.
            const x = lerp(-520, W + 900, easeInOut(fly) * 0.45 + fly * 0.55);
            const y = H * 0.5 - Math.sin(fly * Math.PI * 1.15) * 330 + 190;
            const tilt = -0.2 + fly * 0.34;

            ctx.drawImage(from, 0, 0);

            // Bugs from all sides are on the old slide, until her magic gets close.
            for (let i = 0; i < 26; i++) {
                const start = rand(i, 1) * 0.14;
                const p = easeOut(clamp01((t - start) / 0.26));
                const side = i % 4;
                const goal = [90 + rand(i, 2) * (W - 180), 150 + rand(i, 3) * (H - 300)];
                const origin = side === 0 ? [-120, goal[1]] : side === 1 ? [W + 120, goal[1]] : side === 2 ? [goal[0], -120] : [goal[0], H + 120];
                const angle = Math.atan2(goal[1] - origin[1], goal[0] - origin[0]) + (rand(i, 4) - 0.5) * 0.9;
                const wander = Math.max(0, t - start - 0.2) * 260;
                const bx = lerp(origin[0], goal[0], p) + Math.cos(angle) * wander;
                const by = lerp(origin[1], goal[1], p) + Math.sin(angle) * wander;
                const gone = clamp01((x + 330 - bx) / 260);
                if (p <= 0 || gone >= 1) {
                    continue;
                }
                const size = 110 + rand(i, 5) * 80;
                ctx.save();
                ctx.translate(bx, by - gone * 120);
                if (gone > 0) {
                    // Poof, it is a star now.
                    ctx.globalAlpha *= 1 - gone;
                    ctx.fillStyle = i % 2 ? "#ffe9a8" : "#e9d5ff";
                    star(ctx, 0, 0, size * (0.4 + gone * 0.7), size * 0.16, 4);
                    ctx.fill();
                } else {
                    ctx.rotate(angle + Math.sin(t * 30 + i) * 0.06);
                    bug(ctx, size, BUGS[i % BUGS.length], t * 70 + i);
                }
                ctx.restore();
            }

            // Behind her everything is new. Its edge is bent like the tail of a comet.
            const edgeAt = (py) => x - 90 - Math.abs(py - y) * 0.34 + Math.sin(py / 120 + t * 14) * 24;
            const edge = [];
            for (let py = -40; py <= H + 40; py += 40) {
                edge.push([edgeAt(py), py]);
            }
            ctx.save();
            ctx.beginPath();
            ctx.moveTo(-60, -40);
            edge.forEach(([ex, ey]) => ctx.lineTo(ex, ey));
            ctx.lineTo(-60, H + 40);
            ctx.closePath();
            ctx.clip();
            ctx.drawImage(to, 0, 0);
            ctx.restore();
            ctx.save();
            ctx.globalCompositeOperation = "lighter";
            ctx.lineJoin = "round";
            for (const [width, color] of [[90, "rgba(155, 109, 255, 0.28)"], [40, "rgba(196, 150, 255, 0.5)"], [10, "rgba(245, 235, 255, 0.95)"]]) {
                ctx.strokeStyle = color;
                ctx.lineWidth = width;
                ctx.beginPath();
                edge.forEach(([ex, ey]) => ctx.lineTo(ex, ey));
                ctx.stroke();
            }
            ctx.restore();
            for (let i = 0; i < 46; i++) {
                const age = cycle(t * 3.4 + rand(i, 6));
                const py = rand(i, 7) * H;
                const size = (12 + rand(i, 8) * 30) * (1 - age);
                star(ctx, edgeAt(py) - age * 260 * rand(i, 9), py + age * 130, size, size * 0.28, 4);
                ctx.fillStyle = ["#f0e2ff", "#c496ff", "#ffe9a8"][i % 3];
                ctx.globalAlpha = 1 - age * 0.7;
                ctx.fill();
            }
            ctx.globalAlpha = 1;

            const img = r.image(HEXE);
            if (!img) {
                return;
            }
            const w = 820;
            const h = (w * img.naturalHeight) / img.naturalWidth;
            ctx.save();
            ctx.translate(x, y + Math.sin(t * 22) * 10);
            ctx.save();
            ctx.rotate(tilt);
            ctx.shadowColor = "rgba(196, 150, 255, 0.95)";
            ctx.shadowBlur = 46;
            ctx.drawImage(img, -w / 2, -h / 2, w, h);
            ctx.restore();
            // Her name, like in the event manager.
            const pop = easeOutBack(clamp01((t - 0.36) / 0.14));
            if (pop > 0) {
                ctx.translate(-20, h / 2 + 46);
                ctx.scale(pop, pop);
                const name = r.textWidth(ctx, "Bug Hexe", 44) + 64;
                ctx.fillStyle = "rgba(43, 26, 82, 0.92)";
                roundRect(ctx, -name / 2, -38, name, 76, 38);
                ctx.fill();
                ctx.strokeStyle = "#9b6dff";
                ctx.lineWidth = 3;
                ctx.stroke();
                r.text(ctx, "Bug Hexe", 0, -38, {size: 44, color: "#e8ddff", align: "center", within: 76});
            }
            ctx.restore();
        },
    },
});
