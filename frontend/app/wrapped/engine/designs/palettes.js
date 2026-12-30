// Names, colors and options of every Wrapped design. The drawing code is in the design's own file.

// palette lists colors as: background, panel, title, text, highlight, body text, accent 1, accent 2.
function palette(label, background, panel, title, text, highlight, muted, blobA, blobB, extra = {}) {
    return {label, background, panel, title, text, highlight, muted, blobA, blobB, ...extra};
}

// ELEMENTS are the stages of the evolutions designs. elements is set for those.
export const ELEMENTS = {
    normal: palette("Normal (Eevee)", "#d9a066", "#fffaf2", "#6b3f1d", "#5a3a22", "#b8612a", "#5f4a3a", "#b97a41", "#f6e3c5"),
    fire: palette("Fire (Flareon)", "#f0642f", "#fff6ee", "#a82a10", "#6b2a18", "#d93a12", "#6b4436", "#ff9a2e", "#ffd45c"),
    water: palette("Water (Vaporeon)", "#2f9fd6", "#f2fbff", "#0f5687", "#1d4a68", "#0b7bb8", "#35566b", "#1b6fb3", "#9fe3f2"),
    electric: palette("Electric (Jolteon)", "#f7c81e", "#fffdf0", "#7a5200", "#5c4608", "#b87500", "#5e5228", "#f59f00", "#fff3a3"),
    psychic: palette("Psychic (Espeon)", "#c983d6", "#fdf5ff", "#7a2f8f", "#5a3568", "#b5348f", "#604a69", "#9a5fd0", "#f7b7dc"),
    dark: palette("Dark (Umbreon)", "#1d1f33", "#282b45", "#ffd84d", "#e8e6f2", "#ffd84d", "#cfcde0", "#3d4170", "#ffd84d"),
    grass: palette("Grass (Leafeon)", "#7dbb5a", "#fbfdf0", "#3a6421", "#3e5527", "#4c7f1f", "#4b5c3b", "#4d8f3c", "#e5dd9a"),
    ice: palette("Ice (Glaceon)", "#8fd3e8", "#f6fdff", "#1f6285", "#2b5870", "#1b7fa6", "#3f6172", "#4ea9cc", "#e2f7ff"),
    fairy: palette("Fairy (Sylveon)", "#f7a8c4", "#fff7fb", "#a8325f", "#6e3650", "#cf3d78", "#6b4a5a", "#8cc7f0", "#ffe0ec"),
};

