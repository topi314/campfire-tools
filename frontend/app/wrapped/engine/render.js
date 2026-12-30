// Canvas renderer for Wrapped slides. One drawFrame(t) drives both the preview and the video export.
//
// The renderer owns the slide layouts. A design (see designs/) decides how everything looks: it draws the
// scenery and can replace titles, rows, tiles, frames, transitions and whole slides. A design may define:
//
//   pad, top, bottom      content area inside the 1080x1920 frame
//   upper                 false keeps names in their own case
//   rowGap, rowPad        space between and inside list rows
//   rowMeter              height of the bar that shows a row's share, row() draws it
//   heroHeight, circles   size of the cover above lists, false shows a cover instead of round pictures
//   valueRight            lists show their number on the right
//   tiles                 the stats slide uses tiles instead of a centered list
//   grain                 false never draws film grain
//   credit                {y, size} of the sign-off on the last slide
//   still                 the background never moves, so it is only painted once per slide
//   pictures()            pictures of its own, which have to be loaded before an export
//   transitionTime        seconds, transitionLead: seconds the new slide's content waits for it
//   themeFor(theme, i, s, slides) colors for one slide
//   background(r, ctx, i, lt), underlay(...), overlay(...), post(...)
//   scene(r, ctx, i, lt)  for designs with a thing in front of a background, instead of background: what is behind
//   object(...)           that thing without its content, if it isn't all in underlay. Most transitions only move
//                         the thing with its content and leave the scene where it is.
//   box                   {x, y, w, h} of the thing, needed with scene
//   clip(ctx)             keeps the content inside a shape
//   screen                {x, y, w, h, r} where the spotlight show is, the whole picture without one
//   sign                  true when titles have a surface of their own, the spotlight show then uses it too
//   enter(r, ctx, p, t)   how content comes in, p from 0 to 1
//   title, subtitle, row, rank, tile, bar, frame, panel, transition, progress
//   progressInside        the progress is part of the scenery and moves with it in transitions
//   slides[kind](r, ctx, s, lt)
//
// Designs with a device that shows the slides on its screen share their look in designs/device.js.

import {direction, languageInfo, monthLetters, number, t, upper} from "./i18n.js";
import {alpha, fontOf, fontStack, fontWeight, luminance} from "./themes.js";
import {
    balanceLines, circle, clamp01, confetti, countUp, cycle, easeInOut, easeOut, easeOutBack, ellipsize, H, heart, makeCanvas, makeGrain, roundRect, titleCase, W, wrap,
} from "./draw.js";
import {drawClassic} from "./classic.js";
import {fireworks} from "./fireworks.js";
import {DESIGNS} from "./designs/index.js";
import {drawStage, FLASH, LIGHTS_OUT} from "./stage.js";
import {place, podium, podiumStart} from "./podium.js";
import {isMix, mixed, transition} from "./transitions.js";

export {H, W};

export class Renderer {
    constructor(canvas, {resolveImage, onImageLoad}) {
        this.canvas = canvas;
        this.ctx = canvas.getContext("2d");
        this.resolveImage = resolveImage;
        this.onImageLoad = onImageLoad;
        this.images = new Map();
        this.slides = [];
        this.seconds = 5;
        this.transitionSpeed = 1;
        this.baseTheme = null;
        this.theme = null;
        this.design = DESIGNS.glow;
        this.bufA = makeCanvas();
        this.bufB = makeCanvas();
        this.stills = [];
        this.last = {canvas: makeCanvas(), key: ""};
        this.grain = makeGrain();
        // solo is true while only the object of a design is painted.
        this.solo = false;
        this.filterSupported = "filter" in this.ctx;
        // typed limits how many characters text draws, for designs that type their text.
        this.typed = Infinity;
        // The shared layouts, for designs that only change them a little.
        this.layouts = LAYOUTS;
    }

    // setSlides sets what is drawn. seconds is how long a slide takes, transitionSpeed how fast one changes to the next,
    // seed shuffles the mixes.
    setSlides(slides, theme, seconds, transitionSpeed = 1, seed = 0) {
        this.slides = slides;
        this.seed = seed;
        this.logo = slides.find((s) => s.kind === "intro")?.avatar;
        this.baseTheme = theme;
        this.theme = theme;
        this.design = DESIGNS[theme.design] || DESIGNS.glow;
        this.seconds = seconds;
        this.transitionSpeed = transitionSpeed;
        this.last.key = "";
    }

    // refresh forgets pictures that were kept, for example after a font arrived.
    refresh() {
        this.last.key = "";
        this.stills = [];
    }

    // transitionName returns the transition a slide really gets, after mixes are resolved: a key of the transitions,
    // design for the one of the design, spotlight for the spotlight show, none, or an empty string for the first slide.
    transitionName(index) {
        if (index <= 0 || !this.slides[index]) {
            return "";
        }
        const {stage, kind, transition: own} = this.slides[index];
        const next = kind === "place" && this.slides[index - 1]?.kind === "place";
        if (stage && (["member", "podium"].includes(kind) || next || !own || own === "design")) {
            return "spotlight";
        }
        const name = own || this.baseTheme.transition;
        return isMix(name) ? mixed(name, index, this.seed) : name;
    }

    // transitionFor returns the transition into a slide: the slide's own, or the one for the whole video.
    transitionFor(index) {
        if (index === 0) {
            return COVER;
        }
        const {stage, kind, transition: own} = this.slides[index];
        if (stage && ["member", "podium"].includes(kind)) {
            return this.timed(FLASH);
        }
        // Between two places the stage gets dark again, also when the show has another way to start.
        const next = kind === "place" && this.slides[index - 1].kind === "place";
        if (stage && (next || !own || own === "design")) {
            return this.timed(LIGHTS_OUT);
        }
        let name = own || this.baseTheme.transition;
        if (isMix(name)) {
            name = mixed(name, index, this.seed);
        }
        if (name === "none") {
            return {time: 0, lead: 0};
        }
        // The ones of the designs need both slides to be in the design.
        return this.timed(transition(name) || (this.slides[index - 1].stage === "classic" ? {time: 0.55, lead: 0, draw: zoomTransition} : {
            time: this.design.transitionTime ?? 0.55,
            lead: this.design.transitionLead ?? 0,
            draw: this.design.transition || zoomTransition,
            evolves: this.design.evolves,
        }));
    }

    // timed sets how long a transition takes at the speed of this video.
    timed(found) {
        // Long ones run faster on short slides, so there is always half of the time left to read.
        const factor = Math.min(1 / this.transitionSpeed, this.seconds / 2 / found.time);
        return {...found, time: found.time * factor, lead: found.lead * factor};
    }

    // endOf returns the time inside a slide at its last moment.
    endOf(index) {
        return this.seconds - this.transitionFor(index).lead;
    }

    // lastFrame returns a picture of a slide's last moment. It is kept, because transitions need it many times.
    // With solo it only has the object of the design, without the scene.
    lastFrame(index, solo = false) {
        const loaded = [...this.images.values()].filter((i) => i.ok).length;
        const key = index + ":" + loaded + (solo ? ":solo" : "");
        if (this.last.key !== key) {
            this.last.key = key;
            const ctx = this.last.canvas.getContext("2d");
            if (solo) {
                this.drawObject(ctx, index, this.endOf(index));
            } else {
                this.drawSlide(ctx, index, this.endOf(index));
            }
        }
        return this.last.canvas;
    }

