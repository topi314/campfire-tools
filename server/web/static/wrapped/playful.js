// Transitions with a little story: a fox that pulls in the next slide, and a gift with the next slide in it. They work
// like those in transitions.js, left returns where the moving slide starts. The fox and the gift are own drawings.

import {circle, clamp01, cycle, easeIn, easeInOut, easeOut, easeOutBack, H, heart, lerp, rand, roundRect, star, W} from "./draw.js";

// The fox comes in another element every time. spark draws what it leaves behind, about size high.
export const FOXES = [
    {
        body: "#f0743a", dark: "#b5441c", light: "#ffe6c4", glow: "#ffb52e",
        spark(ctx, size) {
            ctx.moveTo(0, -size);
            ctx.bezierCurveTo(size * 0.9, -size * 0.1, size * 0.6, size * 0.8, 0, size * 0.8);
            ctx.bezierCurveTo(-size * 0.6, size * 0.8, -size * 0.8, 0, 0, -size);
        },
    },
    {
        body: "#4ba6de", dark: "#22639f", light: "#e2f6ff", glow: "#8fe8ff",
        spark(ctx, size) {
            ctx.moveTo(0, -size);
            ctx.quadraticCurveTo(size * 0.9, size * 0.3, 0, size * 0.8);
            ctx.quadraticCurveTo(-size * 0.9, size * 0.3, 0, -size);
        },
    },
    {
        body: "#ffd548", dark: "#bd8710", light: "#fffbe0", glow: "#fff27a",
        spark(ctx, size) {
            [[0.3, -1], [-0.5, 0.15], [-0.05, 0.15], [-0.3, 1], [0.5, -0.2], [0.05, -0.2]].forEach(([x, y]) => ctx.lineTo(x * size, y * size));
        },
    },
    {
        body: "#74bd5c", dark: "#3a7a33", light: "#f2fbd9", glow: "#c8f07a",
        spark(ctx, size) {
            ctx.moveTo(-size * 0.8, size * 0.6);
            ctx.quadraticCurveTo(-size * 0.7, -size * 0.8, size * 0.9, -size * 0.7);
            ctx.quadraticCurveTo(size * 0.7, size * 0.8, -size * 0.8, size * 0.6);
        },
    },
    {
        body: "#a5e3ee", dark: "#4e9db5", light: "#ffffff", glow: "#e4fbff",
        spark: (ctx, size) => star(ctx, 0, 0, size, size * 0.3, 6),
    },
    {
        body: "#474c78", dark: "#23264a", light: "#d8ccff", glow: "#ffe08a",
        spark: (ctx, size) => star(ctx, 0, 0, size, size * 0.42, 5),
    },
    {
        body: "#f4a6c8", dark: "#b85a8a", light: "#fff3f8", glow: "#ffd0e6",
        spark: (ctx, size) => heart(ctx, 0, 0, size * 0.8),
    },
];

function fill(ctx, color, draw) {
    ctx.fillStyle = color;
    ctx.beginPath();
    draw();
    ctx.fill();
}

// leg draws one leg from the hip at x, y. swing goes from -1 to 1.
function leg(ctx, x, y, swing, color, paw) {
    const knee = [x + swing * 34, y + 62];
    const foot = [x + swing * 92, y + 118 - Math.max(0, -Math.cos(swing * 2)) * 10 - Math.abs(swing) * 22];
    ctx.strokeStyle = color;
    ctx.lineCap = "round";
    ctx.lineJoin = "round";
    ctx.lineWidth = 34;
    ctx.beginPath();
    ctx.moveTo(x, y);
    ctx.lineTo(...knee);
    ctx.lineTo(...foot);
    ctx.stroke();
    ctx.strokeStyle = paw;
    ctx.lineWidth = 32;
    ctx.beginPath();
    ctx.moveTo(foot[0] + 3, foot[1]);
    ctx.lineTo(foot[0] - 12, foot[1] + 2);
    ctx.stroke();
}

