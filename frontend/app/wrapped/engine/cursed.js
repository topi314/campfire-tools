// Cursed transitions, for clubs that don't take themselves too seriously. They work like those in transitions.js.
// The tame ones are only a bit silly and belong to the normal transitions.

import {circle, clamp01, cycle, easeInOut, easeOut, easeOutBack, flame, H, lerp, makeCanvas, rand, roundRect, star, W} from "./draw.js";

// What is left of an eaten slide.
let bitten = null;

// BALLS are the balls to catch slides with. mark draws what is on the upper half, from -1 to 1.
export const BALLS = {
    poke: {label: "Poké Ball", top: "#e3342f"},
    great: {
        label: "Great Ball",
        top: "#2f7fd1",
        mark(ctx) {
            for (const side of [-1, 1]) {
                shape(ctx, "#e3342f", [[side * 0.5, -1], [side * 0.36, -0.46], [side * 0.62, -0.34], [side * 0.98, -0.7]]);
            }
        },
    },
    ultra: {
        label: "Ultra Ball",
        top: "#2c2d33",
        mark(ctx) {
            for (const side of [-1, 1]) {
                shape(ctx, "#ffd23f", [[side * 0.34, -1], [side * 0.34, 0], [side * 0.62, 0], [side * 0.62, -1]]);
            }
            shape(ctx, "#ffd23f", [[-0.4, -0.62], [0.4, -0.62], [0.4, -0.42], [-0.4, -0.42]]);
        },
    },
    master: {
        label: "Master Ball",
        top: "#7b3fb5",
        sure: true,
        mark(ctx) {
            for (const side of [-1, 1]) {
                ctx.fillStyle = "#e85fa8";
                circle(ctx, side * 0.62, -0.56, 0.27);
                ctx.fill();
            }
            ctx.strokeStyle = "#ffffff";
            ctx.lineWidth = 0.085;
            ctx.beginPath();
            [[-0.22, -0.45], [-0.17, -0.8], [0, -0.58], [0.17, -0.8], [0.22, -0.45]].forEach(([x, y]) => ctx.lineTo(x, y));
            ctx.stroke();
        },
    },
    premier: {label: "Premier Ball", top: "#fbfbf8", band: "#e3342f"},
    luxury: {
        label: "Luxury Ball",
        top: "#26262b",
        bottom: "#26262b",
        band: "#e0b040",
        mark(ctx) {
            shape(ctx, "#c8352f", [[-1, -0.52], [1, -0.52], [1, -0.36], [-1, -0.36]]);
            shape(ctx, "#e0b040", [[-1, -0.64], [1, -0.64], [1, -0.54], [-1, -0.54]]);
        },
    },
    safari: {
        label: "Safari Ball",
        top: "#5f8f3e",
        mark(ctx) {
            for (const [x, y, size, color] of [[-0.55, -0.4, 0.26, "#3f6b2c"], [0.1, -0.75, 0.24, "#c9b56a"], [0.62, -0.38, 0.3, "#3f6b2c"], [-0.2, -0.36, 0.16, "#c9b56a"], [-0.5, -0.85, 0.2, "#8a6a3a"], [0.5, -0.8, 0.16, "#8a6a3a"]]) {
                ctx.fillStyle = color;
                circle(ctx, x, y, size);
                ctx.fill();
            }
        },
    },
    beast: {
        label: "Beast Ball",
        top: "#2456b8",
        bottom: "#2456b8",
        band: "#12234f",
        mark(ctx) {
            ctx.strokeStyle = "#ffd23f";
            ctx.lineWidth = 0.075;
            for (const side of [-1, 1]) {
                for (const up of [-1, 1]) {
                    ctx.beginPath();
                    ctx.arc(side * 0.95, up * 0.75, 0.62, 0, Math.PI * 2);
                    ctx.stroke();
                }
            }
        },
    },
};

function shape(ctx, color, points) {
    ctx.beginPath();
    points.forEach(([x, y]) => ctx.lineTo(x, y));
    ctx.closePath();
    ctx.fillStyle = color;
    ctx.fill();
}

// caught catches the old slide in a ball, and the new one breaks out. only is the ball to use, without it they vary.
function caught({slides, backdrop}, label, only) {
    return {
        label,
        tame: true,
        moves: true,
        time: 2.4,
        lead: 0.5,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const ball = BALLS[only] || Object.values(BALLS)[index % Object.keys(BALLS).length];
            backdrop(ctx, "#1c2b3a");
            const floor = H * 0.66;
            const caught = easeInOut(clamp01(t / 0.2));
            const free = easeOutBack(clamp01((t - 0.82) / 0.18));
            const fall = clamp01((t - 0.2) / 0.14);
            const y = lerp(H * 0.42, floor, fall < 1 ? fall * fall : 1) - Math.abs(Math.sin(clamp01((t - 0.34) / 0.1) * Math.PI)) * 90;
            // It wobbles three times, as it should. The best ball only needs one.
            const shaking = t > 0.46 && t < (ball.sure ? 0.56 : 0.76) ? (t - 0.46) / 0.1 : 0;
            const tilt = shaking ? Math.sin(cycle(shaking) * Math.PI * 2) * 0.42 * (cycle(shaking) < 0.8 ? 1 : 0) : 0;
            if (caught < 1) {
                const size = 1 - caught;
                ctx.save();
                ctx.translate(W / 2, lerp(H / 2, y, caught));
                ctx.rotate(caught * 5);
                ctx.scale(size, size);
                ctx.drawImage(from, -W / 2, -H / 2);
                ctx.restore();
            }
            if (t > 0.1 && free < 1) {
                const size = 190 * easeOutBack(clamp01((t - 0.1) / 0.1)) * (1 - clamp01((t - 0.82) / 0.06));
                drawBall(ctx, W / 2 + tilt * 60, y, size, tilt, ball, t < 0.22 || t > 0.8);
            }
            const stars = clamp01((t - 0.74) / 0.1);
            if (stars > 0 && stars < 1) {
                for (let i = 0; i < 9; i++) {
                    const angle = (i / 9) * Math.PI * 2;
                    const away = 220 + 260 * easeOut(stars);
                    star(ctx, W / 2 + Math.cos(angle) * away, y + Math.sin(angle) * away, 46 * (1 - stars), 18 * (1 - stars), 5);
                    ctx.fillStyle = i % 2 ? "#ffd23f" : "#ffffff";
                    ctx.fill();
                }
            }
            if (t > 0.74 && t < 0.86) {
                r.text(ctx, "Gotcha!", W / 2, H * 0.3, {size: 150, color: "#ffffff", align: "center", baseline: "middle"});
            }
            if (free > 0) {
                ctx.save();
                ctx.translate(W / 2, lerp(y, H / 2, clamp01(free)));
                ctx.scale(free, free);
                ctx.drawImage(to, -W / 2, -H / 2);
                ctx.restore();
            }
        },
    };
}