    get duration() {
        return Math.max(this.slides.length, 1) * this.seconds;
    }

    get pad() {
        return this.design.pad ?? 80;
    }

    get width() {
        return W - 2 * this.pad;
    }

    get top() {
        return this.design.top ?? 130;
    }

    get bottom() {
        return this.design.bottom ?? H - 110;
    }

    // slideAt returns the slide index and the time inside that slide for t seconds into the video.
    slideAt(t) {
        const i = Math.min(Math.floor(t / this.seconds), Math.max(this.slides.length - 1, 0));
        return {index: i, local: t - i * this.seconds};
    }

    // Images

    // imageRefs returns every image reference the slides use, so they can be loaded before an export.
    imageRefs() {
        const refs = new Set(this.design.pictures?.());
        this.slides.forEach((_, i) => this.transitionFor(i).pictures?.(i).forEach((ref) => refs.add(ref)));
        for (const s of this.slides) {
            [s.photo, s.background, s.hero, s.avatar, ...(s.photos || []), ...(s.members || []).map((m) => m.avatar), ...(s.items || []).map((i) => i.image)]
                .filter(Boolean)
                .forEach((r) => refs.add(r));
        }
        return [...refs];
    }

    async preload() {
        await Promise.all(this.imageRefs().map((ref) => new Promise((resolve) => {
            const entry = this.image(ref, true);
            if (!entry || entry.done) {
                resolve();
                return;
            }
            entry.waiters.push(resolve);
        })));
    }

    // image returns a loaded image for a reference, or null while it is still loading.
    image(ref, entryOnly = false) {
        const src = ref && this.resolveImage(ref);
        if (!src) {
            return null;
        }
        let entry = this.images.get(src);
        if (!entry) {
            const img = new Image();
            entry = {img, ok: false, done: false, waiters: []};
            const finish = (ok) => {
                entry.ok = ok;
                entry.done = true;
                entry.waiters.forEach((w) => w());
                entry.waiters = [];
                if (ok && this.onImageLoad) {
                    this.onImageLoad();
                }
            };
            img.onload = () => finish(img.naturalWidth > 0);
            img.onerror = () => finish(false);
            img.src = src;
            this.images.set(src, entry);
        }
        if (entryOnly) {
            return entry;
        }
        return entry.ok ? entry.img : null;
    }

    // shapeOf returns the shape of a round picture, the club's logo has its own.
    shapeOf(ref) {
        return (ref && ref === this.logo ? this.theme.logo : this.theme.pictures) || "design";
    }

    // outline is the edge of a round picture: a circle, or something else when the theme wants that.
    outline(ctx, x, y, radius, ref) {
        const shape = this.shapeOf(ref);
        const corner = (size) => (this.design.radius === 0 ? 0 : size);
        if (shape === "whole") {
            // As wide and high as the logo is.
            const img = this.image(ref);
            const scale = img ? (radius * 2) / Math.max(img.naturalWidth, img.naturalHeight) : 0;
            const [w, h] = img ? [img.naturalWidth * scale, img.naturalHeight * scale] : [radius * 2, radius * 2];
            roundRect(ctx, x - w / 2, y - h / 2, w, h, corner(radius * 0.08));
        } else if (shape === "square") {
            roundRect(ctx, x - radius, y - radius, radius * 2, radius * 2, corner(radius * 0.5));
        } else {
            circle(ctx, x, y, radius);
        }
    }

    drawImage(ctx, ref, x, y, w, h, {radius = 28, circle = false, frame = true} = {}) {
        const img = this.image(ref);
        const shape = () => {
            if (circle) {
                this.outline(ctx, x + w / 2, y + h / 2, Math.min(w, h) / 2, ref);
            } else {
                roundRect(ctx, x, y, w, h, this.design.radius ?? radius);
            }
        };
        // paint draws it so that it fills the space, or so that all of it fits in.
        const paint = (fit) => {
            const scale = fit(w / img.naturalWidth, h / img.naturalHeight);
            const dw = img.naturalWidth * scale;
            const dh = img.naturalHeight * scale;
            ctx.drawImage(img, x + (w - dw) / 2, y + (h - dh) / 2, dw, dh);
        };
        ctx.save();
        shape();
        ctx.clip();
        if (img && ref === this.logo && this.theme.logo === "whole") {
            if (!circle) {
                // For what is left over at the sides.
                ctx.fillStyle = this.theme.panel;
                ctx.fillRect(x, y, w, h);
            }
            paint(Math.min);
        } else if (img) {
            paint(Math.max);
        } else {
            ctx.fillStyle = alpha(this.theme.muted, 0.12);
            ctx.fillRect(x, y, w, h);
        }
        ctx.restore();
        if (frame && this.design.frame) {
            ctx.save();
            this.design.frame(this, ctx, {x, y, w, h, circle, shape});
            ctx.restore();
        }
    }

    // Frames

    // drawFrame paints the video at t seconds. A frame that fails is skipped, so it can't stop the preview or an export.
    drawFrame(t) {
        try {
            this.paintFrame(t);
        } catch (e) {
            console.error(`Wrapped couldn't draw the frame at ${t.toFixed(2)}s`, e);
            // Drop what the failed frame left behind, like clips and transforms.
            for (const canvas of [this.canvas, this.bufA, this.bufB, this.last.canvas]) {
                canvas.getContext("2d").reset?.();
            }
            this.refresh();
        }
    }

    paintFrame(t) {
        const ctx = this.ctx;
        ctx.setTransform(1, 0, 0, 1, 0, 0);
        ctx.globalAlpha = 1;
        ctx.globalCompositeOperation = "source-over";
        this.typed = Infinity;
        if (!this.baseTheme) {
            return;
        }
        this.theme = this.baseTheme;
        if (this.slides.length === 0) {
            ctx.fillStyle = this.theme.background;
            ctx.fillRect(0, 0, W, H);
            this.text(ctx, "NO SLIDES SELECTED", W / 2, H / 2, {size: 60, color: this.theme.muted, align: "center"});
            return;
        }

        const {index, local} = this.slideAt(Math.max(0, Math.min(t, this.duration - 0.0001)));
        const transition = this.transitionFor(index);
        const lt = local - transition.lead;
        if (local < transition.time) {
            ctx.save();
            transition.draw(this, ctx, index, lt, local / transition.time);
            ctx.restore();
        } else {
            this.drawSlide(ctx, index, lt);
        }
        this.useTheme(index);
        const {stage} = this.slides[index];
        if (stage === "classic" || (stage && !this.design.progress)) {
            // It is dark on the stage.
            this.theme = {...this.theme, muted: "#ffffff"};
            storyProgress(this, ctx, index, clamp01(local / this.seconds));
        } else if (!this.design.progressInside) {
            ctx.save();
            (this.design.progress || storyProgress)(this, ctx, index, clamp01(local / this.seconds));
            ctx.restore();
        }
        if (this.design.post) {
            ctx.save();
            this.design.post(this, ctx, index, local);
            ctx.restore();
        }
    }

