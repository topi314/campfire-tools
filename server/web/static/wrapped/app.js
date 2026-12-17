// Wrapped page: settings editor, live preview, music and video export.

import {bindHelp} from "./help.js";
import {languageOptions, loadLanguage} from "./i18n.js";
import {chosenLook, COLOR_KEYS, FONTS, loadFont, lookFor, presetTheme, TOGGLE_KEYS} from "./themes.js";
import {DESIGN_INFO, swatchColors} from "./designs/palettes.js";
import {buildSlides, catalog, CUSTOM_KINDS, listLine, MAX_LINES, MEMBER_STATS, statChoices} from "./slides.js";
import {Renderer} from "./render.js";
import {
    addPhoto, cleanPhotos, dataURL, defaultProject, deletePhoto, exportProject, getMusic, getPhoto, hasProject, importProject,
    loadProject, MAX_EXCLUDED, MAX_FAREWELL, MAX_MEMBERS, MAX_TITLE, memberURL, photoIds, projectKey, saveProject, setMusic, TOP_COUNTS, withPlaces,
} from "./store.js";
import {closeColorPicker, openColorPicker} from "./colorpicker.js";
import {iconColors, iconTheme} from "./icon.js";
import {contrast, randomColors, randomTheme, trackFor} from "./randomize.js";
import {bindFormat, bindVolume, download, exportStatus, exportVideo, Music, videoName} from "./export.js";
import {isMix, newSeed, TRANSITION_CHOICES} from "./transitions.js";
import {bindTour} from "./tour.js";

const $ = (id) => document.getElementById(id);

const data = JSON.parse($("wrapped-data").textContent);
const key = projectKey(data.club.id, data.year);
const music = new Music();
const photoURLs = new Map();
const photoLoading = new Set();

let project = defaultProject();
let renderer;
let time = 0;
let playing = false;
let playStart = 0;
let playOffset = 0;
// jumpedTo is the slide shown by the last jump, so playing starts at its beginning. -1 after playing.
let jumpedTo = -1;
// stopAt pauses the preview at this time, used to show a single transition.
let stopAt = Infinity;
let exporting = null;
let drawQueued = false;
let saveTimer = 0;

// Images and photos

function resolveImage(ref) {
    if (!ref.startsWith("photo-")) {
        return ref;
    }
    if (photoURLs.has(ref)) {
        return photoURLs.get(ref);
    }
    if (!photoLoading.has(ref)) {
        photoLoading.add(ref);
        getPhoto(ref).then((blob) => {
            if (blob) {
                photoURLs.set(ref, URL.createObjectURL(blob));
                requestDraw();
                renderSlideList();
            }
        });
    }
    return null;
}

async function removePhotos(ids) {
    const used = new Set(photoIds(project));
    for (const id of ids) {
        if (id && !used.has(id)) {
            await deletePhoto(id);
            if (photoURLs.has(id)) {
                URL.revokeObjectURL(photoURLs.get(id));
                photoURLs.delete(id);
            }
        }
    }
}

// Project state

function save() {
    clearTimeout(saveTimer);
    saveTimer = setTimeout(() => saveProject(key, project).catch((e) => status("Couldn't save your changes: " + e.message)), 300);
}

// update applies a change to the project, saves it and redraws everything that depends on it.
function update(change, {list = true} = {}) {
    if (change) {
        change(project);
    }
    const place = currentPlace();
    project.order = catalog(data, project).map((s) => s.id);
    renderer.setSlides(buildSlides(data, project), project.theme, project.seconds, project.transitionSpeed, project.seed);
    returnTo(place);
    loadLanguage(project.language).then((isNew) => {
        if (isNew) {
            update(null, {list: false});
        }
    });
    loadFont(project.theme.font).then((isNew) => {
        if (isNew) {
            renderer.refresh();
            requestDraw();
        }
    });
    if (list) {
        renderSlideList();
    }
    renderPosition();
    requestDraw();
    save();
}

// Preview

// currentPlace remembers which slide is showing. Two slides can share an id, so it also counts which one it is.
function currentPlace() {
    const {index, local} = renderer.slideAt(time);
    const id = renderer.slides[index]?.id;
    const nth = renderer.slides.slice(0, index).filter((s) => s.id === id).length;
    return {id, nth, index, local, duration: renderer.duration};
}

// returnTo goes back to that slide after the slides changed, and keeps a running preview going.
function returnTo({id, nth, index, local, duration}) {
    const count = renderer.slides.length;
    const same = renderer.slides.flatMap((s, i) => (s.id === id ? [i] : []));
    const next = same.length ? same[Math.min(nth, same.length - 1)] : Math.min(index, Math.max(count - 1, 0));
    time = next * project.seconds + Math.min(local, project.seconds - 0.01);
    if (jumpedTo >= 0) {
        jumpedTo = next;
    }
    if (!playing) {
        return;
    }
    if (count === 0) {
        pause();
        return;
    }
    playOffset = time;
    playStart = performance.now();
    stopAt = Infinity;
    // The music has to fade out at the new end.
    if (duration !== renderer.duration) {
        music.play(time, renderer.duration);
    }
}

// paint draws the current moment, also into the small preview when that is showing.
function paint() {
    renderer.drawFrame(time);
    if (!$("w-mini").hidden) {
        const mini = $("w-mini-canvas");
        mini.getContext("2d").drawImage(renderer.canvas, 0, 0, mini.width, mini.height);
    }
}

// bindMini shows a small preview on phones while the big one is scrolled out of view.
function bindMini() {
    let away = false;
    let closed = false;
    const narrow = window.matchMedia("(max-width: 860px)");
    const toggle = () => {
        $("w-mini").hidden = !(away && narrow.matches && !closed);
        requestDraw();
    };
    new IntersectionObserver(([entry]) => {
        away = entry.intersectionRatio < 0.35;
        if (!away) {
            closed = false;
        }
        toggle();
    }, {threshold: [0, 0.35, 0.7]}).observe($("w-canvas"));
    narrow.addEventListener("change", toggle);
    const switchPlay = () => (playing ? pause() : play());
    $("w-mini-play").addEventListener("click", switchPlay);
    dragMini(switchPlay);
    $("w-mini-top").addEventListener("click", () => $("w-canvas").scrollIntoView({behavior: "smooth", block: "center"}));
    $("w-mini-close").addEventListener("click", () => {
        closed = true;
        toggle();
    });
}

// dragMini lets the small preview be dragged around. It snaps to the nearest corner and stays there next time.
function dragMini(onTap) {
    const CORNER = "campfire-wrapped-mini-corner";
    const mini = $("w-mini");
    const canvas = $("w-mini-canvas");
    const snap = (corner) => {
        mini.dataset.corner = corner;
        try {
            localStorage.setItem(CORNER, corner);
        } catch {
            // Without storage it starts in the default corner next time.
        }
    };
    try {
        mini.dataset.corner = localStorage.getItem(CORNER) || "bottom-right";
    } catch {
        mini.dataset.corner = "bottom-right";
    }

    let drag = null;
    canvas.addEventListener("pointerdown", (e) => {
        if (drag || e.button !== 0) {
            return;
        }
        // Grabbing it while it glides stops it.
        mini.getAnimations().forEach((a) => a.cancel());
        drag = {id: e.pointerId, x: e.clientX, y: e.clientY, moved: false};
        canvas.setPointerCapture(e.pointerId);
    });
    canvas.addEventListener("pointermove", (e) => {
        if (!drag || e.pointerId !== drag.id) {
            return;
        }
        const dx = e.clientX - drag.x;
        const dy = e.clientY - drag.y;
        if (!drag.moved && Math.hypot(dx, dy) < 8) {
            return;
        }
        drag.moved = true;
        mini.classList.add("dragging");
        mini.style.transform = `translate(${dx}px, ${dy}px)`;
    });
    const drop = (e) => {
        if (!drag || e.pointerId !== drag.id) {
            return;
        }
        const {moved} = drag;
        drag = null;
        if (!moved) {
            if (e.type === "pointerup") {
                onTap();
            }
            return;
        }
        const from = mini.getBoundingClientRect();
        const bottom = from.top + from.height / 2 > window.innerHeight / 2;
        const right = from.left + from.width / 2 > document.documentElement.clientWidth / 2;
        mini.classList.remove("dragging");
        mini.style.transform = "";
        snap(`${bottom ? "bottom" : "top"}-${right ? "right" : "left"}`);
        // Glide from where it was dropped into the corner.
        const to = mini.getBoundingClientRect();
        if (!window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
            mini.animate([
                {transform: `translate(${from.left - to.left}px, ${from.top - to.top}px)`},
                {transform: "none"},
            ], {duration: 220, easing: "cubic-bezier(0.2, 0.9, 0.3, 1)"});
        }
    };
    canvas.addEventListener("pointerup", drop);
    canvas.addEventListener("pointercancel", drop);
}