// cursed returns the transitions. The helpers come from transitions.js, which decides what is behind moving slides.
export const cursed = ({slides, backdrop, colors}) => ({
    melt: {
        label: "Meltdown",
        tame: true,
        moves: true,
        time: 1.5,
        lead: 0.8,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(to, 0, 0);
            const columns = 54;
            const w = W / columns;
            for (let i = 0; i < columns; i++) {
                // Neighbors start at similar times, so it runs down like thick paint.
                const late = 0.16 + 0.09 * Math.sin(i * 0.3 + index) + 0.05 * Math.sin(i * 0.83) + 0.025 * rand(i, index);
                const p = Math.max(0, t - late) / 0.62;
                const y = p * p * (H + 500);
                if (y < H) {
                    ctx.drawImage(from, i * w, 0, w, H, i * w, y, w + 1, H * (1 + p * 0.5));
                }
            }
        },
    },

    flush: {
        label: "Flushed",
        moves: true,
        time: 1.5,
        lead: 0.6,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            backdrop(ctx, "#7cc6e8");
            const down = clamp01(t / 0.62);
            if (down < 1) {
                // A few copies behind it show the way down the drain.
                for (let k = 5; k >= 0; k--) {
                    const p = clamp01(down - k * 0.035);
                    const size = (1 - p) ** 1.6;
                    const angle = p * p * 17;
                    const away = 330 * Math.sin(p * Math.PI) * size;
                    ctx.save();
                    ctx.globalAlpha = k ? 0.16 : 1;
                    ctx.translate(W / 2 + Math.cos(angle * 1.3) * away, H / 2 + Math.sin(angle * 1.3) * away);
                    ctx.rotate(angle);
                    ctx.scale(size, size);
                    ctx.drawImage(from, -W / 2, -H / 2);
                    ctx.restore();
                }
            }
            // And something comes back up.
            const up = clamp01((t - 0.62) / 0.38);
            if (up > 0) {
                const size = easeOutBack(up);
                ctx.save();
                ctx.translate(W / 2, H / 2 + (1 - up) * 200 * Math.sin(up * 20));
                ctx.rotate((1 - easeOut(up)) * -2.5);
                ctx.scale(size, size * (1 + 0.25 * Math.sin(up * Math.PI * 3) * (1 - up)));
                ctx.drawImage(to, -W / 2, -H / 2);
                ctx.restore();
            }
        },
    },

    gum: {
        label: "Chewing gum",
        tame: true,
        moves: true,
        time: 1.2,
        lead: 0.6,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(to, 0, 0);
            // It is pulled until it snaps, then both ends fly off.
            const pull = easeInOut(clamp01(t / 0.6));
            const snap = clamp01((t - 0.6) / 0.3);
            const rows = 64;
            const h = H / rows;
            for (let i = 0; i < rows; i++) {
                const v = (i + 0.5) / rows;
                const middle = 1 - Math.abs(v - 0.5) * 2;
                const thin = 1 - pull * 0.97 * middle ** 0.5;
                const w = W * thin;
                const wobble = Math.sin(v * 14 + t * 40) * 26 * pull * middle;
                const end = v < 0.5 ? -1 : 1;
                const y = i * h + end * (pull * 160 * (1 - middle) + easeInOut(snap) * H * 0.75);
                if (w > 2 && snap < 1) {
                    ctx.drawImage(from, 0, i * h, W, h, (W - w) / 2 + wobble, y, w, h + 2 + pull * 5);
                }
            }
        },
    },

    noodles: {
        label: "Spaghetti",
        tame: true,
        moves: true,
        time: 1.3,
        lead: 0.65,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const power = Math.sin(t * Math.PI) ** 1.5;
            const image = t < 0.5 ? from : to;
            backdrop(ctx, "#1a1208");
            const rows = 120;
            const h = H / rows;
            for (let i = 0; i < rows; i++) {
                const x = Math.sin(i * 0.21 + t * 13) * 420 * power + Math.sin(i * 0.9 - t * 31) * 190 * power * power;
                const w = W * (1 + 0.7 * power * Math.sin(i * 0.13 + t * 9));
                ctx.drawImage(image, 0, i * h, W, h, x + (W - w) / 2, i * h + Math.sin(i * 0.37 + t * 20) * 60 * power, w, h + 1);
            }
        },
    },

    clones: {
        label: "Clone army",
        tame: true,
        moves: true,
        time: 1.5,
        lead: 0.75,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            backdrop(ctx, "#0d0f16");
            // Zooms out until there is an army of them, and into one that has changed.
            const out = 1 - Math.abs(t - 0.5) * 2;
            const scale = 1 / (1 + 8 * easeInOut(out));
            const w = W * scale;
            const h = H * scale;
            const half = Math.ceil((1 / scale - 1) / 2) + 1;
            for (let y = -half; y <= half; y++) {
                for (let x = -half; x <= half; x++) {
                    const left = W / 2 + (x - 0.5) * w;
                    const top = H / 2 + (y - 0.5) * h;
                    if (left > W || top > H || left + w < 0 || top + h < 0) {
                        continue;
                    }
                    const infected = t > 0.36 + 0.028 * Math.hypot(x, y) + 0.03 * rand(x, y);
                    const dance = out * 0.35 * Math.sin(t * 40 + x * 2 + y * 3);
                    ctx.save();
                    ctx.translate(left + w / 2, top + h / 2);
                    ctx.rotate(dance);
                    ctx.drawImage(infected ? to : from, -w / 2, -h / 2, w + 0.5, h + 0.5);
                    ctx.restore();
                }
            }
        },
    },

    kick: {
        label: "Kicked out",
        moves: true,
        time: 1.3,
        lead: 0.6,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(to, 0, 0);
            const side = index % 2 ? 1 : -1;
            const hit = 0.32;
            const fly = Math.max(0, t - hit);
            if (fly < 0.5) {
                // Squashed by the foot for a moment before it takes off.
                const squash = t > hit - 0.04 && fly < 0.06 ? 0.16 : 0;
                ctx.save();
                ctx.translate(W / 2 + side * fly * 4200, H / 2 - fly * 2600 + fly * fly * 3800);
                ctx.rotate(side * fly * 13);
                ctx.scale((1 - squash) * (1 - fly), (1 + squash * 0.5) * (1 - fly));
                ctx.drawImage(from, -W / 2, -H / 2);
                ctx.restore();
            }
            const reach = t < hit ? easeInOut(t / hit) ** 2 : 1 - easeInOut(clamp01((t - hit - 0.06) / 0.35));
            if (reach > 0) {
                leg(ctx, W / 2 - side * lerp(1500, 330, reach), H * 0.62, side, -0.5 + 0.5 * reach, colors(r, index)[0]);
            }
            const burst = clamp01((t - hit) / 0.22);
            if (burst > 0 && burst < 1) {
                comicStar(ctx, W / 2 - side * 120, H * 0.55, 420 * easeOut(burst), 1 - burst * burst, "BONK!");
            }
        },
    },

    bites: {
        label: "Eaten",
        moves: true,
        time: 1.5,
        lead: 0.8,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(to, 0, 0);
            // Bite after bite, from the top right to the bottom left.
            const bites = 12;
            const eaten = t * (bites + 1.5);
            const places = Array.from({length: bites}, (_, i) => {
                const row = Math.floor(i / 3);
                const x = W * (0.94 - (i % 3) * 0.42) + (rand(i, index) - 0.5) * 90;
                return [row % 2 ? W - x : x, H * (0.1 + row * 0.27) + (rand(i, 2) - 0.5) * 110];
            });
            const next = places[Math.min(Math.floor(eaten), bites - 1)];
            bitten ||= makeCanvas();
            const b = bitten.getContext("2d");
            b.clearRect(0, 0, W, H);
            b.drawImage(from, 0, 0);
            b.save();
            b.globalCompositeOperation = "destination-out";
            places.forEach(([x, y], i) => {
                if (eaten < i + 0.5) {
                    return;
                }
                // One big bite with the marks of the teeth around it.
                circle(b, x, y, 275);
                b.fill();
                for (let k = 0; k < 13; k++) {
                    const a = (k / 13) * Math.PI * 2 + i;
                    circle(b, x + Math.cos(a) * 262, y + Math.sin(a) * 262, 74);
                    b.fill();
                }
            });
            b.restore();
            ctx.drawImage(bitten, 0, 0);
            if (eaten < bites) {
                // Crumbs fall and something is chewing.
                for (let i = 0; i < 14; i++) {
                    const p = cycle(eaten + 0.5);
                    ctx.fillStyle = colors(r, index)[i % 4];
                    const size = 8 + rand(i, 5) * 20;
                    ctx.fillRect(next[0] + (rand(i, 6) - 0.5) * 480, next[1] + rand(i, 7) * 160 + p * p * 520, size, size);
                }
                teeth(ctx, next[0], next[1], 330, Math.abs(Math.cos(eaten * Math.PI)));
            }
        },
    },

    blink: {
        label: "It's watching you",
        time: 1.6,
        lead: 0.65,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(t < 0.5 ? from : to, 0, 0);
            // Two lids close over the slide. In between an eye looks at you.
            const closed = clamp01(Math.min(t / 0.22, (1 - t) / 0.22));
            const skin = colors(r, index)[0];
            const open = t > 0.3 && t < 0.7 ? Math.sin(((t - 0.3) / 0.4) * Math.PI) ** 0.5 : 0;
            const bend = (part) => {
                ctx.beginPath();
                ctx.moveTo(-10, part * (H / 2 + 60) + H / 2);
                ctx.lineTo(-10, H / 2 + part * lerp(H / 2 + 60, 0, closed));
                ctx.quadraticCurveTo(W / 2, H / 2 + part * lerp(H / 2 + 500, 230 * open, closed), W + 10, H / 2 + part * lerp(H / 2 + 60, 0, closed));
                ctx.lineTo(W + 10, part * (H / 2 + 60) + H / 2);
                ctx.closePath();
            };
            if (open > 0) {
                ctx.fillStyle = "#fdfdf8";
                ctx.fillRect(0, H / 2 - 260, W, 520);
                const look = Math.sin(t * 22) * 210;
                ctx.strokeStyle = "rgba(220, 40, 40, 0.5)";
                ctx.lineWidth = 4;
                for (let i = 0; i < 16; i++) {
                    const left = i % 2 ? -10 : W + 10;
                    ctx.beginPath();
                    ctx.moveTo(left, H / 2 + (rand(i, 1) - 0.5) * 240);
                    ctx.quadraticCurveTo(lerp(left, W / 2, 0.3), H / 2 + (rand(i, 2) - 0.5) * 300, lerp(left, W / 2, 0.45 + rand(i, 4) * 0.2), H / 2 + (rand(i, 3) - 0.5) * 160);
                    ctx.stroke();
                }
                [[200, colors(r, index)[2]], [98, "#0b0b10"]].forEach(([size, color]) => {
                    circle(ctx, W / 2 + look, H / 2, size);
                    ctx.fillStyle = color;
                    ctx.fill();
                });
                circle(ctx, W / 2 + look - 50, H / 2 - 60, 34);
                ctx.fillStyle = "#ffffff";
                ctx.fill();
            }
            for (const part of [-1, 1]) {
                bend(part);
                ctx.fillStyle = skin;
                ctx.fill();
                ctx.strokeStyle = "#15131a";
                ctx.lineWidth = 16;
                ctx.stroke();
            }
            // Lashes on the upper lid.
            ctx.lineWidth = 18;
            ctx.lineCap = "round";
            for (let i = 1; i < 10; i++) {
                const u = i / 10;
                const edge = H / 2 - lerp(H / 2 + 60 + 880 * u * (1 - u), 460 * open * u * (1 - u), closed);
                ctx.beginPath();
                ctx.moveTo(u * W, edge);
                ctx.lineTo(u * W + (u - 0.5) * 150, edge - 120);
                ctx.stroke();
            }
        },
    },

    buffering: {
        label: "Bad internet",
        time: 2,
        lead: 0.7,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            // The quality drops, it loads forever, and gets better again.
            const image = t < 0.5 ? from : to;
            const quality = Math.max(0, Math.abs(t - 0.5) * 2 - 0.1) / 0.9;
            const steps = [10, 18, 32, 60, 120, W];
            const w = steps[Math.min(Math.floor(quality * steps.length), steps.length - 1)];
            if (w === W) {
                ctx.drawImage(image, 0, 0);
            } else {
                const h = Math.round((w * H) / W);
                const small = r.bufA.getContext("2d");
                small.save();
                small.setTransform(1, 0, 0, 1, 0, 0);
                small.globalAlpha = 1;
                small.globalCompositeOperation = "source-over";
                small.drawImage(image, 0, 0, w, h);
                small.restore();
                ctx.imageSmoothingEnabled = false;
                ctx.drawImage(r.bufA, 0, 0, w, h, 0, 0, W, H);
                ctx.imageSmoothingEnabled = true;
            }
            const shown = clamp01(Math.min((t - 0.15) / 0.08, (0.85 - t) / 0.08));
            if (shown > 0) {
                ctx.globalAlpha = shown;
                ctx.fillStyle = "rgba(0, 0, 0, 0.5)";
                ctx.fillRect(0, 0, W, H);
                for (let i = 0; i < 12; i++) {
                    const a = (i / 12) * Math.PI * 2;
                    ctx.globalAlpha = shown * (0.15 + 0.85 * cycle(i / 12 - Math.floor(t * 26) / 12));
                    circle(ctx, W / 2 + Math.cos(a) * 130, H / 2 + Math.sin(a) * 130, 22);
                    ctx.fillStyle = "#ffffff";
                    ctx.fill();
                }
                ctx.globalAlpha = shown;
                // It gets stuck at 99%, like always.
                const percent = t < 0.5 ? Math.min(99, Math.floor((t - 0.15) * 420)) : t < 0.74 ? 99 : 100;
                r.text(ctx, `${percent}%`, W / 2, H / 2 + 4, {size: 70, color: "#ffffff", align: "center", baseline: "middle"});
                r.text(ctx, "Buffering…", W / 2, H / 2 + 220, {size: 64, color: "#ffffff", align: "center"});
                ctx.globalAlpha = 1;
            }
        },
    },

    crash: {
        label: "Crash",
        time: 2.4,
        lead: 0.4,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            if (t < 0.12) {
                // It freezes and drags ghost windows behind it.
                for (let i = 0; i <= Math.floor(t * 80); i++) {
                    ctx.drawImage(from, i * 22, i * 34);
                }
                return;
            }
            if (t > 0.86) {
                ctx.drawImage(to, 0, 0);
                // It starts up again like an old screen.
                const p = easeOut((t - 0.86) / 0.14);
                ctx.fillStyle = "#000000";
                ctx.fillRect(0, 0, W, (H / 2) * (1 - p));
                ctx.fillRect(0, H / 2 + (H / 2) * p, W, H);
                return;
            }
            ctx.fillStyle = "#0a64c8";
            ctx.fillRect(0, 0, W, H);
            const x = 110;
            const white = {color: "#ffffff", maxWidth: W - 2 * x, balance: false};
            r.text(ctx, ":(", x, 330, {...white, size: 280});
            const y = r.text(ctx, "Your Wrapped ran into a problem and needs to touch grass.", x, 720, {...white, size: 62, maxLines: 4, lineHeight: 1.2});
            const percent = Math.min(100, Math.floor(clamp01((t - 0.16) / 0.5) ** 2 * 69) + (t > 0.72 ? 31 : 0));
            r.text(ctx, `${percent}% complete`, x, y + 60, {...white, size: 62});
            // A code that leads nowhere.
            const size = 14;
            ctx.fillStyle = "#ffffff";
            ctx.fillRect(x, y + 220, size * 23, size * 23);
            ctx.fillStyle = "#0a64c8";
            for (let i = 0; i < 21; i++) {
                for (let k = 0; k < 21; k++) {
                    const corner = (i < 7 && k < 7) || (i < 7 && k > 13) || (i > 13 && k < 7);
                    const [a, b] = [i > 13 ? i - 14 : i, k > 13 ? k - 14 : k];
                    const ring = Math.max(Math.abs(a - 3), Math.abs(b - 3));
                    if (corner ? ring !== 2 : rand(i, k, 3) > 0.5) {
                        ctx.fillRect(x + (k + 1) * size, y + 220 + (i + 1) * size, size + 0.5, size + 0.5);
                    }
                }
            }
            r.text(ctx, "Stop code: SKIPPED TOO MANY RAID HOURS", x + size * 23 + 40, y + 230, {...white, size: 40, maxWidth: W - 2 * x - size * 23 - 40, maxLines: 5, lineHeight: 1.25});
        },
    },

    // A different ball every time, or always the same one.
    gotcha: caught({slides, backdrop}, "Gotcha (any ball)"),
    ...Object.fromEntries(Object.entries(BALLS).map(([key, {label}]) => ["ball-" + key, {...caught({slides, backdrop}, label, key), ball: true}])),

    popups: {
        label: "Pop-up ads",
        time: 2.4,
        lead: 0.6,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(t < 0.6 ? from : to, 0, 0);
            const ads = [
                ["FREE RAID PASSES!!!", "Click here, this is totally real"],
                ["CONGRATULATIONS!", "You are the 1,000,000th trainer"],
                ["WARNING", "Your PC has 47 shinies"],
                ["Doctors hate this trainer", "One weird trick to catch them all"],
                ["Your storage is full", "Buy more storage for your storage"],
                ["Download more RAM", "Remote Access Mons"],
                ["Are you sure?", "Really sure? Like, really really?"],
            ];
            const count = 30;
            for (let i = 0; i < count; i++) {
                // They pile up faster and faster, and close in the same order.
                const opens = 0.04 + 0.5 * Math.sqrt(i / count);
                const closes = 0.64 + 0.3 * (i / count);
                if (t < opens || t > closes) {
                    continue;
                }
                const size = easeOutBack(clamp01((t - opens) / 0.03));
                const [title, text] = ads[(i * 3 + index) % ads.length];
                const w = 560 + rand(i, 1, index) * 220;
                const h = 270 + rand(i, 2, index) * 110;
                // The first ones are in view, the last ones fill what is left.
                const x = W * (0.5 + (rand(i, 3, index) - 0.5) * 0.95);
                const y = H * (((i * 0.382 + 0.1) % 1) * 0.94 + 0.03);
                ctx.save();
                ctx.translate(x, y);
                ctx.scale(size, size);
                popup(r, ctx, w, h, title, text, i);
                ctx.restore();
            }
        },
    },

    captcha: {
        label: "Captcha",
        time: 2.8,
        lead: 0.5,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(t < 0.84 ? from : to, 0, 0);
            const shown = clamp01(Math.min(t / 0.07, (1 - t) / 0.1));
            ctx.fillStyle = `rgba(0, 0, 0, ${0.55 * shown})`;
            ctx.fillRect(0, 0, W, H);
            const w = 840;
            const x = (W - w) / 2;
            const cell = (w - 60) / 3;
            const h = 250 + w - 30 + 130;
            const y = (H - h) / 2 + (1 - easeOut(shown)) * H * 0.8;
            ctx.fillStyle = "#ffffff";
            roundRect(ctx, x, y, w, h, 12);
            ctx.fill();
            ctx.fillStyle = "#3b78e7";
            ctx.fillRect(x + 20, y + 20, w - 40, 215);
            const white = {color: "#ffffff", maxWidth: w - 110};
            r.text(ctx, "Select all squares with", x + 52, y + 48, {...white, size: 42});
            r.text(ctx, ["touched grass", "rare candy", "a legendary"][index % 3], x + 52, y + 104, {...white, size: 84});
            for (let i = 0; i < 9; i++) {
                const cx = x + 20 + (i % 3) * (cell + 10);
                const cy = y + 250 + Math.floor(i / 3) * (cell + 10);
                // Five of them get clicked, whatever is on them.
                const order = [4, 0, 5, 7, 2].indexOf((i * 2 + index) % 9);
                const picked = order >= 0 ? clamp01((t - 0.18 - order * 0.1) / 0.04) : 0;
                const inset = picked * 26;
                ctx.drawImage(from, (i % 3) * (W / 3), 300 + Math.floor(i / 3) * (W / 3), W / 3, W / 3, cx + inset, cy + inset, cell - 2 * inset, cell - 2 * inset);
                if (picked > 0) {
                    circle(ctx, cx + 34, cy + 34, 32 * picked);
                    ctx.fillStyle = "#3b78e7";
                    ctx.fill();
                    tick(ctx, cx + 34, cy + 34, 15 * picked, "#ffffff", 8);
                }
            }
            const done = t > 0.74;
            ctx.fillStyle = done ? "#1e9e4a" : "#3b78e7";
            roundRect(ctx, x + w - 330, y + h - 108, 310, 88, 8);
            ctx.fill();
            r.text(ctx, done ? "Human" : "Verify", x + w - 175, y + h - 62, {size: 44, color: "#ffffff", align: "center", baseline: "middle", maxWidth: 280});
            r.text(ctx, done ? "Not a spoofer. Probably." : "Are you a spoofer?", x + 30, y + h - 62, {size: 34, color: "#555555", baseline: "middle", maxWidth: w - 390});
        },
    },

    ufo: {
        label: "Abducted",
        moves: true,
        time: 2.2,
        lead: 0.7,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            backdrop(ctx, "#0c1026");
            // It comes, takes the old slide, leaves the new one, and goes.
            const arrive = easeOutBack(clamp01(t / 0.16));
            const leave = clamp01((t - 0.9) / 0.1) ** 2;
            const x = W / 2 + Math.sin(t * 16) * 46 + leave * 1500;
            const y = lerp(-320, 270, arrive) - leave * 500;
            const up = easeInOut(clamp01((t - 0.18) / 0.32));
            const down = easeInOut(clamp01((t - 0.54) / 0.34));
            const carry = (image, p, spin) => {
                const size = 1 - p;
                if (size <= 0.01) {
                    return;
                }
                ctx.save();
                ctx.translate(lerp(W / 2, x, p), lerp(H / 2, y + 60, p));
                ctx.rotate(spin * p + Math.sin(t * 30) * 0.06 * Math.sin(p * Math.PI));
                ctx.scale(size, size);
                ctx.drawImage(image, -W / 2, -H / 2);
                ctx.restore();
            };
            if (down > 0) {
                carry(to, 1 - down, -4);
            } else {
                carry(from, up, 4);
            }
            const beam = clamp01(Math.min((t - 0.14) / 0.06, (0.9 - t) / 0.05));
            if (beam > 0) {
                const g = ctx.createLinearGradient(0, y, 0, H);
                g.addColorStop(0, `rgba(170, 255, 190, ${0.65 * beam})`);
                g.addColorStop(1, `rgba(170, 255, 190, ${0.12 * beam})`);
                ctx.fillStyle = g;
                ctx.beginPath();
                [[-120, 60], [120, 60], [620, H], [-620, H]].forEach(([dx, dy], i) => ctx.lineTo(x + dx, i < 2 ? y + dy : dy));
                ctx.fill();
            }
            saucer(ctx, x, y, t, leave * 0.5 + Math.sin(t * 16) * 0.06);
        },
    },

    cat: {
        label: "Greedy cat",
        moves: true,
        time: 2,
        lead: 0.7,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(to, 0, 0);
            const side = index % 2 ? 1 : -1;
            // Two careful pushes to see what happens, then the real one.
            const push = 150 * easeOut(clamp01((t - 0.14) / 0.06)) + 170 * easeOut(clamp01((t - 0.34) / 0.06)) + 420 * easeOut(clamp01((t - 0.56) / 0.08));
            const fall = Math.max(0, t - 0.6);
            if (fall < 0.36) {
                ctx.save();
                ctx.translate(W / 2 + side * (push + fall * 900), H / 2 + fall * fall * 19000);
                ctx.rotate(side * (push * 0.0002 + fall * 3.2));
                ctx.drawImage(from, -W / 2, -H / 2);
                ctx.restore();
            }
            // The paw waits at the edge, strikes and goes back.
            const strike = Math.max(...[0.17, 0.37, 0.6].map((at) => 1 - clamp01(Math.abs(t - at) / 0.1)));
            const here = clamp01(Math.min(t / 0.08, (0.86 - t) / 0.14));
            if (here > 0) {
                const edge = side > 0 ? 0 : W;
                const reach = lerp(-260, 60, here) + strike * 170 + push * 0.75;
                paw(ctx, edge + side * reach, H * 0.56 - strike * 30, side, 0.16 - strike * 0.22, "#f7e6b4");
            }
            if (t > 0.74) {
                // It doesn't regret anything.
                const look = easeOut(clamp01((t - 0.74) / 0.08)) * (1 - easeInOut(clamp01((t - 0.92) / 0.08)));
                catFace(ctx, W / 2, H + 330 - look * 560, 300, "#f7e6b4", t);
            }
        },
    },

    shredder: {
        label: "Shredder",
        moves: true,
        time: 2,
        lead: 0.6,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            backdrop(ctx, "#d9dde2");
            const feed = easeInOut(clamp01((t - 0.1) / 0.66)) * H;
            const slot = lerp(H + 160, H * 0.56, easeOut(clamp01(t / 0.12))) + easeInOut(clamp01((t - 0.8) / 0.2)) * H * 0.7;
            const shake = t > 0.1 && t < 0.76 ? Math.sin(t * 190) * 5 : 0;
            // The next slide is right behind the old one.
            ctx.save();
            ctx.beginPath();
            ctx.rect(0, 0, W, slot);
            ctx.clip();
            ctx.drawImage(from, shake, feed);
            ctx.drawImage(to, shake * (t < 0.76 ? 1 : 0), feed - H);
            ctx.restore();
            // What went through comes out in strips.
            const strips = 30;
            const w = W / strips;
            for (let i = 0; i < strips; i++) {
                // The part of the old slide that is below the slot.
                const top = Math.max(0, slot - feed);
                const length = H - top;
                if (length <= 0 || feed < 1) {
                    continue;
                }
                const drop = Math.max(0, t - 0.7 - rand(i, 4) * 0.06) ** 2 * 26000;
                const rows = 8;
                for (let k = 0; k < rows; k++) {
                    const sy = top + (k / rows) * length;
                    const y = sy + feed + drop;
                    if (y > H || y + length / rows < slot) {
                        continue;
                    }
                    const away = (y - slot) / H;
                    const sway = Math.sin(i * 2.1 + y / 130 + t * 12) * 46 * away + (i - strips / 2) * away * 16;
                    ctx.drawImage(from, i * w, sy, w, length / rows, i * w + sway, y, w * 0.72, length / rows + 2);
                }
            }
            machine(r, ctx, slot, shake);
        },
    },

    ad: {
        label: "PokéCoins ad",
        time: 3,
        lead: 0.4,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            if (t < 0.05 || t > 0.94) {
                ctx.drawImage(t < 0.5 ? from : to, 0, 0);
                return;
            }
            const g = ctx.createLinearGradient(0, 0, W, H);
            g.addColorStop(0, "#5b2bd6");
            g.addColorStop(1, "#e0338f");
            ctx.fillStyle = g;
            ctx.fillRect(0, 0, W, H);
            // Rays that turn, because every bad ad has them.
            ctx.save();
            ctx.translate(W / 2, H * 0.43);
            ctx.rotate(t * 2);
            ctx.fillStyle = "rgba(255, 220, 90, 0.2)";
            for (let i = 0; i < 12; i++) {
                ctx.rotate(Math.PI / 6);
                ctx.beginPath();
                [[0, 0], [-190, -1700], [190, -1700]].forEach(([x, y]) => ctx.lineTo(x, y));
                ctx.fill();
            }
            ctx.restore();
            // It rains coins, and one of them is huge.
            for (let i = 0; i < 26; i++) {
                const size = 30 + rand(i, 2) * 46;
                coin(ctx, rand(i, 1) * W, cycle(rand(i, 3) + t * (1.2 + rand(i, 4))) * (H + 300) - 150, size, t * 14 + i);
            }
            const beat = 1 + 0.05 * Math.sin(t * 60);
            coin(ctx, W / 2, H * 0.43, 215 * beat, t * 9);
            const [big, small] = [
                ["FREE PokéCoins!!!", "Just hold this gym until spring."],
                ["Get rich with PokéCoins!", "50 a day. Retire in only 4,000 years."],
                ["0 PokéCoins left!", "Your wallet wants to battle."],
            ][index % 3];
            ctx.save();
            ctx.translate(W / 2, H * 0.1);
            ctx.rotate(-0.05);
            ctx.scale(beat, beat);
            r.text(ctx, big, 0, 30, {size: 150, color: "#ffffff", align: "center", maxWidth: 900, maxLines: 2, lineHeight: 1.02});
            ctx.restore();
            r.text(ctx, small, W / 2, H * 0.585, {size: 60, color: "#ffffff", align: "center", maxWidth: 880, maxLines: 2});
            ctx.fillStyle = "#ffd23f";
            roundRect(ctx, W / 2 - 290, H * 0.7, 580, 140, 70);
            ctx.fill();
            r.text(ctx, "Take my money", W / 2, H * 0.7 + 72, {size: 60, color: "#4a1fb8", align: "center", baseline: "middle", maxWidth: 500});
            r.text(ctx, "Ad", 60, 90, {size: 44, color: "#ffffff"});
            r.text(ctx, "Not a real offer. May contain grass.", 50, H - 110, {size: 32, color: "rgba(255, 255, 255, 0.8)", maxWidth: W - 100, maxLines: 2});

            // The button that everybody is waiting for.
            const left = Math.ceil(5 - ((t - 0.05) / 0.72) * 5);
            const ready = left <= 0;
            ctx.fillStyle = "rgba(0, 0, 0, 0.72)";
            ctx.fillRect(W - 430, H - 300, 430, 120);
            r.text(ctx, ready ? "Skip ad >>" : `Skip in ${left}`, W - 215, H - 239, {size: 52, color: "#ffffff", align: "center", baseline: "middle", maxWidth: 380});
            if (ready) {
                const p = easeOut(clamp01((t - 0.78) / 0.1));
                pointer(ctx, lerp(W * 0.4, W - 190, p), lerp(H * 0.6, H - 225, p), t > 0.9 ? 0.8 : 1);
            }
            ctx.fillStyle = "#ffd23f";
            ctx.fillRect(0, H - 14, W * clamp01((t - 0.05) / 0.89), 14);
        },
    },
});

