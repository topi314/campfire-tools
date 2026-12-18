// Pixel adventure: a pixel landscape with framed dialog boxes and text that types itself.
// Everything is drawn at full size and then reduced to big pixels in post.

import {t} from "../i18n.js";
import {luminance, mix, toRGB} from "../themes.js";
import {clamp01, confetti, cycle, easeOut, H, makeCanvas, rand, W} from "../draw.js";

const PIXEL = 4;
const TYPE_SPEED = 48; // characters per second

let low = null;

const snap = (v) => Math.round(v / PIXEL) * PIXEL;

function rect(ctx, x, y, w, h, color) {
    ctx.fillStyle = color;
    ctx.fillRect(snap(x), snap(y), snap(w), snap(h));
}

// box draws a dialog box: a dark outline with cut corners, a light border and a thin inner line.
function box(r, ctx, x, y, w, h) {
    const th = r.theme;
    const ink = th.text;
    rect(ctx, x + 8, y, w - 16, h, ink);
    rect(ctx, x, y + 8, w, h - 16, ink);
    rect(ctx, x + 8, y + 8, w - 16, h - 16, th.panel);
    rect(ctx, x + 16, y + 12, w - 32, 4, th.blobB);
    rect(ctx, x + 16, y + h - 16, w - 32, 4, th.blobB);
    rect(ctx, x + 12, y + 16, 4, h - 32, th.blobB);
    rect(ctx, x + w - 16, y + 16, 4, h - 32, th.blobB);
}

// meter draws a bar like a health bar, share goes from 0 to 1.
function meter(r, ctx, x, y, w, share) {
    const th = r.theme;
    rect(ctx, x, y, w, 20, th.text);
    rect(ctx, x + 4, y + 4, w - 8, 12, mix(th.panel, th.text, 0.25));
    rect(ctx, x + 4, y + 4, (w - 8) * clamp01(share), 12, share > 0.5 ? th.blobA : share > 0.2 ? "#e0a020" : th.highlight);
}

function cloud(ctx, x, y, size, color) {
    rect(ctx, x, y, size * 4, size, color);
    rect(ctx, x + size * 0.5, y - size * 0.6, size * 2.4, size, color);
    rect(ctx, x + size, y - size * 1.1, size * 1.1, size, color);
}

function pine(ctx, x, y, size, leaf, dark, trunk) {
    rect(ctx, x - size * 0.1, y - size * 0.3, size * 0.2, size * 0.3, trunk);
    for (let i = 0; i < 4; i++) {
        const w = size * (0.9 - i * 0.2);
        rect(ctx, x - w / 2, y - size * (0.5 + i * 0.22), w, size * 0.24, leaf);
        rect(ctx, x + w * 0.1, y - size * (0.5 + i * 0.22), w * 0.4, size * 0.24, dark);
    }
}

function portrait(r, ctx, ref, x, y, size) {
    box(r, ctx, x - 24, y - 24, size + 48, size + 48);
    r.drawImage(ctx, ref, x, y, size, size, {frame: false});
}

