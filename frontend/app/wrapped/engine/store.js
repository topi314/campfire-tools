// Browser-side storage for Wrapped projects: settings, custom slides, photos and the custom music file.
// Only exportProject leaves the browser, when the user saves the project for the club.

import {clubWrappedURL, staticURL, trackID} from "./config.js";
import {browserLanguage, LANGUAGES} from "./i18n.js";
import {normalizeTheme, presetTheme} from "./themes.js";
import {newSeed} from "./transitions.js";

const DB_NAME = "campfire-wrapped";
const DB_VERSION = 1;
const MAX_PHOTO_SIZE = 1080;

// TOP_COUNTS are the lengths the check-in ranking can have.
export const TOP_COUNTS = [3, 5, 10, 20, 30, 50];

// MAX_EXCLUDED is how many trainers the server leaves out at most.
export const MAX_EXCLUDED = 100;

// MAX_TITLE is how long an own title can be.
export const MAX_TITLE = 80;

// MAX_FAREWELL is how long the line under the goodbye can be.
export const MAX_FAREWELL = 160;

// MAX_MEMBERS is how many members of the year fit on the podium.
export const MAX_MEMBERS = 3;

// STANDARD_TRACK is the music a new project starts with.
export const STANDARD_TRACK = staticURL("music/morning-walk.mp3");

const localTimeZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";

function isTimeZone(name) {
    try {
        return !!name && !!Intl.DateTimeFormat("en-US", {timeZone: name});
    } catch {
        return false;
    }
}

// These were on by default in version 1, hours and dreamTeams weren't.
const DEFAULT_ON_V1 = [
    "intro", "growth", "bigEvents", "bigMeets", "topEvents", "cat:Community Day", "cat:Max Battle", "cat:Raid Day", "bestMeets", "months",
    "newbies", "loyalty", "topTrainers", "streaks", "stats", "member", "summary",
];

export function defaultProject() {
    return {
        version: 2,
        clubName: "",
        // The language of the slides.
        language: browserLanguage(),
        seconds: 5,
        // How fast one slide changes to the next, 1 is normal.
        transitionSpeed: 1,
        // seed shuffles the order of the transition mixes, every project has its own.
        seed: newSeed(),
        order: [],
        enabled: {},
        anonymous: {flaky: false, noShows: false},
        custom: {},
        headerPhotos: {},
        // Photos that replace the background of a slide.
        backgrounds: {},
        // Own titles and the stats to leave out, by slide id.
        titles: {},
        hidden: {},
        // The line under the goodbye with fireworks.
        farewell: "",
        // Transitions into single slides, by slide id. Without one the slide uses the video's transition.
        transitions: {},
        // Elements of single slides in the evolutions designs, by slide id. Without one the slide takes its turn.
        elements: {},
        // Members of the year: the picked trainers with the winner first, a personal message and the stats to leave out.
        // reveal is "spotlight" for the show with the lights, or "design" for the way of each design.
        member: {ids: [], places: {}, message: "", hidden: {}, reveal: "spotlight"},
        // For weekdays and hours, so they are the same wherever somebody watches.
        timeZone: localTimeZone(),
        // Only events by Community Ambassadors count.
        onlyCA: true,
        // How many trainers the check-in ranking shows.
        topCount: 10,
        // Trainers who count nowhere, like second accounts: their ids and names.
        excluded: [],
        theme: presetTheme(),
        music: {source: "track", track: STANDARD_TRACK},
    };
}