// leg draws a leg with a big boot that comes from the side. side is the direction of the kick.
function leg(ctx, x, y, side, angle, color) {
    ctx.save();
    ctx.translate(x, y);
    ctx.scale(side, 1);
    ctx.rotate(angle * 0.6);
    ctx.lineJoin = "round";
    ctx.strokeStyle = "#15131a";
    ctx.lineWidth = 14;
    ctx.fillStyle = color;
    roundRect(ctx, -1500, -110, 1420, 220, 60);
    ctx.fill();
    ctx.stroke();
    ctx.fillStyle = "#6b4226";
    ctx.beginPath();
    [[-150, -140], [60, -150], [80, 150]].forEach(([px, py]) => ctx.lineTo(px, py));
    ctx.quadraticCurveTo(120, 330, 30, 330);
    ctx.lineTo(-90, 330);
    ctx.quadraticCurveTo(-110, 180, -170, 140);
    ctx.closePath();
    ctx.fill();
    ctx.stroke();
    ctx.fillStyle = "#2a1a10";
    roundRect(ctx, 66, -160, 56, 500, 22);
    ctx.fill();
    ctx.stroke();
    ctx.restore();
}

function comicStar(ctx, x, y, size, strength, word) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(-0.15);
    ctx.globalAlpha *= clamp01(strength);
    for (const [scale, color] of [[1.12, "#15131a"], [1, "#ffd23f"], [0.72, "#ffffff"]]) {
        ctx.beginPath();
        for (let i = 0; i < 24; i++) {
            const a = (i / 24) * Math.PI * 2;
            const d = size * scale * (i % 2 ? 0.66 : 0.9 + 0.2 * rand(i, 8));
            ctx.lineTo(Math.cos(a) * d, Math.sin(a) * d);
        }
        ctx.closePath();
        ctx.fillStyle = color;
        ctx.fill();
    }
    ctx.font = `900 ${Math.max(size * 0.36, 1)}px Impact, "Arial Black", sans-serif`;
    ctx.textAlign = "center";
    ctx.textBaseline = "middle";
    ctx.fillStyle = "#e0281b";
    ctx.fillText(word, 0, 0);
    ctx.restore();
}