// drawFox draws the fox running to the left. Its chest is at 0, 0, step counts its strides.
function drawFox(ctx, fox, step) {
    const run = step * Math.PI * 2;
    const hop = Math.sin(run) * 16;
    ctx.save();
    ctx.translate(0, hop);
    ctx.rotate(Math.sin(run + 0.8) * 0.06);
    leg(ctx, 40, 40, Math.sin(run + 0.6), fox.dark, fox.dark);
    leg(ctx, 285, 36, Math.sin(run + 3.4), fox.dark, fox.dark);

    // The tail, with a tip that glows.
    const wag = Math.sin(run + 1.6) * 26;
    fill(ctx, fox.body, () => {
        ctx.moveTo(300, -20);
        ctx.bezierCurveTo(390, -130 + wag, 520, -150 + wag, 600, -60 + wag);
        ctx.bezierCurveTo(530, 30 + wag, 400, 60, 300, 40);
    });
    fill(ctx, fox.glow, () => {
        ctx.moveTo(505, -121 + wag);
        ctx.quadraticCurveTo(570, -108 + wag, 600, -60 + wag);
        ctx.quadraticCurveTo(560, -5 + wag, 492, 16 + wag);
        ctx.quadraticCurveTo(540, -30 + wag, 505, -121 + wag);
    });

    fill(ctx, fox.body, () => {
        ctx.moveTo(-40, -50);
        ctx.bezierCurveTo(80, -96, 230, -84, 320, -40);
        ctx.bezierCurveTo(350, 20, 320, 70, 260, 66);
        ctx.bezierCurveTo(170, 52, 90, 84, 10, 72);
        ctx.bezierCurveTo(-50, 60, -66, 0, -40, -50);
    });
    fill(ctx, fox.light, () => {
        ctx.moveTo(-34, 26);
        ctx.bezierCurveTo(30, 60, 150, 44, 236, 64);
        ctx.bezierCurveTo(150, 58, 90, 86, 10, 72);
        ctx.quadraticCurveTo(-24, 62, -34, 26);
    });
    leg(ctx, 12, 44, Math.sin(run), fox.body, fox.light);
    leg(ctx, 262, 40, Math.sin(run + 2.8), fox.body, fox.light);

    // The head looks ahead, with long pointed ears that lie back in the wind.
    ctx.translate(-70, -86);
    ctx.rotate(-0.06 + Math.sin(run) * 0.04);
    for (const [x, y, color, inner] of [[44, -50, fox.dark, fox.dark], [14, -62, fox.body, fox.light]]) {
        fill(ctx, color, () => {
            ctx.moveTo(x - 36, y + 34);
            ctx.quadraticCurveTo(x + 10, y - 70, x + 92, y - 96);
            ctx.quadraticCurveTo(x + 74, y - 10, x + 34, y + 50);
        });
        fill(ctx, inner, () => {
            ctx.moveTo(x - 8, y + 22);
            ctx.quadraticCurveTo(x + 20, y - 42, x + 74, y - 74);
            ctx.quadraticCurveTo(x + 58, y - 10, x + 28, y + 32);
        });
    }
    fill(ctx, fox.body, () => {
        ctx.moveTo(70, 10);
        ctx.bezierCurveTo(64, -66, -30, -84, -70, -30);
        ctx.quadraticCurveTo(-130, 6, -152, 28);
        ctx.bezierCurveTo(-110, 60, 40, 92, 70, 10);
    });
    fill(ctx, fox.light, () => {
        ctx.moveTo(-152, 28);
        ctx.quadraticCurveTo(-80, 4, -30, 24);
        ctx.quadraticCurveTo(20, 40, 46, 48);
        ctx.bezierCurveTo(0, 78, -108, 58, -152, 28);
    });
    fill(ctx, "#22232e", () => ctx.ellipse(-150, 26, 14, 11, 0, 0, Math.PI * 2));
    fill(ctx, "#22232e", () => ctx.ellipse(-52, -12, 12, 17, 0.15, 0, Math.PI * 2));
    fill(ctx, "#ffffff", () => ctx.arc(-56, -19, 5, 0, Math.PI * 2));
    ctx.restore();
}

