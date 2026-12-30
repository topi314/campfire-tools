// The state of the Wrapped editor: the project, the numbers of the club, the live preview, music, export and the
// version saved for the club. The components in components/wrapped/editor get it with useEditor.

import type { InjectionKey } from "vue";
import type {
  WrappedCandidate,
  WrappedCatalogEntry,
  WrappedCustomSlide,
  WrappedData,
  WrappedListLine,
  WrappedMemberStats,
  WrappedProject,
  WrappedSaved,
  WrappedSlide,
  WrappedTheme,
} from "~/types/wrapped";
import { clubWrappedURL } from "./engine/config.js";
import { download, exportStatus, exportVideo, Music, videoName } from "./engine/export.js";
import { loadLanguage } from "./engine/i18n.js";
import { iconColors, iconTheme } from "./engine/icon.js";
import { contrast, randomColors, randomTheme, trackFor } from "./engine/randomize.js";
import { Renderer } from "./engine/render.js";
import { buildSlides, catalog, CUSTOM_KINDS, listLine, MAX_LINES } from "./engine/slides.js";
import {
  addPhoto,
  cleanPhotos,
  dataURL,
  defaultProject,
  deletePhoto,
  exportProject,
  getMusic,
  getPhoto,
  hasProject,
  importProject,
  loadProject,
  MAX_EXCLUDED,
  MAX_MEMBERS,
  memberURL,
  photoIds,
  projectKey,
  saveProject,
  setMusic,
  withPlaces,
} from "./engine/store.js";
import { chosenLook, loadFont, lookFor, presetTheme } from "./engine/themes.js";
import { isMix, newSeed, TRANSITION_CHOICES } from "./engine/transitions.js";
import { zip } from "./zip";
import { clock, fetchJSON, fetchText, remember, remembered, scorePerson, useFormats } from "./playback";

export const MEMBER_RESULTS = 8;

// Text colors and what they are written on, for the hint in the color picker.
const TEXT_COLORS = ["title", "text", "muted", "highlight"];

// The dialog of a custom slide while it is open. added are the photos added in it, removed again on cancel.
export interface SlideDialog {
  id?: string;
  kind: WrappedCustomSlide["kind"];
  title: string;
  lines: WrappedListLine[];
  ranks: boolean;
  text: string;
  caption: string;
  photos: string[];
  added: string[];
}

type Undo = { project: WrappedProject } | { theme: WrappedTheme; music: WrappedProject["music"] };