// showPlaying switches the play buttons between play and pause.
function showPlaying() {
    for (const id of ["w-play", "w-mini-play"]) {
        $(id).textContent = playing ? "❚❚" : "▶";
        $(id).setAttribute("aria-label", playing ? "Pause" : "Play");
    }
}

function requestDraw() {
    if (drawQueued || exporting) {
        return;
    }
    drawQueued = true;
    requestAnimationFrame(() => {
        drawQueued = false;
        if (!exporting) {
            paint();
        }
    });
}

function tick() {
    if (!playing) {
        return;
    }
    time = playOffset + (performance.now() - playStart) / 1000;
    if (time >= renderer.duration) {
        time = renderer.duration - 0.001;
        pause();
    } else if (time >= stopAt) {
        pause();
    }
    paint();
    renderPosition();
    if (playing) {
        requestAnimationFrame(tick);
    }
}

function play() {
    if (exporting || renderer.slides.length === 0) {
        return;
    }
    if (jumpedTo >= 0) {
        time = Math.min(jumpedTo, renderer.slides.length - 1) * project.seconds;
    } else if (time >= renderer.duration - 0.05) {
        time = 0;
    }
    jumpedTo = -1;
    playing = true;
    playOffset = time;
    playStart = performance.now();
    showPlaying();
    music.play(time, renderer.duration);
    requestAnimationFrame(tick);
}

function pause() {
    playing = false;
    stopAt = Infinity;
    music.stop();
    showPlaying();
}

// showTransition plays the change into a slide and stops once its content is in. A running preview goes on.
function showTransition(index) {
    if (index < 1 || index >= renderer.slides.length) {
        return;
    }
    const wasPlaying = playing;
    pause();
    jumpedTo = -1;
    time = index * project.seconds - 0.6;
    play();
    stopAt = wasPlaying ? Infinity : index * project.seconds + Math.min(2.8, project.seconds * 0.8);
}

// playReveal plays all slides of the members of the year.
function playReveal() {
    const index = renderer.slides.findIndex((s) => s.id === "member");
    if (index < 0) {
        return;
    }
    const wasPlaying = playing;
    pause();
    jumpedTo = -1;
    time = index * project.seconds;
    play();
    stopAt = wasPlaying ? Infinity : (renderer.slides.findLastIndex((s) => s.id === "member") + 1) * project.seconds - 0.1;
}

// seek shows a slide with its content fully in.
function seek(index) {
    const wasPlaying = playing;
    pause();
    const count = renderer.slides.length;
    index = Math.max(0, Math.min(index, count - 1));
    // Members of the year are only announced at the end of their slides.
    const complete = ["place", "podium"].includes(renderer.slides[index]?.kind) ? project.seconds - 0.1 : Math.min(3.4, project.seconds * 0.8);
    time = index * project.seconds + complete;
    jumpedTo = index;
    renderPosition();
    requestDraw();
    if (wasPlaying) {
        play();
    }
}

