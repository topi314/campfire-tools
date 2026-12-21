// The podium for two or three members of the year. Its steps are the cards of the design, also in the spotlight show.

import {circle, clamp01, confetti, easeOut, easeOutBack, roundRect} from "./draw.js";
import {fontOf} from "./themes.js";

// From light to dark, for first, second and third place.
const METALS = [["#fff0a8", "#f2b824", "#a8730c"], ["#ffffff", "#c3cbd8", "#7c8799"], ["#ffd3a6", "#d08a4c", "#83491c"]];

function metal(ctx, place, y, h) {
    const g = ctx.createLinearGradient(0, y, 0, y + h);
    METALS[place].forEach((color, i) => g.addColorStop(i / 2, color));
    return g;
}

// shape is round, or has corners for pixel designs.
function shape(ctx, x, y, radius, square) {
    roundRect(ctx, x - radius, y - radius, radius * 2, radius * 2, square ? 0 : radius);
}

// podiumColumns returns the places from left to right: the winner is in the middle of three.
const podiumColumns = (count) => (count > 2 ? [1, 0, 2] : [0, 1]);

// podiumX returns where the middle of every place is.
export function podiumX(count, left, width) {
    const order = podiumColumns(count);
    const w = Math.min(width / count, 420);
    return order.map((_, place) => left + width / 2 + (order.indexOf(place) - (count - 1) / 2) * w);
}

// podiumStart returns when a place is on the podium. Everybody knows them by now, so it is quick.
export const podiumStart = (place, count) => 0.2 + (count - 1 - place) * 0.28;

// revealAt returns when a place is revealed. Before that there are only the numbers and a silhouette.
export const revealAt = (end) => Math.max(end - 1.9, end * 0.56);

// statAt returns when a number of a place is shown. They are all there a moment before the reveal.
export function statAt(i, count, end) {
    const last = revealAt(end) - Math.min(0.7, end * 0.16);
    return 0.35 + (i / Math.max(count, 1)) * (last - 0.35);
}

// portraitOf returns where the picture of a place is.
export function portraitOf(top, bottom) {
    const radius = Math.min(230, (bottom - top) * 0.17);
    return {y: top + radius + 24, radius};
}

