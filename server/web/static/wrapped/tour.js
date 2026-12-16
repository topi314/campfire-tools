// The interactive tour of the editor: a card next to a control explains it and waits until it was tried.
// Nothing is blocked while it is open, so every step can also be skipped or done in another order.

const SEEN = "campfire-wrapped-tour-seen";

// try says what finishes a step: an event on one of the matching elements, or an element that shows up.
// Steps without it only explain. Saving is never asked for, because everyone with access to the tracker sees it.
const STEPS = [
    {
        target: "#w-play",
        title: "Watch your year",
        text: "This is your club's video, already filled with its numbers. Press ▶ to play it.",
        try: {event: "click", on: "#w-play, #w-canvas, #w-mini-play"},
        done: "It keeps playing while you change things.",
    },
    {
        target: "#w-random",
        title: "Roll a new look",
        text: "Press Surprise me for a random design, colors and music.",
        try: {event: "click", on: "#w-random"},
        done: "Roll again as often as you like. Undo brings the last look back.",
    },
    {
        target: "#w-designs",
        title: "Or pick a design",
        text: "Every design draws the slides in its own way. Choose one you like.",
        try: {event: "change", on: "#w-designs input"},
        done: "Colors, font and transitions can be changed below.",
    },
    {
        target: "#w-music",
        title: "Set the mood",
        text: "Choose another track, or use your own music file.",
        try: {event: "change", on: "#w-music"},
        done: "Press ▶ to hear it.",
    },
    {
        target: "#w-slides",
        title: "Choose your slides",
        text: "Tick or untick a slide to add it to the video or leave it out. Click a name to see that slide, and ? to read how it's counted.",
        try: {event: "change", on: "#w-slides input"},
        done: "Drag slides or use the arrows to change their order.",
    },
    {
        target: "#w-member-picker, #w-member-picked",
        title: "Honor a trainer",
        text: "Search for a trainer and pick them as member of the year. They get their own slides with their numbers. With two or three trainers there is a podium.",
        try: {shown: "#w-member-picked"},
        done: "You can add a personal message for them below.",
    },
    {
        target: ".wrapped-bar .wrapped-export",
        title: "Take it with you",
        text: "Export makes the video in your browser and downloads it. Slide as PNG saves only the slide that is showing. Language and format are right above.",
    },
    {
        target: "#w-saved-save",
        title: "Share it with your club",
        text: "Your draft stays in this browser until you press Save for the club. Then everyone with access to the tracker can watch it, so only do that for your own club.",
    },
];