export function normalizeProject(project) {
    const base = defaultProject();
    const p = {...base, ...(project ? {version: 1, ...project} : {})};
    // Projects from before there were languages are in English.
    p.language = project && !LANGUAGES[project.language] ? "en" : p.language;
    if (p.version < 2) {
        // The default slides changed, older projects keep the ones they had.
        p.enabled = {hours: false, dreamTeams: false, ...Object.fromEntries(DEFAULT_ON_V1.map((id) => [id, true])), ...p.enabled};
        p.version = 2;
    }
    p.anonymous = {...base.anonymous, ...(p.anonymous || {})};
    p.titles = Object.fromEntries(Object.entries(p.titles || {}).filter(([, title]) => typeof title === "string" && title.trim())
        .map(([id, title]) => [id, title.slice(0, MAX_TITLE)]));
    p.hidden = {...(p.hidden || {})};
    p.elements = Object.fromEntries(Object.entries(p.elements || {}).filter(([, element]) => element && typeof element === "string"));
    p.backgrounds = Object.fromEntries(Object.entries(p.backgrounds || {}).filter(([, id]) => id && typeof id === "string"));
    p.farewell = typeof p.farewell === "string" ? p.farewell.slice(0, MAX_FAREWELL) : "";
    // Members picked before there was the show keep the way of the design.
    // There was only one of them at first.
    const {id: only, ...member} = p.member || {};
    p.member = {...base.member, ...(only ? {ids: [only], reveal: "design"} : {}), ...member};
    p.member.ids = [...new Set(Array.isArray(p.member.ids) ? p.member.ids : [])].filter((id) => id && typeof id === "string").slice(0, MAX_MEMBERS);
    p.member.reveal = p.member.reveal === "design" ? "design" : "spotlight";
    // Before there were places, the ones marked as tied shared the place of the one above them.
    const {tied = [], ...rest} = p.member;
    const ranks = [];
    rest.ids.forEach((id, i) => ranks.push(i && Array.isArray(tied) && tied.includes(id) ? ranks[i - 1] : i));
    p.member = rest;
    [p.member.ids, p.member.places] = withPlaces(p.member.ids, {...Object.fromEntries(rest.ids.map((id, i) => [id, ranks[i]])), ...p.member.places});
    p.excluded = (Array.isArray(p.excluded) ? p.excluded : []).filter((m) => typeof m?.id === "string")
        .slice(0, MAX_EXCLUDED).map((m) => ({id: m.id, name: String(m.name || "Unknown")}));
    p.timeZone = isTimeZone(p.timeZone) ? p.timeZone : base.timeZone;
    p.onlyCA = p.onlyCA !== false;
    p.topCount = TOP_COUNTS.includes(p.topCount) ? p.topCount : base.topCount;
    p.theme = normalizeTheme(p.theme);
    p.music = {...base.music, ...(p.music || {})};
    p.music.track = trackID(p.music.track);
    p.seconds = Math.min(Math.max(Number(p.seconds) || 5, 3), 10);
    p.transitionSpeed = Math.min(Math.max(Number(p.transitionSpeed) || 1, 0.5), 2);
    // Older projects have none, and keep the order they had.
    p.seed = Number.isInteger(p.seed) && p.seed > 0 ? p.seed : 0;
    return p;
}

// dataURL returns where the numbers for a project are, with its events and without the trainers it leaves out.
export function dataURL(clubID, year, project) {
    const query = new URLSearchParams({year, only_ca: project.onlyCA});
    project.excluded.forEach((m) => query.append("exclude", m.id));
    return `${clubWrappedURL(clubID)}/data?${query}`;
}

// withPlaces returns the members of the year sorted by their place, and the place of each one: first, second or third
// place is 0, 1 or 2. Who has none yet gets the place of their position, several can share one.
export function withPlaces(ids, places = {}) {
    const all = Object.fromEntries(ids.map((id, i) => [id, [0, 1, 2].includes(places[id]) ? places[id] : Math.min(i, 2)]));
    return [[...ids].sort((a, b) => all[a] - all[b]), all];
}

// memberURL returns where the numbers of a member of the year are. data are the numbers of the club.
export function memberURL(clubID, data, id) {
    return `${clubWrappedURL(clubID)}/member/${encodeURIComponent(id)}?year=${data.year}&only_ca=${data.onlyCA}`;
}

let dbPromise;

function db() {
    if (!dbPromise) {
        dbPromise = new Promise((resolve, reject) => {
            const req = indexedDB.open(DB_NAME, DB_VERSION);
            req.onupgradeneeded = () => {
                const d = req.result;
                d.createObjectStore("projects");
                d.createObjectStore("photos");
                d.createObjectStore("music");
            };
            req.onsuccess = () => resolve(req.result);
            req.onerror = () => reject(req.error);
        });
    }
    return dbPromise;
}

async function tx(store, mode, fn) {
    const d = await db();
    return new Promise((resolve, reject) => {
        const t = d.transaction(store, mode);
        const req = fn(t.objectStore(store));
        t.oncomplete = () => resolve(req ? req.result : undefined);
        t.onerror = () => reject(t.error);
        t.onabort = () => reject(t.error);
    });
}

