// Handheld: the slides run on the screen of a game console. Its buttons get pressed, the shell has the accent color.

import {t} from "../i18n.js";
import {alpha, inkOn, luminance, mix} from "../themes.js";
import {circle, clamp01, confetti, cycle, easeInOut, easeOut, easeOutBack, flame, H, makeCanvas, plus, rand, roundRect, titleCase, W} from "../draw.js";

const BODY = {x: 26, y: 26, w: W - 52, h: H - 52, r: 110};
const SCREEN = {x: 74, y: 104, w: W - 148, h: 1336, r: 34};
const PAD = {x: 262, y: 1660, arm: 128, width: 88};
const BUTTONS = [{x: 884, y: 1588, label: "A"}, {x: 728, y: 1694, label: "B"}];

let body = {canvas: null, key: ""};

const screenColor = (th) => (luminance(th.panel) > 0.5 ? mix(th.panel, th.blobA, 0.28) : mix(th.panel, "#000000", 0.5));

function clipScreen(ctx) {
    roundRect(ctx, SCREEN.x, SCREEN.y, SCREEN.w, SCREEN.h, SCREEN.r);
    ctx.clip();
}

// drawScene paints what is behind the console.
function drawScene(r, ctx) {
    const th = r.theme;
    const g = ctx.createLinearGradient(0, 0, W, H);
    g.addColorStop(0, mix(th.background, "#ffffff", 0.12));
    g.addColorStop(1, mix(th.background, "#000000", 0.25));
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, W, H);
}

// drawBody paints everything of the console that never moves: the shell, the screen's frame and the speaker.
function drawBody(r, ctx) {
    const th = r.theme;
    const shell = ctx.createLinearGradient(0, BODY.y, W * 0.6, H);
    shell.addColorStop(0, mix(th.blobA, "#ffffff", 0.22));
    shell.addColorStop(0.45, th.blobA);
    shell.addColorStop(1, mix(th.blobA, "#000000", 0.24));
    ctx.save();
    ctx.shadowColor = "rgba(0, 0, 0, 0.55)";
    ctx.shadowBlur = 40;
    ctx.shadowOffsetY = 12;
    ctx.fillStyle = shell;
    roundRect(ctx, BODY.x, BODY.y, BODY.w, BODY.h, BODY.r);
    ctx.fill();
    ctx.restore();
    ctx.strokeStyle = "rgba(255, 255, 255, 0.35)";
    ctx.lineWidth = 5;
    roundRect(ctx, BODY.x + 10, BODY.y + 10, BODY.w - 20, BODY.h - 20, BODY.r - 10);
    ctx.stroke();

    // Fine speckles like in molded plastic.
    for (let i = 0; i < 1400; i++) {
        ctx.fillStyle = i % 2 ? "rgba(255, 255, 255, 0.05)" : "rgba(0, 0, 0, 0.05)";
        ctx.fillRect(rand(i, 1) * W, 1450 + rand(i, 2) * 430, 4, 4);
    }

    // The dark glass around the screen.
    ctx.fillStyle = "#14161f";
    roundRect(ctx, SCREEN.x - 26, SCREEN.y - 34, SCREEN.w + 52, SCREEN.h + 62, 62);
    ctx.fill();
    ctx.strokeStyle = "rgba(255, 255, 255, 0.12)";
    ctx.lineWidth = 4;
    ctx.stroke();
    ctx.fillStyle = screenColor(th);
    roundRect(ctx, SCREEN.x, SCREEN.y, SCREEN.w, SCREEN.h, SCREEN.r);
    ctx.fill();

    // Name plate with our own campfire.
    const dark = mix(th.blobA, "#000000", 0.45);
    flame(ctx, W / 2 - 138, 1514, 40);
    ctx.fillStyle = dark;
    ctx.fill();
    r.text(ctx, "CAMPFIRE", W / 2 + 18, 1517, {size: 40, color: dark, align: "center", baseline: "middle", maxWidth: 300});

    // Hollows for the controls.
    ctx.fillStyle = mix(th.blobA, "#000000", 0.2);
    circle(ctx, PAD.x, PAD.y, PAD.arm + 34);
    ctx.fill();
    ctx.lineCap = "round";
    ctx.beginPath();
    ctx.moveTo(BUTTONS[0].x, BUTTONS[0].y);
    ctx.lineTo(BUTTONS[1].x, BUTTONS[1].y);
    ctx.strokeStyle = mix(th.blobA, "#000000", 0.2);
    ctx.lineWidth = 178;
    ctx.stroke();

    // Speaker slots.
    for (let i = 0; i < 5; i++) {
        ctx.beginPath();
        ctx.moveTo(800 + i * 38, 1846);
        ctx.lineTo(824 + i * 38, 1796);
        ctx.strokeStyle = mix(th.blobA, "#000000", 0.5);
        ctx.lineWidth = 14;
        ctx.stroke();
    }
}

