// Transitions between slides. They work with every design, on top of the one each design brings itself.
//
// draw(r, ctx, index, lt, t) paints the change from slide index - 1 to slide index. t goes from 0 to 1 and lt is
// the time inside the new slide. lead is how many seconds the new slide's content waits for the transition.
// Transitions with moves carry the picture around. In designs that show a thing in front of a scene, like a card on a
// table, they only move that thing.

import {BALLS, cursed, drawBall} from "./cursed.js";
import {burst, rocket} from "./fireworks.js";
import {guests} from "./guests.js";
import {playful} from "./playful.js";
import {mix} from "./themes.js";
import {clamp01, easeInOut, easeOut, easeOutBack, H, lerp, makeCanvas, rand, star, W} from "./draw.js";

// solo is true while a transition only moves the object of a design. It then paints on an empty layer.
let solo = false;

// slides returns pictures of the old and the new slide.
function slides(r, index, lt) {
    const next = r.bufB;
    if (solo) {
        r.drawObject(next.getContext("2d"), index, lt);
    } else {
        r.drawSlide(next.getContext("2d"), index, lt);
    }
    return [r.lastFrame(index - 1, solo), next];
}

// backdrop fills what shows behind the moving slides. With only an object moving, that is the scene.
function backdrop(ctx, fill) {
    if (!solo) {
        ctx.fillStyle = fill;
        ctx.fillRect(0, 0, W, H);
    }
}

// shade darkens or lights up a part of the moving slides, but never the empty space around an object.
function shade(ctx, color, x, y, w, h) {
    ctx.save();
    if (solo) {
        ctx.globalCompositeOperation = "source-atop";
    }
    ctx.fillStyle = color;
    ctx.fillRect(x, y, w, h);
    ctx.restore();
}

// play draws a transition. Designs with a scene keep it still when the transition moves the slides.
function play(transition, r, ctx, index, lt, t) {
    // The show for a single member fills the whole picture, so there is no object to move.
    const classic = [index, index - 1].some((i) => r.slides[i].stage === "classic");
    if (!transition.moves || !r.design.scene || classic) {
        transition.draw(r, ctx, index, lt, t);
        return;
    }
    const layer = r.bufA.getContext("2d");
    layer.save();
    layer.setTransform(1, 0, 0, 1, 0, 0);
    layer.globalAlpha = 1;
    layer.globalCompositeOperation = "source-over";
    layer.clearRect(0, 0, W, H);
    solo = true;
    try {
        transition.draw(r, layer, index, lt, t);
    } finally {
        solo = false;
        layer.restore();
    }
    r.drawScene(ctx, index, lt);
    ctx.drawImage(r.bufA, 0, 0);
    if (r.theme.grain && r.design.grain !== false) {
        r.drawGrain(ctx, lt);
    }
}

function colors(r, index) {
    r.useTheme(index);
    const th = r.theme;
    return [th.blobA, th.highlight, th.blobB, th.title];
}

function bounce(t) {
    if (t < 0.5) {
        return 4 * t * t;
    }
    const u = t - 0.75;
    return 1 - 0.14 * (1 - 16 * u * u);
}

let tinted = null;
let blended = null;

// tint returns a picture with only one color left, for the color shift of the glitch.
function tint(image, color) {
    tinted ||= makeCanvas(W / 2, H / 2);
    const c = tinted.getContext("2d");
    c.globalCompositeOperation = "source-over";
    c.drawImage(image, 0, 0, W / 2, H / 2);
    c.globalCompositeOperation = "multiply";
    c.fillStyle = color;
    c.fillRect(0, 0, W / 2, H / 2);
    return tinted;
}

