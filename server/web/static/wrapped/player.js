// Plays a saved Wrapped, in the gallery and on the page of a club. Nothing is stored, so the viewer's own drafts stay
// as they are. The elements are in the template wrapped_player.

import {bindFormat, bindVolume, download, exportStatus, exportVideo, Music, videoName} from "./export.js";
import {LANGUAGES, languageOptions, loadLanguage} from "./i18n.js";
import {Renderer} from "./render.js";
import {buildSlides} from "./slides.js";
import {dataURL, memberURL, unpackProject} from "./store.js";
import {loadFont} from "./themes.js";

const $ = (id) => document.getElementById(id);
const canvas = $("wv-canvas");
const music = new Music();

let photos = new Map();
let renderer = null;
let time = 0;
let playing = false;
let startedAt = 0;
let drawQueued = false;
let fileName = "";
// exporting cancels the running export, exportDone resolves once it has let go of the canvas and the music.
let exporting = null;
let exportDone = Promise.resolve();
// opened counts the opened Wrappeds, so a slow one that was closed in the meantime doesn't start.
let opened = 0;
// shown has the numbers and the project of the open Wrapped, languageChanged is called when its language was changed.
let shown = null;
let languageChanged = () => {};

const LANGUAGE = "campfire-wrapped-language";

// chosenLanguage returns the language the viewer picked. It stays for other Wrappeds until the tab is closed.
function chosenLanguage() {
    try {
        const code = sessionStorage.getItem(LANGUAGE);
        return LANGUAGES[code] ? code : "";
    } catch {
        return "";
    }
}

// onLanguage sets what is called with the new slides after the viewer changed the language.
export function onLanguage(callback) {
    languageChanged = callback;
}

// changeLanguage shows the open Wrapped in another language. Nothing is saved for the club and it keeps playing.
async function changeLanguage(code) {
    try {
        sessionStorage.setItem(LANGUAGE, code);
    } catch {
        // Then it only counts for this Wrapped.
    }
    const current = opened;
    await loadLanguage(code);
    if (current !== opened || !shown || exporting || $("wv-language").value !== code) {
        return;
    }
    shown.project.language = code;
    renderer.setSlides(buildSlides(shown.data, shown.project), shown.project.theme, shown.project.seconds, shown.project.transitionSpeed, shown.project.seed);
    languageChanged({...shown, slides: renderer.slides});
    requestDraw();
    if (await loadFont(shown.project.theme.font) && current === opened) {
        renderer.refresh();
        requestDraw();
    }
}

async function fetchJSON(url) {
    const response = await fetch(url);
    // An expired login answers with the login page.
    if (response.redirected) {
        throw new Error("you were logged out, reload the page to log in again");
    }
    if (!response.ok) {
        throw new Error((await response.text()).trim());
    }
    return response.json();
}

// load shows a saved Wrapped and returns its numbers and slides, or null when it was closed in the meantime. Without
// autoplay it waits at the finished first slide.
export async function load({club, year, name}, {autoplay = true} = {}) {
    reset();
    const current = ++opened;
    const base = `/tracker/club/${encodeURIComponent(club)}/wrapped`;
    $("wv-status").textContent = "Loading…";
    $("wv-player").hidden = true;
    $("wv-loading").hidden = false;
    try {
        await exportDone;
        const unpacked = await unpackProject(await fetchJSON(`${base}/saved?year=${year}`));
        const {project} = unpacked;
        const data = await fetchJSON(dataURL(club, year, project));
        // Without their stats members are left out of the announcement, like in the editor.
        data.members = (await Promise.all(project.member.ids.map((id) => fetchJSON(memberURL(club, data, id)).catch(() => null)))).filter(Boolean);
        project.language = chosenLanguage() || project.language;
        await loadLanguage(project.language);
        const next = new Renderer(canvas, {resolveImage: (ref) => (ref.startsWith("photo-") ? photos.get(ref) || null : ref), onImageLoad: requestDraw});
        const urls = new Map([...unpacked.photos].map(([id, blob]) => [id, URL.createObjectURL(blob)]));
        if (current !== opened) {
            urls.forEach((url) => URL.revokeObjectURL(url));
            return null;
        }
        photos = urls;
        next.setSlides(buildSlides(data, project), project.theme, project.seconds, project.transitionSpeed, project.seed);
        const track = project.music.source === "track" && data.music.some((t) => t.url === project.music.track) ? project.music.track : null;
        await Promise.all([
            loadFont(project.theme.font),
            next.preload(),
            music.load(track, track).catch((e) => {
                console.info("Couldn't load the music", e);
                return music.load(null, null);
            }),
        ]);
        if (current !== opened) {
            return null;
        }
        next.refresh();
        renderer = next;
        shown = {data, project};
        $("wv-language").value = project.language;
        fileName = videoName(project.clubName || name, year);
        $("wv-status").textContent = project.music.source === "custom" ? "This one uses an own music file, which isn't saved. It plays without sound." : "";
        $("wv-loading").hidden = true;
        $("wv-player").hidden = false;
        time = 0;
        if (autoplay) {
            play();
        } else {
            requestDraw();
        }
        return {...shown, slides: next.slides};
    } catch (e) {
        if (current === opened) {
            $("wv-loading").hidden = true;
            $("wv-status").textContent = "Couldn't load this Wrapped: " + e.message;
        }
        return null;
    }
}

