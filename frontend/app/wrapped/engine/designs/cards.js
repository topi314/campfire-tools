// Trading cards: every slide is a collectible card on a playmat, with a type, HP, attacks and a weakness. Cards flip
// over to the next one.

import {t} from "../i18n.js";
import {alpha, luminance, mix} from "../themes.js";
import {
    circle, clamp01, confetti, cycle, easeInOut, easeOut, easeOutBack, flame, H, rand, roundRect, star, titleCase, W,
} from "../draw.js";

const CARD = {x: 36, y: 84, w: W - 72, h: H - 150};
const EDGE = 36;
const RAINBOW = ["#ff5e7a", "#ffb84d", "#fff27a", "#6df2a4", "#5ec8ff", "#b98cff", "#ff5e7a"];
// Where the line with weakness, resistance and retreat is.
const BATTLE = CARD.y + CARD.h - EDGE - 122;

// The types with their color and symbol. Their colors stand for something, so the theme doesn't change them.
const TYPES = {
    fire: ["#e2552c", (ctx, x, y, s) => flame(ctx, x, y - s * 0.05, s * 1.3)],
    water: ["#3d8fd6", (ctx, x, y, s) => {
        ctx.beginPath();
        ctx.moveTo(x, y - s * 0.62);
        ctx.bezierCurveTo(x + s * 0.2, y - s * 0.25, x + s * 0.44, y, x + s * 0.44, y + s * 0.2);
        ctx.arc(x, y + s * 0.2, s * 0.44, 0, Math.PI);
        ctx.bezierCurveTo(x - s * 0.44, y, x - s * 0.2, y - s * 0.25, x, y - s * 0.62);
    }],
    grass: ["#57a544", (ctx, x, y, s) => {
        ctx.beginPath();
        ctx.moveTo(x - s * 0.5, y + s * 0.5);
        ctx.quadraticCurveTo(x - s * 0.62, y - s * 0.5, x + s * 0.5, y - s * 0.5);
        ctx.quadraticCurveTo(x + s * 0.55, y + s * 0.6, x - s * 0.5, y + s * 0.5);
    }],
    electric: ["#e9b10f", (ctx, x, y, s) => {
        ctx.beginPath();
        [[0.2, -0.65], [-0.42, 0.1], [-0.04, 0.1], [-0.2, 0.65], [0.42, -0.14], [0.04, -0.14]].forEach(([px, py]) => ctx.lineTo(x + px * s, y + py * s));
        ctx.closePath();
    }],
    psychic: ["#9559b8", (ctx, x, y, s) => star(ctx, x, y, s * 0.64, s * 0.2, 4)],
    night: ["#4a5468", (ctx, x, y, s) => {
        ctx.beginPath();
        ctx.arc(x, y, s * 0.54, Math.PI * 0.35, Math.PI * 1.65);
        ctx.arc(x + s * 0.24, y, s * 0.46, Math.PI * 1.6, Math.PI * 0.4, true);
        ctx.closePath();
    }],
};
const ORDER = ["fire", "water", "grass", "psychic", "electric", "night"];
// What each type is afraid of, and what it doesn't mind.
const WEAK = {fire: "water", water: "electric", grass: "fire", electric: "night", psychic: "night", night: "grass"};
const STRONG = {fire: "grass", water: "fire", grass: "water", electric: "water", psychic: "grass", night: "psychic"};

const typeOf = (r) => ORDER[r.index % ORDER.length];
const typeColor = (r) => TYPES[typeOf(r)][0];
const asName = (str) => (str === str.toUpperCase() ? titleCase(str) : str);

function isHolo(r) {
    return ["member", "place", "podium", "intro"].includes(r.slides[r.index].kind);
}

function rainbow(ctx, offset, opacity) {
    const g = ctx.createLinearGradient(-400 + offset, 0, W - 100 + offset, H);
    RAINBOW.forEach((c, i) => g.addColorStop(i / (RAINBOW.length - 1), alpha(c, opacity)));
    return g;
}