    useTheme(index) {
        this.theme = this.design.themeFor ? this.design.themeFor(this.baseTheme, index, this.slides[index], this.slides) : this.baseTheme;
    }

    drawSlide(ctx, index, lt) {
        const slide = this.slides[index];
        if (slide.stage === "classic") {
            this.useTheme(index);
            this.index = index;
            drawClassic(this, ctx, slide, lt, this.endOf(index));
            if (index === this.slides.length - 1) {
                this.drawCredit(ctx, lt);
            }
            return;
        }
        this.drawBackground(ctx, index, lt);
        this.drawContent(ctx, index, lt);
    }

    // drawScene paints only what is behind the object of the design.
    drawScene(ctx, index, lt) {
        this.useTheme(index);
        if (this.design.still) {
            ctx.drawImage(this.stillBackground(index), 0, 0);
            return;
        }
        ctx.save();
        ctx.fillStyle = this.theme.background;
        ctx.fillRect(0, 0, W, H);
        this.design.scene(this, ctx, index, lt);
        this.drawBackdrop(ctx, index);
        ctx.restore();
    }

    // drawObject paints only the object with the slide on it, everything around it stays transparent.
    drawObject(ctx, index, lt) {
        this.useTheme(index);
        ctx.clearRect(0, 0, W, H);
        this.paintObject(ctx, index, lt);
        this.solo = true;
        try {
            this.drawContent(ctx, index, lt);
        } finally {
            this.solo = false;
        }
    }

    // paintObject paints the object without its content.
    paintObject(ctx, index, lt) {
        ctx.save();
        this.design.object?.(this, ctx, index, lt);
        ctx.restore();
        if (this.design.progressInside) {
            ctx.save();
            this.design.progress(this, ctx, index, clamp01((lt + this.transitionFor(index).lead) / this.seconds));
            ctx.restore();
        }
    }

    drawBackground(ctx, index, lt) {
        this.useTheme(index);
        if (this.design.still) {
            ctx.drawImage(this.stillBackground(index), 0, 0);
            return;
        }
        this.paintBackground(ctx, index, lt);
    }

    // stillBackground paints a background that never moves once and keeps the last two, for transitions.
    stillBackground(index) {
        const key = index + JSON.stringify(this.theme) + this.slides.length + this.slides[index].kind + this.slides[index].background
            + !!this.image(this.slides[index].background);
        let entry = this.stills.find((s) => s.key === key);
        if (!entry) {
            entry = this.stills.length < 2 ? {canvas: makeCanvas()} : this.stills.shift();
            entry.key = key;
            this.paintBackground(entry.canvas.getContext("2d"), index, 0);
            this.stills.push(entry);
        }
        return entry.canvas;
    }

    paintBackground(ctx, index, lt) {
        ctx.save();
        ctx.fillStyle = this.theme.background;
        ctx.fillRect(0, 0, W, H);
        this.design.background?.(this, ctx, index, lt);
        this.design.scene?.(this, ctx, index, lt);
        this.drawBackdrop(ctx, index);
        ctx.restore();
        this.paintObject(ctx, index, lt);
    }

    // drawBackdrop paints the own background photo of a slide over the one of the design, darker below for the white text.
    drawBackdrop(ctx, index) {
        const img = this.image(this.slides[index].background);
        if (!img) {
            return;
        }
        const scale = Math.max(W / img.naturalWidth, H / img.naturalHeight);
        const [w, h] = [img.naturalWidth * scale, img.naturalHeight * scale];
        ctx.drawImage(img, (W - w) / 2, (H - h) / 2, w, h);
        const shade = ctx.createLinearGradient(0, 0, 0, H);
        shade.addColorStop(0, "rgba(0, 0, 0, 0.2)");
        shade.addColorStop(1, "rgba(0, 0, 0, 0.6)");
        ctx.fillStyle = shade;
        ctx.fillRect(0, 0, W, H);
    }

    drawContent(ctx, index, lt) {
        const s = this.slides[index];
        this.useTheme(index);
        this.index = index;
        ctx.save();
        this.design.underlay?.(this, ctx, index, lt);
        ctx.restore();
        ctx.save();
        this.design.clip?.(ctx);
        const draw = s.stage ? drawStage : this.design.slides?.[s.kind] || LAYOUTS[s.kind];
        draw(this, ctx, s, lt);
        ctx.restore();
        this.typed = Infinity;
        ctx.save();
        this.design.overlay?.(this, ctx, index, lt);
        ctx.restore();
        if (this.theme.grain && this.design.grain !== false && !this.solo) {
            this.drawGrain(ctx, lt);
        }
        if (index === this.slides.length - 1) {
            this.drawCredit(ctx, lt);
        }
    }

    // drawCredit signs the last slide, like the footer of the website.
    drawCredit(ctx, lt) {
        const p = easeOut(clamp01((lt - 1.6) / 0.6));
        if (p <= 0) {
            return;
        }
        const {y, size} = {y: H - 36, size: 28, ...this.design.credit};
        const color = "#ffffff";
        const before = "Made with";
        // Who drew the guests of the transitions is named too. Designs with their own pictures do that themselves.
        const artist = this.design.pictures ? "" : this.slides.map((_, i) => this.transitionFor(i).artist).find(Boolean);
        const after = "by topi" + (artist ? ` · Art by ${artist}` : "");
        const gap = size * 1.7;
        const left = this.textWidth(ctx, before, size);
        const width = left + gap + this.textWidth(ctx, after, size);
        const x = (W - width) / 2;
        ctx.save();
        ctx.globalAlpha *= p;
        ctx.fillStyle = "rgba(0, 0, 0, 0.45)";
        roundRect(ctx, x - 24, y - size * 0.85, width + 48, size * 1.7, this.design.radius === 0 ? 0 : size);
        ctx.fill();
        const opts = {size, color, baseline: "middle", maxWidth: W};
        this.text(ctx, before, x, y + 2, opts);
        this.text(ctx, after, x + left + gap, y + 2, opts);
        heart(ctx, x + left + gap / 2, y, size * 0.42 * (1 + 0.12 * Math.max(0, Math.sin(lt * 5))));
        ctx.fillStyle = "#ff4d6d";
        ctx.fill();
        ctx.restore();
    }

    drawGrain(ctx, lt) {
        const frame = Math.floor(lt * 24);
        const ox = cycle(frame * 97, 256);
        const oy = cycle(frame * 57, 256);
        ctx.save();
        ctx.globalAlpha = luminance(this.theme.background) < 0.5 ? 0.09 : 0.06;
        ctx.translate(-ox, -oy);
        ctx.fillStyle = ctx.createPattern(this.grain, "repeat");
        ctx.fillRect(0, 0, W + 256, H + 256);
        ctx.restore();
    }

    // Building blocks for layouts and designs

    font(size) {
        const font = fontOf(this.theme);
        return `${fontWeight(this.theme)} ${Math.round(size * font.scale)}px ${fontStack(this.theme)}`;
    }