// teeth draws a floating set of teeth. open goes from 0 to 1.
function teeth(ctx, x, y, size, open) {
    ctx.save();
    ctx.translate(x, y);
    ctx.lineJoin = "round";
    for (const part of [-1, 1]) {
        ctx.save();
        ctx.scale(1, part);
        ctx.translate(0, 20 + open * size * 0.42);
        ctx.fillStyle = "#e8607a";
        ctx.strokeStyle = "#15131a";
        ctx.lineWidth = 10;
        roundRect(ctx, -size * 0.75, size * 0.14, size * 1.5, size * 0.34, 50);
        ctx.fill();
        ctx.stroke();
        ctx.fillStyle = "#ffffff";
        ctx.lineWidth = 6;
        for (let i = 0; i < 6; i++) {
            roundRect(ctx, -size * 0.69 + i * size * 0.23, -size * 0.06, size * 0.22, size * 0.3, 18);
            ctx.fill();
            ctx.stroke();
        }
        ctx.restore();
    }
    ctx.restore();
}

function tick(ctx, x, y, size, color, width) {
    ctx.beginPath();
    [[-1, 0], [-0.25, 0.75], [1, -0.7]].forEach(([dx, dy]) => ctx.lineTo(x + dx * size, y + dy * size));
    ctx.strokeStyle = color;
    ctx.lineWidth = width;
    ctx.lineCap = "round";
    ctx.lineJoin = "round";
    ctx.stroke();
}