export const projectKey = (clubID, year) => `${clubID}:${year}`;

export async function loadProject(key) {
    try {
        return normalizeProject(await tx("projects", "readonly", (s) => s.get(key)));
    } catch (e) {
        console.error("Failed to load Wrapped project", e);
        return defaultProject();
    }
}

// hasProject reports whether something was saved for this club and year before.
export async function hasProject(key) {
    try {
        return !!(await tx("projects", "readonly", (s) => s.getKey(key)));
    } catch (e) {
        return true;
    }
}

export async function saveProject(key, project) {
    await tx("projects", "readwrite", (s) => s.put(project, key));
}

export async function getPhoto(id) {
    return tx("photos", "readonly", (s) => s.get(id));
}

export async function deletePhoto(id) {
    await tx("photos", "readwrite", (s) => s.delete(id));
}

// cleanPhotos deletes photos that no project uses anymore.
export async function cleanPhotos() {
    const projects = await tx("projects", "readonly", (s) => s.getAll());
    const used = new Set(projects.filter(Boolean).flatMap((p) => photoIds(normalizeProject(p))));
    for (const id of await tx("photos", "readonly", (s) => s.getAllKeys())) {
        if (!used.has(id)) {
            await deletePhoto(id);
        }
    }
}

// addPhoto resizes an image file to at most 1080px and stores it, returning its id.
export async function addPhoto(file) {
    const blob = await resizeImage(file);
    const id = "photo-" + crypto.randomUUID();
    await tx("photos", "readwrite", (s) => s.put(blob, id));
    return id;
}

export async function getMusic(key) {
    return tx("music", "readonly", (s) => s.get(key));
}

export async function setMusic(key, file) {
    await tx("music", "readwrite", (s) => (file ? s.put(file, key) : s.delete(key)));
}

async function resizeImage(file) {
    const bitmap = await createImageBitmap(file);
    const scale = Math.min(1, MAX_PHOTO_SIZE / Math.max(bitmap.width, bitmap.height));
    const canvas = document.createElement("canvas");
    canvas.width = Math.round(bitmap.width * scale);
    canvas.height = Math.round(bitmap.height * scale);
    canvas.getContext("2d").drawImage(bitmap, 0, 0, canvas.width, canvas.height);
    bitmap.close();
    return new Promise((resolve) => canvas.toBlob(resolve, "image/jpeg", 0.88));
}

// photoIds returns every photo a project uses.
export function photoIds(project) {
    const ids = new Set([...Object.values(project.headerPhotos), ...Object.values(project.backgrounds)].filter(Boolean));
    for (const custom of Object.values(project.custom)) {
        (custom.photos || []).forEach((id) => ids.add(id));
    }
    return [...ids];
}

// exportProject returns the project with its photos embedded, as a JSON string. extra is added to it.
export async function exportProject(project, extra = {}) {
    const photos = {};
    for (const id of photoIds(project)) {
        const blob = await getPhoto(id);
        if (blob) {
            photos[id] = await blobToDataURL(blob);
        }
    }
    return JSON.stringify({type: "campfire-wrapped", version: 1, project, photos, ...extra});
}

// importProject stores the photos of an exported project and returns the project.
export async function importProject(json) {
    const {project, photos} = await unpackProject(JSON.parse(json));
    for (const [id, blob] of photos) {
        await tx("photos", "readwrite", (s) => s.put(blob, id));
    }
    return project;
}

// unpackProject returns an exported project and its photos by id, without storing anything.
export async function unpackProject(parsed) {
    if (!parsed || parsed.type !== "campfire-wrapped" || !parsed.project) {
        throw new Error("This is not a Wrapped project");
    }
    const photos = new Map();
    for (const [id, dataURL] of Object.entries(parsed.photos || {})) {
        if (!/^photo-[\w-]+$/.test(id) || !/^data:image\//.test(dataURL)) {
            continue;
        }
        photos.set(id, await (await fetch(dataURL)).blob());
    }
    return {project: normalizeProject(parsed.project), photos};
}

function blobToDataURL(blob) {
    return new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(reader.result);
        reader.onerror = () => reject(reader.error);
        reader.readAsDataURL(blob);
    });
}