    // appear brings content in, starting delay seconds into the slide. draw always runs (invisibly before it
    // starts), so layout code inside it sees the same positions.
    appear(ctx, lt, delay, draw) {
        const p = easeOut(clamp01((lt - delay) / 0.6));
        ctx.save();
        if (this.design.enter) {
            this.design.enter(this, ctx, p, lt - delay);
        } else {
            ctx.globalAlpha *= p;
            ctx.translate(0, (1 - p) * 60);
        }
        draw();
        ctx.restore();
        this.typed = Infinity;
    }

    // text draws (optionally wrapped) text that shrinks to fit and returns the y below it. dry only measures. within is the
    // height of a surface that starts at y, the letters are put in its middle.
    text(ctx, str, x, y, {
        size = 60, color, align = "left", maxWidth = this.width, maxLines = 1, lineHeight = 1.08, minSize, baseline = "top", balance = align === "center", dry = false, within = 0,
    } = {}) {
        str = this.spell(str);
        // Pixel fonts only look right in multiples of their grid, or in three quarters of it when there is no more room.
        const grid = fontOf(this.theme).grid;
        const min = grid ? grid * 0.75 : minSize || size * 0.5;
        let step = grid || 2;
        let s = grid ? Math.max(grid, Math.floor(size / grid + 0.35) * grid) : size;
        let lines;
        for (; ; s -= step) {
            if (grid && s <= grid) {
                step = grid / 4;
            }
            ctx.font = this.font(s);
            lines = wrap(ctx, str, maxWidth);
            if ((lines.length <= maxLines && lines.every((l) => ctx.measureText(l).width <= maxWidth)) || s - step < min) {
                break;
            }
        }
        if (lines.length > maxLines) {
            lines = [...lines.slice(0, maxLines - 1), lines.slice(maxLines - 1).join(" ")];
        }
        if (balance && (lines.length === 2 || lines.length === 3)) {
            lines = balanceLines(ctx, str, lines, maxWidth);
        }
        lines = lines.map((l) => ellipsize(ctx, l, maxWidth));
        const font = fontOf(this.theme);
        const tall = !grid && languageInfo().tall && /[\u0300-\u1fff]/.test(str);
        const lh = s * font.scale * (tall ? 1.18 : 1) * (grid ? lineHeight + 0.2 : lineHeight) * (font.lineHeight || 1);
        // Fonts sit at different heights on their line, the shift puts them all at the same one.
        let shift = s * ((baseline === "middle" ? font.middle : font.top) || 0);
        if (within) {
            // Measured, because every font has another space above its letters. Capitals count, so letters that reach
            // below the line don't push the others up. Scripts without capitals count as they are.
            ctx.textBaseline = "alphabetic";
            const ink = ctx.measureText(/[a-z\u00c0-\u052f\d]/i.test(str) ? (/^\d/.test(str) ? "0" : "H") : str);
            const up = ink.actualBoundingBoxAscent;
            shift = (within - (lines.length - 1) * lh + up - ink.actualBoundingBoxDescent) / 2;
        }
        if (!dry) {
            ctx.fillStyle = color || this.theme.muted;
            ctx.textAlign = "left";
            ctx.textBaseline = within ? "alphabetic" : baseline;
            let left = this.typed;
            lines.forEach((line, i) => {
                const width = ctx.measureText(line).width;
                let lx = align === "center" ? x - width / 2 : align === "right" ? x - width : x;
                let ly = y + i * lh + shift;
                if (grid) {
                    lx = Math.round(lx / 4) * 4;
                    ly = Math.round(ly / 4) * 4;
                }
                const shown = left >= line.length ? line : line.slice(0, Math.max(0, Math.floor(left)));
                left -= line.length;
                if (shown) {
                    ctx.direction = direction(line);
                    ctx.fillText(shown, lx, ly);
                }
            });
        }
        return y + lines.length * lh;
    }

    // spell puts text into the capitals the design and the font use.
    spell(str) {
        str = String(str ?? "");
        const font = fontOf(this.theme);
        if (font.caps === false) {
            str = str === str.toUpperCase() ? titleCase(str) : str;
        } else if (this.design.upper !== false) {
            str = upper(str);
        }
        return font.sharpS ? str : str.replace(/ẞ/g, "SS");
    }

    textWidth(ctx, str, size) {
        ctx.font = this.font(size);
        return ctx.measureText(this.spell(str)).width;
    }

    // isTooLong reports whether text doesn't fit on one line, even with letters of minSize.
    isTooLong(ctx, str, minSize, maxWidth) {
        return this.textWidth(ctx, str, minSize) > maxWidth;
    }

    // title draws a slide's title and returns the y below it.
    title(ctx, str, lt, y = this.top, opts = {}) {
        if (!str) {
            return y;
        }
        let bottom = y;
        this.appear(ctx, lt, 0, () => {
            if (this.design.title) {
                bottom = this.design.title(this, ctx, str, y, opts);
                return;
            }
            ctx.shadowColor = alpha(this.theme.background, 0.85);
            ctx.shadowBlur = 30;
            bottom = this.text(ctx, str, W / 2, y, {size: 92, color: this.theme.title, align: "center", maxLines: 3, ...opts});
        });
        return bottom;
    }

    subtitle(ctx, str, lt, y) {
        if (!str) {
            return y;
        }
        let bottom = y;
        this.appear(ctx, lt, 0.1, () => {
            if (this.design.subtitle) {
                bottom = this.design.subtitle(this, ctx, str, y);
                return;
            }
            bottom = this.text(ctx, str, W / 2, y + 16, {size: 34, color: this.theme.muted, align: "center", maxLines: 2});
        });
        return bottom;
    }

    // photo draws a slide's custom photo and returns the y below it.
    photo(ctx, s, lt, y, height = 480) {
        if (!s.photo) {
            return y;
        }
        this.appear(ctx, lt, 0.1, () => this.drawImage(ctx, s.photo, this.pad, y, this.width, height));
        return y + height + 50;
    }

    // panel draws the surface behind text, for designs that have one.
    panel(ctx, x, y, w, h) {
        if (this.design.panel) {
            ctx.save();
            this.design.panel(this, ctx, x, y, w, h);
            ctx.restore();
        }
    }

