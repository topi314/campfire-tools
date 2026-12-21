// Adventure map: a walk across a drawn map. Every slide is a stop on the route, with its content on white cards.

import {t} from "../i18n.js";
import {alpha, inkOn, luminance, mix} from "../themes.js";
import {circle, clamp01, confetti, cycle, easeInOut, easeOutBack, flame, H, lerp, rand, roundRect, titleCase, W} from "../draw.js";

const CELL = 460;
const ROAD = 74;
// The ground is turned and flattened, so the map is seen from above at an angle.
const TURN = -0.42;
const TILT = 0.62;

function stop(i) {
    return {x: i * 1050 + (rand(i, 5) - 0.5) * 240, y: -i * 620 + (rand(i, 9) - 0.5) * 420};
}

// project turns a point on the ground into a point on the screen, relative to the camera.
function project(x, y, cam) {
    const dx = x - cam.x;
    const dy = y - cam.y;
    return {
        x: W / 2 + dx * Math.cos(TURN) - dy * Math.sin(TURN),
        y: H * 0.6 + (dx * Math.sin(TURN) + dy * Math.cos(TURN)) * TILT,
    };
}

function tree(ctx, x, y, size, color, dark) {
    ctx.fillStyle = "rgba(0, 0, 0, 0.12)";
    ctx.beginPath();
    ctx.ellipse(x + size * 0.15, y, size * 0.45, size * 0.18, 0, 0, Math.PI * 2);
    ctx.fill();
    ctx.fillStyle = dark;
    ctx.fillRect(x - size * 0.07, y - size * 0.4, size * 0.14, size * 0.4);
    circle(ctx, x, y - size * 0.72, size * 0.42);
    ctx.fillStyle = color;
    ctx.fill();
    circle(ctx, x - size * 0.12, y - size * 0.84, size * 0.22);
    ctx.fillStyle = "rgba(255, 255, 255, 0.18)";
    ctx.fill();
}

function building(ctx, corners, height, wall, roof) {
    ctx.fillStyle = wall;
    for (let i = 0; i < 4; i++) {
        const a = corners[i];
        const b = corners[(i + 1) % 4];
        ctx.beginPath();
        ctx.moveTo(a.x, a.y);
        ctx.lineTo(b.x, b.y);
        ctx.lineTo(b.x, b.y - height);
        ctx.lineTo(a.x, a.y - height);
        ctx.fill();
    }
    ctx.beginPath();
    corners.forEach((c) => ctx.lineTo(c.x, c.y - height));
    ctx.closePath();
    ctx.fillStyle = roof;
    ctx.fill();
}

function polygon(ctx, points, color) {
    ctx.beginPath();
    points.forEach((p) => ctx.lineTo(p.x, p.y));
    ctx.closePath();
    ctx.fillStyle = color;
    ctx.fill();
}

// pin draws a map pin whose tip is at x, y.
export function pin(ctx, x, y, size, color, inside) {
    const radius = size / 2;
    const cy = y - size * 1.12;
    ctx.beginPath();
    ctx.moveTo(x, y);
    ctx.bezierCurveTo(x - radius * 0.25, y - radius * 0.7, x - radius, cy + radius * 0.8, x - radius, cy);
    ctx.arc(x, cy, radius, Math.PI, 0);
    ctx.bezierCurveTo(x + radius, cy + radius * 0.8, x + radius * 0.25, y - radius * 0.7, x, y);
    ctx.closePath();
    ctx.fillStyle = color;
    ctx.fill();
    ctx.strokeStyle = "#ffffff";
    ctx.lineWidth = size * 0.05;
    ctx.stroke();
    if (inside) {
        inside(x, cy, radius);
    }
}