// drawControls paints the buttons. right and a say how far they are pressed, from 0 to 1.
function drawControls(r, ctx, right, a, lt) {
    const th = r.theme;
    const dark = "#262a38";
    ctx.save();
    ctx.translate(PAD.x, PAD.y);
    // The pad tips to the side that is pressed.
    ctx.transform(1 - 0.05 * right, 0, 0, 1, right * 6, 0);
    ctx.fillStyle = "rgba(0, 0, 0, 0.35)";
    plus(ctx, 0, 12 - right * 4, PAD.arm, PAD.width);
    ctx.fill();
    ctx.fillStyle = dark;
    plus(ctx, 0, 0, PAD.arm, PAD.width);
    ctx.fill();
    ctx.strokeStyle = "rgba(255, 255, 255, 0.18)";
    ctx.lineWidth = 4;
    ctx.stroke();
    circle(ctx, 0, 0, 26);
    ctx.fillStyle = mix(dark, "#000000", 0.35);
    ctx.fill();
    for (let i = 0; i < 4; i++) {
        ctx.beginPath();
        ctx.moveTo(PAD.arm - 18, 0);
        ctx.lineTo(PAD.arm - 44, -18);
        ctx.lineTo(PAD.arm - 44, 18);
        ctx.closePath();
        ctx.fillStyle = i === 0 && right > 0.2 ? th.highlight : "rgba(255, 255, 255, 0.28)";
        ctx.fill();
        ctx.rotate(Math.PI / 2);
    }
    ctx.restore();

    BUTTONS.forEach(({x, y, label}, i) => {
        const press = i === 0 ? a : 0;
        ctx.fillStyle = "rgba(0, 0, 0, 0.35)";
        circle(ctx, x, y + 12, 68);
        ctx.fill();
        const g = ctx.createRadialGradient(x - 20, y - 24, 8, x, y, 76);
        g.addColorStop(0, mix(th.blobB, "#ffffff", 0.4));
        g.addColorStop(1, mix(th.blobB, "#000000", 0.12 + 0.15 * press));
        ctx.fillStyle = g;
        circle(ctx, x, y + press * 9, 68);
        ctx.fill();
        r.text(ctx, label, x, y + press * 9 + 3, {size: 62, color: alpha(inkOn(th.blobB), 0.8), align: "center", baseline: "middle"});
    });

    for (const x of [470, 610]) {
        ctx.save();
        ctx.translate(x, 1824);
        ctx.rotate(-0.35);
        ctx.fillStyle = dark;
        roundRect(ctx, -52, -14, 104, 28, 14);
        ctx.fill();
        ctx.restore();
    }

    // Power light.
    const glow = 0.7 + 0.3 * Math.sin(lt * 3);
    ctx.save();
    ctx.shadowColor = "#ff4d4d";
    ctx.shadowBlur = 24 * glow;
    circle(ctx, 120, 1490, 11);
    ctx.fillStyle = "#ff5c5c";
    ctx.fill();
    ctx.restore();
}