export function drawBall(ctx, x, y, size, tilt, {top, bottom = "#fbfbf8", band = "#1b1a20", mark}, open) {
    if (size <= 1) {
        return;
    }
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(tilt);
    ctx.scale(size, size);
    if (open) {
        const g = ctx.createRadialGradient(0, 0, 0, 0, 0, 2);
        g.addColorStop(0, "rgba(255, 255, 255, 0.95)");
        g.addColorStop(1, "rgba(255, 255, 255, 0)");
        ctx.fillStyle = g;
        circle(ctx, 0, 0, 2);
        ctx.fill();
    }
    ctx.save();
    circle(ctx, 0, 0, 1);
    ctx.clip();
    ctx.fillStyle = bottom;
    ctx.fillRect(-1, -1, 2, 2);
    ctx.fillStyle = top;
    ctx.fillRect(-1, -1, 2, 1);
    mark?.(ctx);
    // Light from the upper left.
    const light = ctx.createRadialGradient(-0.4, -0.5, 0.05, 0, 0, 1.15);
    light.addColorStop(0, "rgba(255, 255, 255, 0.5)");
    light.addColorStop(0.35, "rgba(255, 255, 255, 0)");
    light.addColorStop(0.7, "rgba(0, 0, 0, 0)");
    light.addColorStop(1, "rgba(0, 0, 0, 0.35)");
    ctx.fillStyle = light;
    ctx.fillRect(-1, -1, 2, 2);
    ctx.fillStyle = band;
    ctx.fillRect(-1, -0.075, 2, 0.15);
    ctx.restore();
    ctx.strokeStyle = "#1b1a20";
    ctx.lineWidth = 0.07;
    circle(ctx, 0, 0, 1);
    ctx.stroke();
    for (const [radius, color] of [[0.3, band], [0.2, "#ffffff"]]) {
        circle(ctx, 0, 0, radius);
        ctx.fillStyle = color;
        ctx.fill();
    }
    ctx.lineWidth = 0.03;
    circle(ctx, 0, 0, 0.12);
    ctx.stroke();
    ctx.restore();
}