    // rows draws a list below y: rank, picture, name and number.
    rows(ctx, items, y, lt, {ranks = true, thumb = null, values = this.design.valueRight, delay = 0.35, maxHeight = 250, bottom = this.bottom} = {}) {
        const d = this.design;
        const th = this.theme;
        const n = Math.max(items.length, 1);
        const gap = d.rowGap ?? 0;
        const inner = d.rowPad ?? 0;
        const h = Math.min(maxHeight, (bottom - y - gap * (n - 1)) / n);
        // Spread a short list over the free space instead of leaving the bottom empty.
        y += Math.max(0, bottom - y - h * n - gap * (n - 1)) * 0.3;
        const size = Math.min(78, h * 0.36);
        const most = Math.max(...items.map((i) => i.amount || 0), 1);

        items.forEach((item, i) => {
            const start = delay + i * 0.12;
            this.appear(ctx, lt, start, () => {
                const top = y + i * (h + gap);
                // Designs with a meter keep its space free at the bottom of the row, unless the row is too low for it.
                const meter = item.amount && h >= 150 ? d.rowMeter ?? 0 : 0;
                const cy = top + (h - meter) / 2 + (meter ? 8 : 0);
                if (d.row) {
                    ctx.save();
                    d.row(this, ctx, {x: this.pad, y: top, w: this.width, h, i, share: meter ? item.amount / most : 0, lt: lt - start});
                    ctx.restore();
                }
                let x = this.pad + inner;
                let right = W - this.pad - inner;
                let label = item.label;
                if (ranks && d.rank) {
                    ctx.save();
                    const width = d.rank(this, ctx, {x, cy, h, i});
                    ctx.restore();
                    x += width;
                } else if (ranks) {
                    label = `#${i + 1} ${label}`;
                }
                if (thumb && item.image) {
                    const side = Math.min(h - meter - (inner ? 36 : 30), 130);
                    this.drawImage(ctx, item.image, x, cy - side / 2, side, side, {circle: thumb === "circle", radius: 16});
                    x += side + (inner ? 28 : 36);
                }
                let sub = item.sub;
                if (values && item.value) {
                    const valueSize = Math.min(84, h * 0.42);
                    this.text(ctx, item.value, right, cy, {size: valueSize, color: th.title, align: "right", baseline: "middle", maxWidth: 340});
                    right -= Math.min(this.textWidth(ctx, item.value, valueSize), 340) + 28;
                    sub = item.unit;
                }
                const maxWidth = right - x;
                const room = h - meter - (inner ? 12 : 0);
                const labelOpts = {size, color: th.text, maxWidth, maxLines: sub ? 2 : 3, minSize: size * 0.55};
                const subOpts = {size: Math.min(36, size * 0.5), color: alpha(th.text, 0.85), maxWidth, maxLines: 2};
                const measure = () => [
                    this.text(ctx, label, 0, 0, {...labelOpts, dry: true}),
                    sub ? this.text(ctx, sub, 0, 0, {...subOpts, dry: true}) + 8 : 0,
                ];
                let [labelH, subH] = measure();
                // Too high for the row: smaller letters first, then fewer lines.
                while (labelH + subH > room && labelOpts.size > 24) {
                    labelOpts.size -= 4;
                    labelOpts.minSize = Math.min(labelOpts.minSize, labelOpts.size);
                    [labelH, subH] = measure();
                }
                if (labelH + subH > room) {
                    labelOpts.maxLines = 1;
                    subOpts.maxLines = 1;
                    [labelH, subH] = measure();
                }
                const after = this.text(ctx, label, x, cy - (labelH + subH) / 2, labelOpts);
                if (sub) {
                    this.text(ctx, sub, x, after + 8, subOpts);
                }
            });
        });
    }

    // columns draws a long ranking in two columns, the title has to say what the numbers are. first is how many places come before it.
    columns(ctx, items, y, lt, first = 0) {
        const d = this.design;
        const th = this.theme;
        const gap = d.rowGap ?? 0;
        const between = d.row ? 24 : 40;
        const inner = d.row ? 24 : 0;
        const colW = (this.width - between) / 2;
        const rows = Math.ceil(items.length / 2);
        const h = Math.min(300, (this.bottom - y - gap * (rows - 1)) / rows);
        y += Math.max(0, this.bottom - y - h * rows - gap * (rows - 1)) * 0.3;
        const avatar = Math.min(120, h * 0.42);
        items.forEach((item, i) => {
            this.appear(ctx, lt, 0.3 + i * 0.09, () => {
                const col = i < rows ? 0 : 1;
                const x = this.pad + col * (colW + between);
                const top = y + (i < rows ? i : i - rows) * (h + gap);
                if (d.row) {
                    ctx.save();
                    d.row(this, ctx, {x, y: top, w: colW, h, i, share: 0, small: true, lt});
                    ctx.restore();
                }
                const left = x + inner;
                const inside = colW - 2 * inner;
                let ty = top + (d.row ? Math.max(14, (h - avatar - 72) / 2) : 0);
                this.drawImage(ctx, item.image, left, ty, avatar, avatar, {circle: true});
                this.text(ctx, `#${first + i + 1}`, left + avatar + 24, ty + avatar / 2, {size: 56, color: th.title, maxWidth: inside - avatar - 40 - Math.min(this.textWidth(ctx, item.value, 48), 150), baseline: "middle"});
                this.text(ctx, item.value, left + inside, ty + avatar / 2, {size: 48, color: th.text, align: "right", maxWidth: 150, baseline: "middle"});
                this.text(ctx, item.label, left, ty + avatar + 14, {size: 50, color: th.text, maxWidth: inside, minSize: 24});
            });
        });
    }

    // tiles draws label and value pairs in two columns, a single last tile takes the full width.
    tiles(ctx, stats, y, lt, {delay = 0.4, maxHeight = 210, bottom = this.bottom} = {}) {
        const d = this.design;
        const th = this.theme;
        const gap = d.tileGap ?? 24;
        const rows = Math.max(Math.ceil(stats.length / 2), 1);
        const w = (this.width - gap) / 2;
        const h = Math.min(maxHeight, (bottom - y - gap * (rows - 1)) / rows);
        stats.forEach((stat, i) => {
            const start = delay + i * 0.12;
            this.appear(ctx, lt, start, () => {
                const tw = i === stats.length - 1 && i % 2 === 0 ? this.width : w;
                const x = this.pad + (i % 2) * (w + gap);
                const top = y + Math.floor(i / 2) * (h + gap);
                ctx.save();
                (d.tile || plainTile)(this, ctx, {x, y: top, w: tw, h, i});
                ctx.restore();
                this.text(ctx, countUp(stat.value, lt - start), x + tw / 2, top + h * 0.42, {
                    size: h * 0.4, color: th.title, align: "center", baseline: "middle", maxWidth: tw - 48, minSize: 24,
                });
                const label = {size: Math.min(34, h * 0.18), color: th.muted, align: "center", maxWidth: tw - 20, maxLines: h > 190 || this.isTooLong(ctx, stat.label, 24, tw - 20) ? 2 : 1, minSize: 20};
                const labelH = this.text(ctx, stat.label, 0, 0, {...label, dry: true});
                this.text(ctx, stat.label, x + tw / 2, top + h * 0.78 - labelH / 2, label);
            });
        });
    }
}

function plainTile(r, ctx, {x, y, w, h}) {
    ctx.fillStyle = alpha(r.theme.muted, 0.12);
    roundRect(ctx, x, y, w, h, 28);
    ctx.fill();
}

function storyProgress(r, ctx, index, p) {
    const n = r.slides.length;
    const gap = 10;
    const w = (W - 2 * 40 - gap * (n - 1)) / n;
    for (let i = 0; i < n; i++) {
        const x = 40 + i * (w + gap);
        ctx.fillStyle = alpha(r.theme.muted, 0.25);
        roundRect(ctx, x, 30, w, 8, 4);
        ctx.fill();
        const fill = i < index ? 1 : i === index ? p : 0;
        if (fill > 0) {
            ctx.fillStyle = alpha(r.theme.muted, 0.9);
            roundRect(ctx, x, 30, w * fill, 8, 4);
            ctx.fill();
        }
    }
}