function drawMap(r, ctx, cam, lt, current) {
    const th = r.theme;
    const night = luminance(th.background) < 0.3;
    const road = mix(th.background, "#ffffff", night ? 0.2 : 0.72);
    const roadEdge = mix(th.background, "#000000", night ? 0.25 : 0.1);
    const park = mix(th.background, "#2f9e5b", night ? 0.25 : 0.35);
    const wall = mix(th.background, "#8f8a80", night ? 0.35 : 0.45);
    const roof = mix(th.background, "#ffffff", night ? 0.14 : 0.5);
    const leaf = mix(th.background, "#1f7a48", night ? 0.45 : 0.6);
    const trunk = mix(th.background, "#5a3a20", 0.7);

    ctx.fillStyle = th.background;
    ctx.fillRect(0, 0, W, H);

    const at = (x, y) => project(x, y, cam);
    const col = Math.round(cam.x / CELL);
    const row = Math.round(cam.y / CELL);
    const cells = [];
    for (let cx = col - 4; cx <= col + 4; cx++) {
        for (let cy = row - 6; cy <= row + 5; cy++) {
            const center = at((cx + 0.5) * CELL, (cy + 0.5) * CELL);
            if (center.x > -CELL && center.x < W + CELL && center.y > -CELL && center.y < H + CELL) {
                cells.push({cx, cy, depth: center.y, kind: rand(cx, cy)});
            }
        }
    }
    const square = (x, y, w, h) => [at(x, y), at(x + w, y), at(x + w, y + h), at(x, y + h)];

    // Flat ground first: parks, the river, then the roads on top of it as bridges.
    for (const {cx, cy, kind} of cells) {
        if (kind < 0.36) {
            polygon(ctx, square(cx * CELL, cy * CELL, CELL, CELL), park);
        }
    }
    const river = (width, color) => {
        ctx.beginPath();
        for (let i = -8; i <= 8; i++) {
            const y = cam.y + i * 260;
            const snapped = Math.round(y / 260) * 260;
            const bend = Math.round((cam.x - 900) / 3000) * 3000 + 900;
            const p = at(bend + Math.sin(snapped / 620) * 300, snapped);
            ctx.lineTo(p.x, p.y);
        }
        ctx.strokeStyle = color;
        ctx.lineWidth = width;
        ctx.lineJoin = "round";
        ctx.stroke();
    };
    river(250, mix(th.blobB, "#ffffff", night ? 0.15 : 0.5));
    river(210, th.blobB);

    const line = (x1, y1, x2, y2, width, color) => {
        const a = at(x1, y1);
        const b = at(x2, y2);
        ctx.beginPath();
        ctx.moveTo(a.x, a.y);
        ctx.lineTo(b.x, b.y);
        ctx.strokeStyle = color;
        ctx.lineWidth = width;
        ctx.stroke();
    };
    const reach = CELL * 7;
    for (const [width, color] of [[ROAD, roadEdge], [ROAD - 12, road]]) {
        for (let i = -6; i <= 6; i++) {
            const x = (col + i) * CELL;
            const y = (row + i) * CELL;
            const size = rand(col + i, 77) < 0.4 ? 0.55 : 1;
            line(x, cam.y - reach, x, cam.y + reach, width * size * 0.9, color);
            line(cam.x - reach, y, cam.x + reach, y, width * size * 0.72, color);
        }
    }

    // The route with its stops.
    const from = Math.max(0, Math.floor(current) - 2);
    ctx.lineCap = "round";
    ctx.lineJoin = "round";
    for (const [width, color, dash] of [[26, "#ffffff", []], [14, th.highlight, [2, 34]]]) {
        ctx.beginPath();
        for (let i = from; i <= Math.ceil(current) + 2; i++) {
            const p = stop(i);
            const s = at(p.x, p.y);
            ctx.lineTo(s.x, s.y);
        }
        ctx.setLineDash(dash);
        ctx.lineDashOffset = -lt * 40;
        ctx.strokeStyle = alpha(color, dash.length ? 1 : 0.85);
        ctx.lineWidth = width;
        ctx.stroke();
    }
    ctx.setLineDash([]);

    // Standing things from back to front.
    cells.sort((a, b) => a.depth - b.depth);
    for (const {cx, cy, kind} of cells) {
        const x0 = cx * CELL + ROAD * 0.8;
        const y0 = cy * CELL + ROAD * 0.8;
        const inner = CELL - ROAD * 1.6;
        if (kind < 0.36) {
            const trees = Array.from({length: 6}, (_, i) => at(x0 + rand(cx, cy, i) * inner, y0 + rand(cy, cx, i + 9) * inner));
            trees.sort((a, b) => a.y - b.y).forEach((p, i) => tree(ctx, p.x, p.y, 78 + rand(cx, cy, i + 20) * 46, leaf, trunk));
        } else if (kind < 0.86) {
            const half = inner / 2 - 14;
            for (const [bx, by] of [[0, 0], [1, 0], [0, 1], [1, 1]]) {
                if (rand(cx * 3 + bx, cy * 3 + by) < 0.25) {
                    continue;
                }
                const height = 24 + rand(cx + bx, cy + by, 3) * 70;
                building(ctx, square(x0 + bx * (half + 28), y0 + by * (half + 28), half, half), height, wall, roof);
            }
        }
    }

    for (let i = from; i <= Math.ceil(current) + 2; i++) {
        const p = stop(i);
        const s = at(p.x, p.y);
        if (s.x < -200 || s.x > W + 200 || s.y < -200 || s.y > H + 400) {
            continue;
        }
        const pulse = cycle(lt * 0.7 + i * 0.3);
        ctx.beginPath();
        ctx.ellipse(s.x, s.y, 40 + pulse * 110, (40 + pulse * 110) * TILT, 0, 0, Math.PI * 2);
        ctx.strokeStyle = alpha(th.highlight, 1 - pulse);
        ctx.lineWidth = 8;
        ctx.stroke();
        if (Math.abs(i - current) > 0.5) {
            pin(ctx, s.x, s.y, 110, i < current ? th.blobA : th.highlight, (x, y, radius) => {
                ctx.fillStyle = "#ffffff";
                flame(ctx, x, y, radius * 1.2);
                ctx.fill();
            });
        }
    }

    // Haze at the top, like a horizon.
    const sky = ctx.createLinearGradient(0, 0, 0, 620);
    const haze = night ? "#0b1626" : mix(th.blobB, "#ffffff", 0.6);
    sky.addColorStop(0, alpha(haze, 0.95));
    sky.addColorStop(1, alpha(haze, 0));
    ctx.fillStyle = sky;
    ctx.fillRect(0, 0, W, 620);
}