// polygon fills a shape with slightly round corners.
function polygon(ctx, color, points, round = 0) {
    fill(ctx, color, () => {
        points.forEach(([x, y]) => ctx.lineTo(x, y));
        ctx.closePath();
    });
    if (round) {
        ctx.strokeStyle = color;
        ctx.lineWidth = round;
        ctx.lineJoin = "round";
        ctx.stroke();
    }
}

const TOP = [-0.04, -1.2];

// wall is one side of the pyramid, yellow with a white band. It folds down around its outer corner.
function wall(ctx, left, right, [yellow, white], pivot, angle) {
    const at = (corner, part) => [lerp(TOP[0], corner[0], part), lerp(TOP[1], corner[1], part)];
    ctx.save();
    ctx.translate(...pivot);
    ctx.rotate(angle);
    ctx.translate(-pivot[0], -pivot[1]);
    polygon(ctx, yellow, [TOP, right, left], 0.03);
    polygon(ctx, white, [at(left, 0.71), at(right, 0.71), at(right, 0.87), at(left, 0.87)]);
    ctx.restore();
}

function bow(ctx) {
    const [light, main, dark] = ["#ee4fb8", "#d11f97", "#9c1270"];
    // The ends hang down, then the loops, the ones in front last.
    for (const [x, y, bend] of [[-0.34, 0.62, -0.2], [0.2, 0.78, 0.16], [0.52, 0.5, 0.3]]) {
        fill(ctx, dark, () => {
            ctx.moveTo(-0.07, 0);
            ctx.quadraticCurveTo(bend - 0.08, y * 0.5, x - 0.1, y);
            ctx.lineTo(x + 0.01, y - 0.07);
            ctx.lineTo(x + 0.12, y - 0.03);
            ctx.quadraticCurveTo(bend + 0.12, y * 0.45, 0.08, 0);
        });
    }
    for (const [side, lift, size] of [[-1, -0.52, 0.8], [1, -0.56, 0.8], [-1, -0.14, 1], [1, -0.16, 1]]) {
        const x = side * 0.66 * size;
        fill(ctx, main, () => {
            ctx.moveTo(0, 0.04);
            ctx.bezierCurveTo(x * 0.4, lift - 0.34, x * 1.25, lift - 0.3, x * 1.12, lift + 0.08);
            ctx.bezierCurveTo(x * 1.05, lift + 0.36, x * 0.4, 0.2, 0, 0.06);
        });
        // The inside of the loop.
        fill(ctx, dark, () => {
            ctx.moveTo(x * 0.3, -0.02 + lift * 0.3);
            ctx.bezierCurveTo(x * 0.55, lift - 0.12, x * 1.02, lift - 0.12, x * 0.96, lift + 0.06);
            ctx.bezierCurveTo(x * 0.9, lift + 0.2, x * 0.5, 0.08 + lift * 0.2, x * 0.3, -0.02 + lift * 0.3);
        });
        ctx.strokeStyle = light;
        ctx.lineWidth = 0.035;
        ctx.beginPath();
        ctx.moveTo(x * 0.28, lift * 0.62 - 0.08);
        ctx.quadraticCurveTo(x * 0.75, lift - 0.24, x * 1.04, lift - 0.08);
        ctx.stroke();
    }
    fill(ctx, light, () => ctx.ellipse(0, 0.02, 0.13, 0.15, 0.1, 0, Math.PI * 2));
}

