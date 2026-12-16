// Colors for Wrapped that match a club's icon.

import {chosenLook, COLOR_KEYS, presetTheme} from "./themes.js";
import {DESIGN_INFO, ELEMENTS} from "./designs/palettes.js";
import {fromLCH, readable, toLCH} from "./randomize.js";

const SAMPLE = 64; // The icon is read at this size.
const HUES = 36;
const COLORFUL = 0.045; // Less colorful pixels count as gray.

// Colors that keep their hue, because they stand for something: grass and water, the sky, or paper.
const FIXED = {
    map: ["background", "blobB"],
    retro: ["background", "blobA"],
    passport: ["background", "panel"],
};

// These get the icon's second color.
const SECOND = ["highlight", "blobB"];

const hueDistance = (a, b) => Math.abs(((a - b + 540) % 360) - 180);

// iconColors returns the two main hues of an image and how bright and colorful it is, or null for a gray one.
export async function iconColors(url) {
    const image = new Image();
    image.src = url;
    await image.decode();
    const canvas = document.createElement("canvas");
    canvas.width = canvas.height = SAMPLE;
    const ctx = canvas.getContext("2d", {willReadFrequently: true});
    ctx.drawImage(image, 0, 0, SAMPLE, SAMPLE);
    return mainHues(ctx.getImageData(0, 0, SAMPLE, SAMPLE).data);
}

export function mainHues(pixels) {
    const bins = Array.from({length: HUES}, () => ({weight: 0, x: 0, y: 0, chroma: 0}));
    let brightness = 0;
    let seen = 0;
    let colorful = 0;
    for (let i = 0; i < pixels.length; i += 4) {
        if (pixels[i + 3] < 128) {
            continue;
        }
        const hex = "#" + [0, 1, 2].map((k) => pixels[i + k].toString(16).padStart(2, "0")).join("");
        const [l, c, h] = toLCH(hex);
        seen++;
        brightness += l;
        if (c < COLORFUL || l < 0.15 || l > 0.97) {
            continue;
        }
        colorful++;
        const angle = (h * Math.PI) / 180;
        const bin = bins[Math.floor((((h % 360) + 360) % 360) / (360 / HUES))];
        // Strong colors say more about an icon than large pale areas.
        bin.weight += c;
        bin.x += Math.cos(angle) * c;
        bin.y += Math.sin(angle) * c;
        bin.chroma += c * c;
    }
    if (!seen || colorful / seen < 0.04) {
        return null;
    }
    // Neighbors count too, so a color on the border of two bins isn't split.
    const score = bins.map((bin, i) => bin.weight + 0.6 * (bins[(i + 1) % HUES].weight + bins[(i + HUES - 1) % HUES].weight));
    const hueOf = (i) => {
        const near = [bins[i], bins[(i + 1) % HUES], bins[(i + HUES - 1) % HUES]];
        const [x, y] = [near.reduce((s, b) => s + b.x, 0), near.reduce((s, b) => s + b.y, 0)];
        return ((Math.atan2(y, x) * 180) / Math.PI + 360) % 360;
    };
    const best = score.indexOf(Math.max(...score));
    const main = hueOf(best);
    // The second color has to be clearly different and not just a few pixels.
    let second = -1;
    score.forEach((s, i) => {
        if (bins[i].weight > 0 && hueDistance(hueOf(i), main) > 50 && s > score[best] * 0.12 && (second < 0 || s > score[second])) {
            second = i;
        }
    });
    return {
        main,
        second: second < 0 ? null : hueOf(second),
        brightness: brightness / seen,
        chroma: bins[best].weight ? bins[best].chroma / bins[best].weight : 0,
    };
}

// iconTheme returns the current design in colors that match an icon. Font and transitions stay.
export function iconTheme(theme, colors) {
    const {presets} = DESIGN_INFO[theme.design];
    const keep = {font: theme.font, ...chosenLook(theme)};
    if (DESIGN_INFO[theme.design].elements) {
        // The element that is closest to the icon.
        const [element] = Object.entries(ELEMENTS)
            .filter(([key]) => key !== "normal" && key !== "dark")
            .sort(([, a], [, b]) => hueDistance(toLCH(a.background)[2], colors.main) - hueDistance(toLCH(b.background)[2], colors.main))[0];
        return {...presetTheme(theme.design, element), ...keep};
    }

    // The design's own first palette is the starting point. Dark icons get its darkest one instead.
    const names = Object.keys(presets).filter((name) => !presets[name].mono);
    if (colors.brightness < 0.38) {
        names.sort((a, b) => toLCH(presets[a].panel)[0] - toLCH(presets[b].panel)[0]);
    }
    for (const name of names) {
        const base = {...presetTheme(theme.design, name), ...keep};
        const second = colors.second ?? colors.main + 150;
        for (const accent of [second, colors.main + 180, colors.main]) {
            const next = recolor(base, colors, accent);
            if (readable(next, base)) {
                return next;
            }
        }
    }
    return {...presetTheme(theme.design, names[0]), ...keep};
}

function recolor(base, colors, accent) {
    const theme = {...base};
    for (const [key] of COLOR_KEYS) {
        if ((FIXED[base.design] || []).includes(key)) {
            continue;
        }
        const [l, c] = toLCH(base[key]);
        // The main accent is as strong as the icon, within limits: pale icons never turn it gray.
        const strength = key === "blobA" ? Math.min(Math.max(colors.chroma, 0.08), 0.2) : key === "title" ? Math.max(c, Math.min(colors.chroma * 0.6, 0.12)) : c;
        theme[key] = fromLCH(l, strength, SECOND.includes(key) ? accent : colors.main);
    }
    return theme;
}
