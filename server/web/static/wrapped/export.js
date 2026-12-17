// Video export and music playback for Wrapped.

import {encodeGIF} from "./gif.js";
import {encodeMP4, supportsMP4} from "./mp4.js";
import {makeSeekable} from "./webm.js";

const FADE_OUT = 2.5;
const FPS = 30;

// How long the recorder may take to finish the file after the last frame, without writing any data.
const FINISH_TIMEOUT = 20_000;

// What the browser can record: container, video codec, audio codec, file extension.
const RECORDINGS = [
    ["video/mp4", "avc1.640028", "mp4a.40.2", "mp4"],
    ["video/mp4", "avc1.42E01E", "mp4a.40.2", "mp4"],
    ["video/webm", "vp9", "opus", "webm"],
    ["video/webm", "vp8", "opus", "webm"],
];

// The formats to choose from.
const FORMATS = {
    mp4: "MP4 video (plays everywhere)",
    gif: "GIF (no sound, lower quality)",
    webm: "WebM video",
};
const FORMAT = "campfire-wrapped-format";

const canRecord = (ext) => "captureStream" in HTMLCanvasElement.prototype && !!pickMimeType(ext);

// exportStatus is what to tell while a video is created.
export function exportStatus(realTime) {
    return realTime ? "Recording in real time… keep this tab open and visible until it's done." : "Creating the file… you can do something else meanwhile.";
}

// bindFormat fills a select with the formats this browser can create and remembers the choice.
export async function bindFormat(select, canvas) {
    const mp4 = (await supportsMP4(canvas)) || canRecord("mp4");
    const usable = {mp4, gif: true, webm: canRecord("webm")};
    select.replaceChildren(...Object.entries(FORMATS).filter(([key]) => usable[key]).map(([key, label]) => new Option(label, key)));
    try {
        const last = localStorage.getItem(FORMAT);
        if (usable[last]) {
            select.value = last;
        }
    } catch {
        // Without storage it starts with the first one.
    }
    select.addEventListener("change", () => {
        try {
            localStorage.setItem(FORMAT, select.value);
        } catch {
            // It still counts for now.
        }
    });
}

// videoName returns the file name for a club's Wrapped, without its extension.
export function videoName(clubName, year) {
    const name = (clubName || "club").toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "");
    return `${name || "club"}-wrapped-${year}`;
}

// download saves a blob as a file.
export function download(blob, name) {
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = name;
    document.body.append(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 60_000);
}

// pickMimeType returns the best recording with a file extension. The audio codec is only named when there is audio:
// Firefox waits forever for an audio track when the format lists one and the stream has none.
function pickMimeType(wanted, hasAudio = false) {
    if (typeof MediaRecorder === "undefined") {
        return null;
    }
    for (const [container, video, audio, ext] of RECORDINGS) {
        if (ext !== wanted) {
            continue;
        }
        const type = `${container};codecs=${hasAudio ? `${video},${audio}` : video}`;
        if (MediaRecorder.isTypeSupported(type)) {
            return {type, ext};
        }
    }
    return null;
}

// Music decodes a track once and plays it through Web Audio, for the preview and the export.
export class Music {
    constructor() {
        this.ctx = null;
        this.buffer = null;
        this.key = null;
        this.source = null;
        this.volume = 1;
        this.speakers = null;
        // Browsers only allow sound after a press. Some, like Safari, want it to be turned on during the press itself,
        // and the music may still be loading then.
        for (const type of ["click", "touchend", "keydown"]) {
            document.addEventListener(type, () => this.wake(), {capture: true, passive: true});
        }
        document.addEventListener("visibilitychange", () => {
            if (!document.hidden && this.source) {
                this.wake();
            }
        });
    }

    // wake turns the sound on, also after a call or another app took it away.
    async wake() {
        const ctx = this.audioContext();
        if (ctx.state !== "running") {
            // Not allowed yet. The next press tries again.
            await ctx.resume().catch(() => {});
        }
    }

    audioContext() {
        if (!this.ctx) {
            // Without this an iPhone on silent doesn't play the music.
            if (navigator.audioSession) {
                navigator.audioSession.type = "playback";
            }
            this.ctx = new AudioContext();
            this.speakers = this.ctx.createGain();
            this.speakers.connect(this.ctx.destination);
            this.setVolume(this.volume);
        }
        return this.ctx;
    }