// flapShape draws one flap of an envelope, w by h around 0, 0. It is folded along the edge side (top, right, bottom or left)
// and reaches reach of the way in. open goes from 0, folded shut, to 1, folded out flat.
function flapShape(ctx, w, h, side, reach, open, outside, inside) {
    const fold = Math.cos(open * Math.PI);
    const vertical = side === "top" || side === "bottom";
    const sign = side === "top" || side === "left" ? -1 : 1;
    const length = (vertical ? h : w) * reach * fold;
    ctx.beginPath();
    if (vertical) {
        ctx.moveTo(-w / 2, (sign * h) / 2);
        ctx.lineTo(w / 2, (sign * h) / 2);
        ctx.lineTo(0, (sign * h) / 2 - sign * length);
    } else {
        ctx.moveTo((sign * w) / 2, -h / 2);
        ctx.lineTo((sign * w) / 2, h / 2);
        ctx.lineTo((sign * w) / 2 - sign * length, 0);
    }
    ctx.closePath();
    // Its outside shows while it is folded in, the inside once it is past standing up.
    ctx.fillStyle = mix(fold >= 0 ? outside : inside, "#000000", 0.35 * (1 - Math.abs(fold)));
    ctx.fill();
    ctx.strokeStyle = mix(outside, "#000000", 0.25);
    ctx.lineWidth = 5;
    ctx.lineJoin = "round";
    ctx.stroke();
}