export default {
    pad: 56,
    top: 112,
    bottom: H - 84,
    radius: 0,
    sign: true,
    straight: true,
    rowGap: 20,
    rowPad: 40,
    rowMeter: 44,
    heroHeight: 250,
    circles: false,
    tiles: true,
    grain: false,
    transitionTime: 1,
    credit: {size: 32},
    transitionLead: 0.5,

    background(r, ctx, index, lt) {
        const th = r.theme;
        const night = luminance(th.background) < 0.2;
        const white = mix(th.background, "#ffffff", night ? 0.3 : 0.7);
        // Sky in bands, getting lighter towards the horizon.
        for (let i = 0; i < 6; i++) {
            rect(ctx, 0, 1050 + i * 60, W, 64, mix(th.background, th.panel, (i + 1) * 0.1));
        }
        if (night) {
            for (let i = 0; i < 70; i++) {
                if (Math.sin(lt * 3 + i) > -0.7) {
                    rect(ctx, rand(i, 1) * W, rand(i, 2) * 1200, 8, 8, th.panel);
                }
            }
        } else {
            rect(ctx, 800, 160, 160, 160, white);
            rect(ctx, 820, 140, 120, 200, white);
            rect(ctx, 780, 180, 200, 120, white);
        }
        for (let i = 0; i < 6; i++) {
            const speed = 14 + rand(i, 4) * 26;
            const x = cycle(rand(i, index) * 1400 + lt * speed + index * 200, 1500) - 300;
            cloud(ctx, x, 220 + i * 170, 36 + rand(i, 6) * 30, white);
        }
        // Hills, then the meadow.
        const far = mix(th.blobA, th.background, 0.5);
        const near = mix(th.blobA, th.background, 0.22);
        for (let x = 0; x < W; x += 16) {
            const w = x + index * 300 + lt * 6;
            rect(ctx, x, 1330 - Math.sin(w / 210) * 80 - Math.sin(w / 90) * 24, 16, 600, far);
            rect(ctx, x, 1470 - Math.sin(w / 160 + 2) * 60, 16, 600, near);
        }
        const dark = mix(th.blobA, th.text, 0.35);
        const trunk = mix(th.text, "#8a5a30", 0.5);
        for (let i = 0; i < 9; i++) {
            pine(ctx, ((rand(i, index, 7) * 1300 + i * 130) % 1250) - 80, 1590 + (i % 3) * 20, 170 + rand(i, 3) * 80, th.blobA, dark, trunk);
        }
        rect(ctx, 0, 1600, W, 320, th.blobA);
        for (let i = 0; i < 60; i++) {
            const x = rand(i, index, 2) * W;
            const y = 1620 + rand(i, 8) * 280;
            const sway = Math.sin(lt * 4 + i) > 0 ? 4 : 0;
            rect(ctx, x + sway, y, 8, 16, dark);
            rect(ctx, x + 12 + sway, y - 8, 8, 24, dark);
            rect(ctx, x + 24 + sway, y, 8, 16, dark);
        }
    },

    // Stripes close over the old slide from both sides and open on the new one.
    transition(r, ctx, index, lt, t) {
        const closing = t < 0.5;
        if (closing) {
            r.drawSlide(ctx, index - 1, r.endOf(index - 1));
        } else {
            r.drawSlide(ctx, index, lt);
        }
        const cover = closing ? easeOut(t / 0.5) : 1 - easeOut((t - 0.5) / 0.5);
        const n = 16;
        for (let i = 0; i < n; i++) {
            const w = W * cover;
            rect(ctx, i % 2 === 0 ? 0 : W - w, (i * H) / n, w, H / n + 4, r.theme.text);
        }
    },

    enter(r, ctx, p, t) {
        if (t < 0) {
            ctx.globalAlpha = 0;
        }
        r.typed = Math.max(0, t) * TYPE_SPEED;
    },

    title(r, ctx, str, y) {
        const opts = {size: 64, maxLines: 3, align: "center", maxWidth: r.width - 96, color: r.theme.title, lineHeight: 1.1};
        const h = r.text(ctx, str, 0, 0, {...opts, dry: true});
        box(r, ctx, r.pad, y, r.width, h + 68);
        r.text(ctx, str, W / 2, y, {...opts, within: h + 68});
        return y + h + 68;
    },

    subtitle(r, ctx, str, y) {
        const opts = {size: 32, align: "center", color: r.theme.muted, maxWidth: r.width - 96, maxLines: 2};
        const h = r.text(ctx, str, 0, 0, {...opts, dry: true});
        box(r, ctx, r.pad, y + 12, r.width, h + 48);
        r.text(ctx, str, W / 2, y + 40, opts);
        return y + h + 48;
    },

    row(r, ctx, {x, y, w, h, share, lt, small}) {
        box(r, ctx, x, y, w, h);
        if (share && !small) {
            meter(r, ctx, x + 40, y + h - 44, w - 80, share * easeOut(clamp01(lt / 1)));
        }
    },

    tile(r, ctx, {x, y, w, h}) {
        box(r, ctx, x, y, w, h);
    },

    panel: box,

    frame(r, ctx, {x, y, w, h, circle: round}) {
        const ink = r.theme.text;
        if (round) {
            return;
        }
        rect(ctx, x - 8, y - 8, w + 16, 8, ink);
        rect(ctx, x - 8, y + h, w + 16, 8, ink);
        rect(ctx, x - 8, y, 8, h, ink);
        rect(ctx, x + w, y, 8, h, ink);
    },

    bar(r, ctx, {x, y, w, h, best}) {
        const th = r.theme;
        rect(ctx, x, y, w, h, th.text);
        rect(ctx, x + 4, y + 4, w - 8, h - 4, best ? th.highlight : th.blobA);
        rect(ctx, x + 8, y + 8, 8, h - 8, mix(best ? th.highlight : th.blobA, "#ffffff", 0.4));
    },

    progress(r, ctx, index, p) {
        const n = r.slides.length;
        const w = (W - 112) / n;
        for (let i = 0; i < n; i++) {
            const x = 56 + i * w;
            rect(ctx, x, 40, w - 8, 24, r.theme.text);
            rect(ctx, x + 4, 44, w - 16, 16, r.theme.panel);
            rect(ctx, x + 4, 44, (w - 16) * (i < index ? 1 : i === index ? p : 0), 16, r.theme.highlight);
        }
    },

    post(r, ctx) {
        low ||= makeCanvas(W / PIXEL, H / PIXEL);
        const small = low.getContext("2d", {willReadFrequently: true});
        small.imageSmoothingEnabled = true;
        small.drawImage(r.canvas, 0, 0, low.width, low.height);
        if (r.theme.mono) {
            // Reduce every pixel to the closest of the four shades of the screen.
            const th = r.theme;
            const shades = [th.text, th.blobA, th.background, th.panel].map(toRGB);
            const level = (c) => 0.3 * c[0] + 0.59 * c[1] + 0.11 * c[2];
            const levels = shades.map(level);
            const img = small.getImageData(0, 0, low.width, low.height);
            const d = img.data;
            for (let i = 0; i < d.length; i += 4) {
                const v = 0.3 * d[i] + 0.59 * d[i + 1] + 0.11 * d[i + 2];
                let best = 0;
                for (let k = 1; k < 4; k++) {
                    if (Math.abs(levels[k] - v) < Math.abs(levels[best] - v)) {
                        best = k;
                    }
                }
                [d[i], d[i + 1], d[i + 2]] = shades[best];
            }
            small.putImageData(img, 0, 0);
        }
        ctx.imageSmoothingEnabled = false;
        ctx.drawImage(low, 0, 0, W, H);
    },

    slides: {
        intro(r, ctx, s, lt) {
            const th = r.theme;
            const drop = snap((1 - easeOut(clamp01(lt / 0.8))) * -700);
            ctx.save();
            ctx.translate(0, drop);
            box(r, ctx, r.pad, 170, r.width, 560);
            r.text(ctx, s.kicker, W / 2, 232, {size: 64, color: th.muted, align: "center"});
            r.text(ctx, s.year, W / 2 + 8, 328, {size: 224, color: th.text, align: "center"});
            r.text(ctx, s.year, W / 2, 320, {size: 224, color: th.highlight, align: "center"});
            r.text(ctx, s.title, W / 2, 580, {size: 96, color: th.blobB, align: "center"});
            ctx.restore();
            r.appear(ctx, lt, 0.8, () => portrait(r, ctx, s.photo || s.avatar, W / 2 - 220, 830, 440));
            r.appear(ctx, lt, 1.1, () => {
                const opts = {size: 64, color: th.text, align: "center", maxLines: 2, maxWidth: r.width - 96};
                const h = r.text(ctx, s.clubName, 0, 0, {...opts, dry: true});
                box(r, ctx, r.pad, 1370, r.width, h + 72);
                r.text(ctx, s.clubName, W / 2, 1412, opts);
            });
            if (lt > 1.8 && Math.sin(lt * 6) > -0.3) {
                r.text(ctx, "PRESS START", W / 2 + 4, 1764, {size: 64, color: th.text, align: "center"});
                r.text(ctx, "PRESS START", W / 2, 1760, {size: 64, color: th.panel, align: "center"});
            }
        },

        teaser(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0.2, () => {
                box(r, ctx, W / 2 - 284, 400, 568, 568);
                rect(ctx, W / 2 - 252, 432, 504, 504, mix(th.panel, th.text, 0.15));
            });
            if (lt > 0.5) {
                // A shadowy figure, nobody knows yet who it is.
                const hop = Math.sin(lt * 5) > 0 ? 8 : 0;
                rect(ctx, W / 2 - 80, 520 - hop, 160, 160, th.text);
                rect(ctx, W / 2 - 100, 540 - hop, 200, 120, th.text);
                rect(ctx, W / 2 - 160, 720 - hop, 320, 216 + hop, th.text);
                rect(ctx, W / 2 - 128, 696 - hop, 256, 40, th.text);
                r.text(ctx, "?", W / 2, 770 - hop, {size: 128, color: th.panel, align: "center"});
            }
            r.appear(ctx, lt, 0.8, () => {
                box(r, ctx, r.pad, 1180, r.width, 400);
                r.text(ctx, s.sentence, r.pad + 56, 1244, {size: 64, color: th.text, maxWidth: r.width - 112, maxLines: 4, lineHeight: 1.3});
            });
            if (lt > 2.2 && Math.sin(lt * 8) > 0) {
                rect(ctx, W - r.pad - 88, 1516, 32, 12, th.highlight);
                rect(ctx, W - r.pad - 80, 1528, 16, 8, th.highlight);
            }
        },

        member(r, ctx, s, lt) {
            const th = r.theme;
            confetti(ctx, [th.highlight, th.blobB, th.panel, th.title], lt, 16);
            const y = r.title(ctx, s.title, lt, r.top) + 44;
            const slide = snap((1 - easeOut(clamp01(lt / 0.7))) * 700);
            ctx.save();
            ctx.translate(slide, 0);
            portrait(r, ctx, s.photo || s.avatar, W / 2 - 200, y + 24, 400);
            ctx.restore();
            let next = y + 490;
            r.appear(ctx, lt, 0.6, () => {
                const name = {size: 96, color: th.highlight, align: "center", maxWidth: r.width - 96};
                const message = {size: 32, color: th.muted, align: "center", maxLines: 5, maxWidth: r.width - 112, lineHeight: 1.3};
                const nameH = r.text(ctx, s.name, 0, 0, {...name, dry: true});
                const messageH = s.message ? r.text(ctx, s.message, 0, 0, {...message, dry: true}) + 20 : 0;
                box(r, ctx, r.pad, next, r.width, nameH + messageH + 68);
                r.text(ctx, s.name, W / 2, next + 40, name);
                if (s.message) {
                    r.text(ctx, s.message, W / 2, next + 52 + nameH, message);
                }
                next += nameH + messageH + 68;
            });
            r.tiles(ctx, s.stats, next + 20, lt, {delay: 1.1});
        },
    },
};