export function createEditor(initial: WrappedData) {
  const toast = useToast();
  const confirm = useConfirm();

  const data = shallowRef<WrappedData>(initial);
  const clubID = initial.club.id;
  const year = initial.year;
  const key = projectKey(clubID, year);
  const savedURL = `${clubWrappedURL(clubID)}/saved?year=${year}`;
  // Remembers which saved version this browser had last, to tell about newer ones.
  const SEEN = `campfire-wrapped-seen:${key}`;
  const OWN_CLUB = `campfire-wrapped-own-club:${clubID}`;

  const music = new Music();
  const formats = useFormats();
  const photoURLs = shallowReactive(new Map<string, string>());
  const photoLoading = new Set<string>();

  const project = shallowRef<WrappedProject>(defaultProject());
  const entries = shallowRef<WrappedCatalogEntry[]>([]);
  const slides = shallowRef<WrappedSlide[]>([]);
  const canvas = shallowRef<HTMLCanvasElement | null>(null);
  // mini is the small preview on phones, set while it is showing.
  const mini = shallowRef<HTMLCanvasElement | null>(null);
  const ready = ref(false);

  let renderer: Renderer | null = null;
  let time = 0;
  const playing = ref(false);
  let playStart = 0;
  let playOffset = 0;
  // jumpedTo is the slide shown by the last jump, so playing starts at its beginning. -1 after playing.
  let jumpedTo = -1;
  // stopAt pauses the preview at this time, used to show a single transition.
  let stopAt = Infinity;
  const exporting = shallowRef<AbortController | null>(null);
  const progress = ref<number | null>(null);
  let drawQueued = false;
  let saveTimer: ReturnType<typeof setTimeout> | undefined;

  const status = ref("");
  const position = ref({ index: 0, count: 0, time: 0, duration: 0 });
  const musicStatus = ref("");
  const memberStatus = ref("");
  const excludedStatus = ref("");
  const calculating = ref(false);
  const savedStatus = ref("");
  const savedBusy = ref(false);

  // Looks and projects from before each roll or reset, so they can be brought back.
  const rolledFrom: Undo[] = [];
  const canUndo = ref(false);

  const dialog = shallowRef<SlideDialog | null>(null);

  // Images and photos

  function resolveImage(ref: string): string | null {
    if (!ref.startsWith("photo-")) {
      return ref;
    }
    const url = photoURLs.get(ref);
    if (url) {
      return url;
    }
    loadPhoto(ref);
    return null;
  }

  // loadPhoto makes a URL for a photo of the browser's storage, for the preview and the thumbnails.
  function loadPhoto(id: string) {
    if (photoURLs.has(id) || photoLoading.has(id)) {
      return;
    }
    photoLoading.add(id);
    getPhoto(id).then((blob) => {
      if (blob) {
        photoURLs.set(id, URL.createObjectURL(blob));
        requestDraw();
      }
    });
  }

  async function removePhotos(ids: (string | undefined)[]) {
    const used = new Set(photoIds(project.value));
    for (const id of ids) {
      if (id && !used.has(id)) {
        await deletePhoto(id);
        const url = photoURLs.get(id);
        if (url) {
          URL.revokeObjectURL(url);
          photoURLs.delete(id);
        }
        photoLoading.delete(id);
      }
    }
  }

  // Project state

  function save() {
    clearTimeout(saveTimer);
    saveTimer = setTimeout(
      () => saveProject(key, project.value).catch((e) => fail("Couldn't save your changes", e)),
      300,
    );
  }

  // update applies a change to the project, saves it and redraws everything that depends on it.
  function update(change?: ((p: WrappedProject) => void) | null) {
    if (!renderer) {
      return;
    }
    const p = project.value;
    change?.(p);
    const place = currentPlace();
    entries.value = catalog(data.value, p);
    p.order = entries.value.map((s) => s.id);
    renderer.setSlides(buildSlides(data.value, p), p.theme, p.seconds, p.transitionSpeed, p.seed);
    slides.value = renderer.slides;
    returnTo(place);
    loadLanguage(p.language).then((isNew) => {
      if (isNew) {
        update(null);
      }
    });
    loadFont(p.theme.font).then((isNew) => {
      if (isNew) {
        renderer?.refresh();
        requestDraw();
      }
    });
    triggerRef(project);
    renderPosition();
    requestDraw();
    save();
  }

  function fail(message: string, e: unknown) {
    console.error(e);
    toast.add({ title: message, description: errorMessage(e), color: "error", icon: "i-lucide-circle-alert" });
  }

  // Preview

  // currentPlace remembers which slide is showing. Two slides can share an id, so it also counts which one it is.
  function currentPlace() {
    const r = renderer!;
    const { index, local } = r.slideAt(time);
    const id = r.slides[index]?.id;
    const nth = r.slides.slice(0, index).filter((s) => s.id === id).length;
    return { id, nth, index, local, duration: r.duration };
  }

  // returnTo goes back to that slide after the slides changed, and keeps a running preview going.
  function returnTo({ id, nth, index, local, duration }: ReturnType<typeof currentPlace>) {
    const r = renderer!;
    const count = r.slides.length;
    const same = r.slides.flatMap((s, i) => (s.id === id ? [i] : []));
    const next = same.length ? same[Math.min(nth, same.length - 1)]! : Math.min(index, Math.max(count - 1, 0));
    time = next * project.value.seconds + Math.min(local, project.value.seconds - 0.01);
    if (jumpedTo >= 0) {
      jumpedTo = next;
    }
    if (!playing.value) {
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
    if (duration !== r.duration) {
      music.play(time, r.duration);
    }
  }

  // paint draws the current moment, also into the small preview when that is showing.
  function paint() {
    if (!renderer) {
      return;
    }
    renderer.drawFrame(time);
    if (mini.value) {
      mini.value.getContext("2d")?.drawImage(renderer.canvas, 0, 0, mini.value.width, mini.value.height);
    }
  }

  function requestDraw() {
    if (drawQueued || exporting.value) {
      return;
    }
    drawQueued = true;
    requestAnimationFrame(() => {
      drawQueued = false;
      if (!exporting.value) {
        paint();
      }
    });
  }

  function tick() {
    if (!playing.value || !renderer) {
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
    if (playing.value) {
      requestAnimationFrame(tick);
    }
  }

  function play() {
    if (!renderer || exporting.value || renderer.slides.length === 0) {
      return;
    }
    if (jumpedTo >= 0) {
      time = Math.min(jumpedTo, renderer.slides.length - 1) * project.value.seconds;
    } else if (time >= renderer.duration - 0.05) {
      time = 0;
    }
    jumpedTo = -1;
    playing.value = true;
    playOffset = time;
    playStart = performance.now();
    music.play(time, renderer.duration);
    requestAnimationFrame(tick);
  }

  function pause() {
    playing.value = false;
    stopAt = Infinity;
    music.stop();
  }

  const toggle = () => (playing.value ? pause() : play());

  // showTransition plays the change into a slide and stops once its content is in. A running preview goes on.
  function showTransition(index: number) {
    if (!renderer || index < 1 || index >= renderer.slides.length) {
      return;
    }
    const wasPlaying = playing.value;
    pause();
    jumpedTo = -1;
    time = index * project.value.seconds - 0.6;
    play();
    stopAt = wasPlaying ? Infinity : index * project.value.seconds + Math.min(2.8, project.value.seconds * 0.8);
  }

  // showNextTransition plays the transition into the next slide that doesn't have its own.
  function showNextTransition() {
    if (!renderer) {
      return;
    }
    const current = renderer.slideAt(time).index;
    const next = renderer.slides.findIndex((s, i) => i > current && !s.transition);
    showTransition(next > 0 ? next : renderer.slides.findIndex((s, i) => i > 0 && !s.transition));
  }

  // playReveal plays all slides of the members of the year.
  function playReveal() {
    if (!renderer) {
      return;
    }
    const index = renderer.slides.findIndex((s) => s.id === "member");
    if (index < 0) {
      return;
    }
    const wasPlaying = playing.value;
    pause();
    jumpedTo = -1;
    time = index * project.value.seconds;
    play();
    stopAt = wasPlaying ? Infinity : (renderer.slides.findLastIndex((s) => s.id === "member") + 1) * project.value.seconds - 0.1;
  }

  // seek shows a slide with its content fully in.
  function seek(index: number) {
    if (!renderer) {
      return;
    }
    const wasPlaying = playing.value;
    pause();
    const count = renderer.slides.length;
    index = Math.max(0, Math.min(index, count - 1));
    const seconds = project.value.seconds;
    // Members of the year are only announced at the end of their slides.
    const complete = ["place", "podium"].includes(renderer.slides[index]?.kind ?? "") ? seconds - 0.1 : Math.min(3.4, seconds * 0.8);
    time = index * seconds + complete;
    jumpedTo = index;
    renderPosition();
    requestDraw();
    if (wasPlaying) {
      play();
    }
  }

  // seekSlide shows the last slide with an id: member of the year is two slides, the last one is the reveal.
  function seekSlide(id: string) {
    const index = renderer?.slides.findLastIndex((s) => s.id === id) ?? -1;
    if (index >= 0 && !playing.value) {
      seek(index);
    }
  }

  const step = (by: number) => renderer && seek(renderer.slideAt(time).index + by);

  function renderPosition() {
    if (!renderer) {
      return;
    }
    position.value = { index: renderer.slideAt(time).index, count: renderer.slides.length, time, duration: renderer.duration };
  }

  const positionText = computed(() => {
    const { index, count, time: t, duration } = position.value;
    return count ? `${index + 1} / ${count} · ${clock(t)} / ${clock(duration)}` : "No slides";
  });
  const currentID = computed(() => (position.value.count ? slides.value[position.value.index]?.id : undefined));

  // Slide list

  function move(id: string, delta: number) {
    update((p) => {
      const order = [...p.order];
      const i = order.indexOf(id);
      const j = i + delta;
      if (i < 0 || j < 0 || j >= order.length) {
        return;
      }
      [order[i], order[j]] = [order[j]!, order[i]!];
      p.order = order;
    });
  }

  // drop puts a dragged slide before or after another one.
  function drop(dragged: string, target: string, after: boolean) {
    if (!dragged || dragged === target) {
      return;
    }
    update((p) => {
      const order = p.order.filter((id) => id !== dragged);
      order.splice(order.indexOf(target) + (after ? 1 : 0), 0, dragged);
      p.order = order;
    });
  }

  // defaultTransitionLabel names the transition a slide gets when it has none of its own.
  function defaultTransitionLabel(index: number) {
    const names: Record<string, string> = {
      ...Object.fromEntries(TRANSITION_CHOICES.flatMap(([, choices]) => choices)),
      spotlight: "Spotlight show",
    };
    const name = renderer ? names[renderer.transitionName(index)] : undefined;
    return name ? `Default (${name})` : "Default";
  }

  async function addSlidePhoto(id: string, kind: "headerPhotos" | "backgrounds", file: File) {
    try {
      const photo = await addPhoto(file);
      update((p) => {
        p[kind][id] = photo;
      });
    } catch (e) {
      fail("Couldn't add the photo", e);
    }
  }

  async function removeSlidePhoto(id: string, kind: "headerPhotos" | "backgrounds") {
    const photo = project.value[kind][id];
    update((p) => {
      delete p[kind][id];
    });
    await removePhotos([photo]);
  }

  async function deleteCustom(entry: WrappedCatalogEntry) {
    const ok = await confirm({ title: `Delete the slide "${entry.label}"?`, confirmLabel: "Delete", danger: true });
    if (!ok) {
      return;
    }
    const p = project.value;
    const removed = [...(p.custom[entry.id]?.photos || []), p.headerPhotos[entry.id]];
    update((p) => {
      delete p.custom[entry.id];
      delete p.headerPhotos[entry.id];
      delete p.transitions[entry.id];
      delete p.elements[entry.id];
      delete p.enabled[entry.id];
    });
    await removePhotos(removed);
  }

  // Custom slide dialog

  function openDialog(kind: WrappedCustomSlide["kind"], id?: string) {
    const custom = id ? project.value.custom[id] : undefined;
    const lines = (custom?.lines || []).map(listLine);
    dialog.value = {
      id,
      kind: custom?.kind ?? kind,
      title: custom?.title || "",
      lines: lines.length ? lines : [{ name: "", detail: "" }, { name: "", detail: "" }, { name: "", detail: "" }],
      ranks: custom ? custom.ranks !== false : true,
      text: custom?.text || "",
      caption: custom?.caption || "",
      photos: [...(custom?.photos || [])],
      added: [],
    };
    dialog.value.photos.forEach(loadPhoto);
  }

  async function addDialogPhotos(state: SlideDialog, files: File[]) {
    for (const file of files.slice(0, 4 - state.photos.length)) {
      try {
        const id = await addPhoto(file);
        state.photos.push(id);
        state.added.push(id);
        loadPhoto(id);
      } catch (e) {
        fail("Couldn't add the photo", e);
      }
    }
  }

  async function closeDialog(state: SlideDialog | null, saveIt: boolean) {
    dialog.value = null;
    if (!state) {
      return;
    }
    if (!saveIt) {
      await removePhotos(state.added);
      return;
    }
    const id = state.id || `custom-${crypto.randomUUID()}`;
    const old = project.value.custom[id];
    update((p) => {
      p.custom[id] = {
        kind: state.kind,
        title: state.title.trim(),
        lines: state.lines
          .map((line) => ({ name: line.name.trim(), detail: line.detail.trim() }))
          .filter((line) => line.name)
          .slice(0, MAX_LINES),
        ranks: state.ranks,
        text: state.text.trim(),
        caption: state.caption.trim(),
        photos: [...state.photos],
      };
      p.enabled[id] = true;
    });
    await removePhotos([...(old?.photos || []), ...state.added]);
    const index = renderer?.slides.findIndex((s) => s.id === id) ?? -1;
    if (index >= 0) {
      seek(index);
    }
  }

  // Member of the year

  const memberRank = (c: WrappedCandidate) => 1 + data.value.candidates.findIndex((other) => other.checkIns === c.checkIns);

  function searchPeople(people: WrappedCandidate[], query: string) {
    query = query.trim().toLowerCase();
    if (!query) {
      return people.slice(0, MEMBER_RESULTS);
    }
    return people
      .map((c) => ({ c, score: scorePerson(query, c.name.toLowerCase(), (c.username || "").toLowerCase()) }))
      .filter((r) => r.score >= 0)
      .sort((a, b) => b.score - a.score || b.c.checkIns - a.c.checkIns)
      .slice(0, MEMBER_RESULTS)
      .map((r) => r.c);
  }

  // loadMembers fetches the stats of the picked trainers. Without a pick the slide stays unavailable.
  async function loadMembers() {
    const ids = [...project.value.member.ids];
    data.value.members = [];
    if (!ids.length) {
      memberStatus.value = "";
      update(null);
      return;
    }
    memberStatus.value = "Loading stats…";
    const results = await Promise.allSettled(ids.map((id) => fetchJSON<WrappedMemberStats>(memberURL(clubID, data.value, id))));
    if (ids.join() !== project.value.member.ids.join()) {
      return; // Others were picked in the meantime.
    }
    data.value.members = results.flatMap((result) => (result.status === "fulfilled" ? [result.value] : []));
    const failed = results.find((result): result is PromiseRejectedResult => result.status === "rejected");
    const names = data.value.members.map((m) => m.displayName);
    memberStatus.value = failed
      ? `Couldn't load a trainer: ${errorMessage(failed.reason)}`
      : names.length > 1
        ? `${names.slice(0, -1).join(", ")} and ${names.at(-1)} share the podium at the end of the video.`
        : `${names[0]} gets announced at the end of the video.`;
    update(null);
  }

  function showMember() {
    const index = renderer?.slides.findLastIndex((s) => s.id === "member") ?? -1;
    if (index >= 0) {
      seek(index);
    }
  }

  // setMembers picks the members of the year, the winner first.
  async function setMembers(ids: string[], places = project.value.member.places) {
    update((p) => {
      [p.member.ids, p.member.places] = withPlaces(ids.slice(0, MAX_MEMBERS), places);
      if (ids.length) {
        p.enabled.member = true;
      }
    });
    await loadMembers();
    showMember();
  }

  // moveMemberUp trades places with the one above, so that it also works between two different ones.
  function moveMemberUp(place: number) {
    const { ids, places } = project.value.member;
    const id = ids[place]!;
    const above = ids[place - 1]!;
    setMembers(
      ids.map((other, i) => (i === place ? above : i === place - 1 ? id : other)),
      { ...places, [id]: places[above]!, [above]: places[id]! },
    );
  }

  function setMemberPlace(id: string, place: number) {
    update((p) => {
      [p.member.ids, p.member.places] = withPlaces(p.member.ids, { ...p.member.places, [id]: place });
    });
    showMember();
  }

  // Trainers who are left out, like second accounts. They count nowhere, so the server has to calculate again.

  // What the current numbers are made of. The page starts with events by Community Ambassadors and everyone.
  const countedWhat = () => [project.value.onlyCA, ...project.value.excluded.map((m) => m.id).sort()].join();
  let counted = "true";

  // loadData gets the numbers again when other events or trainers count than before.
  async function loadData(): Promise<void> {
    const wanted = countedWhat();
    if (wanted === counted) {
      return;
    }
    excludedStatus.value = "";
    calculating.value = true;
    let fresh: WrappedData;
    try {
      fresh = await fetchJSON<WrappedData>(dataURL(clubID, year, project.value));
    } catch (e) {
      excludedStatus.value = `Couldn't calculate it again: ${errorMessage(e)}`;
      calculating.value = false;
      throw e;
    }
    if (wanted !== countedWhat()) {
      return loadData(); // Something else was changed in the meantime.
    }
    calculating.value = false;
    const otherEvents = data.value.onlyCA !== fresh.onlyCA;
    counted = wanted;
    Object.assign(data.value, fresh, { members: data.value.members });
    triggerRef(data);
    update(null);
    if (otherEvents) {
      // The stats of the member of the year come from the same events.
      await loadMembers();
    }
  }

  // onlyCAInfo tells how many events count.
  const onlyCAInfo = computed(() => {
    const { caEvents, allEvents, year: y } = data.value;
    if (calculating.value) {
      return "Calculating…";
    }
    if (!allEvents) {
      return "";
    }
    return caEvents ? `${caEvents} of ${allEvents} ${allEvents === 1 ? "event" : "events"} in ${y}` : `No such events in ${y}, so all ${allEvents} count.`;
  });
  // Without such events the server counts all of them.
  const onlyCADisabled = computed(() => data.value.allEvents > 0 && data.value.caEvents === 0);

  function setOnlyCA(value: boolean) {
    project.value.onlyCA = value;
    triggerRef(project);
    save();
    // The line below already tells when it failed.
    loadData().catch(() => {});
  }

  async function setExcluded(excluded: WrappedProject["excluded"]) {
    if (excluded.length > MAX_EXCLUDED) {
      excludedStatus.value = `You can leave out up to ${MAX_EXCLUDED} trainers.`;
      return;
    }
    const isMember = excluded.some((m) => project.value.member.ids.includes(m.id));
    update((p) => {
      p.excluded = excluded;
      if (isMember) {
        p.member.ids = p.member.ids.filter((id) => !excluded.some((m) => m.id === id));
      }
    });
    if (isMember) {
      loadMembers();
    }
    // The status already tells when it failed.
    await loadData().catch(() => {});
  }

  // Theme

  function setLook(theme: WrappedTheme, track: WrappedProject["music"]) {
    const newTrack = track.source !== project.value.music.source || track.track !== project.value.music.track;
    update((p) => {
      p.theme = theme;
      p.music = track;
    });
    if (newTrack) {
      loadMusic();
    }
    canUndo.value = rolledFrom.length > 0;
  }

  function roll(next: (theme: WrappedTheme) => WrappedTheme, withMusic: boolean) {
    const p = project.value;
    rolledFrom.push(structuredClone({ theme: p.theme, music: p.music }));
    const theme = next(p.theme);
    // A track someone picked from their own device stays.
    const keep = !withMusic || p.music.source === "custom";
    setLook(theme, keep ? p.music : { source: "track", track: trackFor(theme.design) });
  }

  const surprise = () => roll(randomTheme, true);
  const randomizeColors = () => roll(randomColors, false);

  // matchIcon changes the colors of a theme to those of the club's icon. Without a usable icon it stays as it is.
  async function matchIcon(theme: WrappedTheme) {
    try {
      const colors = data.value.club.avatarURL && (await iconColors(data.value.club.avatarURL));
      return colors ? iconTheme(theme, colors) : theme;
    } catch (e) {
      console.info("Couldn't read the club's icon", e);
      return theme;
    }
  }

  // defaultLook is what a new project starts with: the standard design and music, in the colors of the club's icon.
  async function defaultLook() {
    const { theme, music: track } = defaultProject();
    return { theme: await matchIcon(theme), track };
  }

  // resetAll starts over: look, music, slides, photos, member of the year and all other settings. Photos stay in
  // the browser until the next visit, so it can be undone.
  async function resetAll() {
    const own = Object.keys(project.value.custom).length;
    const photos = photoIds(project.value).length;
    if (own || photos) {
      const parts = [own && (own === 1 ? "custom slide" : `${own} custom slides`), photos && (photos === 1 ? "photo" : `${photos} photos`)];
      const ok = await confirm({
        title: "Reset everything to the default?",
        description: `This also removes your ${parts.filter(Boolean).join(" and ")}. Undo brings them back until you leave the page.`,
        confirmLabel: "Reset",
        danger: true,
      });
      if (!ok) {
        return;
      }
    }
    const { theme, track } = await defaultLook();
    rolledFrom.push({ project: structuredClone(project.value) });
    project.value = { ...defaultProject(), theme, music: track, excluded: project.value.excluded };
    refreshAll();
    toast.add({ title: "Everything is back to the default", description: "Undo brings your version back.", icon: "i-lucide-rotate-ccw" });
  }

  // resetSlides brings back the default selection and order. Own slides, photos and all other settings stay.
  function resetSlides() {
    rolledFrom.push({ project: structuredClone(project.value) });
    project.value.order = [];
    project.value.enabled = {};
    refreshAll();
    toast.add({ title: "The default slides are back", description: "Undo under Design brings your selection back.", icon: "i-lucide-rotate-ccw" });
  }

  function undo() {
    const last = rolledFrom.pop();
    if (!last) {
      return;
    }
    if ("project" in last) {
      project.value = last.project;
      refreshAll();
      return;
    }
    setLook(last.theme, last.music);
  }

  function selectDesign(design: string) {
    update((p) => {
      p.theme = { ...presetTheme(design), ...lookFor(design, p.theme) } as WrappedTheme;
    });
  }

  function selectPreset(preset: string) {
    update((p) => {
      p.theme = { ...presetTheme(p.theme.design, preset), font: p.theme.font, ...chosenLook(p.theme) } as WrappedTheme;
    });
  }

  function setTheme(k: string, value: string | boolean) {
    update((p) => {
      p.theme[k] = value;
    });
    if (k === "logo") {
      const index = renderer?.slides.findIndex((s) => s.kind === "intro") ?? -1;
      if (index >= 0) {
        seek(index);
      }
    }
    if (k === "intro") {
      seek(0);
    }
    if (k === "transition") {
      showNextTransition();
    }
  }

  function shuffle() {
    update((p) => {
      p.seed = newSeed();
    });
    showNextTransition();
  }

  // colorNote warns about colors that are hard to read.
  function colorNote(k: string, color: string) {
    const theme = { ...project.value.theme, [k]: color };
    const surface = ["glow", "passport"].includes(theme.design) ? "background" : "panel";
    if (TEXT_COLORS.includes(k) && contrast(color, String(theme[surface])) < 3) {
      return "This is hard to read on its background.";
    }
    if (k === surface && TEXT_COLORS.some((text) => contrast(String(theme[text]), color) < 3)) {
      return "Some texts are hard to read on this.";
    }
    return "";
  }

  // beginColor remembers the look before a color is changed, endColor makes the change one step to undo.
  const beginColor = () => structuredClone({ theme: project.value.theme, music: project.value.music });
  function endColor(before: ReturnType<typeof beginColor>, changed: boolean) {
    if (changed) {
      rolledFrom.push(before);
      setLook(project.value.theme, project.value.music);
    }
  }

  // Music

  // musicReady resolves once the picked track is loaded, so an export never starts without it.
  let musicReady: Promise<void> = Promise.resolve();

  function loadMusic() {
    musicReady = loadTrack();
    return musicReady;
  }

  async function loadTrack() {
    const picked = project.value.music;
    const tracks = data.value.music;
    try {
      if (picked.source === "track" && tracks.some((t) => t.url === picked.track)) {
        musicStatus.value = "Loading track…";
        await music.load(picked.track, picked.track);
      } else if (picked.source === "custom") {
        const file = await getMusic(key);
        if (!file) {
          await music.load(null, null);
          musicStatus.value = "Pick an audio file from your device.";
          return;
        }
        musicStatus.value = "Loading track…";
        await music.load(`custom:${file.name}:${file.size}`, file);
      } else {
        await music.load(null, null);
        musicStatus.value = "The video will be silent.";
        return;
      }
      if (project.value.music !== picked || !music.buffer) {
        return; // Another track was picked while this one was loading.
      }
      const d = music.buffer.duration;
      musicStatus.value = `Track ready (${clock(d, true)}).${d < (renderer?.duration ?? 0) ? " It loops to fill the video." : " It fades out at the end."}`;
    } catch (e) {
      if (project.value.music !== picked) {
        return;
      }
      await music.load(null, null);
      musicStatus.value = `Couldn't play this track: ${errorMessage(e)}`;
    } finally {
      // A running preview keeps going and switches to the new track.
      if (playing.value && project.value.music === picked && renderer) {
        music.play(time, renderer.duration);
      }
    }
  }

  function setTrack(value: string) {
    project.value.music = value.startsWith("track:") ? { source: "track", track: value.slice(6) } : { source: value as "none" | "custom", track: "" };
    triggerRef(project);
    save();
    loadMusic();
  }

  async function setMusicFile(file: File) {
    await setMusic(key, file);
    await loadMusic();
  }

  // Export

  async function startExport() {
    if (exporting.value) {
      exporting.value.abort();
      return;
    }
    if (!renderer || renderer.slides.length === 0) {
      status.value = "Tick at least one slide first.";
      return;
    }
    pause();
    exporting.value = new AbortController();
    progress.value = 0;
    status.value = "Getting ready…";
    try {
      await Promise.all([loadFont(project.value.theme.font), musicReady, loadData()]);
      renderer.refresh();
      const result = await exportVideo(renderer, music, {
        signal: exporting.value.signal,
        format: formats.format.value,
        onStart: (realTime) => {
          status.value = exportStatus(realTime);
        },
        onProgress: (p) => {
          progress.value = p;
        },
        onFinishing: () => {
          progress.value = 1;
          status.value = "Finishing the file…";
        },
      });
      if (result) {
        download(result.blob, `${fileName()}.${result.ext}`);
        status.value = `Done! It was downloaded as ${fileName()}.${result.ext} (${(result.blob.size / 1024 / 1024).toFixed(1)} MB).`;
        toast.add({ title: "Your video is ready", description: `Downloaded as ${fileName()}.${result.ext}`, color: "success", icon: "i-lucide-check" });
      } else {
        status.value = "Export canceled.";
      }
    } catch (e) {
      status.value = `Export failed: ${errorMessage(e)}`;
      fail("Export failed", e);
    } finally {
      exporting.value = null;
      progress.value = null;
      requestDraw();
    }
  }

  function downloadPNG() {
    if (!renderer) {
      return;
    }
    paint();
    const { index } = renderer.slideAt(time);
    renderer.canvas.toBlob((blob) => blob && download(blob, `${fileName()}-slide-${index + 1}.png`), "image/png");
  }

  // downloadAllPNGs saves every slide as a picture of its last moment, when everything has moved in, in one ZIP.
  const savingSlides = ref(false);
  async function downloadAllPNGs() {
    if (!renderer || savingSlides.value || exporting.value || renderer.slides.length === 0) {
      return;
    }
    savingSlides.value = true;
    try {
      await renderer.preload();
      const digits = String(renderer.slides.length).length;
      const files: { name: string; blob: Blob }[] = [];
      for (let i = 0; i < renderer.slides.length; i++) {
        renderer.drawFrame(i * renderer.seconds + renderer.endOf(i));
        const blob = await new Promise<Blob | null>((resolve) => renderer!.canvas.toBlob(resolve, "image/png"));
        if (blob) {
          files.push({ name: `${fileName()}-slide-${String(i + 1).padStart(digits, "0")}.png`, blob });
        }
      }
      download(await zip(files), `${fileName()}-slides.zip`);
      toast.add({ title: "Slides downloaded", description: `${files.length} pictures in ${fileName()}-slides.zip`, color: "success", icon: "i-lucide-check" });
    } catch (e) {
      fail("Couldn't save the slides", e);
    } finally {
      savingSlides.value = false;
      requestDraw();
    }
  }

  function fileName() {
    return videoName(project.value.clubName || data.value.club.name, year);
  }

  // The version on the server. There is one per club and year, shared by everyone with access to the tracker.

  const savedBy = (saved: WrappedSaved) => (saved.mine ? "you" : saved.savedBy);
  // seenVersion changes when the browser had another saved version, to tell about newer ones.
  const seenVersion = ref(remembered(SEEN));
  function seen(version: number) {
    remember(SEEN, String(version));
    seenVersion.value = String(version);
  }

  const savedInfo = computed(() => {
    const { saved } = data.value;
    if (!saved) {
      return `Nothing is saved for ${data.value.club.name} ${year} yet.`;
    }
    const when = new Date(saved.savedAt).toLocaleString("en-US", { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" });
    const newer = String(saved.version) !== seenVersion.value ? " Your draft here is a different one." : "";
    return `Last saved by ${savedBy(saved)} on ${when}.${newer}`;
  });

  // poster returns a small picture of the finished first slide.
  async function poster() {
    const small = document.createElement("canvas");
    small.width = 360;
    small.height = 640;
    const ctx = small.getContext("2d")!;
    ctx.imageSmoothingQuality = "high";
    await renderer!.preload();
    // The video opens with its finished first slide.
    renderer!.drawFrame(0);
    ctx.drawImage(renderer!.canvas, 0, 0, small.width, small.height);
    paint();
    return small.toDataURL("image/jpeg", 0.85);
  }

  // confirmSave asks before the first save of a club, and whenever it would replace somebody else's version.
  async function confirmSave() {
    const { saved, club } = data.value;
    const others = saved && !saved.mine;
    if (!others && remembered(OWN_CLUB)) {
      return true;
    }
    const ok = await confirm({
      title: others ? `Replace ${saved.savedBy}'s version?` : `Is ${club.name} your club?`,
      description:
        (others
          ? `${saved.savedBy} already saved a Wrapped for ${club.name} ${year}. Saving yours deletes it for everyone.`
          : `This saves your Wrapped for ${club.name} ${year}, with all texts and photos.`) +
        " Please only do this for your own club. Every club has just one Wrapped per year, and everyone with access to the tracker can watch it.",
      confirmLabel: others ? "Replace it" : "Yes, save it",
      danger: !!others,
    });
    if (ok) {
      remember(OWN_CLUB, "yes");
    }
    return ok;
  }

  async function saveForClub() {
    if (exporting.value || !renderer || renderer.slides.length === 0) {
      savedStatus.value = exporting.value ? "Wait until the video is done." : "Tick at least one slide first.";
      return;
    }
    if (!(await confirmSave())) {
      return;
    }
    savedBusy.value = true;
    savedStatus.value = "Saving…";
    try {
      await loadData();
      const body = await exportProject(project.value, { poster: await poster() });
      let conflict = false;
      try {
        data.value.saved = await $fetch<WrappedSaved>(savedURL, {
          method: "PUT",
          query: { version: data.value.saved?.version ?? 0 },
          headers: { "Content-Type": "application/json" },
          body,
          credentials: "same-origin",
        });
      } catch (e) {
        if (errorStatus(e) !== 409) {
          throw e;
        }
        // Somebody else saved in the meantime, the answer is their version.
        data.value.saved = (e as { data: WrappedSaved }).data;
        conflict = true;
      }
      triggerRef(data);
      if (conflict) {
        savedStatus.value = `Not saved: ${savedBy(data.value.saved!)} saved another version in the meantime. Load it, or save again to replace it.`;
        toast.add({ title: "Not saved", description: savedStatus.value, color: "warning", icon: "i-lucide-triangle-alert" });
        return;
      }
      seen(data.value.saved!.version);
      savedStatus.value =
        "Saved for the club." + (project.value.music.source === "custom" ? " Your own music file isn't included, others will watch it without sound." : "");
      toast.add({ title: "Saved for the club", description: "Everyone with access to the tracker can watch it now.", color: "success", icon: "i-lucide-check" });
    } catch (e) {
      savedStatus.value = `Couldn't save it: ${errorMessage(e)}`;
      fail("Couldn't save it", e);
    } finally {
      savedBusy.value = false;
    }
  }

  // loadSaved replaces the draft with the saved version. Undo brings the draft back.
  async function loadSaved() {
    const before = structuredClone(project.value);
    savedBusy.value = true;
    savedStatus.value = "Loading the saved version…";
    try {
      project.value = await importProject(await fetchText(savedURL));
      await saveProject(key, project.value);
      rolledFrom.push({ project: before });
      if (data.value.saved) {
        seen(data.value.saved.version);
      }
      refreshAll();
      savedStatus.value = "This is the saved version. Undo under Design brings your draft back.";
    } catch (e) {
      savedStatus.value = `Couldn't load the saved version: ${errorMessage(e)}`;
    } finally {
      savedBusy.value = false;
    }
  }

  async function removeSaved() {
    const { saved, club } = data.value;
    if (!saved) {
      return;
    }
    const ok = await confirm({
      title: `Remove the saved Wrapped of ${club.name} ${year}?`,
      description: `It is removed for everyone.${saved.mine ? "" : ` It was saved by ${saved.savedBy}.`} Your draft in this browser stays.`,
      confirmLabel: "Remove",
      danger: true,
    });
    if (!ok) {
      return;
    }
    try {
      await $fetch(savedURL, { method: "DELETE", credentials: "same-origin" });
      data.value.saved = null;
      triggerRef(data);
      savedStatus.value = "The saved version is removed.";
    } catch (e) {
      savedStatus.value = `Couldn't remove it: ${errorMessage(e)}`;
      fail("Couldn't remove it", e);
    }
  }

  async function exportProjectFile() {
    const json = await exportProject(project.value);
    download(new Blob([json], { type: "application/json" }), `${fileName()}-project.json`);
  }

  async function importProjectFile(file: File) {
    try {
      project.value = await importProject(await file.text());
      rolledFrom.length = 0;
      await saveProject(key, project.value);
      refreshAll();
      toast.add({ title: "Project imported", color: "success", icon: "i-lucide-check" });
    } catch (e) {
      fail("Couldn't import the project", e);
    }
  }

  // Setup

  function refreshAll() {
    canUndo.value = rolledFrom.length > 0;
    update(null);
    loadMusic();
    loadMembers();
    loadData().catch(() => {});
  }

  async function init() {
    if (!canvas.value) {
      throw new Error("The preview is missing");
    }
    renderer = new Renderer(canvas.value, { resolveImage, onImageLoad: requestDraw });
    // Photos of slides that were deleted or reset on an earlier visit.
    cleanPhotos().catch((e) => console.info("Couldn't clean up old photos", e));
    const isNew = !(await hasProject(key));
    let p = await loadProject(key);
    if (isNew) {
      p.theme = (await defaultLook()).theme;
      // Continue with what is saved for the club.
      if (data.value.saved) {
        try {
          p = await importProject(await fetchText(savedURL));
          seen(data.value.saved.version);
        } catch (e) {
          status.value = `Couldn't load the saved version: ${errorMessage(e)}`;
        }
      }
    }
    project.value = p;
    await loadFont(p.theme.font);
    refreshAll();
    seek(0);
    ready.value = true;
    await formats.detect(renderer.canvas);
    if (data.value.saved && !isNew && String(data.value.saved.version) !== remembered(SEEN)) {
      status.value = "This is your own draft, not the saved version. You can load that one under Share.";
    }
    if (data.value.totals.events === 0) {
      status.value = `This club has no events in ${year} yet. Pick another year, or add your own slides.`;
    }
  }

  function dispose() {
    exporting.value?.abort();
    pause();
    clearTimeout(saveTimer);
    // The last change is saved right away.
    if (ready.value) {
      saveProject(key, project.value).catch(() => {});
    }
    music.dispose();
    photoURLs.forEach((url) => URL.revokeObjectURL(url));
  }

  return {
    // state
    data,
    project,
    entries,
    slides,
    canvas,
    mini,
    ready,
    playing,
    exporting,
    progress,
    status,
    position,
    positionText,
    currentID,
    musicStatus,
    memberStatus,
    excludedStatus,
    calculating,
    savedStatus,
    savedBusy,
    savedInfo,
    canUndo,
    dialog,
    photoURLs,
    music,
    formats,
    onlyCAInfo,
    onlyCADisabled,
    // actions
    init,
    dispose,
    update,
    loadPhoto,
    requestDraw,
    play,
    pause,
    toggle,
    seek,
    seekSlide,
    step,
    showTransition,
    showNextTransition,
    playReveal,
    showMember,
    move,
    drop,
    defaultTransitionLabel,
    addSlidePhoto,
    removeSlidePhoto,
    deleteCustom,
    openDialog,
    addDialogPhotos,
    closeDialog,
    memberRank,
    searchPeople,
    setMembers,
    moveMemberUp,
    setMemberPlace,
    setOnlyCA,
    setExcluded,
    surprise,
    randomizeColors,
    resetAll,
    resetSlides,
    undo,
    selectDesign,
    selectPreset,
    setTheme,
    shuffle,
    colorNote,
    beginColor,
    endColor,
    setTrack,
    setMusicFile,
    startExport,
    downloadPNG,
    downloadAllPNGs,
    savingSlides,
    saveForClub,
    loadSaved,
    removeSaved,
    exportProjectFile,
    importProjectFile,
    isMix,
    CUSTOM_KINDS,
  };
}

export type Editor = ReturnType<typeof createEditor>;

export const EDITOR: InjectionKey<Editor> = Symbol("wrapped-editor");

// useEditor returns the editor of the page, for the parts of the editor.
export function useEditor(): Editor {
  const editor = inject(EDITOR);
  if (!editor) {
    throw new Error("useEditor needs the Wrapped editor");
  }
  return editor;
}