export const TRANSITIONS = {
    whip: {
        label: "Whip pan",
        moves: true,
        time: 0.7,
        lead: 0.35,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const [dx, dy] = [[-1, 0], [0, -1], [1, 0], [0, 1]][index % 4];
            const at = (v) => easeOutBack(easeInOut(clamp01(v)));
            // Several copies along the way smear the picture like a fast camera.
            for (let k = 0; k < 5; k++) {
                const p = at(t - k * 0.02);
                ctx.globalAlpha = 1 / (k + 1);
                ctx.drawImage(from, dx * p * W, dy * p * H);
                ctx.drawImage(to, dx * (p - 1) * W, dy * (p - 1) * H);
                // Covers the gap when the new slide overshoots a little.
                if (p > 1) {
                    ctx.drawImage(to, dx * (p - 2) * W, dy * (p - 2) * H);
                }
            }
            ctx.globalAlpha = 1;
        },
    },

    glitch: {
        label: "Glitch",
        time: 0.8,
        lead: 0.4,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const step = Math.floor(t * 16);
            const power = Math.sin(t * Math.PI);
            const base = t + (rand(step, index) - 0.5) * 0.5 * power < 0.5 ? from : to;
            ctx.drawImage(base, 0, 0);
            ctx.globalCompositeOperation = "lighter";
            ctx.globalAlpha = 0.55 * power;
            const shift = 50 * power * (rand(step, 2) - 0.3);
            ctx.drawImage(tint(base, "#ff0033"), -shift - 14 * power, 0, W, H);
            ctx.drawImage(tint(base, "#00e5ff"), shift + 14 * power, 0, W, H);
            ctx.globalCompositeOperation = "source-over";
            ctx.globalAlpha = 1;
            for (let i = 0; i < 24; i++) {
                if (rand(i, step, 1) > power) {
                    continue;
                }
                const y = Math.floor(rand(i, step, 2) * H);
                const h = 12 + rand(i, step, 3) * 130;
                const image = rand(i, step, 4) < t ? to : from;
                ctx.drawImage(image, 0, y, W, h, (rand(i, step, 5) - 0.5) * 520 * power, y, W, h);
            }
            for (let i = 0; i < 12; i++) {
                if (rand(i, step, 6) < power * 0.8) {
                    ctx.fillStyle = colors(r, index)[i % 4];
                    ctx.fillRect(rand(i, step, 7) * W, rand(i, step, 8) * H, 60 + rand(i, step, 9) * 320, 10 + rand(i, 3, step) * 46);
                }
            }
        },
    },

    tiles: {
        label: "Flipping tiles",
        moves: true,
        time: 1.1,
        lead: 0.55,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const cols = 6;
            const rows = 10;
            const w = W / cols;
            const h = H / rows;
            backdrop(ctx, mix(r.theme.background, "#000000", 0.55));
            const down = index % 2 === 0;
            for (let y = 0; y < rows; y++) {
                for (let x = 0; x < cols; x++) {
                    const order = (x + (down ? y : rows - 1 - y)) / (cols + rows - 2);
                    const p = easeInOut(clamp01((t - order * 0.6) / 0.4));
                    const width = Math.abs(Math.cos(p * Math.PI));
                    const dw = Math.max(w * width, 1);
                    ctx.drawImage(p < 0.5 ? from : to, x * w, y * h, w, h, x * w + (w - dw) / 2, y * h, dw, h);
                    if (width < 0.98) {
                        shade(ctx, `rgba(0, 0, 0, ${0.45 * (1 - width)})`, x * w + (w - dw) / 2, y * h, dw, h);
                    }
                }
            }
        },
    },

    fireworks: {
        label: "Fireworks",
        moves: true,
        time: 1.6,
        lead: 0.8,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const palette = colors(r, index);
            const time = t * 1.6;
            backdrop(ctx, r.theme.background);
            ctx.drawImage(from, 0, 0);
            // Rockets go up, and the new slide opens where they burst.
            const spots = [[0.28, 0.3], [0.72, 0.46], [0.36, 0.7], [0.75, 0.2], [0.6, 0.82]].map(([x, y], j) => ({
                x: W * (x + (rand(index, j) - 0.5) * 0.12),
                y: H * (y + (rand(index, j, 1) - 0.5) * 0.08),
                go: 0.3 + j * 0.1,
            }));
            const far = Math.hypot(W, H);
            ctx.save();
            ctx.beginPath();
            for (const {x, y, go} of spots) {
                const open = easeInOut(clamp01((time - go - 0.05) / 0.8)) * far;
                if (open > 0) {
                    ctx.moveTo(x + open, y);
                    ctx.arc(x, y, open, 0, Math.PI * 2);
                }
            }
            ctx.clip();
            ctx.drawImage(to, 0, 0);
            ctx.restore();
            const shown = 1 - clamp01((time - 1.2) / 0.4);
            spots.forEach(({x, y, go}, j) => {
                rocket(ctx, x + (j - 1) * 80, H + 20, x, y, time / go, palette[j % palette.length]);
                burst(ctx, x, y, time - go, 330, palette, index + j, shown);
            });
        },
    },

    shatter: {
        label: "Shatter",
        moves: true,
        time: 1.2,
        lead: 0.45,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(to, 0, 0);
            const cols = 5;
            const rows = 8;
            const hitX = W * (0.3 + 0.4 * rand(index, 1));
            const hitY = H * (0.3 + 0.3 * rand(index, 2));
            const box = solo ? r.design.box : {x: 0, y: 0, w: W, h: H};
            const point = (x, y) => [
                box.x + (x / cols) * box.w + (x > 0 && x < cols ? (rand(x, y, index) - 0.5) * 130 : 0),
                box.y + (y / rows) * box.h + (y > 0 && y < rows ? (rand(y, x, index + 9) - 0.5) * 130 : 0),
            ];
            const shards = [];
            for (let y = 0; y < rows; y++) {
                for (let x = 0; x < cols; x++) {
                    const [a, b, c, d] = [point(x, y), point(x + 1, y), point(x + 1, y + 1), point(x, y + 1)];
                    shards.push([a, b, c], [a, c, d]);
                }
            }
            shards.forEach((shard, i) => {
                const cx = (shard[0][0] + shard[1][0] + shard[2][0]) / 3;
                const cy = (shard[0][1] + shard[1][1] + shard[2][1]) / 3;
                const away = Math.hypot(cx - hitX, cy - hitY);
                const time = Math.max(0, t - 0.12 - (away / 2200) * 0.3);
                const x = cx + ((cx - hitX) / (away + 80)) * 900 * time * (0.6 + rand(i, 3));
                const y = cy + ((cy - hitY) / (away + 80)) * 500 * time + 5200 * time * time;
                if (y > H + 300) {
                    return;
                }
                ctx.save();
                ctx.translate(x, y);
                ctx.rotate((rand(i, 4) - 0.5) * 9 * time);
                const scale = 1 - 0.35 * time;
                ctx.scale(scale * Math.cos(time * 5 * rand(i, 5)), scale);
                ctx.beginPath();
                shard.forEach(([px, py]) => ctx.lineTo(px - cx, py - cy));
                ctx.closePath();
                ctx.save();
                ctx.clip();
                const left = Math.max(0, Math.floor(Math.min(...shard.map((p) => p[0]))));
                const top = Math.max(0, Math.floor(Math.min(...shard.map((p) => p[1]))));
                const w = Math.min(W, Math.ceil(Math.max(...shard.map((p) => p[0])))) - left;
                const h = Math.min(H, Math.ceil(Math.max(...shard.map((p) => p[1])))) - top;
                ctx.drawImage(from, left, top, w, h, left - cx, top - cy, w, h);
                ctx.restore();
                ctx.strokeStyle = `rgba(255, 255, 255, ${0.85 * clamp01(t / 0.08)})`;
                ctx.lineWidth = 4;
                ctx.stroke();
                ctx.restore();
            });
            shade(ctx, `rgba(255, 255, 255, ${0.75 * clamp01(1 - Math.abs(t - 0.1) / 0.1)})`, 0, 0, W, H);
        },
    },

    portal: {
        label: "Star portal",
        time: 1.1,
        lead: 0.5,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(from, 0, 0);
            const rings = colors(r, index);
            for (let k = 0; k <= rings.length; k++) {
                const p = clamp01((t - k * 0.09) / (1 - rings.length * 0.09));
                const size = 1900 * p * p * p + 260 * Math.sin(p * Math.PI * 0.5) * (p > 0 ? 1 : 0);
                if (size <= 0) {
                    break;
                }
                ctx.save();
                ctx.translate(W / 2, H / 2);
                ctx.rotate((1 - p) * 3.4 * (index % 2 ? 1 : -1) + k * 0.2);
                star(ctx, 0, 0, size, size * 0.66, 9);
                ctx.restore();
                if (k < rings.length) {
                    ctx.fillStyle = rings[k];
                    ctx.fill();
                } else {
                    ctx.save();
                    ctx.clip();
                    ctx.drawImage(to, 0, 0);
                    ctx.restore();
                }
            }
        },
    },

    liquid: {
        label: "Splash",
        time: 1.2,
        lead: 0.6,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            ctx.drawImage(from, 0, 0);
            const layers = colors(r, index).slice(0, 3);
            const up = index % 2 === 0;
            ctx.save();
            if (!up) {
                ctx.translate(0, H);
                ctx.scale(1, -1);
            }
            for (let k = 0; k <= layers.length; k++) {
                const p = easeInOut(clamp01((t - k * 0.11) / 0.67));
                const height = 170 * Math.sin(p * Math.PI) + 20;
                const edge = H + 220 - p * (H + 460);
                ctx.beginPath();
                ctx.moveTo(0, H + 10);
                for (let x = 0; x <= W; x += 20) {
                    const wave = Math.sin(x / 140 + t * 9 + k * 1.7) * 0.6 + Math.sin(x / 61 - t * 13 + k) * 0.4;
                    ctx.lineTo(x, edge + wave * height);
                }
                ctx.lineTo(W, H + 10);
                ctx.closePath();
                if (k < layers.length) {
                    ctx.fillStyle = layers[k];
                    ctx.fill();
                    // Drops that fly ahead of the wave.
                    for (let i = 0; i < 7; i++) {
                        const jump = Math.sin(clamp01(p * 1.3 - rand(i, k) * 0.3) * Math.PI);
                        ctx.beginPath();
                        ctx.arc(rand(i, k, index) * W, edge - 30 - jump * (150 + rand(k, i) * 260), jump * (12 + rand(i, k, 4) * 34), 0, Math.PI * 2);
                        ctx.fill();
                    }
                } else {
                    ctx.clip();
                    if (!up) {
                        ctx.translate(0, H);
                        ctx.scale(1, -1);
                    }
                    ctx.drawImage(to, 0, 0);
                }
            }
            ctx.restore();
        },
    },

    drop: {
        label: "Fall and bounce",
        moves: true,
        time: 1.2,
        lead: 0.7,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            backdrop(ctx, colors(r, index)[0]);
            // The old slide loses one nail, swings, and falls.
            const side = index % 2 === 0 ? 1 : -1;
            const swing = easeOut(clamp01(t / 0.3));
            const fall = Math.max(0, t - 0.28);
            const box = solo ? r.design.box : {x: 0, y: 0, w: W, h: H};
            const corner = side > 0 ? box.x : box.x + box.w;
            ctx.save();
            ctx.translate(corner, box.y + fall * fall * 16000);
            ctx.rotate(side * (0.2 * swing + Math.sin(t * 22) * 0.03 * (1 - swing) + fall * 1.2));
            ctx.drawImage(from, -corner, -box.y);
            ctx.restore();
            const p = clamp01((t - 0.38) / 0.62);
            if (p > 0) {
                const squash = p > 0.46 && p < 0.62 ? Math.sin(((p - 0.46) / 0.16) * Math.PI) * 0.06 : 0;
                ctx.save();
                ctx.translate(W / 2, H - (1 - bounce(p)) * H);
                ctx.scale(1 + squash, 1 - squash);
                ctx.drawImage(to, -W / 2, -H);
                ctx.restore();
            }
        },
    },

    twist: {
        label: "Vortex",
        moves: true,
        time: 1,
        lead: 0.5,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const twist = Math.sin(t * Math.PI) ** 2 * 3.4 * (index % 2 ? 1 : -1);
            const fade = easeInOut(clamp01((t - 0.3) / 0.4));
            // Both slides are blended once at half size, the rings then only have to turn that picture.
            blended ||= makeCanvas(W / 2, H / 2);
            const b = blended.getContext("2d");
            b.globalAlpha = 1;
            b.clearRect(0, 0, W / 2, H / 2);
            b.drawImage(fade < 1 ? from : to, 0, 0, W / 2, H / 2);
            if (fade > 0 && fade < 1) {
                b.globalAlpha = fade;
                b.drawImage(to, 0, 0, W / 2, H / 2);
            }
            const most = Math.hypot(W, H) / 2;
            const rings = 12;
            const zoom = 1 + 0.3 * Math.sin(t * Math.PI);
            ctx.translate(W / 2, H / 2);
            for (let i = 0; i < rings; i++) {
                const radius = most * (1 - i / rings);
                const size = Math.min(radius / zoom, most);
                ctx.save();
                ctx.beginPath();
                ctx.arc(0, 0, radius, 0, Math.PI * 2);
                ctx.clip();
                if (solo) {
                    // Otherwise the ring around it would show through the empty parts.
                    ctx.clearRect(-most, -most, most * 2, most * 2);
                }
                ctx.rotate(twist * (i / rings) ** 1.4);
                ctx.scale(zoom, zoom);
                // Only the part inside the ring is needed.
                const w = Math.min(size, W / 2);
                const h = Math.min(size, H / 2);
                ctx.drawImage(blended, W / 4 - w / 2, H / 4 - h / 2, w, h, -w, -h, w * 2, h * 2);
                ctx.restore();
            }
        },
    },

    cube: {
        label: "Spinning cube",
        moves: true,
        time: 1,
        lead: 0.5,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const g = ctx.createLinearGradient(0, 0, 0, H);
            const [a, , b] = colors(r, index);
            g.addColorStop(0, mix(a, "#000000", 0.45));
            g.addColorStop(1, mix(b, "#000000", 0.7));
            backdrop(ctx, g);
            const way = index % 2 ? 1 : -1;
            const angle = easeInOut(t) * (Math.PI / 2);
            const distance = 1900;
            const back = 420 * Math.sin(t * Math.PI);
            const strips = 45;
            // Both sides are drawn in thin strips that get smaller with their distance.
            const face = (image, turn) => {
                const place = (u) => {
                    const x = (u - 0.5) * W;
                    const z = W / 2;
                    const px = x * Math.cos(turn) + z * Math.sin(turn);
                    const depth = W / 2 - (z * Math.cos(turn) - x * Math.sin(turn)) + back;
                    const scale = distance / (distance + depth);
                    return [W / 2 + px * scale, scale];
                };
                const light = Math.cos(turn);
                for (let i = 0; i < strips; i++) {
                    const [x0, s0] = place(i / strips);
                    const [x1, s1] = place((i + 1) / strips);
                    if (x1 <= x0) {
                        continue;
                    }
                    const h = H * ((s0 + s1) / 2);
                    ctx.drawImage(image, (i / strips) * W, 0, W / strips, H, x0, (H - h) / 2, x1 - x0 + 1, h);
                    shade(ctx, `rgba(0, 0, 0, ${0.55 * (1 - light)})`, x0, (H - h) / 2, x1 - x0 + 1, h);
                }
            };
            face(from, -way * angle);
            face(to, way * (Math.PI / 2 - angle));
        },
    },

    postcard: {
        label: "Postcard",
        time: 3.8,
        lead: 1.2,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const [main, accent] = colors(r, index);
            const outside = mix(main, "#ffffff", 0.15);
            const inside = mix(main, "#ffffff", 0.7);
            const step = (start, length) => easeInOut(clamp01((t - start) / length));
            ctx.fillStyle = mix(r.theme.background, "#000000", 0.55);
            ctx.fillRect(0, 0, W, H);

            // The old slide shrinks into an open envelope, whose flaps fold in: the bottom, the sides, then the top. A
            // Poké Ball seals it and it shakes three times like a ball that catches something. Then the ball pops off
            // and it unpacks the other way round with the new slide in it, which grows until it fills the picture.
            const small = 0.82;
            const ew = W * small * 0.62;
            const eh = ew * 0.64;
            const sealY = -eh / 2 + eh * 0.6;
            const old = t < 0.62;
            const grow = old ? 1 - step(0, 0.142) : step(0.816, 0.184);
            const shown = old ? easeOut(clamp01((t - 0.032) / 0.095)) : 1 - easeOut(clamp01((t - 0.816) / 0.08));
            const open = (shut, again) => 1 - step(shut, 0.055) + step(again, 0.063);
            const land = clamp01((t - 0.284) / 0.032);
            const popping = clamp01((t - 0.632) / 0.024);
            // Each shake goes left and right once, with a short rest after it.
            const shakes = clamp01((t - 0.342) / 0.263) * 3;
            const swing = clamp01((shakes - Math.min(Math.floor(shakes), 2)) / 0.7);
            const tilt = shakes > 0 && shakes < 3 ? -Math.sin(swing * Math.PI * 2) * 0.3 * Math.sin(swing * Math.PI) ** 0.5 : 0;

            ctx.save();
            // It rocks on its lower edge.
            ctx.translate(W / 2, H / 2 + eh / 2);
            ctx.rotate(tilt);
            ctx.translate(0, -eh / 2);
            const paper = () => {
                const size = lerp(small, 1, grow);
                const pw = lerp(ew, W, grow);
                const ph = lerp(eh, H, grow);
                ctx.save();
                ctx.beginPath();
                ctx.rect(-pw / 2, -ph / 2, pw, ph);
                ctx.clip();
                ctx.drawImage(old ? from : to, (-W * size) / 2, (-H * size) / 2, W * size, H * size);
                ctx.restore();
            };
            if (shown > 0) {
                ctx.save();
                ctx.globalAlpha *= shown;
                ctx.save();
                ctx.shadowColor = "rgba(0, 0, 0, 0.45)";
                ctx.shadowBlur = 60;
                ctx.shadowOffsetY = 30;
                ctx.fillStyle = inside;
                ctx.fillRect(-ew / 2, -eh / 2, ew, eh);
                ctx.restore();
                // The paper is in the envelope while it is small, otherwise in front of it.
                if (grow === 0) {
                    paper();
                }
                // Open flaps lie outside, so the order only matters while they are shut.
                flapShape(ctx, ew, eh, "left", 0.5, open(0.189, 0.68), outside, inside);
                flapShape(ctx, ew, eh, "right", 0.5, open(0.189, 0.68), outside, inside);
                flapShape(ctx, ew, eh, "bottom", 0.62, open(0.158, 0.72), outside, inside);
                flapShape(ctx, ew, eh, "top", 0.6, open(0.221, 0.64), outside, inside);
                if (land > 0 && popping < 1) {
                    // It comes down onto the envelope, and pops off before it opens.
                    const size = popping > 0 ? 1 + popping * 0.8 : lerp(2.6, 1, easeOutBack(land));
                    ctx.globalAlpha *= clamp01(land * 2) * (1 - popping);
                    drawBall(ctx, 0, sealY, 64 * size, -0.3, BALLS.poke);
                }
                ctx.restore();
            }
            if (grow > 0) {
                paper();
            }
            ctx.restore();
            // Sparkles where the ball popped.
            const p = clamp01((t - 0.632) / 0.08);
            for (let i = 0; p > 0 && p < 1 && i < 14; i++) {
                const angle = (i / 14) * Math.PI * 2 + rand(index, i);
                const far = easeOut(p) * (140 + rand(i, index, 2) * 220);
                ctx.save();
                ctx.globalAlpha *= 1 - p;
                ctx.translate(W / 2 + Math.cos(angle) * far, H / 2 + sealY + Math.sin(angle) * far);
                ctx.rotate(p * 4 + i);
                star(ctx, 0, 0, 26, 10, 4);
                ctx.fillStyle = i % 2 ? "#ffffff" : accent;
                ctx.fill();
                ctx.restore();
            }
        },
    },

    slots: {
        label: "Slot machine",
        moves: true,
        time: 1.4,
        lead: 0.8,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const reels = 5;
            const w = W / reels;
            for (let i = 0; i < reels; i++) {
                const p = easeOutBack(easeOut(clamp01(t / (0.6 + i * 0.1))));
                // Every reel rolls past four slides and stops on the new one.
                const roll = p * 4 * (i % 2 ? -1 : 1);
                const first = Math.floor(roll);
                for (let k = first - 1; k <= first + 1; k++) {
                    const image = Math.abs(k) === 0 ? from : Math.abs(k) % 2 && Math.abs(k) < 4 ? from : to;
                    const y = (roll - k) * H;
                    if (y > -H && y < H) {
                        ctx.drawImage(image, i * w, 0, w, H, i * w, y, w, H);
                    }
                }
                const moving = 1 - clamp01((t - 0.4 - i * 0.1) / 0.2);
                shade(ctx, `rgba(0, 0, 0, ${0.5 * moving})`, i * w, 0, 5, H);
                shade(ctx, `rgba(0, 0, 0, ${0.5 * moving})`, i * w + w - 5, 0, 5, H);
            }
        },
    },
};