function renderPosition() {
    const count = renderer.slides.length;
    const {index} = renderer.slideAt(time);
    const fmt = (s) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, "0")}`;
    $("w-position").textContent = count ? `${index + 1} / ${count}\n${fmt(time)} / ${fmt(renderer.duration)}` : "No slides";
    document.querySelectorAll("#w-slides li").forEach((li) => {
        li.classList.toggle("is-current", count > 0 && li.dataset.id === renderer.slides[index]?.id);
    });
}

// Slide list

function renderSlideList() {
    const list = $("w-slides");
    const entries = catalog(data, project);
    list.replaceChildren(...entries.map((entry, i) => slideItem(entry, i, entries.length)));
    renderPosition();
}

const helpButton = bindHelp($("w-help"));

// editing are the slides whose title and stats are open in the list.
const editing = new Set();

// slideEditor lets the title of a slide be changed and single stats be left out.
function slideEditor(entry, li) {
    const show = () => {
        const index = renderer.slides.findLastIndex((s) => s.id === entry.id);
        if (index >= 0 && !playing) {
            seek(index);
        }
    };
    const slide = renderer.slides.findLast((s) => s.id === entry.id);
    const title = el("input", {type: "text", value: project.titles[entry.id] || "", placeholder: slide.defaultTitle || "", maxLength: MAX_TITLE});
    title.addEventListener("focus", show);
    title.addEventListener("input", () => {
        update((p) => {
            if (title.value.trim()) {
                p.titles[entry.id] = title.value;
            } else {
                delete p.titles[entry.id];
            }
        }, {list: false});
        show();
    });
    const editor = el("div", {className: "wrapped-slide-edit"}, [el("label", {}, ["Title (empty for the normal one)", title])]);
    if (entry.id === "fireworks") {
        const line = el("textarea", {value: project.farewell, placeholder: "e.g. Happy New Year!", maxLength: MAX_FAREWELL, rows: 2});
        line.addEventListener("focus", show);
        line.addEventListener("input", () => {
            update((p) => {
                p.farewell = line.value;
            }, {list: false});
            show();
        });
        editor.append(el("label", {}, ["Text below", line]));
    }

    const choices = statChoices(entry.id, data);
    if (choices.length) {
        const boxes = choices.map(([key, label]) => {
            const box = el("input", {type: "checkbox", checked: !project.hidden[entry.id]?.[key]});
            box.addEventListener("change", () => {
                update((p) => {
                    p.hidden[entry.id] = {...p.hidden[entry.id], [key]: !box.checked};
                }, {list: false});
                keepOne();
                show();
            });
            return [box, label];
        });
        // Without any stats the slide would be empty.
        const keepOne = () => {
            const shown = boxes.filter(([box]) => box.checked);
            boxes.forEach(([box]) => {
                box.disabled = shown.length === 1 && box.checked;
            });
        };
        keepOne();
        const group = el("div", {className: "wrapped-toggles"}, boxes.map(([box, label]) => el("label", {className: "wrapped-inline"}, [box, document.createTextNode(" " + label)])));
        group.setAttribute("role", "group");
        group.setAttribute("aria-label", "Stats on this slide");
        editor.append(group);
    }
    // Text can only be selected while the slide itself can't be dragged.
    editor.addEventListener("pointerenter", () => {
        li.draggable = false;
    });
    editor.addEventListener("pointerleave", () => {
        li.draggable = true;
    });
    return editor;
}

function slideItem(entry, i, count) {
    const li = document.createElement("li");
    li.dataset.id = entry.id;
    li.draggable = true;
    li.classList.toggle("is-disabled", !entry.available);

    const handle = el("span", {className: "wrapped-handle", textContent: "⋮⋮", title: "Drag to reorder"});
    const check = el("input", {type: "checkbox", checked: entry.enabled, disabled: !entry.available});
    check.setAttribute("aria-label", "Include " + entry.label);
    check.addEventListener("change", () => update((p) => {
        p.enabled[entry.id] = check.checked;
    }));

    const name = el("button", {type: "button", className: "wrapped-slide-name", textContent: entry.label});
    name.addEventListener("click", () => {
        // Member of the year is two slides, the last one is the reveal.
        const index = renderer.slides.findLastIndex((s) => s.id === entry.id);
        if (index >= 0) {
            seek(index);
        }
    });

    const title = el("div", {className: "wrapped-slide-title"}, [el("div", {className: "wrapped-slide-head"}, [name, helpButton(entry)])]);
    if (entry.custom) {
        title.append(el("span", {className: "wrapped-tag", textContent: CUSTOM_KINDS[entry.kind] || "Custom"}));
    }

    const notes = el("div", {className: "wrapped-slide-notes"});
    if (!entry.available) {
        notes.append(el("span", {textContent: entry.note || `no data for ${data.year}`}));
    }
    if (entry.sensitive && entry.available) {
        notes.append(el("span", {className: "wrapped-warning", textContent: "Names members publicly."}));
        const anon = el("input", {type: "checkbox", checked: !!project.anonymous[entry.id]});
        anon.addEventListener("change", () => update((p) => {
            p.anonymous[entry.id] = anon.checked;
        }));
        notes.append(el("label", {className: "wrapped-inline"}, [anon, document.createTextNode(" Anonymous")]));
    }

    const actions = el("div", {className: "wrapped-slide-actions"});
    if (entry.available && entry.kind !== "photo") {
        const photo = project.headerPhotos[entry.id];
        if (photo) {
            const url = photoURLs.get(photo);
            if (url) {
                actions.append(el("img", {src: url, className: "wrapped-mini", alt: ""}));
            }
            actions.append(button("Remove photo", async () => {
                update((p) => {
                    delete p.headerPhotos[entry.id];
                });
                await removePhotos([photo]);
            }));
        } else {
            actions.append(fileButton(["intro", "member"].includes(entry.id) ? "Photo instead of avatar" : "Add photo", false, async (files) => {
                const id = await addPhoto(files[0]);
                update((p) => {
                    p.headerPhotos[entry.id] = id;
                });
            }));
        }
    }
    if (entry.id === "fireworks") {
        const background = project.backgrounds[entry.id];
        if (background) {
            const url = photoURLs.get(background);
            if (url) {
                actions.append(el("img", {src: url, className: "wrapped-mini", alt: ""}));
            }
            actions.append(button("Remove background", async () => {
                update((p) => {
                    delete p.backgrounds[entry.id];
                });
                await removePhotos([background]);
            }));
        } else {
            actions.append(fileButton("Own background", false, async (files) => {
                const id = await addPhoto(files[0]);
                update((p) => {
                    p.backgrounds[entry.id] = id;
                });
            }));
        }
    }
    if (entry.id === "topTrainers" && entry.available) {
        const select = el("select", {className: "wrapped-transition", title: "How many trainers to show, ten per slide"},
            TOP_COUNTS.map((n) => el("option", {value: n, textContent: "Top " + n})));
        select.setAttribute("aria-label", "How many trainers to show");
        select.value = project.topCount;
        select.addEventListener("change", () => update((p) => {
            p.topCount = Number(select.value);
        }));
        actions.append(select);
    }
    if (entry.custom) {
        actions.append(button("Edit", () => openDialog(project.custom[entry.id].kind, entry.id)));
        actions.append(button("Delete", async () => {
            if (!confirm(`Delete the slide "${entry.label}"?`)) {
                return;
            }
            const removed = [...(project.custom[entry.id].photos || []), project.headerPhotos[entry.id]];
            update((p) => {
                delete p.custom[entry.id];
                delete p.headerPhotos[entry.id];
                delete p.transitions[entry.id];
                delete p.enabled[entry.id];
            });
            await removePhotos(removed);
        }, "danger"));
    }
    const first = renderer.slides.findIndex((s) => s.id === entry.id);
    const editable = first >= 0 && !entry.custom;
    if (editable) {
        const label = statChoices(entry.id, data).length ? "Title & stats" : entry.id === "fireworks" ? "Title & text" : "Title";
        const open = button(label, () => {
            if (!editing.delete(entry.id)) {
                editing.add(entry.id);
            }
            renderSlideList();
            document.querySelector(`#w-slides li[data-id="${CSS.escape(entry.id)}"] .wrapped-slide-edit input`)?.focus();
        });
        open.setAttribute("aria-expanded", String(editing.has(entry.id)));
        actions.append(open);
    }
    if (first > 0) {
        const select = el("select", {className: "wrapped-transition", title: "Transition into this slide"},
            [el("option", {value: "", textContent: defaultTransitionLabel(first)}), ...transitionOptions((value) => !isMix(value))]);
        select.setAttribute("aria-label", "Transition into " + entry.label);
        select.value = project.transitions[entry.id] || "";
        select.addEventListener("change", () => {
            update((p) => {
                if (select.value) {
                    p.transitions[entry.id] = select.value;
                } else {
                    delete p.transitions[entry.id];
                }
            }, {list: false});
            showTransition(first);
        });
        actions.append(select);
    }
    const up = button("↑", () => move(entry.id, -1));
    up.disabled = i === 0;
    up.setAttribute("aria-label", "Move up");
    const down = button("↓", () => move(entry.id, 1));
    down.disabled = i === count - 1;
    down.setAttribute("aria-label", "Move down");
    if (notes.childNodes.length) {
        title.append(notes);
    }
    li.append(handle, check, title);
    if (actions.childNodes.length) {
        li.append(actions);
    }
    li.append(el("div", {className: "wrapped-slide-move"}, [up, down]));
    if (editable && editing.has(entry.id)) {
        li.append(slideEditor(entry, li));
    }

    li.addEventListener("dragstart", (e) => {
        e.dataTransfer.setData("text/plain", entry.id);
        e.dataTransfer.effectAllowed = "move";
        li.classList.add("is-dragging");
    });
    li.addEventListener("dragend", () => li.classList.remove("is-dragging"));
    li.addEventListener("dragover", (e) => {
        e.preventDefault();
        const rect = li.getBoundingClientRect();
        li.classList.toggle("drop-before", e.clientY < rect.top + rect.height / 2);
        li.classList.toggle("drop-after", e.clientY >= rect.top + rect.height / 2);
    });
    li.addEventListener("dragleave", () => li.classList.remove("drop-before", "drop-after"));
    li.addEventListener("drop", (e) => {
        e.preventDefault();
        const after = li.classList.contains("drop-after");
        li.classList.remove("drop-before", "drop-after");
        const dragged = e.dataTransfer.getData("text/plain");
        if (!dragged || dragged === entry.id) {
            return;
        }
        update((p) => {
            const order = p.order.filter((id) => id !== dragged);
            order.splice(order.indexOf(entry.id) + (after ? 1 : 0), 0, dragged);
            p.order = order;
        });
    });
    return li;
}

function move(id, delta) {
    update((p) => {
        const order = [...p.order];
        const i = order.indexOf(id);
        const j = i + delta;
        if (i < 0 || j < 0 || j >= order.length) {
            return;
        }
        [order[i], order[j]] = [order[j], order[i]];
        p.order = order;
    });
}

// Member of the year

const MEMBER_RESULTS = 8;
const MEDALS = ["🥇", "🥈", "🥉"];
const DEFAULT_AVATAR = "/static/default_avatar.png";

const memberRank = (c) => 1 + data.candidates.findIndex((other) => other.checkIns === c.checkIns);

// personRow shows a trainer like the checklist does, with their rank and check-ins on the right.
function personRow(c) {
    const names = el("span", {className: "checklist-person-name"}, [el("span", {textContent: c.name})]);
    if (c.username) {
        names.append(el("span", {className: "small-text", textContent: c.username}));
    }
    return [
        el("span", {className: "checklist-person"}, [
            el("img", {src: c.avatarURL || DEFAULT_AVATAR, className: "icon-32", alt: ""}),
            names,
        ]),
        el("span", {className: "small-text", textContent: c.checkIns ? `#${memberRank(c)} · ${c.checkIns} ${c.checkIns === 1 ? "check-in" : "check-ins"}` : "only RSVPs"}),
    ];
}

function searchMembers(people, query) {
    query = query.trim().toLowerCase();
    if (!query) {
        return people.slice(0, MEMBER_RESULTS);
    }
    return people
        .map((c) => ({c, score: window.scorePerson(query, c.name.toLowerCase(), (c.username || "").toLowerCase())}))
        .filter((r) => r.score >= 0)
        .sort((a, b) => b.score - a.score || b.c.checkIns - a.c.checkIns)
        .slice(0, MEMBER_RESULTS)
        .map((r) => r.c);
}