// popup draws an old window with an ad.
function popup(r, ctx, w, h, title, text, i) {
    ctx.fillStyle = "rgba(0, 0, 0, 0.35)";
    ctx.fillRect(-w / 2 + 12, -h / 2 + 12, w, h);
    ctx.fillStyle = "#d6d3ce";
    ctx.fillRect(-w / 2, -h / 2, w, h);
    ctx.strokeStyle = "#ffffff";
    ctx.lineWidth = 5;
    ctx.strokeRect(-w / 2 + 3, -h / 2 + 3, w - 6, h - 6);
    const g = ctx.createLinearGradient(-w / 2, 0, w / 2, 0);
    g.addColorStop(0, "#0a246a");
    g.addColorStop(1, "#a6caf0");
    ctx.fillStyle = g;
    ctx.fillRect(-w / 2 + 10, -h / 2 + 10, w - 20, 52);
    ctx.fillStyle = "#d6d3ce";
    ctx.fillRect(w / 2 - 60, -h / 2 + 16, 42, 40);
    ctx.strokeStyle = "#15131a";
    ctx.beginPath();
    [[-50, 26], [-28, 46], [-28, 26], [-50, 46]].forEach(([dx, dy], k) => (k % 2 ? ctx.lineTo(w / 2 + dx, -h / 2 + dy) : ctx.moveTo(w / 2 + dx, -h / 2 + dy)));
    ctx.stroke();
    const color = ["#c4161c", "#0a246a", "#0b7a2a", "#8a1ba0"][i % 4];
    const y = r.text(ctx, title, 0, -h / 2 + 84, {size: 52, color, align: "center", maxWidth: w - 60, minSize: 24});
    r.text(ctx, text, 0, y + 10, {size: 30, color: "#222222", align: "center", maxWidth: w - 60, maxLines: 2, minSize: 18});
    ctx.fillStyle = "#f2f0ec";
    ctx.strokeStyle = "#55524c";
    ctx.lineWidth = 3;
    ctx.fillRect(-90, h / 2 - 72, 180, 52);
    ctx.strokeRect(-90, h / 2 - 72, 180, 52);
    r.text(ctx, "OK", 0, h / 2 - 45, {size: 30, color: "#222222", align: "center", baseline: "middle"});
}