const tools = {slides, backdrop, colors, left: (r) => (solo ? r.design.box.x : 0)};
const visitors = guests(tools);
Object.assign(TRANSITIONS, playful(tools), visitors);
const silly = cursed(tools);
const CURSED = [...Object.keys(silly).filter((key) => !silly[key].tame), "hexe"];
// Single balls and creatures can be picked, the mixes already have one that changes.
const ONE_CREATURE = Object.keys(visitors).filter((key) => visitors[key].single);
const ONE_BALL = Object.keys(silly).filter((key) => silly[key].ball);
Object.assign(TRANSITIONS, silly);
const NORMAL = Object.keys(TRANSITIONS).filter((key) => !CURSED.includes(key) && ![...ONE_BALL, ...ONE_CREATURE].includes(key));

// transition returns a transition by its name, undefined when there is none.
export function transition(name) {
    const found = TRANSITIONS[name];
    return found && {time: found.time, lead: found.lead, pictures: found.pictures, artist: found.artist, draw: (...args) => play(found, ...args)};
}

const choice = (key) => [key, TRANSITIONS[key].label];

// Choices for the whole video by group. Slides can use any of these instead, except the mixes.
export const TRANSITION_CHOICES = [
    ["", [["mix", "Normal mix"], ["cursed", "Cursed mix"], ["surprise", "Surprise mix (all)"], ["design", "Matching the design"], ["none", "None"]]],
    ["Normal", NORMAL.map(choice)],
    ["Gotcha with one ball", ONE_BALL.map(choice)],
    ["Pulled by one creature", ONE_CREATURE.map(choice)],
    ["Cursed", CURSED.map(choice)],
];

