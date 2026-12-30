// Fonts, colors and theme handling for Wrapped slides. The color presets belong to the designs.

import {staticURL} from "./config.js";
import {DEFAULT_DESIGN, DESIGN_INFO} from "./designs/palettes.js";
import {languageInfo} from "./i18n.js";

// Fonts are self-hosted in /fonts. When a file is missing the fallback stack is used. lacks are the languages
// (letters in i18n.js) a font has no letters for, they are written in the font standIn, or in the wide one.
// sharpS is set for fonts with the capital ẞ, the others write SS.
export const FONTS = {
    wide: {
        label: "Wide (Unbounded)",
        sharpS: true,
        family: "WrappedWide",
        url: staticURL("fonts/Unbounded.ttf"),
        fallback: "\"Arial Black\", \"Helvetica Neue\", Arial, sans-serif",
        weight: 900,
        // Wide fonts take more room, text sizes are scaled by this factor.
        scale: 0.82,
    },
    condensed: {
        label: "Condensed (Anton)",
        sharpS: true,
        lacks: ["ru"],
        standIn: "sporty",
        family: "WrappedCondensed",
        url: staticURL("fonts/Anton.ttf"),
        fallback: "Impact, \"Arial Narrow\", sans-serif",
        weight: 400,
        scale: 1.12,
    },
    rounded: {
        label: "Rounded (Fredoka)",
        lacks: ["pl", "tr", "ru", "vi", "ro"],
        standIn: "arcade",
        family: "WrappedRounded",
        url: staticURL("fonts/Fredoka.ttf"),
        fallback: "\"Trebuchet MS\", \"Segoe UI\", sans-serif",
        weight: 700,
        scale: 0.95,
    },
    // top and middle move the text by a share of its size, see Renderer.text.
    chunky: {
        label: "Chunky game (Lilita One)",
        lacks: ["pl", "tr", "ru", "vi", "ro"],
        standIn: "arcade",
        family: "WrappedLilitaOne",
        url: staticURL("fonts/LilitaOne.ttf"),
        fallback: "\"Arial Black\", sans-serif",
        weight: 400,
        scale: 0.97,
        top: 0.007,
        middle: 0,
        lineHeight: 1,
    },
    bubbly: {
        label: "Bubbly (Titan One)",
        lacks: ["tr", "ru", "vi", "ro"],
        standIn: "arcade",
        family: "WrappedTitanOne",
        url: staticURL("fonts/TitanOne.ttf"),
        fallback: "\"Arial Black\", sans-serif",
        weight: 400,
        scale: 0.82,
        top: 0,
        middle: -0.03,
        lineHeight: 1.04,
    },
    comic: {
        label: "Comic (Bangers)",
        sharpS: true,
        lacks: ["ru"],
        family: "WrappedBangers",
        url: staticURL("fonts/Bangers.ttf"),
        fallback: "Impact, sans-serif",
        weight: 400,
        scale: 1.08,
        top: 0.017,
        middle: 0.005,
        lineHeight: 1,
    },
    brush: {
        label: "Brush pen (Caveat Brush)",
        lacks: ["ru", "vi"],
        standIn: "script",
        family: "WrappedCaveatBrush",
        url: staticURL("fonts/CaveatBrush.ttf"),
        fallback: "\"Segoe Print\", cursive",
        weight: 400,
        scale: 1.12,
        top: 0,
        middle: 0.04,
        lineHeight: 0.95,
    },
    script: {
        label: "Script (Pacifico)",
        sharpS: true,
        family: "WrappedPacifico",
        url: staticURL("fonts/Pacifico.ttf"),
        fallback: "\"Segoe Script\", cursive",
        weight: 400,
        scale: 0.84,
        top: 0.24,
        middle: 0.13,
        lineHeight: 1.3,
        // Script letters are hard to read in all caps.
        caps: false,
    },
    arcade: {
        label: "Arcade (Righteous)",
        lacks: ["ru", "vi", "ro"],
        standIn: "sporty",
        family: "WrappedRighteous",
        url: staticURL("fonts/Righteous.ttf"),
        fallback: "\"Trebuchet MS\", sans-serif",
        weight: 400,
        scale: 0.92,
        top: 0.031,
        middle: 0.017,
        lineHeight: 1,
    },
    street: {
        label: "Street sign (Bungee)",
        sharpS: true,
        lacks: ["ru"],
        family: "WrappedBungee",
        url: staticURL("fonts/Bungee.ttf"),
        fallback: "\"Arial Black\", sans-serif",
        weight: 400,
        scale: 0.76,
        top: 0.076,
        middle: 0.03,
        lineHeight: 1.12,
    },
    future: {
        label: "Futuristic (Orbitron)",
        lacks: ["pl", "tr", "ru", "vi", "ro", "da"],
        standIn: "sporty",
        family: "WrappedOrbitron",
        url: staticURL("fonts/Orbitron.ttf"),
        fallback: "\"Trebuchet MS\", sans-serif",
        weight: 900,
        scale: 0.76,
        top: 0.046,
        middle: 0,
        lineHeight: 1.15,
    },
    sporty: {
        label: "Sporty (Russo One)",
        lacks: ["vi", "ro"],
        family: "WrappedRussoOne",
        url: staticURL("fonts/RussoOne.ttf"),
        fallback: "\"Arial Black\", sans-serif",
        weight: 400,
        scale: 0.86,
        top: 0.054,
        middle: 0.031,
        lineHeight: 1.04,
    },
    pixel: {
        label: "Pixel (Press Start 2P)",
        lacks: ["vi", "ro"],
        family: "WrappedPixel",
        url: staticURL("fonts/PressStart2P.ttf"),
        fallback: "\"Courier New\", monospace",
        weight: 400,
        scale: 1,
        // Text sizes have to be multiples of this, so the letters stay sharp.
        grid: 32,
    },
};