export const DESIGN_INFO = {
    glow: {
        label: "Glow",
        font: "wide",
        presets: {
            holo: palette("Holo", "#1c1c1c", "#2b2b2b", "#b98cf5", "#f2958a", "#d4f07a", "#ffffff", "#7b4dff", "#3fe0c5"),
            neon: palette("Neon", "#0a0a12", "#1a1a28", "#ff4fd8", "#5ef2ff", "#f9f871", "#ffffff", "#ff00c8", "#00e5ff"),
            sunset: palette("Sunset", "#2a1030", "#3b1c42", "#ff9e5e", "#ffc9d6", "#ffe066", "#ffffff", "#ff4d6d", "#ff9f1c"),
            ocean: palette("Ocean", "#06262e", "#123942", "#4fe3d0", "#ffb59e", "#b8f5ff", "#ffffff", "#0096a6", "#2f6bff"),
            forest: palette("Forest", "#10231a", "#1e3529", "#a5e66f", "#f3e3b8", "#ffc857", "#ffffff", "#2f9e5b", "#b5d94c"),
            royal: palette("Royal", "#1d1238", "#2d204c", "#f2c14e", "#dccbff", "#ffffff", "#ffffff", "#6a35d9", "#e0a526"),
            mono: palette("Mono", "#111111", "#222222", "#ffffff", "#cfcfcf", "#ffffff", "#ffffff", "#8a8a8a", "#4a4a4a"),
            mystic: palette("Mystic", "#0b1530", "#182545", "#7fb3ff", "#e6efff", "#3fd0ff", "#ffffff", "#1f5bff", "#00c2ff"),
            valor: palette("Valor", "#1f0b0b", "#331919", "#ff6b5b", "#ffd9cf", "#ffb347", "#ffffff", "#e0281b", "#ff8a00"),
            instinct: palette("Instinct", "#1d1a08", "#302c15", "#ffd93b", "#fff4c2", "#ffffff", "#ffffff", "#ffcc00", "#ff9f1c"),
            light: palette("Light", "#f6f1ea", "#ffffff", "#5b3cc4", "#b83a2d", "#1a7f5a", "#1c1c1c", "#b9a4ff", "#8ff0d8"),
            candy: palette("Candy", "#ffe9f1", "#ffffff", "#c2185b", "#6a3fb5", "#b3261e", "#3a1a2b", "#ff9ec7", "#b7a5ff"),
            mint: palette("Mint", "#e6f7ef", "#ffffff", "#0b6e5a", "#8a3b12", "#1f5fbf", "#12302a", "#8fe3c4", "#ffd9a0"),
        },
        toggles: ["grain", "blobs"],
    },
    waves: {
        label: "Waves",
        font: "rounded",
        presets: {
            lagoon: palette("Lagoon", "#08263b", "#0f3550", "#8ff0e6", "#f2fbff", "#ffd166", "#cfe6f0", "#1579b8", "#2fc7b5"),
            dusk: palette("Dusk", "#2a1440", "#3a1f55", "#ffb48f", "#fff1f5", "#ffd76a", "#e6d3ea", "#c23b7a", "#ff8a5c"),
            meadow: palette("Meadow", "#0f2b21", "#173b2e", "#c8f08a", "#f4fbee", "#ffc95c", "#d0e4d4", "#1f8a5c", "#a6d64a"),
            foam: palette("Foam", "#f3f9fc", "#ffffff", "#0e5c8f", "#16384d", "#c2402a", "#3c5868", "#3d9bd6", "#8fe0d8"),
        },
        toggles: [],
    },
    shapes: {
        label: "Shapes",
        font: "wide",
        presets: {
            poster: palette("Poster", "#f4ead8", "#fffaf0", "#1f4e8c", "#22262e", "#d1382c", "#4a4c52", "#1f6fb5", "#f0b323"),
            candy: palette("Candy", "#fff0f4", "#ffffff", "#7a2a9a", "#3a2440", "#d12a6a", "#5e4a66", "#8a4fd6", "#ff9a5c"),
            night: palette("Night", "#14151f", "#22242f", "#ffd447", "#f5f5fa", "#ff6b5e", "#c9cbd8", "#3a6bff", "#19c4a3"),
            mint: palette("Mint", "#e8f5ee", "#ffffff", "#0f6650", "#1f332c", "#c2412a", "#455a51", "#178a6b", "#f5b93a"),
        },
        toggles: [],
    },
    lavalamp: {
        label: "Lava lamp",
        font: "bubbly",
        presets: {
            magma: palette("Magma", "#22091f", "#34122e", "#ffc07a", "#fff2ea", "#ffe066", "#ecd2da", "#d8265e", "#ff7a2f"),
            acid: palette("Acid", "#0c1f1c", "#15302b", "#c6ff6b", "#f2fff0", "#ffe45c", "#cfe5da", "#0fa37f", "#8be03a"),
            galaxy: palette("Galaxy", "#120d33", "#1f184a", "#b9a8ff", "#f3f0ff", "#7df0ff", "#d4cff0", "#5a3be0", "#d146c8"),
            peach: palette("Peach", "#fff1e8", "#ffffff", "#a8325a", "#4a2833", "#b83a1e", "#6b4a52", "#ff9a7a", "#ffc9a8"),
        },
        toggles: [],
    },
    neongrid: {
        label: "Neon grid",
        font: "future",
        presets: {
            arcade: palette("Arcade", "#120824", "#1f1138", "#6ff0ff", "#fbf0ff", "#ffd84d", "#d9cbea", "#ff2f92", "#b14dff"),
            ice: palette("Ice", "#06142b", "#0e2342", "#9fe8ff", "#f0f8ff", "#ffe08a", "#c6d8ea", "#2f7bff", "#28d7e6"),
            toxic: palette("Toxic", "#0a160c", "#132617", "#b8ff5e", "#f2fff0", "#fff06a", "#cbe0cc", "#1fa85a", "#7dff4d"),
            ember: palette("Ember", "#1c0a08", "#321511", "#ffb06a", "#fff3ec", "#ffe066", "#e8cfc6", "#e8391f", "#ff8a1f"),
        },
        toggles: [],
    },
    pulse: {
        label: "Pulse lines",
        font: "condensed",
        presets: {
            ink: palette("Ink", "#0d0f14", "#1b1e27", "#ffffff", "#e9ecf5", "#ffcf4d", "#c3c8d6", "#7a8cff", "#f06fb2"),
            ocean: palette("Ocean", "#051e28", "#0d303d", "#7fe9f5", "#effbfd", "#ffd166", "#bfdbe2", "#1fa6c9", "#4fe0a8"),
            sunrise: palette("Sunrise", "#26101f", "#391b30", "#ffc38f", "#fff2ee", "#ffe27a", "#e6cdd6", "#e0457b", "#ff9d4d"),
            paper: palette("Paper", "#f5f2ea", "#ffffff", "#22304a", "#2c3340", "#c23a2a", "#4d535e", "#3f5f9a", "#c2703a"),
        },
        toggles: [],
    },
    map: {
        label: "Adventure map",
        font: "rounded",
        presets: {
            day: palette("Sunny day", "#a5d98c", "#ffffff", "#14505a", "#24515a", "#e8632a", "#35525a", "#17938e", "#74c9ea"),
            night: palette("Night walk", "#1d3a4a", "#12263a", "#8fe3ff", "#e8f4fa", "#ffc857", "#c9dde6", "#3d7bd9", "#175a7a"),
            autumn: palette("Autumn", "#e0bf6c", "#fffaf0", "#6b3410", "#63391d", "#cf4418", "#5b4633", "#b5561f", "#7fb8c9"),
            winter: palette("Winter", "#dcebf2", "#ffffff", "#1d4268", "#2b5278", "#d63a50", "#3f5d75", "#3f7fc1", "#93cbe6"),
        },
        toggles: [],
    },
    retro: {
        label: "Pixel adventure",
        font: "pixel",
        fixedFont: true,
        presets: {
            color: palette("Color screen", "#8fd0f0", "#f8f8f0", "#c03028", "#283048", "#c03028", "#404860", "#58a848", "#3868c8"),
            night: palette("Night color", "#202858", "#f0f0e0", "#503890", "#282840", "#b83870", "#404060", "#285848", "#6858b8"),
            pea: palette("Pea green", "#8bac3f", "#d3e28e", "#173518", "#173518", "#173518", "#173518", "#4a7a35", "#4a7a35", {mono: true}),
            amber: palette("Amber", "#c97f1c", "#ffd98a", "#2f1500", "#2f1500", "#2f1500", "#2f1500", "#7d4200", "#7d4200", {mono: true}),
            gray: palette("Pocket gray", "#a8a8a0", "#e8e8dc", "#20201c", "#20201c", "#20201c", "#20201c", "#686860", "#686860", {mono: true}),
        },
        toggles: ["mono"],
    },
    handheld: {
        label: "Handheld console",
        font: "arcade",
        presets: {
            grape: palette("Grape", "#241a3d", "#2b2650", "#c9b6ff", "#eeeaff", "#ffd45c", "#d6d0f0", "#7a56c9", "#3fc7b4"),
            lagoon: palette("Lagoon", "#0c2b3a", "#16364a", "#8fe6f2", "#e8f8fc", "#ffcf5a", "#c8e2ea", "#1c97ab", "#ff8a5c"),
            coral: palette("Coral", "#3a1620", "#43202c", "#ffc2b5", "#fff0ec", "#ffd86b", "#f0d2cc", "#e2584f", "#4ec5c9"),
            lime: palette("Lime", "#1d2b12", "#26371c", "#cdf08a", "#f4fce4", "#ffdc5c", "#d9e8c4", "#6ea832", "#f2793d"),
            arctic: palette("Arctic white", "#b9cbd8", "#ffffff", "#24517a", "#2c4257", "#c2452d", "#46586a", "#e4ebf0", "#4d8fd1"),
        },
        toggles: [],
    },
    pokedex: {
        label: "Pokédex",
        font: "rounded",
        presets: {
            classic: palette("Classic red", "#e3eff3", "#ffffff", "#a3201f", "#24323d", "#1a65a8", "#44525e", "#d5302e", "#2f9fe0"),
            screen: palette("Dark screen", "#15212b", "#21323f", "#ff9d8f", "#eaf4f8", "#6fd3ff", "#c5d5dd", "#c92c2a", "#35a8e8"),
            emerald: palette("Emerald", "#e6f2e6", "#ffffff", "#12633f", "#25392e", "#b5472a", "#45564b", "#1d8a58", "#f0a93a"),
            sapphire: palette("Sapphire", "#e4ecf7", "#ffffff", "#1c4793", "#25324a", "#c2402a", "#455069", "#2a5fc0", "#4fc6d8"),
            violet: palette("Violet", "#efe8f6", "#ffffff", "#5f2d96", "#352a45", "#b8355f", "#564a66", "#7a43b8", "#4fc2e0"),
        },
        toggles: [],
    },
    livedex: {
        label: "Living Pokédex",
        font: "rounded",
        presets: {
            spark: palette("Spark", "#e8f6fa", "#ffffff", "#a83a12", "#27333e", "#b83a10", "#45535e", "#e8552a", "#38c0ea"),
            volt: palette("Volt", "#1a1d33", "#282d4a", "#ffd84d", "#f1f2fb", "#5fe0ff", "#ced2e6", "#5b55d6", "#ffd23f"),
            mint: palette("Mint", "#e7f7f0", "#ffffff", "#0f6650", "#23392f", "#b5472a", "#445850", "#178a6b", "#8fe86a"),
            berry: palette("Berry", "#fbeaf2", "#ffffff", "#9c2260", "#40263a", "#5f3fb8", "#63485a", "#d13a80", "#8f8bff"),
        },
        toggles: [],
    },
    phone: {
        label: "Living phone",
        font: "rounded",
        presets: {
            night: palette("Dark mode", "#161a2c", "#262c46", "#ffb38a", "#eef2fb", "#6fdcf7", "#c8d0e4", "#e5592b", "#4fcdf0"),
            day: palette("Light mode", "#f2f5fa", "#ffffff", "#a83a12", "#27313f", "#0f6f94", "#48535f", "#e5592b", "#4fcdf0"),
            grape: palette("Grape case", "#1e1830", "#2f2748", "#d3b8ff", "#f3effc", "#ffd45c", "#d2cae4", "#8250d6", "#f07ac0"),
            lime: palette("Lime case", "#f1f7e8", "#ffffff", "#33661a", "#2a3822", "#b0471c", "#4b5843", "#4a8f2a", "#f5c93a"),
            ocean: palette("Ocean case", "#10222f", "#1c3545", "#8fe3f5", "#eaf6fa", "#ffcf5a", "#c2d8e2", "#1f7fc0", "#3fd6b4"),
        },
        toggles: [],
    },
    cards: {
        label: "Trading cards",
        font: "rounded",
        presets: {
            classic: palette("Classic", "#22376b", "#fbf3d5", "#26242e", "#2f2c38", "#c5332f", "#4c4854", "#f0bf2d", "#3f7fd0"),
            midnight: palette("Midnight", "#0f1018", "#23263a", "#f2d98a", "#eceaf5", "#ffb84d", "#c8c6d8", "#8b7bd8", "#2f8f8a"),
            rose: palette("Rose", "#7a2850", "#fff1f3", "#7a1f45", "#5a2a40", "#d13a6a", "#6b4656", "#f2a3bb", "#c9a24a"),
            forest: palette("Forest", "#1f4532", "#f6f3dc", "#23402c", "#33462f", "#b5541c", "#4b5a45", "#8fbf5a", "#d9b04a"),
        },
        toggles: ["grain"],
    },
    passport: {
        label: "Club passport",
        font: "rounded",
        presets: {
            burgundy: palette("Burgundy", "#f1e6cd", "#fffcf2", "#2f4a6d", "#33415a", "#b8352f", "#4d4a43", "#6d2431", "#2f7a66"),
            navy: palette("Navy", "#e9e7dc", "#fffef8", "#1f3f6b", "#2f4158", "#c2452d", "#4a4d52", "#1d3357", "#3a7d5a"),
            forest: palette("Forest", "#ece8cf", "#fffef2", "#2c5238", "#36493a", "#b5541c", "#4b5045", "#23472f", "#3a6ea5"),
            desert: palette("Desert", "#f2dfbd", "#fff9ea", "#7a431c", "#5e4128", "#c2402a", "#5e4c3a", "#8f4f22", "#2f7f86"),
        },
        toggles: ["grain"],
    },
    evolutions: {
        label: "Evolutions",
        font: "rounded",
        elements: true,
        presets: {
            // The slides go through all elements, so there are no single colors to change.
            all: {...ELEMENTS.normal, label: "All, one per slide", element: "all"},
            ...Object.fromEntries(Object.entries(ELEMENTS).map(([key, colors]) => [key, {...colors, element: key}])),
        },
        toggles: [],
    },
};

// The same with a drawn creature on every slide.
DESIGN_INFO.creatures = {...DESIGN_INFO.evolutions, label: "Eevee & friends", transition: "design"};

export const DEFAULT_DESIGN = "glow";

// swatchColors returns the colors that stand for a design in the picker: those of the theme when it uses the
// design, otherwise the ones the design starts with.
export function swatchColors(design, theme) {
    const colors = theme.design === design ? theme : Object.values(DESIGN_INFO[design].presets)[0];
    if (colors.element === "all") {
        return Object.values(ELEMENTS).map((e, i) => (i === 0 && colors.background) || e.background);
    }
    return [colors.background, colors.panel, colors.blobA, colors.highlight];
}