// orb is an energy symbol: a shiny ball with the sign of its type, or a number.
function orb(r, ctx, type, x, y, radius, number) {
    const [color, sign] = TYPES[type];
    const g = ctx.createRadialGradient(x - radius * 0.35, y - radius * 0.4, radius * 0.1, x, y, radius);
    g.addColorStop(0, mix(color, "#ffffff", 0.55));
    g.addColorStop(0.5, color);
    g.addColorStop(1, mix(color, "#000000", 0.3));
    circle(ctx, x, y, radius);
    ctx.fillStyle = g;
    ctx.fill();
    ctx.strokeStyle = "rgba(0, 0, 0, 0.45)";
    ctx.lineWidth = Math.max(radius * 0.07, 2);
    ctx.stroke();
    if (number) {
        r.text(ctx, number, x, y + 2, {size: radius * 1.15, color: "#ffffff", align: "center", baseline: "middle", maxWidth: radius * 1.8});
        return;
    }
    sign(ctx, x, y, radius * 0.95);
    ctx.fillStyle = "#17151c";
    ctx.fill();
}

// metal is the shiny silver of frames and strips.
function metal(ctx, x, y, w, h) {
    const g = ctx.createLinearGradient(x, y, x + w, y + h);
    [[0, "#f7f7f2"], [0.25, "#b9bcc0"], [0.5, "#ffffff"], [0.75, "#a3a7ad"], [1, "#e9eaec"]].forEach(([at, color]) => g.addColorStop(at, color));
    return g;
}

// hitPoints finds a number on the slide that fits as HP.
function hitPoints(s) {
    if (s.kind === "teaser") {
        return "???";
    }
    const numbers = {
        intro: () => s.year,
        ranked: () => s.items[0]?.value,
        growth: () => s.rows[0] && Math.abs(s.rows[0].pct),
        months: () => Math.max(...s.months),
        newbies: () => s.number,
        member: () => s.stats[0]?.value,
        summary: () => s.stats[0]?.value,
    };
    const found = numbers[s.kind]?.();
    return /^[\d.,\u00a0]+$/.test(String(found ?? "")) && String(found) !== "0" ? String(found) : "100";
}

