// Club passport: a travel journal with taped photos, ink stamps and pages that turn.

import {t} from "../i18n.js";
import {alpha, mix} from "../themes.js";
import {circle, clamp01, confetti, easeInOut, easeOut, flame, H, rand, roundRect, star, titleCase, W} from "../draw.js";

const GOLD = "#e3c069";

// stampMark draws an ink stamp: a ring with the campfire, or a box with words.
function stampMark(r, ctx, x, y, size, color, rotate, {words = "", opacity = 0.5} = {}) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(rotate);
    ctx.globalAlpha *= opacity;
    ctx.strokeStyle = color;
    ctx.fillStyle = color;
    if (words) {
        const w = size * 2.6;
        ctx.lineWidth = size * 0.07;
        roundRect(ctx, -w / 2, -size / 2, w, size, size * 0.16);
        ctx.stroke();
        ctx.lineWidth = size * 0.025;
        roundRect(ctx, -w / 2 + size * 0.1, -size * 0.4, w - size * 0.2, size * 0.8, size * 0.1);
        ctx.stroke();
        r.text(ctx, words, 0, size * 0.03, {size: size * 0.42, color, align: "center", baseline: "middle", maxWidth: w - size * 0.35, maxLines: 1, minSize: 12});
    } else {
        ctx.lineWidth = size * 0.05;
        circle(ctx, 0, 0, size);
        ctx.stroke();
        ctx.lineWidth = size * 0.02;
        circle(ctx, 0, 0, size * 0.88);
        ctx.stroke();
        for (let i = 0; i < 24; i++) {
            const a = (i / 24) * Math.PI * 2;
            circle(ctx, Math.cos(a) * size * 0.76, Math.sin(a) * size * 0.76, size * 0.025);
            ctx.fill();
        }
        flame(ctx, 0, -size * 0.03, size * 0.95);
        ctx.fill();
    }
    ctx.restore();
}

function tape(ctx, x, y, w, rotate, color) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(rotate);
    ctx.fillStyle = color;
    ctx.beginPath();
    const h = 46;
    ctx.moveTo(-w / 2, -h / 2);
    ctx.lineTo(w / 2, -h / 2);
    for (let i = 0; i <= 4; i++) {
        ctx.lineTo(w / 2 + (i % 2 ? -8 : 0), -h / 2 + (i / 4) * h);
    }
    for (let i = 4; i >= 0; i--) {
        ctx.lineTo(-w / 2 + (i % 2 ? 8 : 0), -h / 2 + (i / 4) * h);
    }
    ctx.closePath();
    ctx.fill();
    ctx.restore();
}

// wavy draws a line like a pen would, not quite straight.
function wavy(ctx, x, y, w, color, width = 4) {
    ctx.beginPath();
    for (let i = 0; i <= 24; i++) {
        ctx.lineTo(x + (i / 24) * w, y + Math.sin(i * 1.3 + x) * 2.2 + Math.sin(i * 0.4) * 2);
    }
    ctx.strokeStyle = color;
    ctx.lineWidth = width;
    ctx.lineCap = "round";
    ctx.stroke();
}

function inkCircle(ctx, x, y, radius, color, seed) {
    ctx.beginPath();
    for (let i = 0; i <= 34; i++) {
        const a = (i / 30) * Math.PI * 2 + seed;
        const rr = radius * (1 + 0.035 * Math.sin(i * 0.9 + seed * 3));
        ctx.lineTo(x + Math.cos(a) * rr, y + Math.sin(a) * rr * 0.96);
    }
    ctx.strokeStyle = color;
    ctx.lineWidth = 5;
    ctx.lineCap = "round";
    ctx.stroke();
}

function paperCard(r, ctx, x, y, w, h, radius = 10) {
    ctx.shadowColor = "rgba(60, 40, 10, 0.25)";
    ctx.shadowBlur = 16;
    ctx.shadowOffsetY = 6;
    ctx.fillStyle = r.theme.panel;
    roundRect(ctx, x, y, w, h, radius);
    ctx.fill();
    ctx.shadowColor = "transparent";
}