// memberSearch turns a search field and a list into a trainer picker. people returns who can be found, empty is
// the text when nobody matches and onPick gets the picked trainer.
function memberSearch(id, {people, empty, onPick}) {
    const input = $(id);
    const list = $(id + "-list");
    let results = [];
    let active = -1;

    const mark = () => {
        [...list.children].forEach((option, i) => {
            option.classList.toggle("is-active", i === active);
            option.setAttribute("aria-selected", String(i === active));
            if (i === active) {
                option.scrollIntoView({block: "nearest"});
            }
        });
        if (active >= 0) {
            input.setAttribute("aria-activedescendant", `${id}-option-${active}`);
        } else {
            input.removeAttribute("aria-activedescendant");
        }
    };
    const open = () => {
        results = searchMembers(people(), input.value);
        active = input.value.trim() && results.length ? 0 : -1;
        list.replaceChildren(...(results.length
            ? results.map((c, i) => {
                const option = el("li", {id: `${id}-option-${i}`}, personRow(c));
                option.setAttribute("role", "option");
                // Keep the focus in the search field, otherwise the list closes before the click arrives.
                option.addEventListener("mousedown", (e) => e.preventDefault());
                option.addEventListener("click", () => pick(c));
                return option;
            })
            : [el("li", {className: "empty", textContent: empty})]));
        list.hidden = false;
        input.setAttribute("aria-expanded", "true");
        mark();
    };
    const close = () => {
        list.hidden = true;
        input.setAttribute("aria-expanded", "false");
        input.removeAttribute("aria-activedescendant");
    };
    const pick = (c) => {
        input.value = "";
        close();
        onPick(c);
    };

    ["focus", "click", "input"].forEach((type) => input.addEventListener(type, open));
    input.addEventListener("blur", close);
    input.addEventListener("keydown", (e) => {
        const isOpen = !list.hidden;
        if (e.key === "ArrowDown" || e.key === "ArrowUp") {
            e.preventDefault();
            if (!isOpen) {
                open();
                return;
            }
            const count = results.length;
            if (count) {
                const step = e.key === "ArrowDown" ? 1 : -1;
                active = active < 0 && step < 0 ? count - 1 : (active + step + count) % count;
                mark();
            }
        } else if (e.key === "Enter" && isOpen && active >= 0) {
            e.preventDefault();
            pick(results[active]);
        } else if (e.key === "Escape" && isOpen) {
            e.preventDefault();
            close();
        }
    });
}

function renderMember() {
    const {ids, places} = project.member;
    $("w-member-picker").hidden = ids.length >= MAX_MEMBERS;
    $("w-member-label").textContent = ids.length ? `Add another trainer (up to ${MAX_MEMBERS})` : "Trainer";
    $("w-member-picked").hidden = !ids.length;
    $("w-member-picked").replaceChildren(...ids.map((id, place) => {
        // Somebody who isn't in the numbers anymore can still be removed.
        const picked = data.candidates.find((c) => c.id === id) || {name: "Not in these numbers", checkIns: 0};
        // Moving up trades the places, so that it also works between two different ones.
        const above = ids[place - 1];
        const up = button("↑", () => setMembers(ids.map((other, i) => (i === place ? above : i === place - 1 ? id : other)),
            {...places, [id]: places[above], [above]: places[id]}));
        up.title = "One place up";
        up.setAttribute("aria-label", `Move ${picked.name} one place up`);
        const remove = button("Remove", () => setMembers(ids.filter((other) => other !== id)));
        remove.setAttribute("aria-label", `Remove ${picked.name}`);
        // Several can share a place.
        const rank = el("select", {className: "wrapped-transition"}, ["1st", "2nd", "3rd"].map((label, i) => el("option", {value: i, textContent: `${MEDALS[i]} ${label}`})));
        rank.value = places[id];
        rank.setAttribute("aria-label", `Place of ${picked.name}`);
        rank.addEventListener("change", () => {
            update((p) => {
                [p.member.ids, p.member.places] = withPlaces(p.member.ids, {...p.member.places, [id]: Number(rank.value)});
            });
            renderMember();
            showMember();
        });
        return el("li", {className: "wrapped-picked"}, [
            ...personRow(picked),
            ...(ids.length > 1 ? [rank] : []),
            ...(place ? [up] : []),
            remove,
        ]);
    }));
    $("w-member-message").value = project.member.message;
    $("w-member-reveal").value = project.member.reveal;
    $("w-member-stats").replaceChildren(...MEMBER_STATS.map(([key, label]) => {
        const input = el("input", {type: "checkbox", checked: !project.member.hidden[key]});
        input.addEventListener("change", () => {
            update((p) => {
                p.member.hidden[key] = !input.checked;
            }, {list: false});
            showMember();
        });
        return el("label", {className: "wrapped-inline"}, [input, document.createTextNode(" " + label)]);
    }));
}

// loadMembers fetches the stats of the picked trainers. Without a pick the slide stays unavailable.
async function loadMembers() {
    const ids = [...project.member.ids];
    const statusEl = $("w-member-status");
    data.members = [];
    if (!ids.length) {
        statusEl.textContent = "";
        update(null);
        return;
    }
    statusEl.textContent = "Loading stats…";
    const results = await Promise.allSettled(ids.map(async (id) => {
        const response = await fetch(memberURL(data.club.id, data, id));
        if (!response.ok) {
            throw new Error((await response.text()).trim());
        }
        return response.json();
    }));
    if (ids.join() !== project.member.ids.join()) {
        return; // Others were picked in the meantime.
    }
    data.members = results.filter((result) => result.value).map((result) => result.value);
    const failed = results.find((result) => result.reason);
    const names = data.members.map((m) => m.displayName);
    statusEl.textContent = failed
        ? "Couldn't load a trainer: " + failed.reason.message
        : names.length > 1
            ? `${names.slice(0, -1).join(", ")} and ${names.at(-1)} share the podium at the end of the video.`
            : `${names[0]} gets announced at the end of the video.`;
    update(null);
}

function showMember() {
    const index = renderer.slides.findLastIndex((s) => s.id === "member");
    if (index >= 0) {
        seek(index);
    }
}

// setMembers picks the members of the year, the winner first.
async function setMembers(ids, places = project.member.places) {
    update((p) => {
        [p.member.ids, p.member.places] = withPlaces(ids.slice(0, MAX_MEMBERS), places);
        if (ids.length) {
            p.enabled.member = true;
        }
    });
    renderMember();
    await loadMembers();
    showMember();
}

function bindMember() {
    memberSearch("w-member", {
        people: () => data.candidates.filter((c) => c.checkIns > 0 && !project.member.ids.includes(c.id)),
        empty: `No trainer with this name checked in during ${data.year}.`,
        onPick: (c) => setMembers([...project.member.ids, c.id]),
    });
    $("w-member-message").addEventListener("input", (e) => update((p) => {
        p.member.message = e.target.value.trim();
    }, {list: false}));
    $("w-member-message").addEventListener("focus", showMember);
    $("w-member-reveal").addEventListener("change", (e) => {
        update((p) => {
            p.member.reveal = e.target.value;
        }, {list: false});
        playReveal();
    });
}

// Trainers who are left out, like second accounts. They count nowhere, so the server has to calculate again.

// What the current numbers are made of. The page starts with events by Community Ambassadors and everyone.
const countedWhat = () => [project.onlyCA, ...project.excluded.map((m) => m.id).sort()].join();
let counted = "true";

// loadData gets the numbers again when other events or trainers count than before.
async function loadData() {
    const wanted = countedWhat();
    if (wanted === counted) {
        renderOnlyCA();
        return;
    }
    const statusEl = $("w-excluded-status");
    statusEl.textContent = "Calculating…";
    $("w-only-ca-info").textContent = "Calculating…";
    let fresh;
    try {
        fresh = await (await request(dataURL(data.club.id, data.year, project))).json();
    } catch (e) {
        statusEl.textContent = "Couldn't calculate it again: " + e.message;
        $("w-only-ca-info").textContent = statusEl.textContent;
        throw e;
    }
    if (wanted !== countedWhat()) {
        return loadData(); // Something else was changed in the meantime.
    }
    const otherEvents = data.onlyCA !== fresh.onlyCA;
    counted = wanted;
    Object.assign(data, fresh);
    statusEl.textContent = "";
    renderOnlyCA();
    renderMember();
    update(null);
    if (otherEvents) {
        // The stats of the member of the year come from the same events.
        await loadMembers();
    }
}

function renderOnlyCA() {
    const {caEvents, allEvents, year} = data;
    const input = $("w-only-ca");
    // Without such events the server counts all of them.
    input.disabled = allEvents > 0 && caEvents === 0;
    input.checked = project.onlyCA && !input.disabled;
    $("w-only-ca-info").textContent = !allEvents
        ? ""
        : caEvents
            ? `${caEvents} of ${allEvents} ${allEvents === 1 ? "event" : "events"} in ${year}`
            : `No such events in ${year}, so all ${allEvents} count.`;
}