// COVER opens the video with the finished first slide, because apps use the first frame as the thumbnail. After a
// moment it fades into the slide's animation.
const COVER = {
    time: 0.45,
    lead: 0.45,
    draw(r, ctx, index, lt, t) {
        r.drawSlide(ctx, index, 0);
        ctx.globalAlpha = 1 - clamp01((t - 0.5) / 0.5);
        ctx.drawImage(r.lastFrame(index), 0, 0);
    },
};

function zoomTransition(r, ctx, index, lt, t) {
    const p = easeInOut(t);
    const from = r.lastFrame(index - 1);
    r.drawSlide(r.bufB.getContext("2d"), index, lt);
    ctx.fillStyle = r.theme.background;
    ctx.fillRect(0, 0, W, H);
    const spin = index % 2 === 0;
    composite(r, ctx, from, 1 + 0.35 * p, spin ? 0.25 * p : 0, 1 - p, 28 * p);
    composite(r, ctx, r.bufB, 1.35 - 0.35 * p, spin ? -0.25 * (1 - p) : 0, p, 28 * (1 - p));
}

function composite(r, ctx, buffer, scale, rotate, opacity, blur) {
    ctx.save();
    ctx.globalAlpha = clamp01(opacity);
    if (r.filterSupported && blur > 0.5) {
        ctx.filter = `blur(${blur.toFixed(1)}px)`;
    }
    ctx.translate(W / 2, H / 2);
    ctx.rotate(rotate);
    ctx.scale(scale, scale);
    ctx.drawImage(buffer, -W / 2, -H / 2);
    ctx.restore();
}

const plainSurface = (r, ctx) => (x, y, w, h) => (r.design.panel ? r.panel(ctx, x, y, w, h) : plainTile(r, ctx, {x, y, w, h}));

// Slide layouts every design can use. intro, teaser and member come from the designs.