function cover(r, ctx) {
    const th = r.theme;
    const g = ctx.createLinearGradient(0, 0, W, H);
    g.addColorStop(0, mix(th.blobA, "#ffffff", 0.1));
    g.addColorStop(0.5, th.blobA);
    g.addColorStop(1, mix(th.blobA, "#000000", 0.28));
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, W, H);
    // Leather texture.
    for (let i = 0; i < 900; i++) {
        ctx.fillStyle = i % 2 ? "rgba(255, 255, 255, 0.035)" : "rgba(0, 0, 0, 0.06)";
        circle(ctx, rand(i, 1) * W, rand(i, 2) * H, 3 + rand(i, 3) * 7);
        ctx.fill();
    }
    ctx.fillStyle = "rgba(0, 0, 0, 0.25)";
    ctx.fillRect(0, 0, 34, H);
    ctx.strokeStyle = GOLD;
    ctx.lineWidth = 6;
    roundRect(ctx, 76, 96, W - 136, H - 180, 34);
    ctx.stroke();
    ctx.lineWidth = 2;
    roundRect(ctx, 92, 112, W - 168, H - 212, 24);
    ctx.stroke();
}

export default {
    pad: 92,
    top: 140,
    bottom: H - 130,
    radius: 6,
    upper: false,
    rowGap: 0,
    rowPad: 10,
    valueRight: true,
    tiles: true,
    tileGap: 30,
    transitionTime: 0.95,
    transitionLead: 0.3,
    still: true,

    background(r, ctx, index) {
        const th = r.theme;
        if (r.slides[index].kind === "intro") {
            cover(r, ctx);
            return;
        }
        // Fine wavy security lines, like on real passport pages.
        ctx.lineWidth = 2;
        for (let k = 0; k < 26; k++) {
            ctx.beginPath();
            for (let x = 0; x <= W; x += 30) {
                ctx.lineTo(x, k * 80 + Math.sin(x / 130 + k * 0.5 + index) * 34 + Math.sin(x / 47 + k) * 8);
            }
            ctx.strokeStyle = alpha(k % 2 ? th.blobB : th.blobA, 0.1);
            ctx.stroke();
        }
        // Old stamps, different on every page.
        const colors = [th.blobB, th.highlight, th.title, th.blobA];
        for (let i = 0; i < 5; i++) {
            const left = i % 2 === 0;
            stampMark(r, ctx,
                left ? 70 + rand(index, i) * 220 : W - 70 - rand(index, i) * 220,
                240 + i * 360 + rand(index, i, 2) * 140,
                120 + rand(i, index, 3) * 60, colors[(i + index) % 4], (rand(index, i, 5) - 0.5) * 1.2, {opacity: 0.13});
        }
        // The fold on the left and worn edges.
        const fold = ctx.createLinearGradient(0, 0, 120, 0);
        fold.addColorStop(0, "rgba(70, 45, 10, 0.35)");
        fold.addColorStop(1, "rgba(70, 45, 10, 0)");
        ctx.fillStyle = fold;
        ctx.fillRect(0, 0, 120, H);
        ctx.setLineDash([22, 18]);
        ctx.strokeStyle = alpha(th.blobA, 0.45);
        ctx.lineWidth = 4;
        ctx.beginPath();
        ctx.moveTo(26, 0);
        ctx.lineTo(26, H);
        ctx.stroke();
        ctx.setLineDash([]);
        r.text(ctx, t("page", {a: index, b: r.slides.length - 1}), W / 2, H - 98, {size: 32, color: alpha(th.muted, 0.7), align: "center", baseline: "middle"});
    },

    // The old page turns over its left edge and shows the new one below.
    transition(r, ctx, index, lt, t) {
        const p = easeInOut(t);
        const page = r.lastFrame(index - 1);
        r.drawSlide(ctx, index, lt);
        ctx.fillStyle = `rgba(30, 20, 5, ${0.45 * (1 - p)})`;
        ctx.fillRect(0, 0, W, H);
        const width = Math.cos((p * Math.PI) / 2);
        ctx.save();
        ctx.shadowColor = "rgba(0, 0, 0, 0.5)";
        ctx.shadowBlur = 60;
        ctx.transform(Math.max(width, 0.001), -0.07 * Math.sin(p * Math.PI), 0, 1, 0, 0);
        ctx.drawImage(page, 0, 0);
        ctx.shadowColor = "transparent";
        const shade = ctx.createLinearGradient(0, 0, W, 0);
        shade.addColorStop(0, `rgba(0, 0, 0, ${0.5 * p})`);
        shade.addColorStop(0.7, `rgba(0, 0, 0, ${0.1 * p})`);
        shade.addColorStop(1, `rgba(255, 255, 255, ${0.3 * p})`);
        ctx.fillStyle = shade;
        ctx.fillRect(0, 0, W, H);
        ctx.restore();
    },

    // Things get pressed onto the page like a stamp.
    enter(r, ctx, p, t) {
        const press = 1 + 0.12 * (1 - easeOut(clamp01(t / 0.35)));
        ctx.globalAlpha *= clamp01(p * 1.4);
        ctx.translate(W / 2, H / 2);
        ctx.scale(press, press);
        ctx.translate(-W / 2, -H / 2);
    },

    title(r, ctx, str, y, opts) {
        const th = r.theme;
        const text = {size: Math.min(opts.size || 80, 88), maxLines: 2, color: th.title, maxWidth: r.width, minSize: 48, balance: true};
        const after = r.text(ctx, str, r.pad, y, text);
        wavy(ctx, r.pad, after + 14, Math.min(r.textWidth(ctx, str, text.size), r.width), th.highlight, 7);
        return after + 26;
    },

    subtitle(r, ctx, str, y) {
        return r.text(ctx, str, r.pad, y + 12, {size: 34, color: r.theme.muted, maxLines: 2});
    },

    row(r, ctx, {x, y, w, h, small}) {
        if (small) {
            paperCard(r, ctx, x, y + 8, w, h - 16);
            return;
        }
        wavy(ctx, x, y + h - 2, w, alpha(r.theme.title, 0.35), 3);
    },

    rank(r, ctx, {x, cy, h, i}) {
        const size = Math.min(h * 0.6, 96);
        const color = i === 0 ? r.theme.highlight : r.theme.title;
        inkCircle(ctx, x + size / 2 + 4, cy, size / 2, color, i + 1);
        r.text(ctx, i + 1, x + size / 2 + 4, cy + 2, {size: size * 0.6, color, align: "center", baseline: "middle"});
        return size + 34;
    },

    // Tiles look like ticket stubs.
    tile(r, ctx, {x, y, w, h, i}) {
        const th = r.theme;
        ctx.translate(x + w / 2, y + h / 2);
        ctx.rotate((rand(i, 31) - 0.5) * 0.03);
        ctx.translate(-x - w / 2, -y - h / 2);
        ctx.shadowColor = "rgba(60, 40, 10, 0.25)";
        ctx.shadowBlur = 14;
        ctx.shadowOffsetY = 6;
        ctx.beginPath();
        ctx.moveTo(x, y);
        ctx.lineTo(x + w, y);
        ctx.lineTo(x + w, y + h / 2 - 22);
        ctx.arc(x + w, y + h / 2, 22, -Math.PI / 2, Math.PI / 2, true);
        ctx.lineTo(x + w, y + h);
        ctx.lineTo(x, y + h);
        ctx.lineTo(x, y + h / 2 + 22);
        ctx.arc(x, y + h / 2, 22, Math.PI / 2, -Math.PI / 2, true);
        ctx.closePath();
        ctx.fillStyle = th.panel;
        ctx.fill();
        ctx.shadowColor = "transparent";
        ctx.fillStyle = [th.blobB, th.highlight, th.title, th.blobA][i % 4];
        ctx.fillRect(x, y, w, 14);
    },

    panel: paperCard,

    frame(r, ctx, {x, y, w, h, circle: round, shape}) {
        const th = r.theme;
        if (round || w < 200) {
            shape();
            ctx.strokeStyle = th.panel;
            ctx.lineWidth = 8;
            ctx.stroke();
            shape();
            ctx.strokeStyle = alpha(th.title, 0.5);
            ctx.lineWidth = 2;
            ctx.stroke();
            return;
        }
        ctx.strokeStyle = th.panel;
        ctx.lineWidth = 26;
        ctx.strokeRect(x + 5, y + 5, w - 10, h - 10);
        ctx.strokeStyle = "rgba(60, 40, 10, 0.2)";
        ctx.lineWidth = 2;
        ctx.strokeRect(x - 9, y - 9, w + 18, h + 18);
        const color = alpha(mix(th.blobB, "#fff6c8", 0.65), 0.82);
        tape(ctx, x + 40, y + 6, 190, -0.5, color);
        tape(ctx, x + w - 40, y + 6, 190, 0.5, color);
    },

    bar(r, ctx, {x, y, w, h, best, i}) {
        const color = best ? r.theme.highlight : r.theme.title;
        ctx.fillStyle = alpha(color, best ? 0.85 : 0.22);
        ctx.fillRect(x, y, w, h);
        ctx.save();
        ctx.beginPath();
        ctx.rect(x, y, w, h);
        ctx.clip();
        ctx.strokeStyle = alpha(color, 0.6);
        ctx.lineWidth = 3;
        for (let k = -w; k < h + w; k += 18) {
            ctx.beginPath();
            ctx.moveTo(x, y + h - k);
            ctx.lineTo(x + w, y + h - k - w);
            ctx.stroke();
        }
        ctx.restore();
        ctx.strokeStyle = color;
        ctx.lineWidth = 4;
        ctx.strokeRect(x + rand(i) * 2, y, w, h);
    },

    // Page markers along the right edge.
    progress(r, ctx, index, p) {
        const n = r.slides.length;
        const gap = (H - 400) / n;
        for (let i = 0; i < n; i++) {
            const here = i === index;
            ctx.fillStyle = i <= index ? r.theme.highlight : alpha(r.theme.muted, 0.3);
            const w = here ? 22 + 14 * p : 14;
            roundRect(ctx, W - w, 200 + i * gap, w + 10, gap - 10, 6);
            ctx.fill();
        }
    },

    slides: {
        intro(r, ctx, s, lt) {
            const gold = {color: GOLD, align: "center"};
            r.appear(ctx, lt, 0.1, () => r.text(ctx, s.kicker, W / 2, 210, {size: 66, ...gold}));
            r.appear(ctx, lt, 0.3, () => r.text(ctx, t("clubPassport"), W / 2, 310, {size: 88, maxWidth: W - 260, ...gold}));
            r.appear(ctx, lt, 0.5, () => {
                star(ctx, W / 2, 830, 370, 320, 24);
                ctx.strokeStyle = GOLD;
                ctx.lineWidth = 8;
                ctx.stroke();
                r.drawImage(ctx, s.photo || s.avatar, W / 2 - 270, 560, 540, 540, {circle: true, frame: false});
                r.outline(ctx, W / 2, 830, 272, s.photo || s.avatar);
                ctx.lineWidth = 10;
                ctx.stroke();
            });
            r.appear(ctx, lt, 0.8, () => {
                r.text(ctx, s.title, W / 2, 1240, {size: 100, ...gold});
                r.text(ctx, s.year, W / 2, 1340, {size: 230, ...gold});
            });
            r.appear(ctx, lt, 1.1, () => r.text(ctx, s.clubName, W / 2, 1610, {size: 64, maxLines: 2, maxWidth: W - 260, ...gold}));
        },

        teaser(r, ctx, s, lt) {
            const th = r.theme;
            r.appear(ctx, lt, 0.2, () => {
                paperCard(r, ctx, r.pad, 260, r.width, 1060, 16);
                ctx.fillStyle = th.blobB;
                ctx.fillRect(r.pad, 290, r.width, 100);
                r.text(ctx, t("pageOfHonor"), W / 2, 342, {size: 56, color: "#ffffff", align: "center", baseline: "middle"});
                ctx.fillStyle = alpha(th.title, 0.12);
                ctx.fillRect(r.pad + 50, 450, 340, 440);
                circle(ctx, r.pad + 220, 600, 90);
                ctx.fillStyle = alpha(th.title, 0.35);
                ctx.fill();
                ctx.beginPath();
                ctx.ellipse(r.pad + 220, 890, 150, 170, 0, Math.PI, 0);
                ctx.fill();
            });
            [t("name"), t("rank"), titleCase(t("checkIns"))].forEach((label, i) => r.appear(ctx, lt, 0.6 + i * 0.3, () => {
                const y = 450 + i * 150;
                r.text(ctx, label, r.pad + 440, y, {size: 34, color: th.muted});
                wavy(ctx, r.pad + 440, y + 108, 400, alpha(th.title, 0.5));
                r.text(ctx, "? ? ?", r.pad + 450, y + 42, {size: 56, color: th.title});
            }));
            r.appear(ctx, lt, 1.4, () => r.text(ctx, s.sentence, W / 2, 1000, {
                size: 92, color: th.title, align: "center", maxLines: 3, maxWidth: r.width - 100,
            }));
            stampMark(r, ctx, W / 2, 1530, 130 + 6 * Math.sin(lt * 5), th.highlight, -0.1, {opacity: clamp01(lt - 1.6) * 0.8});
        },

        member(r, ctx, s, lt) {
            const th = r.theme;
            let y = r.title(ctx, s.title, lt, r.top, {size: 72}) + 44;
            const top = y;
            r.appear(ctx, lt, 0.2, () => r.drawImage(ctx, s.photo || s.avatar, r.pad + 10, top + 10, 420, 500));
            r.appear(ctx, lt, 0.5, () => {
                const x = r.pad + 490;
                const w = r.width - 490;
                r.text(ctx, t("name"), x, top + 10, {size: 34, color: th.muted});
                let after = r.text(ctx, s.name, x, top + 54, {size: 84, color: th.highlight, maxWidth: w, maxLines: 2, minSize: 34});
                wavy(ctx, x, after + 8, w, alpha(th.title, 0.5));
                if (s.message) {
                    after = r.text(ctx, t("remarks"), x, after + 40, {size: 34, color: th.muted});
                    r.text(ctx, s.message, x, after + 8, {size: 44, color: th.title, maxWidth: w, maxLines: 7, minSize: 28, lineHeight: 1.2});
                }
            });
            y = top + 590;
            r.tiles(ctx, s.stats, y, lt, {delay: 0.9, maxHeight: 230});
            // The big stamp comes down last.
            const p = clamp01((lt - 1.7) / 0.28);
            if (p > 0) {
                ctx.save();
                ctx.translate(r.pad + 300, top + 520);
                const scale = 1 + 1.6 * (1 - easeOut(p));
                ctx.scale(scale, scale);
                stampMark(r, ctx, 0, 0, 150, th.highlight, -0.16, {words: titleCase(t("memberOfYear")), opacity: 0.9 * p});
                ctx.restore();
            }
            confetti(ctx, [th.highlight, th.blobB, th.blobA, GOLD], lt - 0.6);
        },
    },
};