function renderExcluded() {
    const count = project.excluded.length;
    $("w-excluded-count").textContent = count ? ` (${count})` : "";
    $("w-excluded-people").replaceChildren(...project.excluded.map((m) => el("li", {}, [
        el("span", {textContent: m.name}),
        button("Count again", () => setExcluded(project.excluded.filter((other) => other.id !== m.id))),
    ])));
}

async function setExcluded(excluded) {
    if (excluded.length > MAX_EXCLUDED) {
        $("w-excluded-status").textContent = `You can leave out up to ${MAX_EXCLUDED} trainers.`;
        return;
    }
    const isMember = excluded.some((m) => project.member.ids.includes(m.id));
    update((p) => {
        p.excluded = excluded;
        if (isMember) {
            p.member.ids = p.member.ids.filter((id) => !excluded.some((m) => m.id === id));
        }
    });
    renderExcluded();
    if (isMember) {
        renderMember();
        loadMembers();
    }
    // The status already tells when it failed.
    await loadData().catch(() => {});
}

// Custom slide dialog

let dialogState = null;

function openDialog(kind, id) {
    const form = $("w-dialog-form");
    const custom = id ? project.custom[id] : {kind, title: "", lines: [], text: "", caption: "", photos: [], ranks: true};
    dialogState = {id, kind: custom.kind, photos: [...(custom.photos || [])], added: []};
    $("w-dialog-title").textContent = `${id ? "Edit" : "New"} slide: ${CUSTOM_KINDS[custom.kind]}`;
    form.elements.title.value = custom.title || "";
    const lines = (custom.lines || []).map(listLine);
    $("w-dialog-lines").replaceChildren(...(lines.length ? lines : [{}, {}, {}]).map(lineRow));
    updateLines();
    form.elements.ranks.checked = custom.ranks !== false;
    form.elements.text.value = custom.text || "";
    form.elements.caption.value = custom.caption || "";
    form.querySelectorAll("[data-kind]").forEach((node) => {
        node.hidden = node.dataset.kind !== custom.kind;
    });
    renderDialogPhotos();
    $("w-dialog").returnValue = "";
    $("w-dialog").showModal();
    form.elements.title.focus();
}

// lineRow is one line of a list slide: its name, an optional detail and a button to remove it.
function lineRow({name = "", detail = ""} = {}) {
    const row = el("li", {}, [
        el("input", {type: "text", value: name, maxLength: 60, placeholder: "Solgaleo", className: "wrapped-line-name"}),
        el("input", {type: "text", value: detail, maxLength: 60, placeholder: "54 votes"}),
        button("×", () => {
            row.remove();
            updateLines();
        }),
    ]);
    const [nameInput, detailInput] = row.querySelectorAll("input");
    nameInput.setAttribute("aria-label", "Name");
    detailInput.setAttribute("aria-label", "Detail");
    row.querySelector("button").setAttribute("aria-label", "Remove line");
    row.addEventListener("keydown", (e) => {
        if (e.key !== "Enter" || e.target.tagName !== "INPUT") {
            return;
        }
        // Enter goes to the next line instead of saving the slide.
        e.preventDefault();
        if (row.nextElementSibling) {
            row.nextElementSibling.querySelector("input").focus();
        } else {
            addLine();
        }
    });
    return row;
}

function addLine() {
    const list = $("w-dialog-lines");
    if (list.children.length < MAX_LINES) {
        list.append(lineRow());
        updateLines();
    }
    list.lastElementChild.querySelector("input").focus();
}

function updateLines() {
    $("w-dialog-add-line").hidden = $("w-dialog-lines").children.length >= MAX_LINES;
}

function renderDialogPhotos() {
    const wrap = $("w-dialog-photos");
    wrap.replaceChildren(...dialogState.photos.map((photo, i) => {
        const img = el("img", {alt: "", src: photoURLs.get(photo) || ""});
        if (!photoURLs.has(photo)) {
            getPhoto(photo).then((blob) => {
                if (blob) {
                    photoURLs.set(photo, URL.createObjectURL(blob));
                    img.src = photoURLs.get(photo);
                }
            });
        }
        return el("figure", {}, [img, button("Remove", () => {
            dialogState.photos.splice(i, 1);
            renderDialogPhotos();
        })]);
    }));
    $("w-dialog-photo-input").closest("label").hidden = dialogState.photos.length >= 4;
}

async function closeDialog(saveIt) {
    const form = $("w-dialog-form");
    const state = dialogState;
    dialogState = null;
    if (!state) {
        return;
    }
    if (!saveIt) {
        await removePhotos(state.added);
        return;
    }
    const id = state.id || "custom-" + crypto.randomUUID();
    const old = project.custom[id];
    update((p) => {
        p.custom[id] = {
            kind: state.kind,
            title: form.elements.title.value.trim(),
            lines: [...$("w-dialog-lines").children].map((row) => {
                const [name, detail] = [...row.querySelectorAll("input")].map((input) => input.value.trim());
                return {name, detail};
            }).filter((line) => line.name),
            ranks: form.elements.ranks.checked,
            text: form.elements.text.value.trim(),
            caption: form.elements.caption.value.trim(),
            photos: state.photos,
        };
        p.enabled[id] = true;
    });
    await removePhotos([...(old?.photos || []), ...state.added]);
    const index = renderer.slides.findIndex((s) => s.id === id);
    if (index >= 0) {
        seek(index);
    }
}

// Theme

// Looks from before each roll or reset, so they can be brought back.
const rolledFrom = [];

function setLook(theme, track) {
    const newTrack = track.source !== project.music.source || track.track !== project.music.track;
    update((p) => {
        p.theme = theme;
        p.music = track;
    }, {list: false});
    renderTheme();
    if (newTrack) {
        renderMusic();
        loadMusic();
    }
    $("w-random-undo").disabled = rolledFrom.length === 0;
}

function roll(next, withMusic) {
    rolledFrom.push(structuredClone({theme: project.theme, music: project.music}));
    const theme = next(project.theme);
    // A track someone picked from their own device stays.
    const keep = !withMusic || project.music.source === "custom";
    setLook(theme, keep ? project.music : {source: "track", track: trackFor(theme.design)});
}

// matchIcon changes the colors of a theme to those of the club's icon. Without a usable icon it stays as it is.
async function matchIcon(theme) {
    try {
        const colors = data.club.avatarURL && await iconColors(data.club.avatarURL);
        return colors ? iconTheme(theme, colors) : theme;
    } catch (e) {
        console.info("Couldn't read the club's icon", e);
        return theme;
    }
}

// defaultLook is what a new project starts with: the standard design and music, in the colors of the club's icon.
async function defaultLook() {
    const {theme, music: track} = defaultProject();
    return {theme: await matchIcon(theme), track};
}

// resetAll starts over: look, music, slides, photos, member of the year and all other settings. Photos stay in
// the browser until the next visit, so it can be undone.
async function resetAll() {
    const own = Object.keys(project.custom).length;
    const photos = photoIds(project).length;
    if (own || photos) {
        const parts = [own && (own === 1 ? "custom slide" : `${own} custom slides`), photos && (photos === 1 ? "photo" : `${photos} photos`)];
        if (!confirm(`Reset everything to the default? This also removes your ${parts.filter(Boolean).join(" and ")}.`)) {
            return;
        }
    }
    const {theme, track} = await defaultLook();
    rolledFrom.push({project: structuredClone(project)});
    project = {...defaultProject(), theme, music: track, excluded: project.excluded};
    refreshAll();
    status("Everything is back to the default. Undo brings your version back.");
}

// resetSlides brings back the default selection and order. Own slides, photos and all other settings stay.
function resetSlides() {
    rolledFrom.push({project: structuredClone(project)});
    project.order = [];
    project.enabled = {};
    refreshAll();
    status("The default slides are back. Undo under Design brings your selection back.");
}

function undo() {
    const last = rolledFrom.pop();
    if (last.project) {
        project = last.project;
        refreshAll();
        status("");
        return;
    }
    setLook(last.theme, last.music);
}

// Text colors and what they are written on, for the hint in the color picker.
const TEXT_COLORS = ["title", "text", "muted", "highlight"];