// The surprise can be anything, normal or cursed.
const MIXES = {mix: ["design", ...NORMAL], cursed: CURSED, surprise: ["design", ...NORMAL, ...CURSED]};

export const isMix = (name) => name in MIXES;

// mixed picks the transition of a slide in a mix. All of them come up before one repeats. seed shuffles the order, so
// every project has its own. Without one the order is the same for all, like before there were seeds.
const shuffled = new Map();
export function mixed(name, index, seed = 0) {
    const all = MIXES[name];
    if (!seed) {
        // The step must not share a factor with the length, otherwise some would never come up.
        const shared = (a, b) => (b ? shared(b, a % b) : a);
        const step = [4, 3, 5, 7].find((s) => shared(all.length, s) === 1) || 1;
        return all[(index * step + 3) % all.length];
    }
    const key = `${name}:${seed}`;
    let order = shuffled.get(key);
    if (!order) {
        // mulberry32, so the same seed gives the same order everywhere.
        let state = seed >>> 0;
        const random = () => {
            state = (state + 0x6d2b79f5) >>> 0;
            let t = state;
            t = Math.imul(t ^ (t >>> 15), t | 1);
            t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
            return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
        };
        order = [...all];
        for (let i = order.length - 1; i > 0; i--) {
            const j = Math.floor(random() * (i + 1));
            [order[i], order[j]] = [order[j], order[i]];
        }
        shuffled.set(key, order);
    }
    return order[index % order.length];
}

// newSeed returns a seed for a new order of the mixes.
export const newSeed = () => 1 + Math.floor(Math.random() * 2147483646);