function drawCard(r, ctx, lt) {
    const th = r.theme;
    const color = typeColor(r);
    const inside = {x: CARD.x + EDGE, y: CARD.y + EDGE, w: CARD.w - 2 * EDGE, h: CARD.h - 2 * EDGE};
    // The border, with a fine light edge.
    ctx.save();
    ctx.shadowColor = "rgba(0, 0, 0, 0.5)";
    ctx.shadowBlur = 50;
    ctx.shadowOffsetY = 18;
    const border = ctx.createLinearGradient(0, CARD.y, W, CARD.y + CARD.h);
    border.addColorStop(0, mix(th.blobA, "#ffffff", 0.3));
    border.addColorStop(0.5, th.blobA);
    border.addColorStop(1, mix(th.blobA, "#000000", 0.14));
    ctx.fillStyle = border;
    roundRect(ctx, CARD.x, CARD.y, CARD.w, CARD.h, 50);
    ctx.fill();
    ctx.restore();
    ctx.strokeStyle = "rgba(0, 0, 0, 0.3)";
    ctx.lineWidth = 3;
    ctx.stroke();

    // The face of the card in the color of its type.
    const face = ctx.createLinearGradient(0, inside.y, W * 0.3, inside.y + inside.h);
    face.addColorStop(0, mix(th.panel, color, 0.5));
    face.addColorStop(0.4, mix(th.panel, color, 0.2));
    face.addColorStop(0.75, mix(th.panel, color, 0.26));
    face.addColorStop(1, mix(th.panel, color, 0.48));
    ctx.fillStyle = face;
    roundRect(ctx, inside.x, inside.y, inside.w, inside.h, 18);
    ctx.fill();
    ctx.save();
    ctx.clip();
    // The sign of the type shines through, large and pale.
    TYPES[typeOf(r)][1](ctx, W / 2 + 120, H * 0.62, 620);
    ctx.fillStyle = alpha(color, 0.1);
    ctx.fill();
    if (isHolo(r)) {
        // Foil: a rainbow that moves with the light, with fine lines and glints.
        ctx.fillStyle = rainbow(ctx, Math.sin(lt * 0.9) * 420, 0.3);
        ctx.fillRect(0, 0, W, H);
        ctx.strokeStyle = "rgba(255, 255, 255, 0.16)";
        ctx.lineWidth = 3;
        ctx.beginPath();
        for (let x = -H; x < W; x += 34) {
            ctx.moveTo(x, 0);
            ctx.lineTo(x + H * 0.6, H);
        }
        ctx.stroke();
        for (let i = 0; i < 46; i++) {
            const glint = Math.max(0, Math.sin(lt * 3 + i * 1.9));
            star(ctx, rand(i, 1) * W, rand(i, 2) * H, 28 * glint, 5 * glint, 4);
            ctx.fillStyle = alpha("#ffffff", 0.8 * glint);
            ctx.fill();
        }
    }
    ctx.restore();
    ctx.strokeStyle = "rgba(0, 0, 0, 0.35)";
    ctx.lineWidth = 3;
    roundRect(ctx, inside.x, inside.y, inside.w, inside.h, 18);
    ctx.stroke();

    // Weakness, resistance and retreat.
    const type = typeOf(r);
    const small = {size: 27, color: th.muted, baseline: "middle", maxWidth: 200};
    ctx.fillStyle = alpha(luminance(th.panel) > 0.5 ? "#ffffff" : "#000000", 0.3);
    roundRect(ctx, inside.x + 14, BATTLE - 34, inside.w - 28, 68, 12);
    ctx.fill();
    ctx.strokeStyle = alpha(th.muted, 0.35);
    ctx.lineWidth = 2;
    ctx.stroke();
    const third = (inside.w - 28) / 3;
    const at = (k) => inside.x + 34 + k * third;
    // Long words get smaller, so they end before the symbol.
    const word = (key, x, maxWidth) => r.text(ctx, t(key), x, BATTLE + 2, {...small, maxWidth, minSize: 14});
    word("weakness", at(0), 130);
    orb(r, ctx, WEAK[type], at(0) + 156, BATTLE, 19);
    r.text(ctx, "×2", at(0) + 184, BATTLE + 2, {...small, size: 32, color: th.text});
    word("resistance", at(1), 138);
    orb(r, ctx, STRONG[type], at(1) + 164, BATTLE, 19);
    r.text(ctx, "-30", at(1) + 192, BATTLE + 2, {...small, size: 32, color: th.text});
    word("retreat", at(2) + 20, 98);
    for (let i = 0; i <= r.index % 3; i++) {
        orb(r, ctx, "night", at(2) + 142 + i * 42, BATTLE, 19);
    }

    // The small print: artist, number in the collection and rarity.
    const y = BATTLE + 72;
    const print = {size: 25, color: alpha(th.muted, 0.9), baseline: "middle"};
    r.text(ctx, "Illus. Campfire Tools", inside.x + 30, y, {...print, maxWidth: 360});
    const number = `${String(r.index + 1).padStart(3, "0")}/${String(r.slides.length).padStart(3, "0")}`;
    r.text(ctx, number, W - inside.x - 72, y, {...print, size: 28, align: "right", maxWidth: 200});
    ctx.fillStyle = th.muted;
    if (isHolo(r)) {
        star(ctx, W - inside.x - 44, y - 2, 19, 8, 5);
    } else if (r.index % 2) {
        ctx.beginPath();
        [[0, -16], [16, 0], [0, 16], [-16, 0]].forEach(([dx, dy]) => ctx.lineTo(W - inside.x - 44 + dx, y - 2 + dy));
        ctx.closePath();
    } else {
        circle(ctx, W - inside.x - 44, y - 2, 13);
    }
    ctx.fill();
}