function colorNote(k, color) {
    const theme = {...project.theme, [k]: color};
    const surface = ["glow", "passport"].includes(theme.design) ? "background" : "panel";
    if (TEXT_COLORS.includes(k) && contrast(color, theme[surface]) < 3) {
        return "This is hard to read on its background.";
    }
    if (k === surface && TEXT_COLORS.some((text) => contrast(theme[text], color) < 3)) {
        return "Some texts are hard to read on this.";
    }
    return "";
}

function colorButton(k, label) {
    const swatch = el("span", {className: "wrapped-color-swatch"});
    const code = el("span", {className: "small-text"});
    const show = (color) => {
        swatch.style.backgroundColor = color;
        code.textContent = color;
    };
    show(project.theme[k]);
    const open = button("", () => {
        if (open.getAttribute("aria-expanded") === "true") {
            closeColorPicker();
            return;
        }
        const before = structuredClone({theme: project.theme, music: project.music});
        openColorPicker(open, {
            label,
            color: project.theme[k],
            swatches: [...COLOR_KEYS.map(([other]) => project.theme[other]), ...swatchColors(project.theme.design, {}), "#ffffff", "#1c1c1c"],
            note: (color) => colorNote(k, color),
            onInput: (color) => {
                show(color);
                update((p) => {
                    p.theme[k] = color;
                }, {list: false});
            },
            onClose: (changed) => {
                if (changed) {
                    const focused = document.activeElement === open;
                    rolledFrom.push(before);
                    setLook(project.theme, project.music);
                    // The buttons were drawn again, so the keyboard continues at the new one.
                    if (focused) {
                        document.querySelector(`[data-color="${k}"]`)?.focus();
                    }
                }
            },
        });
    }, "wrapped-color");
    open.append(swatch, code);
    open.dataset.color = k;
    open.setAttribute("aria-haspopup", "dialog");
    open.setAttribute("aria-expanded", "false");
    open.setAttribute("aria-label", `${label}: ${project.theme[k]}`);
    return el("div", {className: "wrapped-color-item"}, [el("span", {textContent: label}), open]);
}

function renderTheme() {
    const theme = project.theme;
    const info = DESIGN_INFO[theme.design];
    $("w-designs").replaceChildren(...Object.entries(DESIGN_INFO).map(([key, d]) => {
        const input = el("input", {type: "radio", name: "w-design", value: key, checked: key === theme.design});
        input.addEventListener("change", () => {
            update((p) => {
                p.theme = {...presetTheme(key), ...lookFor(key, p.theme)};
            }, {list: false});
            renderTheme();
        });
        const swatch = el("span", {className: "wrapped-swatch"}, swatchColors(key, theme).map((color) => {
            const dot = el("span");
            dot.style.backgroundColor = color;
            return dot;
        }));
        return el("label", {className: "wrapped-design"}, [input, swatch, el("span", {textContent: d.label})]);
    }));

    const preset = $("w-preset");
    preset.replaceChildren(...Object.entries(info.presets).map(([value, p]) => el("option", {value, textContent: p.label})));
    preset.value = theme.preset;
    if (COLOR_KEYS.some(([k]) => theme[k] !== info.presets[theme.preset][k])) {
        preset.prepend(el("option", {value: "", textContent: "Custom colors", disabled: true, selected: true}));
    }
    const transition = $("w-transition");
    transition.replaceChildren(...transitionOptions());
    transition.value = theme.transition;
    $("w-shuffle").hidden = !isMix(theme.transition);
    const font = $("w-font");
    font.replaceChildren(...Object.entries(FONTS).map(([value, f]) => el("option", {value, textContent: f.label})));
    font.value = theme.font;
    font.closest("label").hidden = !!info.fixedFont;
    $("w-pictures").value = theme.pictures;
    $("w-logo").value = theme.logo;
    document.querySelectorAll("[data-design]").forEach((node) => {
        node.hidden = node.dataset.design !== theme.design;
    });
    $("w-creature-moves").value = theme.creatureMoves;
    $("w-creature-enter").value = theme.creatureEnter;

    // Evolutions in all elements brings its own colors for every slide.
    $("w-colors").hidden = theme.element === "all";
    $("w-colors").replaceChildren(...COLOR_KEYS.map(([k, label]) => {
        return colorButton(k, label);
    }));
    $("w-toggles").replaceChildren(...TOGGLE_KEYS.filter(([k]) => info.toggles.includes(k)).map(([k, label]) => {
        const input = el("input", {type: "checkbox", checked: !!project.theme[k]});
        input.addEventListener("change", () => update((p) => {
            p.theme[k] = input.checked;
        }, {list: false}));
        return el("label", {className: "wrapped-inline"}, [input, document.createTextNode(" " + label)]);
    }));
}

// Music

function renderMusic() {
    const select = $("w-music");
    const options = [el("option", {value: "none", textContent: "No music"})];
    for (const track of data.music) {
        options.push(el("option", {value: "track:" + track.url, textContent: track.name}));
    }
    options.push(el("option", {value: "custom", textContent: "Your own track…"}));
    select.replaceChildren(...options);
    select.value = project.music.source === "track" && data.music.some((t) => t.url === project.music.track)
        ? "track:" + project.music.track
        : project.music.source === "custom" ? "custom" : "none";
    $("w-music-file-label").hidden = select.value !== "custom";
}

// musicReady resolves once the picked track is loaded, so an export never starts without it.
let musicReady = Promise.resolve();

function loadMusic() {
    musicReady = loadTrack();
    return musicReady;
}

async function loadTrack() {
    const statusEl = $("w-music-status");
    const picked = project.music;
    try {
        if (project.music.source === "track" && data.music.some((t) => t.url === project.music.track)) {
            statusEl.textContent = "Loading track…";
            await music.load(project.music.track, project.music.track);
        } else if (project.music.source === "custom") {
            const file = await getMusic(key);
            if (!file) {
                await music.load(null, null);
                statusEl.textContent = "Pick an audio file from your device.";
                return;
            }
            statusEl.textContent = "Loading track…";
            await music.load("custom:" + file.name + ":" + file.size, file);
        } else {
            await music.load(null, null);
            statusEl.textContent = "The video will be silent.";
            return;
        }
        if (project.music !== picked || !music.buffer) {
            return; // Another track was picked while this one was loading.
        }
        const d = music.buffer.duration;
        const fmt = (s) => `${Math.floor(s / 60)}:${String(Math.round(s % 60)).padStart(2, "0")}`;
        statusEl.textContent = `Track ready (${fmt(d)}).` + (d < renderer.duration ? " It loops to fill the video." : " It fades out at the end.");
    } catch (e) {
        if (project.music !== picked) {
            return;
        }
        await music.load(null, null);
        statusEl.textContent = "Couldn't play this track: " + e.message;
    } finally {
        // A running preview keeps going and switches to the new track.
        if (playing && project.music === picked) {
            music.play(time, renderer.duration);
        }
    }
}

// Export

async function startExport() {
    if (exporting) {
        exporting.abort();
        return;
    }
    if (renderer.slides.length === 0) {
        status("Tick at least one slide first.");
        return;
    }
    pause();
    exporting = new AbortController();
    const exportButton = $("w-export");
    const progress = $("w-progress");
    exportButton.textContent = "Cancel";
    document.body.classList.add("wrapped-exporting");
    progress.hidden = false;
    progress.value = 0;
    status("Getting ready…");
    try {
        await Promise.all([loadFont(project.theme.font), musicReady, loadData()]);
        renderer.refresh();
        const result = await exportVideo(renderer, music, {
            signal: exporting.signal,
            format: $("w-format").value,
            onStart: (realTime) => status(exportStatus(realTime)),
            onProgress: (p) => {
                progress.value = p;
            },
            onFinishing: () => {
                progress.value = 1;
                status("Finishing the file…");
            },
        });
        if (result) {
            download(result.blob, `${fileName()}.${result.ext}`);
            status(`Done! It was downloaded as ${fileName()}.${result.ext} (${(result.blob.size / 1024 / 1024).toFixed(1)} MB).`);
        } else {
            status("Export canceled.");
        }
    } catch (e) {
        console.error(e);
        status("Export failed: " + e.message);
    } finally {
        exporting = null;
        exportButton.textContent = "Export";
        document.body.classList.remove("wrapped-exporting");
        progress.hidden = true;
        requestDraw();
    }
}