export const LAYOUTS = {
    ranked(r, ctx, s, lt) {
        let y = r.title(ctx, s.title, lt);
        y = r.subtitle(ctx, s.subtitle, lt, y) + 46;
        const hero = s.photo || (["hero", "thumbs", "circles"].includes(s.style) && s.hero);
        if (s.style === "circles" && !s.photo && r.design.circles !== false) {
            y = circles(r, ctx, s.items.map((i) => i.image), y, lt);
        } else if (hero) {
            const h = s.items.length > 3 ? r.design.heroHeight ?? 470 : 600;
            r.appear(ctx, lt, 0.15, () => {
                r.drawImage(ctx, hero, r.pad, y, r.width, h);
                if (s.heroLabel && !s.photo) {
                    badge(r, ctx, s.heroLabel, r.pad + 30, y + 30);
                }
            });
            y += h + 46;
        }
        if (s.style === "columns") {
            r.columns(ctx, s.items, y, lt, s.first);
            return;
        }
        const thumb = s.style === "thumbs" ? "square" : s.style === "avatars" ? "circle" : null;
        r.rows(ctx, s.items, y, lt, {ranks: s.ranks !== false, thumb, values: s.values, maxHeight: thumb ? 230 : 250});
    },

    growth(r, ctx, s, lt) {
        const th = r.theme;
        let y = r.title(ctx, s.title, lt);
        y = r.photo(ctx, s, lt, y + 50, 400);
        const n = Math.max(s.rows.length, 1);
        const gap = r.design.tile ? 24 : 0;
        const h = Math.min(340, (r.bottom - y - gap * (n - 1)) / n);
        s.rows.forEach((row, i) => {
            const delay = 0.3 + i * 0.18;
            r.appear(ctx, lt, delay, () => {
                const top = y + i * (h + gap);
                if (r.design.tile) {
                    ctx.save();
                    r.design.tile(r, ctx, {x: r.pad, y: top, w: r.width, h, i});
                    ctx.restore();
                }
                const count = Math.round(row.pct * easeOut(clamp01((lt - delay) / 1.2)));
                const opts = {align: "center", baseline: "middle"};
                r.text(ctx, row.label, W / 2, top + h * 0.17, {size: Math.min(42, h * 0.14), color: th.muted, ...opts});
                r.text(ctx, `${row.pct >= 0 ? "+" : "-"}${Math.abs(count)}%`, W / 2, top + h * 0.5, {
                    size: Math.min(150, h * 0.48), color: row.pct >= 0 ? th.highlight : th.text, ...opts,
                });
                r.text(ctx, `${row.from} → ${row.to}`, W / 2, top + h * 0.83, {size: Math.min(36, h * 0.12), color: alpha(th.muted, 0.8), ...opts});
            });
        });
    },

    newbies(r, ctx, s, lt) {
        const th = r.theme;
        const framed = !!r.design.panel;
        let y = r.title(ctx, s.title, lt);
        y = r.photo(ctx, s, lt, y + 40, 420) + 10;
        const top = y;
        const size = framed ? 250 : 290;
        const label = {size: 44, color: th.muted, align: "center", maxLines: 3, maxWidth: r.width - 60};
        const numberH = r.text(ctx, "0", 0, 0, {size, dry: true});
        const bottom = top + numberH + r.text(ctx, s.numberLabel, 0, 0, {...label, dry: true}) + (framed ? 90 : 30);
        r.appear(ctx, lt, 0.2, () => {
            r.panel(ctx, r.pad, top, r.width, bottom - top);
            const count = Math.round(s.number * easeOut(clamp01((lt - 0.2) / 1.4)));
            const py = top + (framed ? 30 : 0);
            r.text(ctx, number(count) + (s.suffix || ""), W / 2, py, {size, color: th.highlight, align: "center", maxWidth: r.width - 60});
            r.text(ctx, s.numberLabel, W / 2, py + numberH + 16, label);
        });
        y = bottom + 40;
        if (s.sub) {
            const opts = {size: 52, color: th.text, align: "center", maxLines: 2, maxWidth: r.width - 60};
            const h = r.text(ctx, s.sub, 0, 0, {...opts, dry: true});
            r.appear(ctx, lt, 0.7, () => {
                r.panel(ctx, r.pad, y, r.width, h + 60);
                r.text(ctx, s.sub, W / 2, y + 30, opts);
            });
        }
        if (s.items.length) {
            r.rows(ctx, s.items, y, lt, {thumb: "circle", delay: 0.8, maxHeight: 170});
        }
    },

    months(r, ctx, s, lt) {
        const th = r.theme;
        let y = r.title(ctx, s.title, lt);
        y = r.photo(ctx, s, lt, y + 40, 400) + 10;
        const inset = r.design.panel ? 40 : 0;
        r.appear(ctx, lt, 0.15, () => {
            r.panel(ctx, r.pad, y, r.width, r.bottom - y);
            const after = r.text(ctx, s.highlight, W / 2, y + inset, {size: 130, color: th.highlight, align: "center", maxWidth: r.width - 2 * inset});
            r.text(ctx, s.sub, W / 2, after + 16, {size: 40, color: th.muted, align: "center", maxLines: 2, minSize: 28, maxWidth: r.width - 2 * inset});
        });

        const top = y + inset + 260;
        const bottom = r.bottom - inset - 80;
        const max = Math.max(...s.months, 1);
        const gap = 16;
        const left = r.pad + inset;
        // Other things than months bring their own letters.
        const letters = s.letters || monthLetters();
        const w = (r.width - 2 * inset - gap * (s.months.length - 1)) / s.months.length;
        s.months.forEach((value, i) => {
            const grow = easeOut(clamp01((lt - 0.5 - i * 0.06) / 0.8));
            const h = Math.max((bottom - top) * (value / max) * grow, 6);
            const x = left + i * (w + gap);
            const best = [s.best].flat().includes(i);
            ctx.save();
            if (r.design.bar) {
                r.design.bar(r, ctx, {x, y: bottom - h, w, h, best, i});
            } else {
                ctx.fillStyle = best ? th.highlight : alpha(th.title, 0.7);
                roundRect(ctx, x, bottom - h, w, h, 14);
                ctx.fill();
            }
            ctx.restore();
            r.text(ctx, letters[i], x + w / 2, bottom + 24, {size: 40, minSize: 18, color: best ? th.highlight : th.muted, align: "center", maxWidth: w + gap});
        });
    },

    stats(r, ctx, s, lt) {
        const th = r.theme;
        if (r.design.tiles) {
            let y = r.title(ctx, s.title, lt);
            y = r.subtitle(ctx, s.clubName, lt, y) + 46;
            y = r.photo(ctx, s, lt, y, 340);
            r.tiles(ctx, s.rows.map(([label, value]) => ({label, value})), y, lt, {maxHeight: 330});
            return;
        }
        let y = r.title(ctx, s.title, lt, r.top, {size: 130, color: th.highlight});
        r.appear(ctx, lt, 0.1, () => r.text(ctx, s.clubName, W / 2, y + 10, {size: 38, color: th.muted, align: "center", maxLines: 2}));
        y = r.photo(ctx, s, lt, y + 130, 360);
        const h = Math.min(200, (r.bottom - y) / Math.max(s.rows.length, 1));
        s.rows.forEach(([label, value], i) => {
            r.appear(ctx, lt, 0.3 + i * 0.12, () => {
                const top = y + i * h;
                r.text(ctx, label, W / 2, top, {size: Math.min(46, h * 0.3), color: th.highlight, align: "center"});
                r.text(ctx, countUp(value, lt - 0.3 - i * 0.12), W / 2, top + Math.min(52, h * 0.34), {size: Math.min(84, h * 0.5), color: th.highlight, align: "center"});
            });
        });
    },

    // The whole year on one picture: numbers, two short lists and the member of the year.
    summary(r, ctx, s, lt) {
        const th = r.theme;
        const gap = r.design.tileGap ?? 24;
        let y = r.title(ctx, s.title, lt);
        y = r.subtitle(ctx, s.clubName, lt, y) + 34;
        y = r.photo(ctx, s, lt, y, 260);
        const room = r.bottom - y;
        const surface = plainSurface(r, ctx);

        const memberH = s.members.length ? Math.min(room * 0.16, 210) : 0;
        const tileH = Math.min(room * 0.15, 190);
        r.tiles(ctx, s.stats, y, lt, {delay: 0.2, maxHeight: tileH});
        y += Math.ceil(s.stats.length / 2) * (tileH + gap);

        const listH = Math.min(r.bottom - y - (memberH ? memberH + gap : 0), 620);
        const w = (r.width - gap * (s.lists.length - 1)) / Math.max(s.lists.length, 1);
        s.lists.forEach((list, k) => {
            r.appear(ctx, lt, 0.7 + k * 0.15, () => {
                const x = r.pad + k * (w + gap);
                const inset = 28;
                const head = Math.min(listH * 0.2, 86);
                const line = (listH - head - inset) / 5;
                surface(x, y, w, listH);
                const title = {size: Math.min(36, head * 0.5), color: th.highlight, maxWidth: w - 2 * inset, minSize: 18};
                if (r.isTooLong(ctx, list.title, 24, title.maxWidth)) {
                    r.text(ctx, list.title, x + inset, y + head * 0.2, {...title, size: head * 0.36, maxLines: 2, lineHeight: 1});
                } else {
                    r.text(ctx, list.title, x + inset, y + head * 0.62, {...title, baseline: "middle"});
                }
                list.items.forEach((name, i) => {
                    const cy = y + head + line * (i + 0.5);
                    // Long names use two lines, so all of them have about the same size.
                    const size = Math.min(line * 0.42, 42);
                    const opts = {size, color: th.text, maxWidth: w - 2 * inset - 46, maxLines: 2, minSize: size * 0.55, lineHeight: 1};
                    const h = r.text(ctx, name, 0, 0, {...opts, dry: true});
                    r.text(ctx, i + 1, x + inset, cy, {size, color: th.title, baseline: "middle", maxWidth: 40});
                    r.text(ctx, name, x + inset + 46, cy - h / 2, opts);
                });
            });
        });
        if (s.lists.length) {
            y += listH + gap;
        }

        if (s.members.length > 1) {
            r.appear(ctx, lt, 1.1, () => {
                surface(r.pad, y, r.width, memberH);
                r.text(ctx, s.memberTitle, W / 2, y + memberH * 0.2, {size: Math.min(34, memberH * 0.18), color: th.highlight, align: "center", baseline: "middle", maxWidth: r.width - 48});
                const each = (r.width - 40) / s.members.length;
                s.members.forEach((member, i) => {
                    const size = Math.min(memberH * 0.46, each * 0.32);
                    const x = r.pad + 20 + i * each;
                    const cy = y + memberH * 0.63;
                    r.drawImage(ctx, member.avatar, x + 8, cy - size / 2, size, size, {circle: true});
                    const opts = {size: Math.min(40, memberH * 0.2), color: th.title, maxWidth: each - size - 34, maxLines: 2, minSize: 18, lineHeight: 1};
                    const h = r.text(ctx, member.name, 0, 0, {...opts, dry: true});
                    r.text(ctx, member.name, x + size + 24, cy - h / 2, {...opts, within: h});
                });
            });
        } else if (s.members.length) {
            const [member] = s.members;
            r.appear(ctx, lt, 1.1, () => {
                surface(r.pad, y, r.width, memberH);
                const size = memberH * 0.72;
                const x = r.pad + (memberH - size) / 2 + 6;
                r.drawImage(ctx, member.avatar, x, y + (memberH - size) / 2, size, size, {circle: true});
                const left = x + size + 28;
                const maxWidth = r.pad + r.width - left - 24;
                r.text(ctx, s.memberTitle, left, y + memberH * 0.3, {size: Math.min(34, memberH * 0.19), color: th.highlight, baseline: "middle", maxWidth});
                r.text(ctx, member.name, left, y + memberH * 0.64, {size: Math.min(76, memberH * 0.4), color: th.title, baseline: "middle", maxWidth, minSize: 30});
            });
        }
    },

    // One of two or three members of the year: first the numbers, then who it is.
    place(r, ctx, s, lt) {
        const y = r.title(ctx, s.title, lt, r.top, {size: 72, maxLines: 2});
        place(r, ctx, s, lt, {top: y + 20, bottom: r.bottom, left: r.pad, width: r.width, surface: plainSurface(r, ctx)});
    },

    // All of them together.
    podium(r, ctx, s, lt) {
        const th = r.theme;
        confetti(ctx, [th.title, th.text, th.highlight, th.blobA, th.blobB], lt - podiumStart(0, s.members.length), r.design.radius === 0 ? 16 : 0);
        const y = r.title(ctx, s.title, lt, r.top, {size: 72, maxLines: 2});
        podium(r, ctx, s, lt, {top: y + 24, bottom: r.bottom, left: r.pad, width: r.width, surface: plainSurface(r, ctx)});
    },

    // A design can give the fireworks colors of its own.
    fireworks(r, ctx, s, lt, colors = [r.theme.highlight, r.theme.title, r.theme.blobA, r.theme.blobB]) {
        const th = r.theme;
        fireworks(ctx, {x: r.pad, y: r.top, w: r.width, h: r.bottom - r.top, time: lt, colors, seed: r.index});
        const y = r.photo(ctx, s, lt, r.top, 420);
        // On an own photo the colors of the design can't be read, white can.
        const own = !!r.image(s.background);
        const big = {size: 124, color: own ? "#ffffff" : th.title, align: "center", maxLines: 3};
        const small = {size: 64, color: own ? "#f2f2f2" : th.muted, align: "center", maxLines: 5, lineHeight: 1.18};
        const titleH = r.text(ctx, s.title, W / 2, 0, {...big, dry: true});
        const messageH = s.message ? r.text(ctx, s.message, W / 2, 0, {...small, dry: true}) + 50 : 0;
        // The fireworks go off above the text.
        const top = y + Math.max(0, (r.bottom - y - titleH - messageH) * (s.photo ? 0.4 : 0.66));
        const glow = () => {
            ctx.shadowColor = own ? "rgba(0, 0, 0, 0.85)" : alpha(th.background, 0.9);
            ctx.shadowBlur = 30;
        };
        r.appear(ctx, lt, 0.3, () => {
            glow();
            r.text(ctx, s.title, W / 2, top, big);
        });
        if (s.message) {
            r.appear(ctx, lt, 0.8, () => {
                glow();
                r.text(ctx, s.message, W / 2, top + titleH + 50, small);
            });
        }
    },

    text(r, ctx, s, lt) {
        const th = r.theme;
        let y = r.title(ctx, s.title, lt);
        y = r.photo(ctx, s, lt, y + 40, 460) + 10;
        const paragraphs = s.paragraphs.length ? s.paragraphs : ["…"];
        const inset = r.design.panel ? 48 : 0;
        const opts = {color: th.muted, maxLines: 40, lineHeight: 1.18, maxWidth: r.width - 2 * inset};
        // Shrink the text until every paragraph fits on the slide.
        let size = 62;
        let height = 0;
        for (; size > 20; size -= 2) {
            height = paragraphs.reduce((sum, p) => sum + r.text(ctx, p, 0, 0, {...opts, size, minSize: size, dry: true}) + size, -size);
            if (y + height + 2 * inset <= r.bottom) {
                break;
            }
        }
        if (r.design.panel) {
            y += Math.max(0, r.bottom - y - height - 2 * inset) * 0.3;
            const top = y;
            r.appear(ctx, lt, 0.1, () => r.panel(ctx, r.pad, top, r.width, height + 2 * inset));
        }
        y += inset;
        paragraphs.forEach((p, i) => {
            r.appear(ctx, lt, 0.3 + i * 0.35, () => {
                y = r.text(ctx, p, r.pad + inset, y, {...opts, size, minSize: size}) + size;
            });
        });
    },

    photo(r, ctx, s, lt) {
        const th = r.theme;
        const photos = [s.photo, ...s.photos].filter(Boolean).slice(0, 4);
        const L = Math.max(r.pad, 70);
        const layouts = {
            0: [],
            1: [[L, 220, W - 2 * L, 1080, 0]],
            2: [[L, 190, 620, 620, -0.05], [W - L - 620, 720, 620, 620, 0.05]],
            3: [[L, 180, 540, 540, -0.06], [W - L - 500, 340, 500, 500, 0.05], [220, 770, 540, 540, 0.03]],
            4: [[L, 180, 450, 450, -0.05], [W - L - 450, 240, 450, 450, 0.06], [L + 20, 710, 450, 450, 0.04], [W - L - 470, 770, 450, 450, -0.04]],
        };
        layouts[photos.length].forEach(([x, y, w, h, rot], i) => {
            const p = easeOutBack(clamp01((lt - 0.1 - i * 0.15) / 0.7));
            if (p <= 0) {
                return;
            }
            ctx.save();
            ctx.translate(x + w / 2, y + h / 2);
            ctx.rotate(r.design.straight ? 0 : rot);
            ctx.scale(p, p);
            if (!r.design.frame) {
                ctx.fillStyle = th.muted;
                roundRect(ctx, -w / 2 - 12, -h / 2 - 12, w + 24, h + 24, 22);
                ctx.fill();
            }
            r.drawImage(ctx, photos[i], -w / 2, -h / 2, w, h, {radius: 14});
            ctx.restore();
        });
        const after = r.title(ctx, s.title, lt - 0.4, photos.length ? 1380 : 300);
        if (s.caption) {
            const opts = {size: 44, color: th.muted, align: "center", maxLines: 4, maxWidth: r.width - 80};
            const h = r.text(ctx, s.caption, 0, 0, {...opts, dry: true});
            r.appear(ctx, lt, 0.7, () => {
                r.panel(ctx, r.pad, after + 24, r.width, h + 56);
                r.text(ctx, s.caption, W / 2, after + 52, opts);
            });
        }
    },
};

function circles(r, ctx, images, y, lt) {
    const spots = [[300, 220, 210], [690, 270, 155], [190, 520, 125], [460, 520, 112], [730, 560, 88]];
    images.slice(0, spots.length).forEach((image, i) => {
        const [cx, cy, radius] = spots[i];
        const p = easeOutBack(clamp01((lt - 0.15 - i * 0.1) / 0.7));
        if (p <= 0) {
            return;
        }
        ctx.save();
        ctx.translate(cx, y + cy - 10);
        ctx.scale(p, p);
        r.drawImage(ctx, image, -radius, -radius, radius * 2, radius * 2, {circle: true});
        ctx.restore();
    });
    return y + (images.length > 2 ? 670 : 480);
}

function badge(r, ctx, label, x, y) {
    const w = r.textWidth(ctx, label, 32) + 48;
    ctx.fillStyle = r.theme.highlight;
    roundRect(ctx, x, y, w, 66, r.design.radius ?? 33);
    ctx.fill();
    const color = luminance(r.theme.highlight) > 0.45 ? "#1c1c1c" : "#ffffff";
    r.text(ctx, label, x + 24, y + 34, {size: 32, color, baseline: "middle", maxWidth: w});
}