function saucer(ctx, x, y, t, tilt) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(tilt);
    ctx.lineWidth = 10;
    ctx.strokeStyle = "#15131a";
    ctx.fillStyle = "rgba(170, 230, 255, 0.9)";
    ctx.beginPath();
    ctx.ellipse(0, -50, 150, 150, 0, Math.PI, 0);
    ctx.closePath();
    ctx.fill();
    ctx.stroke();
    // The pilot.
    ctx.fillStyle = "#7bd65a";
    ctx.beginPath();
    ctx.ellipse(0, -92, 46, 58, 0, 0, Math.PI * 2);
    ctx.fill();
    ctx.fillStyle = "#15131a";
    for (const side of [-1, 1]) {
        ctx.beginPath();
        ctx.ellipse(side * 19, -98, 11, 19, side * 0.5, 0, Math.PI * 2);
        ctx.fill();
    }
    ctx.fillStyle = "#9aa6b8";
    ctx.beginPath();
    ctx.ellipse(0, 0, 340, 82, 0, 0, Math.PI * 2);
    ctx.fill();
    ctx.stroke();
    for (let i = 0; i < 7; i++) {
        circle(ctx, -240 + i * 80, 8 + 22 * Math.cos((i - 3) * 0.42), 18);
        ctx.fillStyle = (Math.floor(t * 30) + i) % 2 ? "#ffd23f" : "#ff5a5a";
        ctx.fill();
    }
    ctx.restore();
}

// paw draws a cat's arm that comes from the side, with its claws out.
function paw(ctx, x, y, side, angle, color) {
    ctx.save();
    ctx.translate(x, y);
    ctx.scale(side, 1);
    ctx.rotate(angle);
    ctx.lineWidth = 12;
    ctx.lineJoin = "round";
    ctx.strokeStyle = "#15131a";
    ctx.fillStyle = color;
    roundRect(ctx, -1400, -80, 1420, 160, 76);
    ctx.fill();
    ctx.stroke();
    ctx.fillStyle = "#ffffff";
    for (const [dx, dy, turn] of [[118, -84, -0.35], [160, 0, 0], [118, 84, 0.35]]) {
        ctx.save();
        ctx.translate(dx - 14, dy);
        ctx.rotate(turn);
        ctx.beginPath();
        [[-10, -19], [66, 4], [-10, 19]].forEach(([px, py]) => ctx.lineTo(px, py));
        ctx.closePath();
        ctx.fill();
        ctx.stroke();
        ctx.restore();
    }
    ctx.fillStyle = color;
    for (const [dx, dy, size] of [[-20, 0, 122], [66, -76, 54], [100, 0, 56], [66, 76, 54]]) {
        circle(ctx, dx, dy, size);
        ctx.fill();
        ctx.stroke();
    }
    circle(ctx, -20, 0, 114);
    ctx.fill();
    ctx.fillStyle = "#c98a4b";
    for (const [dx, dy, size] of [[-14, 0, 50], [68, -76, 22], [104, 0, 24], [68, 76, 22]]) {
        circle(ctx, dx, dy, size);
        ctx.fill();
    }
    ctx.restore();
}