function downloadPNG() {
    paint();
    const {index} = renderer.slideAt(time);
    renderer.canvas.toBlob((blob) => download(blob, `${fileName()}-slide-${index + 1}.png`), "image/png");
}

// The version on the server. There is one per club and year, shared by everyone with access to the tracker.

const savedURL = `/tracker/club/${encodeURIComponent(data.club.id)}/wrapped/saved?year=${data.year}`;
// Remembers which saved version this browser had last, to tell about newer ones.
const SEEN = "campfire-wrapped-seen:" + key;
const OWN_CLUB = "campfire-wrapped-own-club:" + data.club.id;

function remember(name, value) {
    try {
        localStorage.setItem(name, value);
    } catch {
        // Without storage it asks again next time.
    }
}

function remembered(name) {
    try {
        return localStorage.getItem(name);
    } catch {
        return null;
    }
}

const savedBy = (saved) => (saved.mine ? "you" : saved.savedBy);

function renderSaved() {
    const {saved} = data;
    $("w-saved-view").hidden = !saved;
    $("w-saved-load").hidden = !saved;
    $("w-saved-remove").hidden = !saved;
    if (!saved) {
        $("w-saved-info").textContent = `Nothing is saved for ${data.club.name} ${data.year} yet.`;
        return;
    }
    const when = new Date(saved.savedAt).toLocaleString("en-GB", {day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit"});
    const newer = String(saved.version) !== remembered(SEEN) ? " Your draft here is a different one." : "";
    $("w-saved-info").textContent = `Last saved by ${savedBy(saved)} on ${when}.${newer}`;
}

// poster returns a small picture of the finished first slide.
async function poster() {
    const small = el("canvas", {width: 360, height: 640});
    const ctx = small.getContext("2d");
    ctx.imageSmoothingQuality = "high";
    await renderer.preload();
    // The video opens with its finished first slide.
    renderer.drawFrame(0);
    ctx.drawImage(renderer.canvas, 0, 0, small.width, small.height);
    paint();
    return small.toDataURL("image/jpeg", 0.85);
}

// confirmSave asks before the first save of a club, and whenever it would replace somebody else's version.
async function confirmSave() {
    const {saved} = data;
    const others = saved && !saved.mine;
    if (!others && remembered(OWN_CLUB)) {
        return true;
    }
    $("w-save-title").textContent = others ? `Replace ${saved.savedBy}'s version?` : `Is ${data.club.name} your club?`;
    $("w-save-text").textContent = others
        ? `${saved.savedBy} already saved a Wrapped for ${data.club.name} ${data.year}. Saving yours deletes it for everyone.`
        : `This saves your Wrapped for ${data.club.name} ${data.year}, with all texts and photos.`;
    $("w-save-confirm").textContent = others ? "Replace it" : "Yes, save it";
    const dialog = $("w-save-dialog");
    dialog.returnValue = "cancel";
    dialog.showModal();
    await new Promise((resolve) => dialog.addEventListener("close", resolve, {once: true}));
    if (dialog.returnValue !== "save") {
        return false;
    }
    remember(OWN_CLUB, "yes");
    return true;
}

// request calls the server and throws when it doesn't answer as expected.
async function request(url, options) {
    const response = await fetch(url, options);
    // An expired login answers with the login page.
    if (response.redirected) {
        throw new Error("you were logged out. Your draft is still in this browser, reload the page to log in again.");
    }
    if (!response.ok && response.status !== 409) {
        throw new Error((await response.text()).trim());
    }
    return response;
}

function savedStatus(text) {
    $("w-saved-status").textContent = text;
}

async function saveForClub() {
    if (exporting || renderer.slides.length === 0) {
        savedStatus(exporting ? "Wait until the video is done." : "Tick at least one slide first.");
        return;
    }
    if (!(await confirmSave())) {
        return;
    }
    $("w-saved-save").disabled = true;
    savedStatus("Saving…");
    $("w-saved-progress").hidden = false;
    try {
        await loadData();
        const body = await exportProject(project, {poster: await poster()});
        const response = await request(`${savedURL}&version=${data.saved?.version ?? 0}`, {method: "PUT", headers: {"Content-Type": "application/json"}, body});
        data.saved = await response.json();
        if (response.status === 409) {
            renderSaved();
            savedStatus(`Not saved: ${savedBy(data.saved)} saved another version in the meantime. Load it, or save again to replace it.`);
            return;
        }
        remember(SEEN, data.saved.version);
        renderSaved();
        savedStatus("Saved for the club." + (project.music.source === "custom" ? " Your own music file isn't included, others will watch it without sound." : ""));
    } catch (e) {
        savedStatus("Couldn't save it: " + e.message);
    } finally {
        $("w-saved-save").disabled = false;
        $("w-saved-progress").hidden = true;
    }
}

// loadSaved replaces the draft with the saved version. Undo brings the draft back.
async function loadSaved() {
    const before = structuredClone(project);
    savedStatus("Loading the saved version…");
    $("w-saved-progress").hidden = false;
    try {
        const response = await request(savedURL);
        project = await importProject(await response.text());
        await saveProject(key, project);
        rolledFrom.push({project: before});
        remember(SEEN, data.saved.version);
        refreshAll();
        renderSaved();
        savedStatus("This is the saved version. Undo brings your draft back.");
    } catch (e) {
        savedStatus("Couldn't load the saved version: " + e.message);
    } finally {
        $("w-saved-progress").hidden = true;
    }
}

async function removeSaved() {
    if (!confirm(`Remove the saved Wrapped of ${data.club.name} ${data.year} for everyone?${data.saved.mine ? "" : ` It was saved by ${data.saved.savedBy}.`} Your draft in this browser stays.`)) {
        return;
    }
    try {
        await request(savedURL, {method: "DELETE"});
        data.saved = null;
        renderSaved();
        savedStatus("The saved version is removed.");
    } catch (e) {
        savedStatus("Couldn't remove it: " + e.message);
    }
}

function fileName() {
    return videoName(project.clubName || data.club.name, data.year);
}

function status(text) {
    $("w-status").textContent = text;
}

// DOM helpers

// defaultTransitionLabel names the transition a slide gets when it has none of its own.
function defaultTransitionLabel(index) {
    const names = {...Object.fromEntries(TRANSITION_CHOICES.flatMap(([, choices]) => choices)), spotlight: "Spotlight show"};
    const name = names[renderer.transitionName(index)];
    return name ? `Transition: default (${name})` : "Transition: default";
}

// transitionOptions returns the options of a select with the transitions, in groups.
function transitionOptions(filter = () => true) {
    return TRANSITION_CHOICES.flatMap(([group, choices]) => {
        const options = choices.filter(([value]) => filter(value)).map(([value, label]) => el("option", {value, textContent: label}));
        return group ? [el("optgroup", {label: group}, options)] : options;
    });
}

function el(tag, props = {}, children = []) {
    const node = document.createElement(tag);
    Object.assign(node, props);
    node.append(...children);
    return node;
}

function button(text, onClick, className = "") {
    const b = el("button", {type: "button", textContent: text, className});
    b.addEventListener("click", onClick);
    return b;
}

function fileButton(text, multiple, onFiles) {
    const input = el("input", {type: "file", accept: "image/*", multiple, hidden: true});
    input.addEventListener("change", async () => {
        if (input.files.length) {
            try {
                await onFiles([...input.files]);
            } catch (e) {
                status("Couldn't add the photo: " + e.message);
            }
        }
        input.value = "";
    });
    return el("label", {className: "button wrapped-file-button"}, [document.createTextNode(text), input]);
}

// Setup

function bindControls() {
    const clubName = $("w-club-name");
    clubName.value = project.clubName;
    clubName.addEventListener("input", () => update((p) => {
        p.clubName = clubName.value.trim();
    }, {list: false}));

    const language = $("w-language");
    language.append(...languageOptions());
    language.value = project.language;
    language.addEventListener("change", () => update((p) => {
        p.language = language.value;
    }, {list: false}));

    $("w-year").addEventListener("change", (e) => {
        const url = new URL(window.location.href);
        url.searchParams.set("year", e.target.value);
        window.location.href = url.toString();
    });

    $("w-transition-speed").addEventListener("input", (e) => {
        update((p) => {
            p.transitionSpeed = Number(e.target.value);
        }, {list: false});
        renderTransitionSpeed();
    });
    $("w-transition-speed").addEventListener("change", showNextTransition);

    const seconds = $("w-seconds");
    seconds.value = project.seconds;
    $("w-seconds-value").textContent = project.seconds;
    seconds.addEventListener("input", () => {
        $("w-seconds-value").textContent = seconds.value;
        update((p) => {
            p.seconds = Number(seconds.value);
        }, {list: false});
    });

    document.querySelectorAll("[data-add]").forEach((b) => b.addEventListener("click", () => openDialog(b.dataset.add)));
    $("w-dialog-form").addEventListener("submit", (e) => {
        if (e.submitter && e.submitter.value === "save" && !e.target.elements.title.value.trim() && dialogState?.kind !== "photo") {
            e.preventDefault();
            e.target.elements.title.focus();
            e.target.elements.title.setCustomValidity("Give the slide a title");
            e.target.elements.title.reportValidity();
            return;
        }
        e.target.elements.title.setCustomValidity("");
    });
    $("w-dialog-add-line").addEventListener("click", addLine);
    $("w-dialog-cancel").addEventListener("click", () => $("w-dialog").close("cancel"));
    $("w-dialog").addEventListener("close", () => closeDialog($("w-dialog").returnValue === "save"));
    $("w-dialog-photo-input").addEventListener("change", async (e) => {
        const files = [...e.target.files].slice(0, 4 - dialogState.photos.length);
        e.target.value = "";
        for (const file of files) {
            try {
                const id = await addPhoto(file);
                dialogState.photos.push(id);
                dialogState.added.push(id);
            } catch (err) {
                status("Couldn't add the photo: " + err.message);
            }
        }
        renderDialogPhotos();
    });

    bindMember();
    $("w-only-ca").addEventListener("change", (e) => {
        project.onlyCA = e.target.checked;
        save();
        // The line below already tells when it failed.
        loadData().catch(() => {});
    });
    memberSearch("w-excluded", {
        people: () => data.candidates.filter((c) => !project.excluded.some((m) => m.id === c.id)),
        empty: `No trainer with this name in ${data.year}.`,
        onPick: (c) => setExcluded([...project.excluded, {id: c.id, name: c.name}]),
    });
    bindMini();
    bindVolume(music, $("w-volume"));

    $("w-random").addEventListener("click", () => roll(randomTheme, true));
    $("w-random-colors").addEventListener("click", () => roll(randomColors, false));
    $("w-reset").addEventListener("click", resetAll);
    $("w-reset-slides").addEventListener("click", resetSlides);
    $("w-random-undo").addEventListener("click", undo);
    $("w-preset").addEventListener("change", (e) => {
        update((p) => {
            p.theme = {...presetTheme(p.theme.design, e.target.value), font: p.theme.font, ...chosenLook(p.theme)};
        }, {list: false});
        renderTheme();
    });
    $("w-transition").addEventListener("change", (e) => {
        update((p) => {
            p.theme.transition = e.target.value;
        });
        renderTheme();
        showNextTransition();
    });
    $("w-shuffle").addEventListener("click", () => {
        update((p) => {
            p.seed = newSeed();
        });
        showNextTransition();
    });
    $("w-pictures").addEventListener("change", (e) => update((p) => {
        p.theme.pictures = e.target.value;
    }, {list: false}));
    $("w-logo").addEventListener("change", (e) => {
        update((p) => {
            p.theme.logo = e.target.value;
        }, {list: false});
        const index = renderer.slides.findIndex((s) => s.kind === "intro");
        if (index >= 0) {
            seek(index);
        }
    });
    ["moves", "enter"].forEach((key) => $(`w-creature-${key}`).addEventListener("change", (e) => update((p) => {
        p.theme[key === "moves" ? "creatureMoves" : "creatureEnter"] = e.target.value;
    }, {list: false})));
    $("w-font").addEventListener("change", (e) => update((p) => {
        p.theme.font = e.target.value;
    }, {list: false}));

    $("w-music").addEventListener("change", async (e) => {
        const value = e.target.value;
        project.music = value.startsWith("track:")
            ? {source: "track", track: value.slice(6)}
            : {source: value, track: ""};
        $("w-music-file-label").hidden = value !== "custom";
        save();
        await loadMusic();
    });
    $("w-music-file").addEventListener("change", async (e) => {
        const file = e.target.files[0];
        if (!file) {
            return;
        }
        await setMusic(key, file);
        await loadMusic();
    });

    $("w-play").addEventListener("click", () => (playing ? pause() : play()));
    $("w-first").addEventListener("click", () => seek(0));
    $("w-last").addEventListener("click", () => seek(renderer.slides.length - 1));
    $("w-prev").addEventListener("click", () => seek(renderer.slideAt(time).index - 1));
    $("w-next").addEventListener("click", () => seek(renderer.slideAt(time).index + 1));
    $("w-canvas").addEventListener("click", () => (playing ? pause() : play()));
    $("w-export").addEventListener("click", startExport);
    $("w-png").addEventListener("click", downloadPNG);

    $("w-saved-save").addEventListener("click", saveForClub);
    $("w-save-cancel").addEventListener("click", () => $("w-save-dialog").close("cancel"));
    $("w-saved-load").addEventListener("click", loadSaved);
    $("w-saved-remove").addEventListener("click", removeSaved);
    $("w-project-export").addEventListener("click", async () => {
        const json = await exportProject(project);
        download(new Blob([json], {type: "application/json"}), `${fileName()}-project.json`);
    });
    $("w-project-import").addEventListener("change", async (e) => {
        const file = e.target.files[0];
        e.target.value = "";
        if (!file) {
            return;
        }
        try {
            project = await importProject(await file.text());
            rolledFrom.length = 0;
            await saveProject(key, project);
            refreshAll();
            status("Project imported.");
        } catch (err) {
            status("Couldn't import the project: " + err.message);
        }
    });
}

// showNextTransition plays the transition into the next slide that doesn't have its own.
function showNextTransition() {
    const current = renderer.slideAt(time).index;
    const next = renderer.slides.findIndex((s, i) => i > current && !s.transition);
    showTransition(next > 0 ? next : renderer.slides.findIndex((s, i) => i > 0 && !s.transition));
}

function renderTransitionSpeed() {
    $("w-transition-speed").value = project.transitionSpeed;
    $("w-transition-speed-value").textContent = `${project.transitionSpeed}×`;
}

function refreshAll() {
    closeColorPicker();
    $("w-random-undo").disabled = rolledFrom.length === 0;
    $("w-club-name").value = project.clubName;
    $("w-language").value = project.language;
    renderTransitionSpeed();
    $("w-seconds").value = project.seconds;
    $("w-seconds-value").textContent = project.seconds;
    renderTheme();
    renderMusic();
    renderMember();
    renderExcluded();
    update(null);
    loadMusic();
    loadMembers();
    loadData().catch(() => {});
}

async function init() {
    renderer = new Renderer($("w-canvas"), {resolveImage, onImageLoad: requestDraw});
    // Photos of slides that were deleted or reset on an earlier visit.
    cleanPhotos().catch((e) => console.info("Couldn't clean up old photos", e));
    const isNew = !(await hasProject(key));
    project = await loadProject(key);
    if (isNew) {
        project.theme = (await defaultLook()).theme;
        // Continue with what is saved for the club.
        if (data.saved) {
            try {
                project = await importProject(await (await request(savedURL)).text());
                remember(SEEN, data.saved.version);
            } catch (e) {
                status("Couldn't load the saved version: " + e.message);
            }
        }
    }
    await loadFont(project.theme.font);
    bindControls();
    refreshAll();
    renderSaved();
    seek(0);
    bindTour($("w-tour"), $("w-tour-card"));
    await bindFormat($("w-format"), renderer.canvas);
    if (data.saved && !isNew && String(data.saved.version) !== remembered(SEEN)) {
        status("This is your own draft, not the saved version. You can load that one under Save and share.");
    }
    if (data.totals.events === 0) {
        status(`This club has no events in ${data.year} yet. Pick another year, or add your own slides.`);
    }
}

init().catch((e) => {
    console.error(e);
    status("Wrapped failed to load: " + e.message);
});