function drawBack(r, ctx) {
    const th = r.theme;
    ctx.fillStyle = th.blobB;
    roundRect(ctx, CARD.x, CARD.y, CARD.w, CARD.h, 56);
    ctx.fill();
    ctx.strokeStyle = th.blobA;
    ctx.lineWidth = 26;
    roundRect(ctx, CARD.x + 34, CARD.y + 34, CARD.w - 68, CARD.h - 68, 36);
    ctx.stroke();
    star(ctx, W / 2, H / 2, 330, 250, 12);
    ctx.fillStyle = th.blobA;
    ctx.fill();
    circle(ctx, W / 2, H / 2, 220);
    ctx.fillStyle = mix(th.blobB, "#000000", 0.35);
    ctx.fill();
    flame(ctx, W / 2, H / 2 - 10, 290);
    ctx.fillStyle = th.blobA;
    ctx.fill();
}

// windowFrame is the metal frame of a picture, with a strip of facts below like in an encyclopedia.
function windowFrame(r, ctx, x, y, w, h) {
    ctx.save();
    ctx.shadowColor = "rgba(0, 0, 0, 0.45)";
    ctx.shadowBlur = 14;
    ctx.shadowOffsetY = 5;
    ctx.strokeStyle = metal(ctx, x, y, w, h);
    ctx.lineWidth = 16;
    ctx.strokeRect(x, y, w, h);
    ctx.restore();
    ctx.strokeStyle = "rgba(0, 0, 0, 0.35)";
    ctx.lineWidth = 2;
    ctx.strokeRect(x - 8, y - 8, w + 16, h + 16);
    ctx.strokeRect(x + 8, y + 8, w - 16, h - 16);

    const strip = {x: x + 36, y: y + h - 21, w: w - 72, h: 42};
    ctx.fillStyle = metal(ctx, strip.x, strip.y, strip.w, strip.h);
    ctx.beginPath();
    [[0, 0], [strip.w, 0], [strip.w - 18, strip.h], [18, strip.h]].forEach(([dx, dy]) => ctx.lineTo(strip.x + dx, strip.y + dy));
    ctx.closePath();
    ctx.fill();
    ctx.stroke();
    const facts = `NO. ${String(r.index + 1).padStart(3, "0")}   ${t("communityCard")}   ${t("season", {year: r.slides[0]?.year || ""})}`;
    r.text(ctx, facts, W / 2, strip.y + strip.h / 2 + 1, {size: 24, color: "#2c2d33", align: "center", baseline: "middle", maxWidth: strip.w - 60});
}

// Red as on real cards, but light enough for dark ones.
const abilityColor = (r) => (luminance(r.theme.panel) > 0.5 ? "#b3261e" : "#ff8a7a");

// ability is a text in the style of a special skill.
function ability(r, ctx, name, str, y) {
    const th = r.theme;
    const w = r.textWidth(ctx, t("ability"), 30) + 44;
    ctx.fillStyle = "#b3261e";
    roundRect(ctx, r.pad, y, w, 46, 23);
    ctx.fill();
    ctx.strokeStyle = "#f3d9a0";
    ctx.lineWidth = 3;
    ctx.stroke();
    r.text(ctx, t("ability"), r.pad + w / 2, y + 24, {size: 30, color: "#ffffff", align: "center", baseline: "middle"});
    r.text(ctx, name, r.pad + w + 18, y + 24, {size: 44, color: abilityColor(r), baseline: "middle", maxWidth: r.width - w - 20});
    return r.text(ctx, str, r.pad, y + 62, {size: 36, color: th.text, maxLines: 4, minSize: 26, lineHeight: 1.16});
}