export const COLOR_KEYS = [
    ["background", "Background"],
    ["panel", "Panels"],
    ["title", "Titles"],
    ["text", "Text"],
    ["highlight", "Highlight"],
    ["muted", "Body text"],
    ["blobA", "Accent 1"],
    ["blobB", "Accent 2"],
];

export const TOGGLE_KEYS = [
    ["grain", "Film grain"],
    ["blobs", "Glow blobs"],
    ["mono", "Four-shade screen"],
];

// presetTheme returns a design with one of its color presets, its first one by default.
export function presetTheme(design = DEFAULT_DESIGN, preset = "") {
    const key = DESIGN_INFO[design] ? design : DEFAULT_DESIGN;
    const info = DESIGN_INFO[key];
    const name = info.presets[preset] ? preset : Object.keys(info.presets)[0];
    const {label, ...colors} = info.presets[name];
    return {
        design: key,
        preset: name,
        font: info.font,
        grain: true,
        blobs: true,
        // Most start with the mix, some have one that belongs to them.
        transition: info.transition || "mix",
        // The shape of round pictures: "design" keeps them round, "square" makes rounded squares.
        pictures: "design",
        // The shape of the club's logo: also "whole", which never cuts anything off.
        logo: "design",
        // Only for the creatures: whether they evolve on a slide or only hop, and where they come in from.
        creatureMoves: "hop",
        creatureEnter: "below",
        // Only for the evolutions designs with all elements: the element of the first slide.
        intro: "normal",
        mono: false,
        element: "",
        ...colors,
    };
}

// normalizeTheme fills missing keys from the preset, so older saved projects keep working.
export function normalizeTheme(theme) {
    if (!theme || !DESIGN_INFO[theme.design]) {
        return presetTheme();
    }
    const normalized = {...presetTheme(theme.design, theme.preset), ...theme};
    if (DESIGN_INFO[theme.design].fixedFont) {
        normalized.font = DESIGN_INFO[theme.design].font;
    }
    return normalized;
}

// chosenLook returns what somebody chose on their own and stays when the design or the colors change.
export const chosenLook = ({transition, pictures = "design", logo = "design", creatureMoves = "hop", creatureEnter = "below", intro = "normal"}) =>
    ({transition, pictures, logo, creatureMoves, creatureEnter, intro});

// lookFor returns what stays when another design is picked. The transition only does when it was somebody's choice.
export function lookFor(design, theme) {
    const {transition} = presetTheme(theme.design);
    const {transition: next} = presetTheme(design);
    return {...chosenLook(theme), transition: theme.transition === transition ? next : theme.transition};
}

function fontFor(key) {
    const {letters} = languageInfo();
    let font = FONTS[key] || FONTS.wide;
    while (letters && font.lacks?.includes(letters)) {
        // The wide one is made for short titles, so it has to be smaller to replace another font.
        font = FONTS[font.standIn] || {...FONTS.wide, scale: 0.72};
    }
    return font;
}

export function fontOf(theme) {
    return fontFor(theme.font);
}

// fontWeight is heavy for languages in a font of the device, so their letters match the bold ones of our fonts.
export const fontWeight = (theme) => (languageInfo().system ? 900 : fontOf(theme).weight);

export function fontStack(theme) {
    const font = fontOf(theme);
    const {system} = languageInfo();
    return `"${font.family}", ${system ? system + ", " : ""}${font.fallback}`;
}

const loading = new Map();

// loadFont loads a font, or its stand-in for the current language, when it is first needed. It resolves to true for the call that loaded it, so the caller
// can draw again. A missing file is skipped and the fallback stack is used.
export async function loadFont(key) {
    const font = fontFor(key);
    const isNew = !loading.has(font.url);
    if (isNew) {
        const face = new FontFace(font.family, `url(${font.url})`, {
            weight: "100 900",
            // Most fonts only have a few Greek letters. All of them have to come from the same font.
            unicodeRange: font === FONTS.pixel ? "U+0-10FFFF" : "U+0-36F, U+400-10FFFF",
        });
        loading.set(font.url, face.load().then(() => document.fonts.add(face)).catch(() => {
            console.info(`Wrapped font ${font.url} not available, using fallback fonts`);
        }));
    }
    await loading.get(font.url);
    return isNew;
}

// mix blends two hex colors, t = 0 gives a, t = 1 gives b.
export function mix(a, b, t) {
    const pa = toRGB(a);
    const pb = toRGB(b);
    const c = pa.map((v, i) => Math.round(v + (pb[i] - v) * t));
    return "#" + c.map((v) => v.toString(16).padStart(2, "0")).join("");
}

export function alpha(hex, a) {
    const [r, g, b] = toRGB(hex);
    return `rgba(${r}, ${g}, ${b}, ${a})`;
}

// toRGB turns a hex color into its red, green and blue values.
export function toRGB(hex) {
    let h = String(hex || "#000000").replace("#", "");
    if (h.length === 3) {
        h = h.split("").map((c) => c + c).join("");
    }
    const n = parseInt(h, 16) || 0;
    return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

// inkOn returns a text color that stands out on a colored surface.
export function inkOn(hex) {
    return luminance(hex) > 0.62 ? "#1d2430" : "#ffffff";
}

// luminance returns how bright a hex color is, from 0 to 1.
export function luminance(hex) {
    const [r, g, b] = toRGB(hex);
    return (0.2126 * r + 0.7152 * g + 0.0722 * b) / 255;
}