// place draws one member between top and bottom: the numbers one by one, then a flash, and then who it is.
export function place(r, ctx, s, lt, {top, bottom, left, width, surface}) {
    const th = r.theme;
    const end = r.endOf(r.index);
    const reveal = revealAt(end);
    const square = r.design.radius === 0;
    const pixels = !!fontOf(th).grid;
    const x = left + width / 2;
    const {y, radius} = portraitOf(top, bottom);
    const since = lt - reveal;
    const known = since >= 0;
    const enter = easeOutBack(clamp01((lt - 0.1) / 0.5));
    if (enter <= 0) {
        return;
    }

    // It gets restless right before the reveal.
    const tense = known ? 0 : clamp01((since + 1) / 1);
    const shake = tense * tense * 9;
    const pop = known ? 1 + 0.22 * Math.max(0, 1 - since / 0.35) : 1 + 0.03 * Math.sin(lt * (5 + tense * 12));
    ctx.save();
    ctx.translate(x + Math.sin(lt * 71) * shake, y + Math.cos(lt * 83) * shake);
    ctx.scale(enter * pop, enter * pop);
    ctx.fillStyle = metal(ctx, s.place, -radius, radius * 2);
    const edge = (size) => (square ? shape(ctx, 0, 0, size, true) : r.outline(ctx, 0, 0, size));
    edge(radius);
    ctx.fill();
    const inner = radius - 14;
    if (known) {
        r.drawImage(ctx, s.avatar, -inner, -inner, inner * 2, inner * 2, {circle: !square, frame: false});
    } else {
        ctx.save();
        edge(inner);
        ctx.clip();
        ctx.fillStyle = "#15172a";
        ctx.fillRect(-radius, -radius, radius * 2, radius * 2);
        ctx.fillStyle = "#04050b";
        ctx.beginPath();
        ctx.ellipse(0, inner * 1.06, inner * 0.72, inner * 0.62, 0, 0, Math.PI * 2);
        ctx.fill();
        circle(ctx, 0, -inner * 0.12, inner * 0.42);
        ctx.fill();
        ctx.restore();
        r.text(ctx, "?", 0, -inner * 0.12, {size: pixels ? 128 : inner * 0.62, color: "#ffffff", align: "center", baseline: "middle"});
    }
    ctx.restore();

    // The medal tells from the start which place this is about.
    const medal = Math.max(radius * 0.52, 76);
    const [mx, my] = [x + radius * 0.76, y + radius * 0.72];
    ctx.save();
    ctx.translate(mx, my);
    ctx.scale(enter, enter);
    ctx.fillStyle = "#ffffff";
    shape(ctx, 0, 0, medal / 2 + 7, square);
    ctx.fill();
    ctx.fillStyle = metal(ctx, s.place, -medal / 2, medal);
    shape(ctx, 0, 0, medal / 2, square);
    ctx.fill();
    r.text(ctx, s.place + 1, 0, -medal / 2, {size: pixels ? 64 : medal * 0.66, color: "#33240a", align: "center", maxWidth: medal, within: medal});
    ctx.restore();

    const nameTop = y + radius + Math.min(54, radius * 0.3);
    const nameH = Math.min(150, (bottom - top) * 0.11);
    const opts = {size: nameH * 0.68, minSize: 34, align: "center", maxWidth: width - 60, within: nameH};
    r.appear(ctx, lt, 0.2, () => surface(left, nameTop, width, nameH));
    if (known) {
        const p = easeOutBack(clamp01(since / 0.4));
        ctx.save();
        ctx.translate(x, nameTop + nameH / 2);
        ctx.scale(p, p);
        r.text(ctx, s.name, 0, -nameH / 2, {...opts, color: th.highlight});
        ctx.restore();
    } else {
        r.appear(ctx, lt, 0.3, () => r.text(ctx, "? ? ?", x, nameTop, {...opts, color: th.muted}));
    }

    const gap = 18;
    const first = nameTop + nameH + 26;
    const count = s.stats.length;
    const rows = Math.ceil(count / 2);
    const h = Math.min(210, (bottom - first - gap * (rows - 1)) / Math.max(rows, 1));
    const w = (width - gap) / 2;
    s.stats.forEach((stat, i) => {
        const p = easeOutBack(clamp01((lt - statAt(i, count, end)) / 0.35));
        if (p <= 0) {
            return;
        }
        const wide = i === count - 1 && count % 2 === 1;
        const tw = wide ? width : w;
        ctx.save();
        ctx.translate(left + (i % 2) * (w + gap) + tw / 2, first + Math.floor(i / 2) * (h + gap) + h / 2);
        // Every number comes down from close up.
        const scale = 1 + 0.5 * (1 - p);
        ctx.globalAlpha *= clamp01(p);
        ctx.scale(scale, scale);
        surface(-tw / 2, -h / 2, tw, h);
        r.text(ctx, stat.value, 0, -h / 2 + h * 0.06, {size: h * 0.42, minSize: 20, color: th.title, align: "center", maxWidth: tw - 36, within: h * 0.58});
        r.text(ctx, stat.label, 0, -h / 2 + h * 0.62, {size: Math.min(36, h * 0.2), minSize: 16, color: th.muted, align: "center", maxWidth: tw - 30, within: h * 0.3});
        ctx.restore();
    });

    if (known) {
        confetti(ctx, [METALS[s.place][0], METALS[s.place][1], th.highlight, th.blobA, th.blobB], since, square ? 16 : 0);
    }
    // One flash of light. It isn't repeated, and it goes away slowly enough for the eyes.
    const bright = since < 0 ? clamp01((since + 0.22) / 0.22) : 1 - easeOut(clamp01(since / 0.7));
    if (bright > 0) {
        const reach = 260 + 900 * bright;
        const g = ctx.createRadialGradient(x, y, 0, x, y, reach);
        g.addColorStop(0, `rgba(255, 255, 255, ${bright})`);
        g.addColorStop(0.3, `rgba(255, 250, 230, ${bright * 0.9})`);
        g.addColorStop(1, "rgba(255, 244, 205, 0)");
        ctx.fillStyle = g;
        ctx.fillRect(x - reach, y - reach, reach * 2, reach * 2);
    }
}