    // setVolume changes how loud you hear the music, from 0 to 1. Exported videos always have the full volume.
    setVolume(volume) {
        this.volume = volume;
        if (this.speakers) {
            // Squared, because that is closer to how loud it feels. A short ramp avoids clicks.
            this.speakers.gain.setTargetAtTime(volume ** 2, this.ctx.currentTime, 0.02);
        }
    }

    // load decodes a track from a URL or a Blob. key identifies it so the same track is decoded once.
    // When another track is asked for in the meantime, the slower one is dropped.
    async load(key, source) {
        this.wanted = key;
        if (!source) {
            this.buffer = null;
            this.key = null;
            return;
        }
        if (this.key === key && this.buffer) {
            return;
        }
        const data = source instanceof Blob ? await source.arrayBuffer() : await (await fetch(source)).arrayBuffer();
        const buffer = await new OfflineAudioContext(2, 1, 48000).decodeAudioData(data);
        if (this.wanted === key) {
            this.buffer = buffer;
            this.key = key;
        }
    }

    // play starts the track at offset seconds and fades it out at the end of a video of duration seconds.
    play(offset, duration, destination) {
        this.stop();
        if (!this.buffer) {
            return;
        }
        const ctx = this.audioContext();
        const source = ctx.createBufferSource();
        source.buffer = this.buffer;
        source.loop = this.buffer.duration < duration;
        const gain = ctx.createGain();
        const now = ctx.currentTime;
        const remaining = Math.max(duration - offset, 0);
        const fadeStart = Math.max(remaining - FADE_OUT, 0);
        gain.gain.setValueAtTime(1, now);
        gain.gain.setValueAtTime(1, now + fadeStart);
        gain.gain.linearRampToValueAtTime(0, now + remaining);
        source.connect(gain);
        gain.connect(this.speakers);
        // An export also records it, so you hear what goes into the video.
        if (destination) {
            gain.connect(destination);
        }
        source.start(now, offset % this.buffer.duration);
        source.stop(now + remaining + 0.05);
        this.source = source;
        if (ctx.state !== "running") {
            // Its clock stands still until the sound is on, so the music has to catch up with the slides.
            const asked = performance.now();
            const catchUp = () => {
                if (ctx.state !== "running") {
                    return;
                }
                ctx.removeEventListener("statechange", catchUp);
                const late = (performance.now() - asked) / 1000;
                if (this.source === source && late > 0.1) {
                    this.play(offset + late, duration, destination);
                }
            };
            ctx.addEventListener("statechange", catchUp);
            this.wake();
        }
    }

    // render returns the music for a whole video as an AudioBuffer with 48 kHz, null without music.
    async render(duration) {
        if (!this.buffer) {
            return null;
        }
        const ctx = new OfflineAudioContext(2, Math.ceil(duration * 48000), 48000);
        const source = ctx.createBufferSource();
        source.buffer = this.buffer;
        source.loop = this.buffer.duration < duration;
        const gain = ctx.createGain();
        gain.gain.setValueAtTime(1, 0);
        gain.gain.setValueAtTime(1, Math.max(duration - FADE_OUT, 0));
        gain.gain.linearRampToValueAtTime(0, duration);
        source.connect(gain);
        gain.connect(ctx.destination);
        source.start(0);
        return ctx.startRendering();
    }

    stop() {
        if (this.source) {
            try {
                this.source.stop();
            } catch (e) {
                // Already stopped.
            }
            this.source = null;
        }
    }
}

const VOLUME = "campfire-wrapped-volume";

// bindVolume connects a slider from 0 to 100 and the button in front of it, which mutes, with the music. The volume is
// remembered for the next visit.
export function bindVolume(music, slider) {
    const icon = slider.previousElementSibling;
    const apply = () => {
        const volume = Number(slider.value) / 100;
        music.setVolume(volume);
        icon.textContent = volume === 0 ? "🔇" : volume < 0.5 ? "🔉" : "🔊";
        const label = volume === 0 ? "Unmute" : "Mute";
        icon.title = label;
        icon.setAttribute("aria-label", label);
        if (volume > 0) {
            loud = slider.value;
        }
    };
    // What it goes back to after it was muted.
    let loud = 100;
    try {
        slider.value = localStorage.getItem(VOLUME) ?? 100;
    } catch {
        // Without storage it starts at full volume.
    }
    apply();
    const change = () => {
        apply();
        try {
            localStorage.setItem(VOLUME, slider.value);
        } catch {
            // It still works until the page is closed.
        }
    };
    slider.addEventListener("input", change);
    icon.addEventListener("click", () => {
        slider.value = Number(slider.value) ? 0 : loud;
        change();
    });
}