// reset stops and forgets the Wrapped that was open.
export function reset() {
    opened++;
    exporting?.abort();
    pause();
    renderer = null;
    shown = null;
    photos.forEach((url) => URL.revokeObjectURL(url));
    photos = new Map();
}

// startExport records the video like the editor does.
async function startExport() {
    if (!renderer?.slides.length) {
        return;
    }
    pause();
    const current = opened;
    const button = $("wv-export");
    const progress = $("wv-progress");
    // It may already show another Wrapped when a canceled export ends.
    const status = (text) => {
        if (current === opened) {
            $("wv-status").textContent = text;
        }
    };
    exporting = new AbortController();
    button.textContent = "Cancel";
    $("wv-player").classList.add("exporting");
    $("wv-language").disabled = true;
    progress.hidden = false;
    progress.value = 0;
    status("Getting ready…");
    try {
        const result = await exportVideo(renderer, music, {
            signal: exporting.signal,
            format: $("wv-format").value,
            onStart: (realTime) => status(exportStatus(realTime)),
            onProgress: (p) => {
                progress.value = p;
            },
            onFinishing: () => status("Finishing the file…"),
        });
        if (result) {
            download(result.blob, `${fileName}.${result.ext}`);
            status(`Done! It was downloaded as ${fileName}.${result.ext} (${(result.blob.size / 1024 / 1024).toFixed(1)} MB).`);
        } else {
            status("Export canceled.");
        }
    } catch (e) {
        console.error(e);
        status("Export failed: " + e.message);
    } finally {
        exporting = null;
        button.textContent = "Export";
        $("wv-player").classList.remove("exporting");
        $("wv-language").disabled = false;
        progress.hidden = true;
        requestDraw();
    }
}

function requestDraw() {
    if (drawQueued || exporting) {
        return;
    }
    drawQueued = true;
    requestAnimationFrame(() => {
        drawQueued = false;
        if (renderer && !exporting) {
            paint();
        }
    });
}

function paint() {
    renderer.drawFrame(time);
    const count = renderer.slides.length;
    $("wv-position").textContent = count ? `${renderer.slideAt(time).index + 1} / ${count}` : "";
}

function tick() {
    if (!playing || !renderer) {
        return;
    }
    time = (performance.now() - startedAt) / 1000;
    if (time >= renderer.duration) {
        time = renderer.duration - 0.001;
        pause();
    }
    paint();
    if (playing) {
        requestAnimationFrame(tick);
    }
}

function play() {
    if (!renderer || playing || exporting || !renderer.slides.length) {
        requestDraw();
        return;
    }
    if (time >= renderer.duration - 0.05) {
        time = 0;
    }
    playing = true;
    startedAt = performance.now() - time * 1000;
    music.play(time, renderer.duration);
    showPlaying();
    requestAnimationFrame(tick);
}

function pause() {
    playing = false;
    music.stop();
    showPlaying();
}

function showPlaying() {
    $("wv-play").textContent = playing ? "❚❚" : "▶";
    $("wv-play").setAttribute("aria-label", playing ? "Pause" : "Play");
}

// playFrom plays from the start of a slide.
export function playFrom(index) {
    if (!renderer?.slides.length || exporting) {
        return;
    }
    index = Math.max(0, Math.min(index, renderer.slides.length - 1));
    pause();
    time = index * renderer.seconds;
    play();
}

export const isExporting = () => !!exporting;

const toggle = () => (playing ? pause() : play());
const step = (by) => renderer && playFrom(renderer.slideAt(time).index + by);

$("wv-play").addEventListener("click", toggle);
canvas.addEventListener("click", toggle);
$("wv-first").addEventListener("click", () => playFrom(0));
$("wv-last").addEventListener("click", () => playFrom(Infinity));
$("wv-prev").addEventListener("click", () => step(-1));
$("wv-next").addEventListener("click", () => step(1));
$("wv-export").addEventListener("click", () => {
    if (exporting) {
        exporting.abort();
    } else {
        exportDone = startExport();
    }
});
$("wv-language").append(...languageOptions());
$("wv-language").addEventListener("change", (e) => changeLanguage(e.target.value));
bindVolume(music, $("wv-volume"));
bindFormat($("wv-format"), canvas);