// podium draws the members between top and bottom, with the message and their numbers below. surface draws a card.
export function podium(r, ctx, s, lt, {top, bottom, left, width, surface}) {
    const {members, stats, message} = s;
    const n = members.length;
    const column = Math.min(width / n, 420);
    const x = podiumX(n, left, width);
    const inner = column - 20;
    const th = r.theme;
    const square = r.design.radius === 0;

    const messageOpts = {size: 40, color: th.text, align: "center", maxLines: 3, minSize: 26, lineHeight: 1.15, maxWidth: width - 60};
    const messageH = message ? r.text(ctx, message, 0, 0, {...messageOpts, dry: true}) + 50 : 0;
    const rowGap = 12;
    const nameOpts = {size: 46, color: th.title, align: "center", maxLines: 2, minSize: 22, lineHeight: 1.02, maxWidth: inner - 24};
    const nameH = Math.max(...members.map((m) => r.text(ctx, m.name, 0, 0, {...nameOpts, dry: true})));
    // The podium needs most of the space, so there may only be room for the first numbers. It doesn't have to be higher
    // than the winner with their picture on the highest step.
    const highest = nameH + 244 + inner;
    const share = Math.max((bottom - top) * 0.36, bottom - top - messageH - highest - 60);
    // Pixel letters can't be small.
    const pixels = !!fontOf(th).grid;
    const least = pixels ? 128 : 92;
    const rows = stats.slice(0, Math.max(1, Math.floor(share / least)));
    const rowH = rows.length ? Math.min(136, share / rows.length - rowGap) : 0;
    const below = messageH + (messageH ? 20 : 0) + rows.length * (rowH + rowGap);
    const h = Math.min(bottom - top - below - 24, highest);
    // What is left over goes above and below.
    top += Math.max(0, bottom - top - below - 24 - h) * 0.4;
    const floor = top + h;
    // Every step has the name and a medal, the better ones are higher.
    const medal = Math.max(44, Math.min(84, h * 0.12));
    const stepOf = (place) => nameH + medal + 40 + (2 - place) * Math.min(52, h * 0.07);

    members.forEach((member, place) => {
        // Who shares a place has the same step and medal.
        const rank = s.ranks?.[place] ?? place;
        const start = podiumStart(place, n);
        const rise = easeOut(clamp01((lt - start) / 0.5));
        if (rise <= 0) {
            return;
        }
        const step = stepOf(rank);
        const y = floor - step;
        const p = easeOutBack(clamp01((lt - start - 0.2) / 0.5));
        ctx.save();
        ctx.globalAlpha *= clamp01((lt - start) / 0.2);
        ctx.translate(0, (1 - rise) * step * 0.6);
        surface(x[place] - column / 2 + 6, y, column - 12, step);
        r.text(ctx, member.name, x[place], y + 10, {...nameOpts, within: nameH + 10});
        const cy = y + nameH + 20 + (step - nameH - 20) / 2;
        ctx.fillStyle = metal(ctx, rank, cy - medal / 2, medal);
        shape(ctx, x[place], cy, medal / 2, square);
        ctx.fill();
        r.text(ctx, rank + 1, x[place], cy - medal / 2, {size: pixels ? 32 : medal * 0.66, color: "#33240a", align: "center", maxWidth: medal, within: medal});
        ctx.restore();

        if (p <= 0) {
            return;
        }
        // The winner's picture is the largest one, they all have to fit above their step.
        const size = Math.max(Math.min(inner, h - stepOf(0) - 12) * (rank ? 0.82 : 1), 40);
        ctx.save();
        ctx.translate(x[place], y - 12 - size / 2);
        ctx.scale(p, p);
        ctx.fillStyle = metal(ctx, rank, -size / 2, size);
        if (square) {
            shape(ctx, 0, 0, size / 2, true);
        } else {
            r.outline(ctx, 0, 0, size / 2);
        }
        ctx.fill();
        const half = size / 2 - Math.max(size * 0.04, 8);
        r.drawImage(ctx, member.avatar, -half, -half, half * 2, half * 2, {circle: !square, frame: false});
        ctx.restore();
    });

    let y = floor + 24;
    const done = podiumStart(0, n) + 0.5;
    if (message) {
        const top = y;
        r.appear(ctx, lt, done, () => {
            surface(left, top, width, messageH);
            r.text(ctx, message, left + width / 2, top, {...messageOpts, within: messageH});
        });
        y += messageH + 20;
    }
    rows.forEach((row, i) => r.appear(ctx, lt, done + 0.1 + i * 0.08, () => {
        const rowY = y + i * (rowH + rowGap);
        surface(left, rowY, width, rowH);
        const head = rowH * 0.4;
        r.text(ctx, row.label, left + width / 2, rowY + 4, {size: Math.min(34, rowH * 0.29), minSize: 16, color: th.muted, align: "center", maxWidth: width - 40, within: head});
        row.values.forEach((value, place) => r.text(ctx, value || "–", x[place], rowY + head, {
            size: pixels ? 32 : Math.min(54, rowH * 0.44), minSize: 20, color: th.title, align: "center", maxWidth: inner - 10, within: rowH - head - 4,
        }));
    }));
}