export default {
    pad: 104,
    top: 136,
    bottom: BATTLE - 54,
    radius: 10,
    upper: false,
    rowGap: 0,
    rowPad: 6,
    valueRight: true,
    tiles: true,
    tileGap: 18,
    transitionTime: 0.9,
    transitionLead: 0.6,
    still: true,
    box: CARD,
    screen: {x: CARD.x + 22, y: CARD.y + 22, w: CARD.w - 44, h: CARD.h - 44, r: 34},

    scene(r, ctx) {
        const th = r.theme;
        const light = mix(th.background, "#ffffff", 0.07);
        ctx.save();
        ctx.translate(W / 2, H / 2);
        ctx.rotate(-0.5);
        for (let y = -1500; y < 1500; y += 190) {
            for (let x = -1500; x < 1500; x += 190) {
                flame(ctx, x + ((y / 190) % 2) * 95, y, 80);
                ctx.fillStyle = light;
                ctx.fill();
            }
        }
        ctx.restore();
        const g = ctx.createRadialGradient(W / 2, H / 2, 300, W / 2, H / 2, 1250);
        g.addColorStop(0, "rgba(0, 0, 0, 0)");
        g.addColorStop(1, "rgba(0, 0, 0, 0.55)");
        ctx.fillStyle = g;
        ctx.fillRect(0, 0, W, H);
    },

    underlay(r, ctx, index, lt) {
        drawCard(r, ctx, lt);
    },

    // A stripe of light runs over the card now and then.
    overlay(r, ctx, index, lt) {
        roundRect(ctx, CARD.x, CARD.y, CARD.w, CARD.h, 56);
        ctx.clip();
        const x = -700 + cycle(lt + 0.4, 3.4) * 1000;
        const g = ctx.createLinearGradient(x, 0, x + 420, 190);
        g.addColorStop(0, "rgba(255, 255, 255, 0)");
        g.addColorStop(0.5, `rgba(255, 255, 255, ${isHolo(r) ? 0.34 : 0.2})`);
        g.addColorStop(1, "rgba(255, 255, 255, 0)");
        ctx.fillStyle = g;
        ctx.fillRect(0, 0, W, H);
    },

    // The old card turns to its back, the new one turns up from it.
    transition(r, ctx, index, lt, t) {
        r.drawBackground(ctx, index, lt);
        const p = easeInOut(t) * 2;
        const front = p < 0.5 || p > 1.5;
        const width = Math.abs(Math.cos(p * Math.PI));
        ctx.save();
        ctx.translate(W / 2, H / 2);
        ctx.transform(Math.max(width, 0.01), Math.sin(p * Math.PI) * 0.05, 0, 1 - 0.06 * Math.sin((p * Math.PI) / 2), 0, 0);
        ctx.translate(-W / 2, -H / 2);
        if (front) {
            const buffer = r.bufA.getContext("2d");
            buffer.setTransform(1, 0, 0, 1, 0, 0);
            buffer.clearRect(0, 0, W, H);
            r.drawContent(buffer, p < 1 ? index - 1 : index, p < 1 ? r.endOf(index - 1) : lt);
            ctx.drawImage(r.bufA, 0, 0);
        } else {
            drawBack(r, ctx);
        }
        ctx.restore();
    },

    enter(r, ctx, p) {
        ctx.globalAlpha *= p;
        ctx.translate((1 - p) * -50, 0);
    },

    // The head of the card: stage, name, HP and type.
    title(r, ctx, str, y) {
        const th = r.theme;
        const s = r.slides[r.index];
        const stage = s.kind === "intro" ? t("basic") : ["member", "place", "podium"].includes(s.kind) ? t("legendary") : t("stage", {n: 1 + (r.index % 2)});
        const w = r.textWidth(ctx, stage, 27) + 40;
        ctx.fillStyle = metal(ctx, r.pad, y, w, 38);
        roundRect(ctx, r.pad, y, w, 38, 10);
        ctx.fill();
        ctx.strokeStyle = "rgba(0, 0, 0, 0.4)";
        ctx.lineWidth = 2;
        ctx.stroke();
        r.text(ctx, stage, r.pad + w / 2, y + 20, {size: 27, color: "#26242e", align: "center", baseline: "middle"});
        const last = r.slides[r.index - 1];
        if (last && s.kind !== "intro") {
            const from = last.kind === "intro" ? last.clubName : last.kind === "member" ? last.name : asName(String(last.title || "???"));
            r.text(ctx, t("evolvesFrom", {name: from}), r.pad + w + 16, y + 20, {size: 27, color: alpha(th.muted, 0.95), baseline: "middle", maxWidth: r.width - w - 20});
        }

        const top = y + 46;
        const hp = hitPoints(s);
        const hpW = Math.min(r.textWidth(ctx, hp, 62), 210);
        const right = W - r.pad - 88;
        const room = r.width - 88 - hpW - 64 - 24;
        const name = {size: 66, maxLines: 2, color: th.title, maxWidth: room, minSize: 38, lineHeight: 1};
        const lines = r.text(ctx, asName(str), 0, 0, {...name, dry: true});
        const h = Math.max(lines, 78);
        r.text(ctx, asName(str), r.pad, top + (h - lines) / 2, name);
        r.text(ctx, hp, right, top + h / 2 + 2, {size: 62, color: th.highlight, align: "right", baseline: "middle", maxWidth: 210});
        r.text(ctx, t("hp"), right - hpW - 8, top + h / 2 + 14, {size: 30, color: th.highlight, align: "right", baseline: "middle"});
        orb(r, ctx, typeOf(r), W - r.pad - 40, top + h / 2, 37);
        return top + h + 8;
    },

    subtitle(r, ctx, str, y) {
        return r.text(ctx, str, r.pad, y + 4, {size: 32, color: alpha(r.theme.muted, 0.9), maxLines: 2});
    },

    // Rows are attacks: their cost, the name and the damage.
    row(r, ctx, {x, y, w, h, i, small}) {
        const th = r.theme;
        if (small) {
            ctx.fillStyle = alpha(luminance(th.panel) > 0.5 ? "#ffffff" : "#000000", 0.34);
            roundRect(ctx, x, y + 6, w, h - 12, 14);
            ctx.fill();
            ctx.strokeStyle = alpha(typeColor(r), 0.6);
            ctx.lineWidth = 3;
            ctx.stroke();
            return;
        }
        if (i > 0) {
            ctx.fillStyle = alpha(th.text, 0.4);
            ctx.fillRect(x, y - 1, w, 3);
        }
    },

    // The place is on the first energy. Better places cost more.
    rank(r, ctx, {x, cy, h, i}) {
        const size = Math.min(h * 0.24, 38);
        const cost = Math.max(3 - i, 1);
        for (let k = cost - 1; k >= 0; k--) {
            orb(r, ctx, k === 2 ? "night" : typeOf(r), x + size + k * size * 1.35, cy, size, k === 0 ? i + 1 : 0);
        }
        return size * 2 + 2 * size * 1.35 + 18;
    },

    tile(r, ctx, {x, y, w, h}) {
        const th = r.theme;
        const color = typeColor(r);
        ctx.fillStyle = alpha(luminance(th.panel) > 0.5 ? "#ffffff" : "#000000", 0.4);
        roundRect(ctx, x, y, w, h, 16);
        ctx.fill();
        ctx.strokeStyle = alpha(color, 0.85);
        ctx.lineWidth = 4;
        ctx.stroke();
    },

    panel(r, ctx, x, y, w, h) {
        ctx.fillStyle = alpha(luminance(r.theme.panel) > 0.5 ? "#ffffff" : "#000000", 0.42);
        roundRect(ctx, x, y, w, h, 16);
        ctx.fill();
        ctx.strokeStyle = alpha(typeColor(r), 0.75);
        ctx.lineWidth = 4;
        ctx.stroke();
    },

    frame(r, ctx, {x, y, w, h, circle: round, shape}) {
        if (round || w < 200) {
            shape();
            ctx.strokeStyle = metal(ctx, x, y, w, h);
            ctx.lineWidth = 7;
            ctx.stroke();
            return;
        }
        if (w < 700) {
            ctx.strokeStyle = metal(ctx, x, y, w, h);
            ctx.lineWidth = 16;
            ctx.strokeRect(x, y, w, h);
            return;
        }
        windowFrame(r, ctx, x, y, w, h);
    },

    bar(r, ctx, {x, y, w, h, best}) {
        ctx.fillStyle = best ? r.theme.highlight : typeColor(r);
        roundRect(ctx, x, y, w, h, 8);
        ctx.fill();
    },

    progress(r, ctx, index, p) {
        const n = r.slides.length;
        const w = (W - 80) / n;
        for (let i = 0; i < n; i++) {
            const x = 40 + i * w;
            ctx.fillStyle = alpha("#ffffff", 0.25);
            roundRect(ctx, x, 34, w - 10, 12, 6);
            ctx.fill();
            const fill = i < index ? 1 : i === index ? p : 0;
            if (fill > 0) {
                ctx.fillStyle = r.theme.blobA;
                roundRect(ctx, x, 34, (w - 10) * fill, 12, 6);
                ctx.fill();
            }
        }
    },

    slides: {
        intro(r, ctx, s, lt) {
            const th = r.theme;
            let y = r.title(ctx, s.clubName, lt) + 22;
            const art = 760;
            r.appear(ctx, lt, 0.2, () => r.drawImage(ctx, s.photo || s.avatar, r.pad, y, r.width, art));
            y += art + 34;
            const pop = easeOutBack(clamp01((lt - 0.5) / 0.7));
            ctx.save();
            ctx.translate(W / 2, y + 112);
            ctx.scale(pop, pop);
            r.text(ctx, s.year, 0, 0, {size: 250, color: th.highlight, align: "center", baseline: "middle", minSize: 160});
            ctx.restore();
            r.appear(ctx, lt, 0.9, () => r.text(ctx, s.title, W / 2, y + 220, {size: 100, color: th.title, align: "center"}));
            r.appear(ctx, lt, 1.2, () => ability(r, ctx, t("lookBack"), t("lookBackText"), y + 350));
        },

        // The card nobody knows yet.
        teaser(r, ctx, s, lt) {
            const th = r.theme;
            let y = r.title(ctx, "???", lt) + 22;
            const art = 760;
            r.appear(ctx, lt, 0.2, () => {
                ctx.fillStyle = mix(th.background, "#000000", 0.25);
                ctx.fillRect(r.pad, y, r.width, art);
                const beat = 1 + 0.06 * Math.sin(lt * 7);
                flame(ctx, W / 2, y + art / 2, 520 * beat);
                ctx.fillStyle = alpha(typeColor(r), 0.5);
                ctx.fill();
                r.text(ctx, "?", W / 2, y + art / 2 + 20, {size: 430 * beat, color: "#ffffff", align: "center", baseline: "middle"});
                windowFrame(r, ctx, r.pad, y, r.width, art);
            });
            y += art + 50;
            r.appear(ctx, lt, 0.8, () => r.text(ctx, s.before, W / 2, y, {size: 56, color: th.muted, align: "center"}));
            r.appear(ctx, lt, 1.1, () => r.text(ctx, titleCase(s.title), W / 2, y + 70, {size: 112, color: th.highlight, align: "center", maxLines: 2, lineHeight: 1}));
            r.appear(ctx, lt, 1.8, () => r.text(ctx, s.after, W / 2, y + 310, {size: 76, color: th.muted, align: "center"}));
        },

        member(r, ctx, s, lt) {
            const th = r.theme;
            let y = r.title(ctx, s.name, lt) + 22;
            r.appear(ctx, lt, 0.2, () => r.drawImage(ctx, s.photo || s.avatar, r.pad, y, r.width, 560));
            y += 560 + 34;
            r.appear(ctx, lt, 0.5, () => {
                if (s.message) {
                    y = ability(r, ctx, asName(s.title), s.message, y) + 18;
                } else {
                    y = r.text(ctx, asName(s.title), W / 2, y, {size: 54, color: abilityColor(r), align: "center"}) + 14;
                }
            });
            r.tiles(ctx, s.stats, y, lt, {delay: 0.9, maxHeight: 190});
            const burst = easeOut(clamp01(lt / 0.9));
            if (burst < 1) {
                ctx.fillStyle = alpha("#ffffff", 0.7 * (1 - burst));
                roundRect(ctx, CARD.x, CARD.y, CARD.w, CARD.h, 50);
                ctx.fill();
            }
            confetti(ctx, RAINBOW, lt);
        },
    },
};