// catFace draws a cat that only thinks about coins.
function catFace(ctx, x, y, size, color, t) {
    ctx.save();
    ctx.translate(x, y);
    ctx.lineWidth = 12;
    ctx.lineJoin = "round";
    ctx.lineCap = "round";
    ctx.strokeStyle = "#15131a";
    // Dark ears with a light inside.
    for (const side of [-1, 1]) {
        for (const [scale, fill] of [[1, "#3a302b"], [0.55, "#e8a7a0"]]) {
            ctx.save();
            ctx.translate(side * size * 0.72, -size * 0.62);
            ctx.rotate(side * 0.32);
            ctx.scale(scale, scale);
            ctx.beginPath();
            [[-0.34, 0.2], [0, -0.66], [0.34, 0.2]].forEach(([dx, dy]) => ctx.lineTo(dx * size, dy * size));
            ctx.closePath();
            ctx.fillStyle = fill;
            ctx.fill();
            if (scale === 1) {
                ctx.stroke();
            }
            ctx.restore();
        }
    }
    // Three hairs between them and whiskers at the sides.
    for (const k of [-1, 0, 1]) {
        ctx.beginPath();
        ctx.moveTo(k * size * 0.08, -size * 0.7);
        ctx.quadraticCurveTo(k * size * 0.14, -size * 0.95, k * size * 0.3, -size * (1.08 - Math.abs(k) * 0.08));
        ctx.stroke();
    }
    for (const side of [-1, 1]) {
        for (const k of [-1, 1]) {
            ctx.beginPath();
            ctx.moveTo(side * size * 0.9, size * (0.16 + k * 0.1));
            ctx.lineTo(side * size * 1.36, size * (0.12 + k * 0.2));
            ctx.stroke();
        }
    }
    // A wide head.
    ctx.beginPath();
    ctx.ellipse(0, 0, size * 1.06, size * 0.8, 0, 0, Math.PI * 2);
    ctx.fillStyle = color;
    ctx.fill();
    ctx.stroke();
    for (const side of [-1, 1]) {
        ctx.save();
        ctx.translate(side * size * 0.42, -size * 0.06);
        ctx.rotate(side * 0.12);
        ctx.beginPath();
        ctx.ellipse(0, 0, size * 0.21, size * 0.27, 0, 0, Math.PI * 2);
        ctx.fillStyle = "#ffffff";
        ctx.fill();
        ctx.stroke();
        ctx.beginPath();
        ctx.ellipse(Math.sin(t * 50) * size * 0.04, size * 0.02, size * 0.05, size * 0.19, 0, 0, Math.PI * 2);
        ctx.fillStyle = "#15131a";
        ctx.fill();
        // Sly lids.
        ctx.beginPath();
        [[-0.26, -0.3], [0.26, -0.3], [0.26, -0.12 - side * 0.05], [-0.26, -0.12 + side * 0.05]].forEach(([dx, dy]) => ctx.lineTo(dx * size, dy * size));
        ctx.closePath();
        ctx.fillStyle = color;
        ctx.fill();
        ctx.beginPath();
        ctx.moveTo(-0.23 * size, (-0.12 + side * 0.05) * size);
        ctx.lineTo(0.23 * size, (-0.12 - side * 0.05) * size);
        ctx.stroke();
        ctx.restore();
    }
    // The grin, with two fangs.
    ctx.beginPath();
    ctx.moveTo(-size * 0.4, size * 0.3);
    ctx.quadraticCurveTo(0, size * 0.42, size * 0.4, size * 0.3);
    ctx.quadraticCurveTo(size * 0.24, size * 0.66, 0, size * 0.66);
    ctx.quadraticCurveTo(-size * 0.24, size * 0.66, -size * 0.4, size * 0.3);
    ctx.closePath();
    ctx.fillStyle = "#8f2f3c";
    ctx.fill();
    ctx.stroke();
    ctx.fillStyle = "#ffffff";
    for (const side of [-1, 1]) {
        ctx.beginPath();
        [[0.16, 0.345], [0.28, 0.325], [0.21, 0.47]].forEach(([dx, dy]) => ctx.lineTo(side * dx * size, dy * size));
        ctx.closePath();
        ctx.fill();
    }
    // Its most valuable possession.
    ctx.save();
    ctx.translate(0, -size * 0.5);
    ctx.scale(0.72, 1);
    coin(ctx, 0, 0, size * 0.3, 0);
    circle(ctx, 0, 0, size * 0.3);
    ctx.stroke();
    ctx.restore();
    ctx.restore();
}

function machine(r, ctx, y, shake) {
    ctx.save();
    ctx.translate(shake, 0);
    ctx.fillStyle = "#2b2f38";
    roundRect(ctx, -30, y - 90, W + 60, 200, 34);
    ctx.fill();
    ctx.fillStyle = "#3d434f";
    roundRect(ctx, -30, y - 90, W + 60, 70, 34);
    ctx.fill();
    ctx.fillStyle = "#0c0d11";
    ctx.fillRect(24, y - 62, W - 48, 18);
    circle(ctx, W - 100, y + 45, 20);
    ctx.fillStyle = "#4cd964";
    ctx.fill();
    r.text(ctx, "Evidence-O-Matic 3000", 70, y + 46, {size: 44, color: "#c9ced8", baseline: "middle", maxWidth: 760});
    ctx.restore();
}

// coin draws a spinning gold coin with our campfire on it.
function coin(ctx, x, y, size, turn) {
    const width = Math.max(Math.abs(Math.cos(turn)), 0.08);
    ctx.save();
    ctx.translate(x, y);
    // The edge shows while it turns.
    ctx.fillStyle = "#b9770e";
    ctx.beginPath();
    ctx.ellipse(Math.sin(turn) * size * 0.14, 0, size * width, size, 0, 0, Math.PI * 2);
    ctx.fill();
    ctx.scale(width, 1);
    const g = ctx.createLinearGradient(-size, -size, size, size);
    g.addColorStop(0, "#fff3a8");
    g.addColorStop(0.45, "#ffcf33");
    g.addColorStop(1, "#e89a12");
    circle(ctx, 0, 0, size);
    ctx.fillStyle = g;
    ctx.fill();
    circle(ctx, 0, 0, size * 0.78);
    ctx.strokeStyle = "#c9820f";
    ctx.lineWidth = size * 0.07;
    ctx.stroke();
    flame(ctx, 0, -size * 0.03, size * 1.02);
    ctx.fillStyle = "#c9820f";
    ctx.fill();
    ctx.restore();
}

function pointer(ctx, x, y, scale) {
    ctx.save();
    ctx.translate(x, y);
    ctx.scale(scale * 4.4, scale * 4.4);
    ctx.beginPath();
    [[0, 0], [0, 17], [4, 13], [7, 20], [10, 19], [7, 12], [12, 12]].forEach(([dx, dy]) => ctx.lineTo(dx, dy));
    ctx.closePath();
    ctx.fillStyle = "#ffffff";
    ctx.fill();
    ctx.strokeStyle = "#15131a";
    ctx.lineWidth = 1.4;
    ctx.lineJoin = "round";
    ctx.stroke();
    ctx.restore();
}
