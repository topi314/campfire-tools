// Random looks for Wrapped: design, colors, font and the music that goes with it. Slides are never touched.

import {chosenLook, COLOR_KEYS, presetTheme, toRGB} from "./themes.js";
import {DESIGN_INFO} from "./designs/palettes.js";
import {STANDARD_TRACK} from "./store.js";
import {staticURL} from "./config.js";

// Fonts that suit each design.
const DESIGN_FONTS = {
    waves: ["rounded", "wide", "script", "brush", "bubbly"],
    shapes: ["wide", "chunky", "street", "sporty"],
    lavalamp: ["bubbly", "chunky", "rounded", "arcade"],
    neongrid: ["future", "arcade", "sporty", "wide"],
    pulse: ["condensed", "wide", "future", "sporty"],
    map: ["rounded", "chunky", "bubbly", "sporty", "street"],
    retro: ["pixel"],
    handheld: ["arcade", "future", "rounded", "chunky"],
    pokedex: ["rounded", "arcade", "future", "sporty"],
    livedex: ["rounded", "chunky", "bubbly", "arcade"],
    phone: ["rounded", "chunky", "bubbly", "future"],
    cards: ["rounded", "chunky", "comic", "sporty", "arcade"],
    passport: ["rounded", "brush", "script", "arcade"],
    evolutions: ["rounded", "chunky", "bubbly", "arcade"],
    creatures: ["rounded", "chunky", "bubbly"],
    glow: ["wide", "condensed", "future", "comic", "sporty", "arcade"],
};

// The built-in track that fits each design, the others use the standard track.
const DESIGN_TRACKS = {
    retro: staticURL("music/victory-lap.mp3"),
    handheld: staticURL("music/night-raid.mp3"),
    pokedex: staticURL("music/victory-lap.mp3"),
    phone: staticURL("music/night-raid.mp3"),
    cards: staticURL("music/victory-lap.mp3"),
    passport: staticURL("music/campfire-glow.mp3"),
    waves: staticURL("music/campfire-glow.mp3"),
    lavalamp: staticURL("music/campfire-glow.mp3"),
    neongrid: staticURL("music/night-raid.mp3"),
    pulse: staticURL("music/night-raid.mp3"),
    glow: staticURL("music/night-raid.mp3"),
};

export function trackFor(design) {
    return DESIGN_TRACKS[design] || STANDARD_TRACK;
}

// Text colors and the surfaces they have to be readable on.
const READABLE = ["title", "text", "muted", "highlight"];
const SURFACES = ["panel", "background"];

const pick = (list) => list[Math.floor(Math.random() * list.length)];

// randomTheme returns a new look in another design than the current one.
export function randomTheme(current) {
    const design = pick(Object.keys(DESIGN_INFO).filter((key) => key !== current.design));
    const theme = presetTheme(design, pick(Object.keys(DESIGN_INFO[design].presets)));
    theme.font = pick(DESIGN_FONTS[design]);
    const {pictures, logo} = chosenLook(current);
    Object.assign(theme, {pictures, logo});
    // Half of the time a ready-made palette, otherwise one nobody has seen before.
    return Math.random() < 0.5 ? theme : randomColors(theme);
}

// randomColors keeps the design and font and only changes the colors.
export function randomColors(theme) {
    const {presets} = DESIGN_INFO[theme.design];
    const others = Object.keys(presets).filter((key) => key !== theme.preset);
    const base = {...presetTheme(theme.design, pick(others)), font: theme.font, ...chosenLook(theme)};
    // The elements of the evolutions have fixed colors, a purple Flareon would make no sense.
    if (DESIGN_INFO[theme.design].elements) {
        return base;
    }
    for (let i = 0; i < 12; i++) {
        const mixed = shiftHues(base);
        if (readable(mixed, base)) {
            return mixed;
        }
    }
    return base;
}

// shiftHues turns all colors of a palette around the color wheel. They keep their brightness, so a palette that
// is readable stays readable, and the accents move a little further for more variety.
function shiftHues(base) {
    const turn = 25 + Math.random() * 310;
    const accent = turn + (Math.random() - 0.5) * 120;
    const theme = {...base};
    for (const [key] of COLOR_KEYS) {
        const [l, c, h] = toLCH(base[key]);
        theme[key] = fromLCH(l, c, h + (["highlight", "blobB"].includes(key) ? accent : turn));
    }
    return theme;
}

// readable reports whether text stands out as well as in the palette it was made from, or at least well enough.
export function readable(theme, base) {
    const enough = READABLE.every((text) => SURFACES.every((surface) => {
        const before = contrast(base[text], base[surface]);
        return contrast(theme[text], theme[surface]) >= Math.min(before * 0.92, 4.5);
    }));
    // Signs and badges have white text on the first accent.
    return enough && contrast("#ffffff", theme.blobA) >= Math.min(contrast("#ffffff", base.blobA) * 0.92, 3);
}

// contrast returns the WCAG contrast ratio of two hex colors, from 1 to 21.
export function contrast(a, b) {
    const light = (hex) => {
        const [r, g, bl] = toRGB(hex).map(linear);
        return 0.2126 * r + 0.7152 * g + 0.0722 * bl + 0.05;
    };
    const [x, y] = [light(a), light(b)];
    return Math.max(x, y) / Math.min(x, y);
}

function linear(v) {
    v /= 255;
    return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
}

// toLCH converts a hex color to OKLCH: lightness, colorfulness and hue in degrees.
export function toLCH(hex) {
    const [r, g, b] = toRGB(hex).map(linear);
    const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
    const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
    const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
    const a = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
    const bb = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
    return [0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s, Math.hypot(a, bb), (Math.atan2(bb, a) * 180) / Math.PI];
}

// fromLCH converts back to hex. Colors a screen can't show lose colorfulness until it can.
export function fromLCH(lightness, chroma, hue) {
    const angle = (hue * Math.PI) / 180;
    for (let c = chroma; ; c -= 0.005) {
        const a = Math.max(c, 0) * Math.cos(angle);
        const b = Math.max(c, 0) * Math.sin(angle);
        const l = (lightness + 0.3963377774 * a + 0.2158037573 * b) ** 3;
        const m = (lightness - 0.1055613458 * a - 0.0638541728 * b) ** 3;
        const s = (lightness - 0.0894841775 * a - 1.291485548 * b) ** 3;
        const rgb = [
            4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
            -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
            -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
        ];
        if (c <= 0 || rgb.every((v) => v >= -0.0005 && v <= 1.0005)) {
            return "#" + rgb.map((v) => {
                v = Math.max(0, Math.min(1, v));
                const byte = Math.round((v <= 0.0031308 ? v * 12.92 : 1.055 * v ** (1 / 2.4) - 0.055) * 255);
                return byte.toString(16).padStart(2, "0");
            }).join("");
        }
    }
}
