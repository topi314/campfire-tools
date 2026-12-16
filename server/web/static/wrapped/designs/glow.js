// Glow: dark slides with drifting light blobs and big centered type.

import {t} from "../i18n.js";
import {alpha, luminance, mix} from "../themes.js";
import {circle, clamp01, confetti, easeOutBack, H, roundRect, star, W} from "../draw.js";

function badgeStar(r, ctx, lt, outer, inner, points) {
    const th = r.theme;
    ctx.save();
    ctx.rotate(lt * 0.25);
    star(ctx, 0, 0, outer, inner, points);
    ctx.fillStyle = th.highlight;
    ctx.fill();
    ctx.rotate(-0.4);
    star(ctx, 0, 0, outer * 1.1, inner * 1.12, points);
    ctx.strokeStyle = th.title;
    ctx.lineWidth = 8;
    ctx.stroke();
    ctx.restore();
}

export default {
    background(r, ctx, index, lt) {
        const th = r.theme;
        if (!th.blobs) {
            return;
        }
        const dark = luminance(th.background) < 0.5;
        const colors = [th.blobA, th.blobB, th.title, th.text, th.highlight];
        // Glow bands alternate between top, bottom and both, so consecutive slides look different.
        const bands = [[0], [H], [0, H]][index % 3];
        ctx.globalCompositeOperation = dark ? "lighter" : "multiply";
        for (const bandY of bands) {
            for (let k = 0; k < 5; k++) {
                const seed = (k * 0.37 + index * 0.21) % 1;
                const x = W * (0.1 + 0.8 * seed) + Math.sin(lt * 0.7 + k * 2.1 + index) * 90;
                // Blob centers sit around the edge, so the glow stays out of the titles.
                const y = bandY + (bandY === 0 ? -1 : 1) * (40 + 60 * Math.sin(k * 1.3 + index)) + Math.cos(lt * 0.6 + k * 1.7) * 50;
                const radius = 380 + 140 * Math.sin(k * 2.3 + index * 0.7);
                const color = colors[(k + index) % colors.length];
                const g = ctx.createRadialGradient(x, y, 0, x, y, radius);
                g.addColorStop(0, alpha(color, 0.6));
                g.addColorStop(0.5, alpha(color, dark ? 0.2 : 0.25));
                g.addColorStop(1, alpha(color, 0));
                ctx.fillStyle = g;
                ctx.fillRect(x - radius, y - radius, radius * 2, radius * 2);
            }
        }
    },

    slides: {
        intro(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0, () => r.text(ctx, s.kicker, W / 2, 200, {size: 84, color: th.muted, align: "center"}));
            const pop = easeOutBack(clamp01((lt - 0.15) / 0.8));
            ctx.save();
            ctx.translate(W / 2, 470);
            ctx.scale(pop, pop);
            r.text(ctx, s.year, 0, 0, {size: 330, color: th.title, align: "center", baseline: "middle", minSize: 200});
            ctx.restore();
            r.appear(ctx, lt, 0.4, () => r.text(ctx, s.title, W / 2, 620, {size: 130, color: th.muted, align: "center"}));
            const grow = easeOutBack(clamp01((lt - 0.6) / 0.9));
            ctx.save();
            ctx.translate(W / 2, 1180);
            ctx.scale(grow, grow);
            badgeStar(r, ctx, lt, 440, 320, 10);
            if (s.photo) {
                r.drawImage(ctx, s.photo, -290, -290, 580, 580, {radius: 40});
            } else if (s.avatar) {
                r.drawImage(ctx, s.avatar, -240, -240, 480, 480, {circle: true});
            }
            ctx.restore();
            r.appear(ctx, lt, 1.2, () => r.text(ctx, s.clubName, W / 2, 1660, {size: 76, color: th.text, align: "center", maxLines: 2}));
        },

        teaser(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0.2, () => r.text(ctx, t("andThe"), W / 2, 560, {size: 80, color: th.muted, align: "center"}));
            const pop = easeOutBack(clamp01((lt - 0.8) / 0.7));
            ctx.save();
            ctx.translate(W / 2, 700);
            ctx.scale(pop, pop);
            r.text(ctx, s.title, 0, 0, {size: 150, color: th.title, align: "center", maxLines: 3, minSize: 90});
            ctx.restore();
            r.appear(ctx, lt, 1.6, () => r.text(ctx, t("is"), W / 2, 1230, {size: 110, color: th.muted, align: "center"}));
            for (let i = 0; i < 3; i++) {
                r.appear(ctx, lt, 2 + i * 0.3, () => {
                    circle(ctx, W / 2 + (i - 1) * 100, 1450, 24 * (1 + 0.35 * Math.max(0, Math.sin(lt * 9 - i * 0.9))));
                    ctx.fillStyle = th.highlight;
                    ctx.fill();
                });
            }
        },

        member(r, ctx, s, lt) {
            const th = r.theme;
            confetti(ctx, [th.title, th.text, th.highlight, th.blobA, th.blobB], lt);
            r.title(ctx, s.title, lt, 110, {size: 80, maxLines: 2});
            const grow = easeOutBack(clamp01((lt - 0.1) / 0.8));
            ctx.save();
            ctx.translate(W / 2, 590);
            ctx.scale(grow, grow);
            badgeStar(r, ctx, lt, 310, 250, 12);
            r.drawImage(ctx, s.photo || s.avatar, -205, -205, 410, 410, {circle: true});
            ctx.restore();
            let y = 950;
            r.appear(ctx, lt, 0.5, () => {
                y = r.text(ctx, s.name, W / 2, y, {size: 124, color: th.highlight, align: "center", minSize: 44});
            });
            if (s.message) {
                r.appear(ctx, lt, 0.8, () => {
                    y = r.text(ctx, s.message, W / 2, y + 24, {size: 44, color: th.muted, align: "center", maxLines: 4, minSize: 30, lineHeight: 1.15});
                });
            }
            r.tiles(ctx, s.stats, y + 56, lt, {delay: 1, bottom: H - 80});
        },
    },

    frame(r, ctx, {shape, circle: round}) {
        shape();
        ctx.strokeStyle = round ? r.theme.background : mix(r.theme.background, r.theme.muted, 0.2);
        ctx.lineWidth = round ? 6 : 3;
        ctx.stroke();
    },

    bar(r, ctx, {x, y, w, h, best}) {
        ctx.fillStyle = best ? r.theme.highlight : alpha(r.theme.title, 0.7);
        roundRect(ctx, x, y, w, h, 14);
        ctx.fill();
    },
};