function shadow(ctx, size = 26, opacity = 0.22) {
    ctx.shadowColor = `rgba(10, 35, 40, ${opacity})`;
    ctx.shadowBlur = size;
    ctx.shadowOffsetY = size * 0.35;
}

function card(r, ctx, x, y, w, h, radius = 34) {
    shadow(ctx);
    ctx.fillStyle = r.theme.panel;
    roundRect(ctx, x, y, w, h, radius);
    ctx.fill();
    ctx.shadowColor = "transparent";
}

// sign draws text on a colored plate and returns the y below it.
function sign(r, ctx, str, y, {size = 76, maxLines = 2, color = r.theme.blobA} = {}) {
    if (!str) {
        return y;
    }
    const opts = {size, maxLines, align: "center", maxWidth: r.width - 100, color: inkOn(color), minSize: size * 0.6};
    const h = r.text(ctx, str, 0, 0, {...opts, dry: true});
    ctx.save();
    shadow(ctx);
    ctx.fillStyle = color;
    roundRect(ctx, r.pad, y, r.width, h + 56, 40);
    ctx.fill();
    ctx.restore();
    ctx.strokeStyle = alpha("#ffffff", 0.55);
    ctx.lineWidth = 5;
    roundRect(ctx, r.pad + 12, y + 12, r.width - 24, h + 32, 30);
    ctx.stroke();
    r.text(ctx, str, W / 2, y, {...opts, within: h + 56});
    return y + h + 56;
}

function avatarPin(r, ctx, ref, x, y, size, lt, delay) {
    const p = clamp01((lt - delay) / 0.7);
    if (p <= 0) {
        return;
    }
    // Drops in from above and bounces once on landing.
    const drop = (1 - easeOutBack(p)) * -900;
    ctx.beginPath();
    ctx.ellipse(x, y, size * 0.3 * p, size * 0.1 * p, 0, 0, Math.PI * 2);
    ctx.fillStyle = "rgba(0, 0, 0, 0.25)";
    ctx.fill();
    pin(ctx, x, y + drop, size, r.theme.highlight, (cx, cy, radius) => {
        // A square has to be smaller to fit into the round pin.
        const a = radius * (r.shapeOf(ref) === "design" ? 0.8 : 0.68);
        r.drawImage(ctx, ref, cx - a, cy - a, a * 2, a * 2, {circle: true, frame: false});
    });
}