// exportVideo creates a video of the slides and returns it as a Blob with its file extension, null when it was
// canceled. onStart tells whether it runs in real time, then the tab has to stay visible.
export async function exportVideo(renderer, music, {format = "mp4", onStart, ...options} = {}) {
    await renderer.preload();
    if (format === "gif") {
        onStart?.(false);
        const blob = await encodeGIF(renderer, options);
        return blob && {blob, ext: "gif"};
    }
    if (format === "mp4" && (await supportsMP4(renderer.canvas))) {
        onStart?.(false);
        try {
            const blob = await encodeMP4(renderer, await music.render(renderer.duration), options);
            return blob && {blob, ext: "mp4"};
        } catch (e) {
            if (!canRecord("mp4")) {
                throw e;
            }
            console.info("Couldn't encode the MP4, recording it instead", e);
        }
    }
    onStart?.(true);
    return record(renderer, music, format, options);
}

// record lets the browser record the slides while they play.
async function record(renderer, music, format, {onProgress, onFinishing, signal}) {
    const mime = pickMimeType(format, !!music.buffer);
    if (!mime) {
        throw new Error("This browser can't record videos. Try a current Chrome, Edge, Firefox or Safari.");
    }

    const duration = renderer.duration;
    renderer.drawFrame(0);

    const stream = renderer.canvas.captureStream(FPS);
    let destination = null;
    if (music.buffer) {
        destination = music.audioContext().createMediaStreamDestination();
        destination.stream.getAudioTracks().forEach((track) => stream.addTrack(track));
    }

    const recorder = new MediaRecorder(stream, {
        mimeType: mime.type,
        videoBitsPerSecond: 10_000_000,
        audioBitsPerSecond: 192_000,
    });
    const chunks = [];
    let lastData = 0;
    recorder.ondataavailable = (e) => {
        lastData = performance.now();
        if (e.data && e.data.size > 0) {
            chunks.push(e.data);
        }
    };
    let recorderError = null;
    recorder.onerror = (e) => {
        recorderError = e.error || new Error("The browser's video recorder failed");
    };
    let finished = false;
    recorder.onstop = () => {
        finished = true;
    };

    recorder.start(250);
    if (destination) {
        music.play(0, duration, destination);
    }
    const start = performance.now();

    await new Promise((resolve) => {
        const frame = () => {
            const t = (performance.now() - start) / 1000;
            if ((signal && signal.aborted) || recorderError || t >= duration) {
                renderer.drawFrame(Math.min(t, duration));
                resolve();
                return;
            }
            renderer.drawFrame(t);
            if (onProgress) {
                onProgress(t / duration);
            }
            requestAnimationFrame(frame);
        };
        requestAnimationFrame(frame);
    });

    // Give the recorder a moment to take the last frame.
    await new Promise((resolve) => setTimeout(resolve, 200));
    if (onFinishing) {
        onFinishing();
    }
    if (recorder.state !== "inactive") {
        recorder.stop();
    }
    music.stop();
    // Slow encoders may still be writing, so only give up when no data arrives for a while.
    lastData = performance.now();
    let stuck = false;
    while (!finished && !recorderError && !(signal && signal.aborted) && !stuck) {
        await new Promise((resolve) => setTimeout(resolve, 100));
        stuck = performance.now() - lastData > FINISH_TIMEOUT;
    }
    stream.getTracks().forEach((track) => track.stop());

    if (signal && signal.aborted) {
        return null;
    }
    if (recorderError) {
        throw recorderError;
    }
    if (!finished || chunks.length === 0) {
        throw new Error("The browser didn't finish the video file. Try again, or use Chrome or Edge.");
    }
    let blob = new Blob(chunks, {type: mime.type.split(";")[0]});
    if (mime.ext === "webm") {
        try {
            blob = await makeSeekable(blob);
        } catch (e) {
            // The video still plays, it just can't be seeked.
            console.error("Failed to add the duration to the video", e);
        }
    }
    return {blob, ext: mime.ext};
}