// bindTour starts the tour with the button. The button stands out until the tour was opened once.
export function bindTour(start, card) {
    const $ = (name) => card.querySelector(`[data-tour="${name}"]`);
    let index = -1;
    let finished = new Set();
    let target = null;
    let queued = false;

    try {
        start.classList.toggle("button-primary", !localStorage.getItem(SEEN));
    } catch {
        // Without storage it just looks like any other button.
    }

    const visible = (selector) => [...document.querySelectorAll(selector)].find((e) => e.getClientRects().length > 0);

    function mark(element) {
        if (element !== target) {
            target?.classList.remove("wrapped-tour-target");
            element?.classList.add("wrapped-tour-target");
            target = element;
        }
    }

    // place puts the card on the side of the control where it hides the least of it, of the preview and of what has the focus.
    function place() {
        mark(visible(STEPS[index].target));
        card.style.left = "";
        card.style.top = "";
        if (!target || window.matchMedia("(max-width: 860px)").matches) {
            return; // The stylesheet docks it to the bottom.
        }
        const gap = 14;
        const view = {width: document.documentElement.clientWidth, height: window.innerHeight};
        const a = target.getBoundingClientRect();
        const {width, height} = card.getBoundingClientRect();
        const clamp = (value, max) => Math.max(gap, Math.min(value, max - gap));
        const middle = (Math.max(a.top, 0) + Math.min(a.bottom, view.height)) / 2 - height / 2;
        const center = a.left + a.width / 2 - width / 2;
        const focused = document.activeElement;
        const avoid = [[a, 4], [document.getElementById("w-canvas").getBoundingClientRect(), 1]];
        if (focused && focused !== document.body && !card.contains(focused)) {
            avoid.push([focused.getBoundingClientRect(), 4]);
        }
        const hidden = ({x, y}) => avoid.reduce((sum, [r, weight]) => sum + weight
            * Math.max(0, Math.min(x + width, r.right) - Math.max(x, r.left))
            * Math.max(0, Math.min(y + height, r.bottom) - Math.max(y, r.top)), 0);
        const best = [
            [a.right + gap, middle], [a.left - gap - width, middle], [center, a.bottom + gap], [center, a.top - gap - height],
        ].map(([x, y]) => ({x: clamp(x, view.width - width), y: clamp(y, view.height - height)}))
            .reduce((least, spot) => (hidden(spot) < hidden(least) ? spot : least));
        card.style.left = `${best.x}px`;
        card.style.top = `${best.y}px`;
    }

    function follow() {
        if (index < 0 || queued) {
            return;
        }
        queued = true;
        requestAnimationFrame(() => {
            queued = false;
            if (index >= 0) {
                place();
            }
        });
    }

    function render() {
        const step = STEPS[index];
        const isDone = finished.has(index);
        $("count").textContent = `${index + 1} of ${STEPS.length}`;
        $("title").textContent = step.title;
        $("text").textContent = step.text;
        $("done").textContent = isDone ? `✓ ${step.done}` : "";
        $("back").disabled = index === 0;
        const last = index === STEPS.length - 1;
        $("next").textContent = last ? "Finish" : step.try && !isDone ? "Skip" : "Next";
        card.classList.toggle("is-waiting", !!step.try && !isDone);
        follow();
    }

    function show(next) {
        index = next;
        const step = STEPS[index];
        if (step.try?.shown && visible(step.try.shown)) {
            finished.add(index);
        }
        const element = document.querySelector(step.target);
        element?.closest("details")?.setAttribute("open", "");
        render();
        place();
        const smooth = !window.matchMedia("(prefers-reduced-motion: reduce)").matches;
        // Something taller than the window starts at its top.
        const tall = target && target.offsetHeight > window.innerHeight / 2;
        target?.scrollIntoView({behavior: smooth ? "smooth" : "auto", block: tall ? "start" : "nearest"});
        $("title").focus({preventScroll: true});
    }

    function close() {
        index = -1;
        mark(null);
        card.hidePopover();
        document.body.classList.remove("wrapped-touring");
        start.focus({preventScroll: true});
    }

    function finish() {
        if (index >= 0 && !finished.has(index)) {
            finished.add(index);
            render();
        }
    }

    start.addEventListener("click", () => {
        if (index >= 0) {
            close();
            return;
        }
        finished = new Set();
        document.body.classList.add("wrapped-touring");
        card.showPopover();
        show(0);
        start.classList.remove("button-primary");
        try {
            localStorage.setItem(SEEN, "1");
        } catch {
            // Without storage the button stands out again next time.
        }
    });
    $("back").addEventListener("click", () => show(index - 1));
    $("next").addEventListener("click", () => (index === STEPS.length - 1 ? close() : show(index + 1)));
    $("close").addEventListener("click", close);
    card.addEventListener("keydown", (e) => {
        if (e.key === "Escape") {
            close();
        }
    });

    for (const type of ["click", "change"]) {
        // Capturing, because some controls are replaced by their own handler before the event gets here.
        document.addEventListener(type, (e) => {
            const goal = STEPS[index]?.try;
            if (goal?.event === type && e.target.closest?.(goal.on)) {
                finish();
            }
            follow();
        }, true);
    }
    new MutationObserver(() => {
        const goal = STEPS[index]?.try;
        if (goal?.shown && visible(goal.shown)) {
            finish();
        }
        follow();
    }).observe(document.getElementById("wrapped"), {subtree: true, childList: true, attributeFilter: ["hidden", "open"]});
    window.addEventListener("scroll", follow, {capture: true, passive: true});
    window.addEventListener("resize", follow);
    document.addEventListener("focusin", follow);
}