// drawGift draws a pyramid in clear film on a small device. lid takes off the bow and the film,
// unfold folds down the walls.
function drawGift(ctx, x, y, size, {tilt = 0, lid = 0, unfold = 0, shine = 0} = {}) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(tilt);
    ctx.scale(size, size);

    // The device, seen from its front corner: pink sides that get narrower to the bottom, and a white rim on top. On the
    // right the rim is wider and has a green display.
    const [left, front, right, corner] = [[-0.97, 0.5], [0.6, 0.77], [0.98, 0.17], [0.83, -0.02]];
    const [low, lowFront] = [[-0.74, 0.76], [0.46, 0.95]];
    polygon(ctx, "#a8107a", [front, right, [0.98, 0.21], [0.56, 0.93], lowFront], 0.07);
    polygon(ctx, "#d914b4", [left, front, lowFront, low], 0.09);
    polygon(ctx, "#b50f92", [[-0.7, 0.755], [0.46, 0.94], [0.45, 0.975], [-0.66, 0.795]], 0.03);
    // The rim.
    polygon(ctx, "#d7c3dc", [[0.52, 0.66], [0.72, 0.3], [0.7, 0.12], corner, right, [0.62, 0.77]], 0.05);
    polygon(ctx, "#ffffff", [[-0.97, 0.46], [0.56, 0.69], [0.6, 0.76], [-0.97, 0.52]], 0.08);
    polygon(ctx, "#c0129a", [[-0.92, 0.45], [0.54, 0.685], [0.74, 0.32], [0.72, 0.14], corner, [-0.42, -0.07]], 0.05);
    polygon(ctx, "#7d0a5f", [[-0.86, 0.43], [0.52, 0.65], [0.7, 0.3], [0.69, 0.12], [0.76, 0.02], [-0.4, -0.03]], 0.02);
    for (const i of [0, 1, 2]) {
        const [x0, y0] = [0.755 + i * 0.062, 0.2 - i * 0.045];
        polygon(ctx, "#1fe04a", [[x0, y0], [x0 + 0.03, y0 - 0.02], [x0 + 0.07, y0 + 0.1], [x0 + 0.04, y0 + 0.12]], 0.012);
    }
    fill(ctx, "#9c0c7c", () => ctx.ellipse(0.315, 0.835, 0.07, 0.056, 0.2, 0, Math.PI * 2));
    fill(ctx, "#ffffff", () => ctx.ellipse(0.3, 0.825, 0.064, 0.052, 0.2, 0, Math.PI * 2));
    if (shine > 0) {
        fill(ctx, `rgba(255, 246, 200, ${shine})`, () => ctx.ellipse(0.02, 0.3, 0.6, 0.23, -0.06, 0, Math.PI * 2));
    }

    if (unfold < 1) {
        ctx.save();
        ctx.globalAlpha *= 1 - clamp01((unfold - 0.7) / 0.3);
        const [a, b, c] = [[-0.91, 0.45], [0.53, 0.68], [0.8, 0.0]];
        wall(ctx, b, c, ["#e6c81a", "#b9bcc9"], c, unfold * 1.9);
        wall(ctx, a, b, ["#fbe62a", "#f4f7ff"], a, -unfold * 1.9);
        ctx.restore();
    }

    if (lid < 1.5) {
        ctx.save();
        ctx.translate(lid * 0.9, -lid * 2.6 + lid * lid * 0.5);
        ctx.rotate(lid * 0.7);
        ctx.globalAlpha *= 1 - clamp01((lid - 0.9) / 0.6);
        // The film gets narrow at the bow and opens like a fan above it.
        ctx.save();
        ctx.globalAlpha *= 1 - clamp01(lid / 0.7);
        fill(ctx, "rgba(206, 238, 255, 0.2)", () => {
            ctx.moveTo(-0.98, 0.4);
            ctx.quadraticCurveTo(-0.5, -0.3, -0.12, -0.98);
            ctx.lineTo(0.06, -0.98);
            ctx.quadraticCurveTo(0.6, -0.5, 0.92, 0.0);
            ctx.lineTo(0.56, 0.7);
            ctx.closePath();
        });
        ctx.strokeStyle = "rgba(255, 255, 255, 0.6)";
        ctx.lineWidth = 0.022;
        for (const [x0, x1, y1] of [[-0.1, -0.7, 0.4], [-0.06, -0.3, 0.5], [0, 0.16, 0.56], [0.04, 0.6, 0.36]]) {
            ctx.beginPath();
            ctx.moveTo(x0, -0.9);
            ctx.quadraticCurveTo(x1 * 0.4, -0.2, x1, y1);
            ctx.stroke();
        }
        ctx.restore();
        fill(ctx, "rgba(205, 236, 255, 0.55)", () => {
            ctx.moveTo(-0.1, -0.98);
            [[-0.52, -1.62], [-0.3, -1.6], [-0.18, -1.78], [0, -1.64], [0.16, -1.8], [0.28, -1.6], [0.5, -1.64]].forEach(([px, py]) => ctx.lineTo(px, py));
            ctx.lineTo(0.06, -0.98);
        });
        // The tag on its string.
        ctx.strokeStyle = "#8fb9c9";
        ctx.lineWidth = 0.025;
        ctx.beginPath();
        ctx.moveTo(-0.05, -0.98);
        ctx.quadraticCurveTo(-0.5, -1.16, -0.78, -0.9);
        ctx.stroke();
        ctx.save();
        ctx.translate(-0.96, -0.76);
        ctx.rotate(-0.6);
        roundRect(ctx, -0.27, -0.15, 0.54, 0.3, 0.05);
        ctx.fillStyle = "#a9dbe8";
        ctx.fill();
        fill(ctx, "#ffffff", () => ctx.arc(0.2, 0, 0.035, 0, Math.PI * 2));
        ctx.restore();
        ctx.translate(0, -1);
        bow(ctx);
        ctx.restore();
    }
    ctx.restore();
}

