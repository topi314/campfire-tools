// Living Pokédex: it has a face, comments on every slide and crackles with electricity.

import {alpha, mix} from "../themes.js";
import {clamp01, H, rand, roundRect, W} from "../draw.js";
import {bolt, device, face, say, screenPath, sparks} from "./device.js";

const SCREEN = {x: 104, y: 346, w: 872, h: 1216, r: 40};
const BODY = {x: 58, y: 110, w: W - 116, h: 1716, r: 140};
const VISOR = {x: 170, y: 146, w: W - 340, h: 154, r: 77};
const TALK = {x: 140, y: 1614, w: W - 280, h: 106, r: 36};
// Where sparks start and their direction.
const SPARKS = [
    [40, 420, Math.PI * 0.9], [W - 40, 520, 0.1], [36, 1240, Math.PI], [W - 36, 1330, 0],
    [430, 66, -2.5], [650, 66, -0.6], [200, 1862, 2.4], [880, 1862, 0.7],
];

const dark = (th) => mix(th.blobB, "#0a0e1c", 0.86);

function scene(r, ctx) {
    const th = r.theme;
    const back = ctx.createRadialGradient(W / 2, 700, 200, W / 2, 900, 1250);
    back.addColorStop(0, mix(th.blobB, "#0a1230", 0.35));
    back.addColorStop(1, mix(th.blobB, "#0a1230", 0.8));
    ctx.fillStyle = back;
    ctx.fillRect(0, 0, W, H);
    ctx.fillStyle = alpha(mix(th.blobB, "#ffffff", 0.4), 0.12);
    for (let i = 0; i < 16; i++) {
        bolt(ctx, rand(i, 1) * W, (i / 15) * H, 40 + rand(i, 2) * 70, (rand(i, 3) - 0.5) * 1.2);
        ctx.fill();
    }

}

function body(r, ctx) {
    const th = r.theme;
    // Antenna and side fins, behind the body.
    ctx.fillStyle = mix(th.blobB, "#ffffff", 0.25);
    ctx.strokeStyle = mix(th.blobB, "#000000", 0.35);
    ctx.lineWidth = 6;
    ctx.lineJoin = "round";
    bolt(ctx, W / 2, 78, 70, 0.15);
    ctx.fill();
    ctx.stroke();
    for (const side of [-1, 1]) {
        ctx.beginPath();
        [[446, 820], [534, 770], [510, 860], [536, 900], [446, 960]].forEach(([x, y]) => ctx.lineTo(W / 2 + side * x, y));
        ctx.closePath();
        ctx.fill();
        ctx.stroke();
    }

    const shell = ctx.createLinearGradient(0, BODY.y, W * 0.6, H);
    shell.addColorStop(0, mix(th.blobA, "#ffffff", 0.25));
    shell.addColorStop(0.4, th.blobA);
    shell.addColorStop(1, mix(th.blobA, "#000000", 0.2));
    ctx.save();
    ctx.shadowColor = "rgba(0, 0, 0, 0.5)";
    ctx.shadowBlur = 40;
    ctx.shadowOffsetY = 14;
    ctx.fillStyle = shell;
    screenPath(ctx, BODY);
    ctx.fill();
    ctx.restore();
    ctx.strokeStyle = "rgba(255, 255, 255, 0.4)";
    ctx.lineWidth = 5;
    roundRect(ctx, BODY.x + 11, BODY.y + 11, BODY.w - 22, BODY.h - 22, BODY.r - 11);
    ctx.stroke();

    for (const box of [VISOR, TALK]) {
        ctx.fillStyle = dark(th);
        screenPath(ctx, box);
        ctx.fill();
        ctx.strokeStyle = mix(th.blobA, "#000000", 0.35);
        ctx.lineWidth = 6;
        ctx.stroke();
    }
    ctx.fillStyle = th.background;
    screenPath(ctx, SCREEN);
    ctx.fill();
    ctx.strokeStyle = dark(th);
    ctx.lineWidth = 16;
    ctx.stroke();
}

export default device({
    screen: SCREEN,
    scene,
    body,
    box: {x: 4, y: 6, w: W - 8, h: 1826},
    live(r, ctx, index, lt) {
        const glow = mix(r.theme.blobB, "#ffffff", 0.35);
        sparks(ctx, SPARKS, lt, mix(r.theme.blobB, "#ffffff", 0.55));
        face(r, ctx, index, lt, {x: W / 2, y: VISOR.y + VISOR.h / 2, size: 72, color: glow});
        say(r, ctx, index, lt, W / 2, TALK.y + TALK.h / 2 + 2, {size: 42, color: glow, maxWidth: TALK.w - 60, minSize: 24});
    },
    pad: 138,
    top: 386,
    bottom: 1492,
    credit: {y: 1530, size: 22},
    transitionTime: 0.6,
    transitionLead: 0.3,

    // A short power surge tears the picture into strips.
    transition(r, ctx, index, lt, t) {
        let picture = r.bufB;
        if (t < 0.5) {
            picture = r.lastFrame(index - 1);
        } else {
            r.drawSlide(r.bufB.getContext("2d"), index, lt);
        }
        r.drawBackground(ctx, index, lt);
        const power = Math.sin(t * Math.PI);
        const beat = Math.floor(t * 12);
        const strips = 19;
        const h = SCREEN.h / strips;
        ctx.save();
        screenPath(ctx, SCREEN);
        ctx.clip();
        for (let i = 0; i < strips; i++) {
            const y = SCREEN.y + i * h;
            const shift = (rand(i, beat, index) - 0.5) * 420 * power ** 2;
            ctx.drawImage(picture, SCREEN.x, y, SCREEN.w, h, SCREEN.x + shift, y, SCREEN.w, h);
        }
        ctx.fillStyle = alpha(mix(r.theme.blobB, "#ffffff", 0.6), 0.75 * power ** 6);
        ctx.fillRect(SCREEN.x, SCREEN.y, SCREEN.w, SCREEN.h);
        ctx.restore();
    },

    progress(r, ctx, index, p) {
        const n = r.slides.length;
        const gap = 10;
        const w = (560 - gap * (n - 1)) / n;
        for (let i = 0; i < n; i++) {
            const x = W / 2 - 280 + i * (w + gap);
            ctx.fillStyle = "rgba(0, 0, 0, 0.3)";
            roundRect(ctx, x, 1758, w, 16, Math.min(8, w / 2));
            ctx.fill();
            const done = w * (i < index ? 1 : i === index ? clamp01(p) : 0);
            if (done > 0) {
                ctx.fillStyle = mix(r.theme.blobB, "#ffffff", 0.45);
                roundRect(ctx, x, 1758, done, 16, Math.min(8, done / 2));
                ctx.fill();
            }
        }
    },
});