export default {
    pad: 64,
    top: 120,
    bottom: H - 90,
    upper: false,
    sign: true,
    rowGap: 20,
    rowPad: 30,
    valueRight: true,
    tiles: true,
    grain: false,
    transitionTime: 1.1,
    transitionLead: 0.45,

    background(r, ctx, index, lt) {
        const p = stop(index);
        drawMap(r, ctx, {x: p.x + Math.sin(lt * 0.35) * 40, y: p.y - 60 + lt * 6}, lt, index);
    },

    // The camera walks to the next stop while the old cards leave and the new ones come in.
    transition(r, ctx, index, lt, t) {
        const p = easeInOut(t);
        const a = stop(index - 1);
        const b = stop(index);
        const end = r.endOf(index - 1);
        r.useTheme(index);
        drawMap(r, ctx, {
            x: lerp(a.x + Math.sin(end * 0.35) * 40, b.x + Math.sin(lt * 0.35) * 40, p),
            y: lerp(a.y - 60 + end * 6, b.y - 60 + lt * 6, p),
        }, lt, index - 1 + p);
        if (t < 0.4) {
            const buffer = r.bufA.getContext("2d");
            buffer.setTransform(1, 0, 0, 1, 0, 0);
            buffer.clearRect(0, 0, W, H);
            r.drawContent(buffer, index - 1, end);
            const out = t / 0.4;
            ctx.save();
            ctx.globalAlpha = 1 - out;
            ctx.translate(0, -out * 160);
            ctx.drawImage(r.bufA, 0, 0);
            ctx.restore();
        }
        r.drawContent(ctx, index, lt);
    },

    enter(r, ctx, p, t) {
        const pop = 0.9 + 0.1 * easeOutBack(clamp01(t / 0.5));
        ctx.globalAlpha *= p;
        ctx.translate(W / 2, 0);
        ctx.scale(pop, 1);
        ctx.translate(-W / 2, (1 - p) * 70);
    },

    title: (r, ctx, str, y, opts) => sign(r, ctx, str, y, {size: Math.min(opts.size || 76, 84), maxLines: opts.maxLines || 2}),

    subtitle(r, ctx, str, y) {
        const opts = {size: 34, align: "center", color: r.theme.muted, maxWidth: r.width - 160, maxLines: 2};
        const h = r.text(ctx, str, 0, 0, {...opts, dry: true});
        const w = Math.min(r.textWidth(ctx, str, 34) + 80, r.width - 80);
        card(r, ctx, W / 2 - w / 2, y + 16, w, h + 30, 30);
        r.text(ctx, str, W / 2, y + 32, opts);
        return y + h + 46;
    },

    row(r, ctx, {x, y, w, h}) {
        card(r, ctx, x, y, w, h);
    },

    rank(r, ctx, {x, cy, h, i}) {
        const th = r.theme;
        const size = Math.min(h * 0.62, 96);
        const color = i === 0 ? th.highlight : th.blobA;
        ctx.fillStyle = color;
        circle(ctx, x + size / 2, cy, size / 2);
        ctx.fill();
        r.text(ctx, i + 1, x + size / 2, cy + size * 0.03, {size: size * 0.6, color: inkOn(color), align: "center", baseline: "middle"});
        return size + 26;
    },

    tile(r, ctx, {x, y, w, h}) {
        card(r, ctx, x, y, w, h);
    },

    panel: card,

    frame(r, ctx, {shape}) {
        shadow(ctx, 18);
        shape();
        ctx.strokeStyle = "#ffffff";
        ctx.lineWidth = 10;
        ctx.stroke();
    },

    bar(r, ctx, {x, y, w, h, best}) {
        ctx.fillStyle = best ? r.theme.highlight : r.theme.blobA;
        roundRect(ctx, x, y, w, h, w / 2);
        ctx.fill();
    },

    // A small route along the top with a dot that walks it.
    progress(r, ctx, index, p) {
        const n = Math.max(r.slides.length - 1, 1);
        const x = (i) => 70 + (i / n) * (W - 140);
        ctx.lineCap = "round";
        for (const [to, width, color] of [[n, 14, "#ffffff"], [Math.min(index + p, n), 8, r.theme.highlight]]) {
            ctx.beginPath();
            ctx.moveTo(x(0), 56);
            ctx.lineTo(x(to), 56);
            ctx.strokeStyle = color;
            ctx.lineWidth = width;
            ctx.stroke();
        }
        for (let i = 0; i <= n; i++) {
            circle(ctx, x(i), 56, 12);
            ctx.fillStyle = "#ffffff";
            ctx.fill();
            circle(ctx, x(i), 56, 7);
            ctx.fillStyle = i <= index ? r.theme.highlight : r.theme.blobA;
            ctx.fill();
        }
        circle(ctx, x(Math.min(index + p, n)), 56, 20);
        ctx.fillStyle = "#ffffff";
        ctx.fill();
        circle(ctx, x(Math.min(index + p, n)), 56, 14);
        ctx.fillStyle = r.theme.highlight;
        ctx.fill();
    },

    slides: {
        intro(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0.1, () => {
                card(r, ctx, r.pad, 150, r.width, 560, 60);
                r.text(ctx, s.kicker, W / 2, 200, {size: 64, color: th.muted, align: "center"});
                r.text(ctx, s.year, W / 2, 262, {size: 280, color: th.highlight, align: "center"});
                r.text(ctx, s.title, W / 2, 540, {size: 120, color: th.title, align: "center"});
            });
            avatarPin(r, ctx, s.photo || s.avatar, W / 2, 1545, 500, lt, 0.5);
            r.appear(ctx, lt, 1.1, () => sign(r, ctx, s.clubName, 1600, {size: 80}));
        },

        teaser(r, ctx, s, lt) {
            r.appear(ctx, lt, 0.2, () => sign(r, ctx, s.before, 330, {size: 70}));
            r.appear(ctx, lt, 0.8, () => {
                card(r, ctx, r.pad, 520, r.width, 420, 60);
                r.text(ctx, titleCase(s.title), W / 2, 590, {size: 150, color: r.theme.title, align: "center", maxLines: 2, maxWidth: r.width - 80});
            });
            r.appear(ctx, lt, 1.6, () => sign(r, ctx, s.after, 990, {size: 70, color: r.theme.highlight}));
            const p = clamp01((lt - 2) / 0.6);
            if (p > 0) {
                pin(ctx, W / 2, 1720 + (1 - easeOutBack(p)) * -700 - Math.abs(Math.sin(lt * 4)) * 30, 335, r.theme.highlight, (x, y, radius) => {
                    r.text(ctx, "?", x, y + radius * 0.06, {size: radius * 1.5, color: inkOn(r.theme.highlight), align: "center", baseline: "middle"});
                });
            }
        },

        member(r, ctx, s, lt) {
            const th = r.theme;
            confetti(ctx, [th.highlight, th.blobA, th.blobB, "#ffffff", "#ffd23f"], lt);
            r.title(ctx, s.title, lt, 110, {size: 66});
            avatarPin(r, ctx, s.photo || s.avatar, W / 2, 905, 395, lt, 0.1);
            let y = 920;
            r.appear(ctx, lt, 0.5, () => {
                const message = {size: 42, color: th.muted, align: "center", maxLines: 4, maxWidth: r.width - 100, minSize: 30, lineHeight: 1.15};
                const nameH = r.text(ctx, s.name, 0, 0, {size: 116, maxWidth: r.width - 80, minSize: 44, dry: true});
                const messageH = s.message ? r.text(ctx, s.message, 0, 0, {...message, dry: true}) + 16 : 0;
                card(r, ctx, r.pad, y, r.width, nameH + messageH + 60, 50);
                r.text(ctx, s.name, W / 2, y + 32, {size: 116, color: th.highlight, align: "center", maxWidth: r.width - 80, minSize: 44});
                if (s.message) {
                    r.text(ctx, s.message, W / 2, y + 40 + nameH, message);
                }
                y += nameH + messageH + 60;
            });
            r.tiles(ctx, s.stats, y + 26, lt, {delay: 1, bottom: H - 70});
        },
    },
};