export const playful = ({slides, backdrop, colors, left}) => ({
    fox: {
        label: "Elemental fox",
        moves: true,
        time: 2,
        lead: 1.3,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const fox = FOXES[index % FOXES.length];
            backdrop(ctx, colors(r, index)[0]);
            // The fox comes in first, the slide it pulls pushes the old one out.
            const edge = lerp(W + 760, 0, easeInOut(clamp01(t / 0.9)) * 0.75 + clamp01(t / 0.9) * 0.25);
            ctx.drawImage(from, Math.min(0, edge - W), 0);
            ctx.drawImage(to, edge, 0);

            const ahead = lerp(0, 420, clamp01((t - 0.72) / 0.28));
            const x = edge - 660 - ahead;
            const y = H * 0.66;
            const distance = (W + 760 - edge + ahead) / 620;
            for (let i = 0; i < 26; i++) {
                const age = cycle(distance * 2.2 + rand(i, 1));
                const size = (16 + 26 * rand(i, 2)) * (1 - age);
                ctx.save();
                ctx.globalAlpha *= 0.9 * (1 - age);
                ctx.translate(x + 430 + age * 420 + rand(i, 3) * 90, y - 90 + rand(i, 4) * 210 - age * 60);
                ctx.rotate(rand(i, 5) * 2 - 1 + age * 2);
                fill(ctx, i % 3 ? fox.glow : fox.light, () => fox.spark(ctx, size));
                ctx.restore();
            }
            // It lets go of the ropes once the slide is in place.
            const rope = 1 - clamp01((t - 0.74) / 0.08);
            if (rope > 0) {
                ctx.save();
                ctx.globalAlpha *= rope;
                ctx.strokeStyle = "#6b4a2f";
                ctx.lineWidth = 9;
                const hook = edge + left(r) + 4;
                for (const end of [-200, 150]) {
                    ctx.beginPath();
                    ctx.moveTo(x + 20, y - 20);
                    ctx.quadraticCurveTo(x + 420, y + end * 0.9 + Math.sin(distance * 12) * 14, hook, y + end);
                    ctx.stroke();
                    circle(ctx, hook, y + end, 15);
                    ctx.fillStyle = "#6b4a2f";
                    ctx.fill();
                }
                ctx.restore();
            }
            ctx.save();
            ctx.translate(x, y);
            drawFox(ctx, fox, distance * 1.9);
            ctx.restore();
        },
    },

    gift: {
        label: "Gift",
        time: 2.2,
        lead: 1.1,
        draw(r, ctx, index, lt, t) {
            const [from, to] = slides(r, index, lt);
            const [main, accent] = colors(r, index);
            const floor = H * 0.7;
            ctx.drawImage(from, 0, 0);
            ctx.fillStyle = `rgba(10, 14, 28, ${0.72 * easeOut(clamp01(t / 0.2))})`;
            ctx.fillRect(0, 0, W, H);

            // It falls down, bounces, gets impatient and opens.
            const fall = clamp01(t / 0.16);
            const bounce = Math.abs(Math.sin(clamp01((t - 0.16) / 0.12) * Math.PI)) * 110;
            const shake = t > 0.3 && t < 0.46 ? Math.sin((t - 0.3) * 160) * 0.09 * clamp01((t - 0.3) / 0.06) : 0;
            const open = clamp01((t - 0.46) / 0.3);
            const away = easeIn(clamp01((t - 0.66) / 0.22)) * 900;
            const y = lerp(-400, floor, fall * fall) - bounce + away;

            if (open > 0) {
                const rays = easeOut(open);
                ctx.save();
                ctx.globalCompositeOperation = "lighter";
                ctx.translate(W / 2, floor + 110);
                ctx.globalAlpha *= 0.5 * (1 - clamp01((t - 0.7) / 0.2));
                for (let i = 0; i < 12; i++) {
                    const angle = -Math.PI / 2 + (i - 5.5) * 0.25 + Math.sin(lt * 1.4) * 0.05;
                    fill(ctx, i % 2 ? "#ffe9a8" : "#fff8dc", () => {
                        ctx.moveTo(0, 0);
                        ctx.lineTo(Math.cos(angle - 0.06) * 2100 * rays, Math.sin(angle - 0.06) * 2100 * rays);
                        ctx.lineTo(Math.cos(angle + 0.06) * 2100 * rays, Math.sin(angle + 0.06) * 2100 * rays);
                    });
                }
                ctx.restore();
            }
            const card = () => {
                // The new slide is a postcard until it is large enough to fill the picture.
                const p = easeInOut(clamp01((t - 0.56) / 0.4));
                if (p <= 0) {
                    return;
                }
                const border = 46 * (1 - clamp01((p - 0.8) / 0.2));
                const size = lerp(0.16, 1, p);
                ctx.save();
                // It rises out of the opening, so its lower part is hidden at first.
                const out = clamp01((p - 0.1) / 0.4);
                ctx.beginPath();
                ctx.rect(0, 0, W, floor + 82 + out * out * H);
                ctx.clip();
                ctx.translate(W / 2, lerp(floor + 90, H / 2, easeOut(p)));
                ctx.rotate(-0.16 * Math.sin(p * Math.PI));
                ctx.scale(size, size);
                ctx.fillStyle = "#fffdf6";
                roundRect(ctx, -W / 2 - border, -H / 2 - border, W + border * 2, H + border * 2, border);
                ctx.fill();
                ctx.drawImage(to, -W / 2, -H / 2);
                ctx.restore();
            };
            const gift = () => drawGift(ctx, W / 2, y, 250, {tilt: shake, lid: easeOut(open) * 1.6, unfold: easeInOut(clamp01((open - 0.08) / 0.62)), shine: clamp01(open * 4)});
            gift();
            card();
            const party = clamp01((t - 0.48) / 0.5);
            for (let i = 0; party > 0 && party < 1 && i < 40; i++) {
                const angle = -Math.PI / 2 + (rand(i, 1) - 0.5) * 2.4;
                const far = easeOut(party) * (500 + rand(i, 2) * 900);
                ctx.save();
                ctx.globalAlpha *= 1 - party;
                ctx.translate(W / 2 + Math.cos(angle) * far, floor + 110 + Math.sin(angle) * far + party * party * 500);
                ctx.rotate(party * 9 + i);
                ctx.fillStyle = [main, accent, "#ffd23f", "#ffffff"][i % 4];
                ctx.fillRect(-14, -8, 28, 16);
                ctx.restore();
            }
        },
    },
});
