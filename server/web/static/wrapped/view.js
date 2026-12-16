// The page of a club's saved Wrapped: the video with its numbers next to it.

import {titleCase} from "./draw.js";
import {direction, language, monthLetters, number, plural, t} from "./i18n.js";
import {load, onLanguage, playFrom} from "./player.js";

const $ = (id) => document.getElementById(id);
const page = $("wrapped-view");

// Slides that only make sense in the video.
const ONLY_VIDEO = ["intro", "text", "photo", "teaser", "place", "summary"];
// The general numbers come first, the rest has the order of the video.
const FIRST = ["stats", "growth"];

function el(tag, props = {}, children = []) {
    const node = document.createElement(tag);
    Object.assign(node, props);
    node.append(...children);
    return node;
}

// readable turns the capitals of the slides into normal text.
const readable = (text) => (text === text.toUpperCase() ? titleCase(text) : text);

const small = (text) => el("span", {className: "small-text", dir: "auto", textContent: readable(text)});

function list(items, ranks = true) {
    return el(ranks ? "ol" : "ul", {}, items.map((item, i) => el("li", {}, [
        el("span", {className: "wrapped-stat-name"}, [
            ...(ranks ? [el("span", {className: "wrapped-stat-rank", textContent: i + 1})] : []),
            ...(item.image ? [el("img", {src: item.image, alt: "", loading: "lazy"})] : []),
            el("span", {}, [item.label, ...(item.value && item.unit && !item.onlyCheckIns ? [small(item.unit)] : [])]),
        ]),
        el("strong", {textContent: item.value || ""}),
    ])));
}

function pairs(rows) {
    return el("dl", {}, rows.map(([label, value]) => el("div", {}, [el("dt", {textContent: readable(label)}), el("dd", {textContent: value})])));
}

// Draws what a slide says as normal text.
const CONTENT = {
    stats: (s) => [pairs(s.rows)],
    growth: (s) => [el("dl", {}, s.rows.map((row) => el("div", {}, [
        el("dt", {textContent: readable(row.label)}),
        el("dd", {}, [el("bdi", {dir: "ltr", textContent: `${row.pct >= 0 ? "+" : "-"}${Math.abs(row.pct)}%`}), small(`${row.from} → ${row.to}`)]),
    ])))],
    months: (s) => {
        const most = Math.max(...s.months, 1);
        return [
            el("p", {}, [el("strong", {textContent: readable(s.highlight)}), " ", small(s.sub)]),
            el("div", {className: "wrapped-stat-months", style: `grid-template-columns: repeat(${s.months.length}, 1fr)`}, s.months.map((value, i) => {
                const bar = el("span", {title: `${number(value)} ${readable(plural(value, s.unit || "checkIn"))}`, className: [s.best].flat().includes(i) ? "is-best" : ""});
                bar.style.height = `${Math.max((value / most) * 100, 2)}%`;
                return el("div", {}, [el("div", {}, [bar]), el("span", {className: "small-text", dir: "auto", textContent: (s.letters || monthLetters())[i]})]);
            })),
        ];
    },
    newbies: (s) => [pairs([[s.numberLabel, number(s.number) + (s.suffix || "")]]), ...(s.sub ? [small(s.sub)] : []), ...(s.items.length ? [list(s.items)] : [])],
    ranked: (s) => [...(s.subtitle ? [small(s.subtitle)] : []), list(s.items, s.ranks !== false)],
    podium: (s) => [
        ...(s.message ? [el("p", {textContent: s.message})] : []),
        ...s.members.flatMap((member, place) => [
            el("div", {className: "wrapped-stat-member"}, [
                el("span", {textContent: ["🥇", "🥈", "🥉"][place]}), el("img", {src: member.avatar, alt: ""}), el("strong", {textContent: member.name}),
            ]),
            pairs(s.stats.filter((stat) => stat.values[place]).map((stat) => [stat.label, stat.values[place]])),
        ]),
    ],
    member: (s) => [
        el("div", {className: "wrapped-stat-member"}, [el("img", {src: s.avatar, alt: ""}), el("strong", {textContent: s.name})]),
        ...(s.message ? [el("p", {textContent: s.message})] : []),
        pairs(s.stats.map((stat) => [stat.label, stat.value])),
    ],
};

// merge puts slides that belong together into one, like the parts of a long ranking.
function merge(slides) {
    const cards = new Map();
    slides.forEach((slide, index) => {
        if (ONLY_VIDEO.includes(slide.kind) || !CONTENT[slide.kind]) {
            return;
        }
        const card = cards.get(slide.id);
        if (!card) {
            cards.set(slide.id, {...slide, index, parts: [slide]});
            return;
        }
        card.parts.push(slide);
    });
    return [...cards.values()].map((card) => {
        // Rankings count down in the video.
        const parts = card.parts.toSorted((a, b) => (a.first || 0) - (b.first || 0));
        // Which part it was doesn't matter anymore.
        return parts.length > 1 ? {...card, subtitle: card.wholeSubtitle, items: parts.flatMap((part) => part.items)} : card;
    });
}

function showStats({project, slides}) {
    const rank = (card) => (FIRST.includes(card.id) ? FIRST.indexOf(card.id) : FIRST.length);
    const cards = merge(slides).filter((card) => !(card.id in project.custom)).sort((a, b) => rank(a) - rank(b) || a.index - b.index);
    $("wrapped-stats").lang = language();
    $("wrapped-stats").dir = direction(t("events"));
    $("wrapped-stats").replaceChildren(...cards.map((card) => {
        const title = el("button", {type: "button", textContent: readable(card.title), title: "Play this slide"});
        title.addEventListener("click", () => {
            playFrom(card.index);
            $("wv-canvas").scrollIntoView({behavior: "smooth", block: "nearest"});
        });
        return el("section", {className: "wrapped-stat"}, [el("h3", {}, [title]), ...CONTENT[card.kind](card)]);
    }));
}

$("wrapped-view-year").addEventListener("change", (e) => {
    window.location.search = new URLSearchParams({year: e.target.value});
});
$("wrapped-edit").addEventListener("click", () => $("wrapped-edit-dialog").showModal());
$("wrapped-edit-cancel").addEventListener("click", () => $("wrapped-edit-dialog").close());
$("wrapped-edit-confirm").addEventListener("click", () => {
    try {
        // The editor doesn't have to ask the same again.
        localStorage.setItem("campfire-wrapped-own-club:" + page.dataset.club, "yes");
    } catch {
        // Then it does.
    }
});

onLanguage(showStats);

// Browsers only allow sound after a click, so it waits for one.
const shown = await load(page.dataset, {autoplay: false});
if (shown) {
    showStats(shown);
}