function panel(r, ctx, x, y, w, h, radius = 22) {
    const th = r.theme;
    ctx.fillStyle = th.panel;
    roundRect(ctx, x, y, w, h, radius);
    ctx.fill();
    ctx.strokeStyle = alpha(th.muted, 0.16);
    ctx.lineWidth = 3;
    ctx.stroke();
}

// A tap that goes down quickly and comes back up.
const tap = (t, at) => Math.sin(clamp01((t - at) / 0.28) * Math.PI);

export default {
    pad: 108,
    top: 196,
    bottom: 1404,
    upper: false,
    rowGap: 14,
    rowPad: 24,
    valueRight: true,
    tiles: true,
    tileGap: 16,
    grain: false,
    circles: false,
    progressInside: true,
    heroHeight: 250,
    transitionTime: 0.75,
    // Below the content, but still on the screen.
    credit: {y: 1423, size: 22},
    transitionLead: 0.4,

    box: BODY,
    screen: SCREEN,
    scene: drawScene,

    object(r, ctx, index, lt) {
        const th = r.theme;
        const key = [th.background, th.panel, th.blobA, th.font, document.fonts.size].join();
        if (body.key !== key) {
            body.canvas ||= makeCanvas();
            body.key = key;
            const c = body.canvas.getContext("2d");
            c.clearRect(0, 0, W, H);
            drawBody(r, c);
        }
        ctx.drawImage(body.canvas, 0, 0);
        // Right goes to the next slide, A confirms once its content comes in.
        drawControls(r, ctx, index > 0 ? tap(lt, -0.36) : 0, tap(lt, 0.3), lt);
    },

    // Nothing leaves the screen.
    clip: clipScreen,

    // The glass: fine lines of the display and a reflection. The console switches on with the first slide.
    overlay(r, ctx, index, lt) {
        clipScreen(ctx);
        ctx.fillStyle = "rgba(0, 0, 0, 0.07)";
        for (let y = SCREEN.y; y < SCREEN.y + SCREEN.h; y += 6) {
            ctx.fillRect(SCREEN.x, y, SCREEN.w, 2);
        }
        ctx.beginPath();
        ctx.moveTo(SCREEN.x + SCREEN.w * 0.62, SCREEN.y);
        ctx.lineTo(SCREEN.x + SCREEN.w, SCREEN.y);
        ctx.lineTo(SCREEN.x + SCREEN.w, SCREEN.y + 560);
        ctx.closePath();
        ctx.fillStyle = "rgba(255, 255, 255, 0.05)";
        ctx.fill();
        if (r.slides[index].kind === "intro" && lt < 0.55) {
            const open = easeOut(clamp01((lt - 0.12) / 0.4)) * (SCREEN.h / 2);
            const middle = SCREEN.y + SCREEN.h / 2;
            ctx.fillStyle = "#05060a";
            ctx.fillRect(SCREEN.x, SCREEN.y, SCREEN.w, SCREEN.h / 2 - open);
            ctx.fillRect(SCREEN.x, middle + open, SCREEN.w, SCREEN.h / 2 - open);
            ctx.fillStyle = `rgba(255, 255, 255, ${1 - clamp01(lt / 0.5)})`;
            ctx.fillRect(SCREEN.x, middle - open - 5, SCREEN.w, 10);
            ctx.fillRect(SCREEN.x, middle + open - 5, SCREEN.w, 10);
        }
    },

    // The picture scrolls on the screen while the console stays where it is.
    transition(r, ctx, index, lt, t) {
        r.drawBackground(ctx, index, lt);
        const p = easeInOut(t);
        ctx.save();
        clipScreen(ctx);
        for (const [i, time, offset] of [[index - 1, r.endOf(index - 1), -p], [index, lt, 1 - p]]) {
            ctx.save();
            ctx.translate(offset * SCREEN.w, 0);
            r.drawContent(ctx, i, time);
            ctx.restore();
        }
        ctx.restore();
    },

    enter(r, ctx, p) {
        ctx.globalAlpha *= p;
        ctx.translate((1 - p) * 60, 0);
    },

    title(r, ctx, str, y, opts) {
        const th = r.theme;
        const text = {size: Math.min(opts.size || 66, 70), maxLines: 2, color: th.title, maxWidth: r.width - 40, minSize: 44, align: "center"};
        const after = r.text(ctx, str, W / 2, y, text);
        ctx.fillStyle = th.blobB;
        roundRect(ctx, W / 2 - 60, after + 10, 120, 8, 4);
        ctx.fill();
        return after + 12;
    },

    subtitle(r, ctx, str, y) {
        return r.text(ctx, str, W / 2, y + 22, {size: 32, color: r.theme.muted, align: "center", maxLines: 2});
    },

    // A cursor wanders through the list like in a game menu.
    row(r, ctx, {x, y, w, h, i, lt, small}) {
        const th = r.theme;
        panel(r, ctx, x, y, w, h);
        const items = r.slides[r.index].items || [];
        const time = small ? lt - 1.4 : lt + 0.35 + i * 0.12 - 1.4;
        if (time > 0 && items.length && Math.floor(time * 1.8) % items.length === i) {
            ctx.strokeStyle = th.highlight;
            ctx.lineWidth = 6;
            roundRect(ctx, x, y, w, h, 22);
            ctx.stroke();
        }
    },

    rank(r, ctx, {x, cy, h, i}) {
        const th = r.theme;
        const size = Math.min(h * 0.6, 84);
        const color = i === 0 ? th.highlight : mix(th.panel, th.muted, 0.22);
        ctx.fillStyle = color;
        roundRect(ctx, x, cy - size / 2, size, size, 16);
        ctx.fill();
        r.text(ctx, i + 1, x + size / 2, cy + 2, {size: size * 0.62, color: i === 0 ? inkOn(color) : th.text, align: "center", baseline: "middle"});
        return size + 22;
    },

    tile(r, ctx, {x, y, w, h}) {
        panel(r, ctx, x, y, w, h);
    },

    panel,

    frame(r, ctx, {shape, w}) {
        shape();
        ctx.strokeStyle = mix(r.theme.panel, r.theme.muted, 0.35);
        ctx.lineWidth = w < 200 ? 4 : 6;
        ctx.stroke();
    },

    bar(r, ctx, {x, y, w, h, best}) {
        const th = r.theme;
        // Stacked blocks like an equalizer.
        ctx.fillStyle = best ? th.highlight : th.blobB;
        for (let at = 0; at < h; at += 26) {
            roundRect(ctx, x, y + h - at - Math.min(20, h - at), w, Math.min(20, h - at), 5);
            ctx.fill();
        }
    },

    // The status bar: slide number and a battery that charges while the video plays.
    progress(r, ctx, index, p) {
        const th = r.theme;
        const n = r.slides.length;
        const y = SCREEN.y + 42;
        r.text(ctx, `${index + 1}/${n}`, SCREEN.x + 36, y, {size: 32, color: alpha(th.muted, 0.8), baseline: "middle", maxWidth: 200});
        const x = SCREEN.x + SCREEN.w - 130;
        ctx.strokeStyle = alpha(th.muted, 0.8);
        ctx.lineWidth = 4;
        roundRect(ctx, x, y - 17, 84, 34, 9);
        ctx.stroke();
        ctx.fillStyle = alpha(th.muted, 0.8);
        roundRect(ctx, x + 88, y - 8, 8, 16, 3);
        ctx.fill();
        ctx.fillStyle = th.highlight;
        roundRect(ctx, x + 7, y - 10, Math.max(70 * clamp01((index + p) / n), 6), 20, 4);
        ctx.fill();
    },

    slides: {
        intro(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0.5, () => r.text(ctx, s.kicker, W / 2, 214, {size: 58, color: th.muted, align: "center"}));
            const pop = easeOutBack(clamp01((lt - 0.6) / 0.6));
            ctx.save();
            ctx.translate(W / 2, 400);
            ctx.scale(pop, pop);
            r.text(ctx, s.year, 0, 0, {size: 270, color: th.highlight, align: "center", baseline: "middle", minSize: 160});
            ctx.restore();
            r.appear(ctx, lt, 0.9, () => r.text(ctx, s.title, W / 2, 520, {size: 108, color: th.title, align: "center"}));
            r.appear(ctx, lt, 1.1, () => {
                panel(r, ctx, W / 2 - 228, 690, 456, 456, 60);
                r.drawImage(ctx, s.photo || s.avatar, W / 2 - 204, 714, 408, 408, {radius: 44, frame: false});
            });
            r.appear(ctx, lt, 1.3, () => r.text(ctx, s.clubName, W / 2, 1180, {size: 68, color: th.text, align: "center", maxLines: 2, maxWidth: r.width - 20}));
            if (lt > 2 && Math.sin(lt * 5) > -0.4) {
                r.text(ctx, t("pressA"), W / 2, 1364, {size: 38, color: th.muted, align: "center", baseline: "middle"});
            }
        },

        teaser(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0.2, () => r.text(ctx, s.before, W / 2, 360, {size: 64, color: th.muted, align: "center"}));
            r.appear(ctx, lt, 0.8, () => r.text(ctx, titleCase(s.title), W / 2, 460, {size: 140, color: th.title, align: "center", maxLines: 2}));
            r.appear(ctx, lt, 1.5, () => r.text(ctx, s.after, W / 2, 800, {size: 84, color: th.highlight, align: "center"}));
            r.appear(ctx, lt, 1.7, () => {
                panel(r, ctx, r.pad + 60, 1010, r.width - 120, 84, 42);
                const load = easeInOut(clamp01((lt - 1.8) / Math.max(r.endOf(r.index) - 2.2, 0.8)));
                ctx.fillStyle = th.highlight;
                roundRect(ctx, r.pad + 74, 1024, Math.max((r.width - 148) * load, 56), 56, 28);
                ctx.fill();
                r.text(ctx, t("loading") + ".".repeat(1 + Math.floor(cycle(lt * 3, 3))), r.pad + 70, 1120, {size: 40, color: th.muted});
            });
        },

        member(r, ctx, s, lt) {
            const th = r.theme;
            confetti(ctx, [th.highlight, th.blobA, th.blobB, th.title, "#ffffff"], lt);
            let y = r.title(ctx, s.title, lt, r.top - 6, {size: 58}) + 34;
            const pop = easeOutBack(clamp01((lt - 0.1) / 0.6));
            const size = 290;
            ctx.save();
            ctx.translate(W / 2, y + size / 2);
            ctx.scale(pop, pop);
            panel(r, ctx, -size / 2, -size / 2, size, size, 48);
            r.drawImage(ctx, s.photo || s.avatar, -size / 2 + 16, -size / 2 + 16, size - 32, size - 32, {radius: 36, frame: false});
            ctx.restore();
            y += size + 22;
            r.appear(ctx, lt, 0.5, () => {
                y = r.text(ctx, s.name, W / 2, y, {size: 96, color: th.highlight, align: "center", minSize: 40});
                if (s.message) {
                    y = r.text(ctx, s.message, W / 2, y + 12, {size: 38, color: th.muted, align: "center", maxLines: 4, minSize: 28, lineHeight: 1.15});
                }
            });
            r.tiles(ctx, s.stats, y + 26, lt, {delay: 0.9, maxHeight: 190});
        },

        // Photos are laid out for the whole picture, so they are made to fit the screen.
        photo(r, ctx, s, lt) {
            const scale = SCREEN.h / H;
            ctx.translate(W / 2, SCREEN.y + 20);
            ctx.scale(scale, scale);
            ctx.translate(-W / 2, -60);
            r.layouts.photo(r, ctx, s, lt);
        },
    },
};
