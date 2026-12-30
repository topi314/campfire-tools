// Slide catalog: turns the club data and the saved project into the list of slides to draw.

import {caps, count, date, monthName, number as n, plural, setLanguage, t} from "./i18n.js";
import {insightSlide, insightSlides} from "./insights.js";

const DEFAULT_CATEGORY_SLIDES = ["Community Day", "Max Battle", "Raid Day"];
const SKIPPED_CATEGORIES = ["Other", "No Event"];

const CATEGORY_LABELS = {
    "Community Day": {short: "CD", style: "thumbs"},
    "Max Battle": {short: "Max Battle", style: "circles"},
    "Raid Day": {short: "Raid Day", style: "thumbs"},
    "GO Fest": {short: "GO Fest", style: "hero"},
    "GO Fest Finale": {short: "Finale", style: "hero"},
    "GO Tour": {short: "GO Tour", style: "hero"},
    "GO Wild Area": {short: "GO Wild Area", style: "hero"},
};

// Stats on the member of the year slide: the name in the editor, the text on the slide and the value to show, or an empty
// string to leave it out.
export const MEMBER_STATS = [
    ["checkIns", "Check-ins", "checkIns", (m) => n(m.checkIns)],
    ["rank", "Club rank", "clubRank", (m, data) => "#" + (1 + data.candidates.filter((c) => c.checkIns > m.checkIns).length)],
    ["showUpRate", "Show-up rate", "showUp", (m) => `${m.showUpRate}%`],
    ["monthsActive", "Months active", "monthsActive", (m) => String(m.monthsActive)],
    ["favorite", "Favorite event", "favorite", (m) => m.favorite],
    ["firstCheckIn", "With us since", "since", (m) => date(m.firstCheckIn, {month: "short", year: "numeric"})],
];

const TOP_CATEGORIES = 5;

// statCategories are the types of events on the slide with the numbers of the year.
const statCategories = (data) => data.categories.filter((c) => !SKIPPED_CATEGORIES.includes(c.name) && c.checkIns > 0).slice(0, TOP_CATEGORIES);

const GROWTH = [["events", "Events"], ["checkIns", "Check-ins"], ["uniqueTrainers", "Trainers"], ["newTrainers", "New trainers"]];

// statChoices returns the stats of a slide that can be left out: their key and their name in the editor.
export function statChoices(id, data) {
    switch (id) {
        case "growth":
            return GROWTH.filter(([key]) => (data.growth[key] ?? null) !== null);
        case "stats":
            return [["events", "Events"], ["checkIns", "Check-ins"], ["uniqueTrainers", "Trainers"], ...statCategories(data).map((c) => [c.name, c.name])];
        case "summary":
            return [["checkIns", "Check-ins"], ["uniqueTrainers", "Trainers"], ["events", "Events"], ["month", "Busiest month"], ["topTrainers", "Top trainers"], ["meets", "Biggest meets"]];
        default:
            return [];
    }
}

// MAX_LINES is how many lines fit on a list slide.
export const MAX_LINES = 10;

export const CUSTOM_KINDS = {
    list: "Ranked list",
    text: "Text / quotes",
    photo: "Photo collage",
};

// DEFAULT_ORDER tells the year as a story: the numbers, the events, the people and the finale.
const DEFAULT_ORDER = [
    "intro", "stats", "growth", "months", "times",
    "bigEvents", "bigMeets", "topEvents", "cat", "bestMeets", "spots", "hosts", "hours", "showUp",
    "newbies", "loyalty", "comebacks", "milestones", "specialists", "dreamTeams", "streaks", "topTrainers", "flaky", "noShows",
    "member", "summary", "fireworks",
];

// DEFAULT_ON are the best of every part, so the video takes about a minute. When this changes, saved projects have to
// keep their slides, see normalizeProject.
const DEFAULT_ON = new Set([
    "intro", "stats", "growth", "months",
    "bigEvents", "topEvents", "hours",
    "newbies", "loyalty", "dreamTeams", "streaks", "topTrainers",
    "member", "summary",
]);

// statSlides lists every stat slide the data allows, in the default order.
// available is false when the data for a slide is empty, sensitive marks slides that name members negatively.
export function statSlides(data, project) {
    const year = data.year;
    const slides = [
        {id: "intro", label: "Intro", available: true},
        {
            id: "growth",
            label: `Growth vs ${data.prevYear}`,
            available: !!data.prevTotals,
            note: data.prevTotals ? "" : `no events in ${data.prevYear}`,
        },
        {
            id: "bigEvents",
            label: "The big four: totals",
            available: data.bigEvents.length > 0,
        },
        {id: "bigMeets", label: "The big four: all events", available: data.bigEvents.length > 0},
        {id: "topEvents", label: "Biggest meets", available: data.topEvents.length > 0},
    ];

    const categories = Object.keys(data.categoryTop || {}).filter((c) => !SKIPPED_CATEGORIES.includes(c));
    const ordered = [
        ...DEFAULT_CATEGORY_SLIDES.filter((c) => categories.includes(c)),
        ...categories.filter((c) => !DEFAULT_CATEGORY_SLIDES.includes(c)).sort(),
    ];
    for (const category of ordered) {
        slides.push({
            id: "cat:" + category,
            label: `${category} check-ins`,
            available: true,
        });
    }
    for (const category of DEFAULT_CATEGORY_SLIDES.filter((c) => !categories.includes(c))) {
        slides.push({id: "cat:" + category, label: `${category} check-ins`, available: false, note: "no events"});
    }

    slides.push(
        {id: "bestMeets", label: "Best attended meets", available: data.bestMeets.length > 0},
        {id: "months", label: "Busiest month", available: data.totals.checkIns > 0},
        {id: "newbies", label: "New faces", available: data.newbies.count > 0},
        {id: "topTrainers", label: `Top ${topTrainers(data, project).length || project.topCount} check-ins`, available: data.topTrainers.length > 0},
        {
            id: "flaky",
            label: "Flakiest trainers",
            available: data.flaky.length > 0,
            sensitive: true,
        },
        {
            id: "noShows",
            label: "Most RSVPs without checking in",
            available: data.noShows.length > 0,
            sensitive: true,
        },
        {id: "stats", label: `${year} stats`, available: true},
        {
            id: "member",
            label: "Member of the year",
            available: data.members?.length > 0,
            note: "no trainer picked yet",
        },
        {id: "summary", label: "Summary of the year", available: data.totals.checkIns > 0},
        {id: "fireworks", label: "Fireworks goodbye", available: true},
    );
    slides.push(...insightSlides(data));

    const place = ({id}) => DEFAULT_ORDER.indexOf(id.startsWith("cat:") ? "cat" : id);
    return slides.sort((a, b) => place(a) - place(b)).map((slide) => ({...slide, defaultOn: DEFAULT_ON.has(slide.id)}));
}

// catalog returns the stat slides and custom slides in the project's order.
// Slides the project has never seen (new categories, first visit) are placed by the default order.
export function catalog(data, project) {
    const stats = statSlides(data, project);
    const byId = new Map(stats.map((s) => [s.id, s]));
    for (const [id, custom] of Object.entries(project.custom)) {
        byId.set(id, {
            id,
            label: custom.title || CUSTOM_KINDS[custom.kind] || "Custom slide",
            custom: true,
            kind: custom.kind,
            available: true,
            defaultOn: true,
        });
    }

    const order = project.order.filter((id) => byId.has(id));
    const defaultOrder = stats.map((s) => s.id);
    for (const id of defaultOrder) {
        if (order.includes(id)) {
            continue;
        }
        // Insert after the nearest earlier slide of the default order that is already placed.
        const before = defaultOrder.slice(0, defaultOrder.indexOf(id)).reverse().find((prev) => order.includes(prev));
        order.splice(before ? order.indexOf(before) + 1 : 0, 0, id);
    }
    for (const id of byId.keys()) {
        if (!order.includes(id)) {
            // Own slides come before the finale.
            const finale = order.indexOf("member");
            order.splice(finale >= 0 ? finale : order.length, 0, id);
        }
    }

    return order.map((id) => {
        const slide = byId.get(id);
        const enabled = id in project.enabled ? project.enabled[id] : slide.defaultOn;
        return {...slide, enabled: enabled && slide.available};
    });
}

// A club that skipped one of them doesn't have four.
const bigTitle = (bigEvents) => t(bigEvents.length === 4 ? "bigFour" : "bigEvents");

// bigMeetSlides lists every meet of the big events, with a few on each slide so they stay readable.
function bigMeetSlides(bigEvents, base) {
    const meets = bigEvents.flatMap((big) => big.list.map((e) => {
        const day = date(e.time, {month: "short", day: "numeric"});
        const about = `${big.name} · ${day}`;
        return {label: e.name, ...checkIns(e.checkIns), sub: about, unit: about, image: e.coverURL};
    }));
    const pages = Math.ceil(meets.length / 6);
    // Evenly, so the last slide isn't almost empty.
    const size = Math.ceil(meets.length / pages);
    return Array.from({length: pages}, (_, page) => ({
        ...base,
        photo: page ? null : base.photo,
        kind: "ranked",
        style: "thumbs",
        ranks: false,
        values: true,
        title: bigTitle(bigEvents),
        subtitle: t("allEvents") + (pages > 1 ? ` · ${page + 1}/${pages}` : ""),
        // For where all parts are shown together.
        wholeSubtitle: t("allEvents"),
        items: meets.slice(page * size, (page + 1) * size),
    }));
}

const busiestMonth = (data) => data.months.reduce((a, b) => (b.checkIns > a.checkIns ? b : a), data.months[0]);

const checkIns = (v) => ({sub: count(v, "checkIn"), value: n(v), unit: plural(v, "checkIn"), onlyCheckIns: true, amount: v});

// countedAbove is for slides that already say at the top that the numbers are check-ins.
const countedAbove = (v) => ({...checkIns(v), unit: ""});

// summarySlide puts the highlights of the year on one slide. People are only named when their own slide is on.
function summarySlide(data, project) {
    const shown = new Set(catalog(data, project).filter((s) => s.enabled).map((s) => s.id));
    const meets = [...data.bigEvents.flatMap((big) => big.list), ...data.topEvents].sort((a, b) => b.checkIns - a.checkIns);
    const lists = [
        {key: "topTrainers", title: t("topTrainers"), items: shown.has("topTrainers") ? data.topTrainers.slice(0, 5).map((t) => t.displayName) : []},
        {key: "meets", title: t("biggestMeets"), items: meets.slice(0, 5).map((e) => e.name)},
    ];
    const visible = ({key}) => !project.hidden.summary?.[key];
    return {
        kind: "summary",
        title: `${data.year} WRAPPED`,
        stats: [
            {key: "checkIns", label: t("checkIns"), value: n(data.totals.checkIns)},
            {key: "uniqueTrainers", label: t("trainers"), value: n(data.totals.uniqueTrainers)},
            {key: "events", label: t("events"), value: n(data.totals.events)},
            {key: "month", label: t("busiestMonth"), value: caps(monthName(busiestMonth(data).month - 1))},
        ].filter(visible),
        lists: lists.filter((list) => list.items.length && visible(list)),
        memberTitle: t(data.members?.length > 1 ? "membersOfYear" : "memberOfYear"),
        members: shown.has("member") ? data.members.map((m) => ({name: m.displayName, avatar: m.avatarURL})) : [],
    };
}

const topTrainers = (data, project) => data.topTrainers.slice(0, project.topCount);

// topSlides splits a long ranking into slides with ten trainers each. They count down, so the best come last.
function topSlides(trainers, base) {
    const slides = [];
    for (let first = 0; first < trainers.length; first += 10) {
        const part = trainers.slice(first, first + 10);
        slides.unshift({
            ...base,
            // The photo only fits once.
            photo: first ? null : base.photo,
            kind: "ranked",
            style: trainers.length > 5 ? "columns" : "avatars",
            values: true,
            title: t("topCheckIns", {n: trainers.length}),
            subtitle: trainers.length > 10 ? `#${first + 1} – #${first + part.length}` : "",
            wholeSubtitle: "",
            first,
            items: part.map((t) => ({label: t.displayName, ...countedAbove(t.checkIns), image: t.avatarURL})),
        });
    }
    return slides;
}

// buildSlides returns the slide specs the renderer draws, for the enabled slides in order.
export function buildSlides(data, project) {
    setLanguage(project.language);
    const clubName = project.clubName || data.club.name;
    const slides = [];

    for (const entry of catalog(data, project)) {
        if (!entry.enabled) {
            continue;
        }
        const photo = project.headerPhotos[entry.id] || null;
        const base = {id: entry.id, photo, transition: project.transitions[entry.id] || "", element: project.elements?.[entry.id] || ""};
        if (entry.custom) {
            slides.push({...base, ...customSlide(project.custom[entry.id])});
            continue;
        }

        const insight = insightSlide(entry.id, data, project);
        if (insight) {
            slides.push({...base, ...insight});
            continue;
        }

        switch (entry.id) {
            case "intro":
                slides.push({
                    ...base,
                    kind: "intro",
                    kicker: "POKÉMON GO",
                    year: String(data.year),
                    title: "WRAPPED",
                    clubName,
                    avatar: data.club.avatarURL,
                });
                break;
            case "growth": {
                const g = data.growth;
                const p = data.prevTotals;
                const c = data.totals;
                const labels = {events: t("events"), checkIns: t("checkIns"), uniqueTrainers: t("trainers"), newTrainers: t("newTrainers")};
                const rows = statChoices("growth", data).filter(([key]) => !project.hidden.growth?.[key])
                    .map(([key]) => [labels[key], g[key], p[key], c[key]]);
                slides.push({
                    ...base,
                    kind: "growth",
                    title: t("vs", {year: data.year, prev: data.prevYear}),
                    rows: rows.map(([label, pct, prev, cur]) => ({label, pct, from: n(prev), to: n(cur)})),
                });
                break;
            }
            case "bigEvents":
                slides.push({
                    ...base,
                    kind: "ranked",
                    style: "thumbs",
                    // They are in the order of the year, not a ranking.
                    ranks: false,
                    // The totals are what this slide is about, so every design shows them large.
                    values: true,
                    title: bigTitle(data.bigEvents),
                    subtitle: t("totalCheckIns"),
                    items: data.bigEvents.map((e) => ({
                        label: e.name,
                        sub: `${count(e.checkIns, "checkIn")} · ${count(e.meets, "event")}`,
                        value: n(e.checkIns),
                        unit: count(e.meets, "event"),
                        amount: e.checkIns,
                        image: e.coverURL,
                    })),
                });
                break;
            case "bigMeets":
                slides.push(...bigMeetSlides(data.bigEvents, base));
                break;
            case "topEvents":
                slides.push({
                    ...base,
                    kind: "ranked",
                    style: "hero",
                    values: true,
                    title: t("biggestMeets"),
                    subtitle: [t("checkIns"), ...(data.bigEvents.length ? [t(data.bigEvents.length === 4 ? "withoutBigFour" : "withoutBigEvents")] : [])].join(" · "),
                    hero: data.topEvents[0].coverURL,
                    items: data.topEvents.map((e) => ({label: e.name, ...countedAbove(e.checkIns), image: e.coverURL})),
                });
                break;
            case "bestMeets":
                slides.push({
                    ...base,
                    kind: "ranked",
                    style: "plain",
                    title: t("bestMeets"),
                    subtitle: t("average"),
                    items: data.bestMeets.map((m) => ({
                        label: m.name,
                        sub: `${n(m.avgCheckIns)} ${t("onAverage")} · ${count(m.meets, "meet")}`,
                        value: n(m.avgCheckIns),
                        unit: count(m.meets, "meet"),
                        amount: m.avgCheckIns,
                    })),
                });
                break;
            case "topTrainers":
                slides.push(...topSlides(topTrainers(data, project), base));
                break;
            case "newbies":
                slides.push({
                    ...base,
                    kind: "newbies",
                    title: t("newFaces"),
                    number: data.newbies.count,
                    numberLabel: plural(data.newbies.count, "newTrainersSub"),
                    items: data.newbies.top.map((t) => ({label: t.displayName, ...checkIns(t.checkIns), image: t.avatarURL})),
                });
                break;
            case "months": {
                const best = busiestMonth(data);
                slides.push({
                    ...base,
                    kind: "months",
                    title: t("busiestMonth"),
                    highlight: caps(monthName(best.month - 1)),
                    sub: `${count(best.checkIns, "checkIn")} · ${count(best.events, "event")}`,
                    months: data.months.map((m) => m.checkIns),
                    best: best.month - 1,
                });
                break;
            }
            case "flaky":
                slides.push(project.anonymous.flaky ? anonymousNoShows(data, base, t("flaky")) : {
                    ...base,
                    kind: "ranked",
                    style: "plain",
                    title: t("flaky"),
                    subtitle: t("flakySub"),
                    items: data.flaky.map((f) => {
                        const unit = t("noShowsOf", {a: n(f.noShows), b: n(f.rsvps)});
                        return {label: f.displayName, sub: `${f.noShowRate}% ${unit}`, value: `${f.noShowRate}%`, unit, amount: f.noShowRate};
                    }),
                });
                break;
            case "noShows":
                slides.push(project.anonymous.noShows ? anonymousNoShows(data, base, t("noShowsAnon")) : {
                    ...base,
                    kind: "ranked",
                    style: "plain",
                    title: t("noShows"),
                    items: data.noShows.map((f) => ({label: f.displayName, sub: count(f.noShows, "withoutCheckIn"), value: n(f.noShows), unit: plural(f.noShows, "withoutCheckIn"), amount: f.noShows})),
                });
                break;
            case "stats": {
                const rows = [
                    ["events", t("events"), data.totals.events],
                    ["checkIns", t("totalCheckIns"), data.totals.checkIns],
                    ["uniqueTrainers", t("trainers"), data.totals.uniqueTrainers],
                    ...statCategories(data).map((c) => [c.name, t("checkInsOf", {name: caps(c.name)}), c.checkIns]),
                ].filter(([key]) => !project.hidden.stats?.[key]).map(([, label, value]) => [label, n(value)]);
                slides.push({...base, kind: "stats", title: t("yearStats", {year: data.year}), clubName, rows});
                break;
            }
            case "member": {
                // The winners first. Several can share a place, then they get the same medal and step.
                const members = [...data.members].sort((a, b) => (project.member.places[a.id] ?? 0) - (project.member.places[b.id] ?? 0));
                const ranks = members.map((m, i) => project.member.places[m.id] ?? i);
                // The show for one member has its own stage, the one for more is in the design.
                const stage = project.member.reveal === "spotlight" && (members.length > 1 ? "design" : "classic");
                const [first] = members;
                const picked = MEMBER_STATS.filter(([key]) => !project.member.hidden[key]);
                const statsOf = (m) => picked.map(([, , label, value]) => ({label: t(label), value: value(m, data)})).filter((stat) => stat.value);
                const stats = statsOf(first);
                if (members.length > 1) {
                    const title = t("membersOfYearIn", {year: data.year});
                    // One after the other with the winner last, and then all of them on the podium.
                    members.forEach((m, place) => slides.splice(slides.length - place, 0, {
                        id: entry.id,
                        kind: "place",
                        title,
                        place: ranks[place],
                        name: m.displayName,
                        avatar: (!place && photo) || m.avatarURL,
                        transition: base.transition,
                        element: base.element,
                        stage,
                        stats: statsOf(m),
                    }));
                    slides.push(
                        {
                            ...base,
                            kind: "podium",
                            title,
                            members: members.map((m, i) => ({name: m.displayName, avatar: (!i && photo) || m.avatarURL})),
                            ranks,
                            message: project.member.message,
                            stage,
                            stats: picked.map(([, , label, value]) => ({label: t(label), values: members.map((m) => value(m, data))}))
                                .filter((stat) => stat.values.some(Boolean)),
                        },
                    );
                    break;
                }
                slides.push(
                    {
                        id: entry.id, kind: "teaser", title: t("memberOfYear"), before: t("andThe"), after: t("is"), sentence: t("memberIs"),
                        transition: base.transition, element: base.element, stage, stats,
                    },
                    {
                        ...base,
                        kind: "member",
                        title: t("memberOfYearIn", {year: data.year}),
                        name: first.displayName,
                        avatar: first.avatarURL,
                        message: project.member.message,
                        stage,
                        stats,
                    },
                );
                break;
            }
            case "summary":
                slides.push({...base, ...summarySlide(data, project), clubName});
                break;
            case "fireworks":
                slides.push({
                    ...base, kind: "fireworks", title: t("seeYouIn", {year: data.year + 1}), message: project.farewell.trim(),
                    background: project.backgrounds.fireworks || null,
                });
                break;
            default:
                if (entry.id.startsWith("cat:")) {
                    const category = entry.id.slice(4);
                    const events = data.categoryTop[category] || [];
                    const info = CATEGORY_LABELS[category] || {short: category, style: "hero"};
                    slides.push({
                        ...base,
                        kind: "ranked",
                        style: info.style,
                        values: true,
                        title: t("checkInsOf", {name: caps(category)}),
                        heroLabel: t("biggestOf", {name: caps(info.short)}),
                        hero: events[0] && events[0].coverURL,
                        items: events.map((e) => ({label: e.name, ...countedAbove(e.checkIns), image: e.coverURL})),
                    });
                }
        }
    }
    return slides.map((slide) => withTitle(slide, project.titles[slide.id]));
}

// withTitle replaces the title of a slide. defaultTitle is the one it had, for the editor.
function withTitle(slide, title) {
    const own = title?.trim();
    if (!own) {
        return {...slide, defaultTitle: slide.title};
    }
    return {
        ...slide, title: own, defaultTitle: slide.title,
        // Some designs write the announcement of the member of the year as one sentence.
        ...(slide.sentence && {sentence: `${slide.before} ${own} ${slide.after}`.trim()}),
    };
}

function anonymousNoShows(data, base, title) {
    const noShows = data.noShows.reduce((sum, t) => sum + t.noShows, 0);
    return {
        ...base,
        kind: "newbies",
        title,
        number: noShows,
        numberLabel: plural(noShows, "anonSub"),
        items: [],
        sub: t("missed"),
    };
}

// listLine returns a list slide's line as name and detail. Older projects saved lines as "name | detail".
export function listLine(line) {
    if (typeof line === "string") {
        const [name, ...rest] = line.split("|");
        return {name: name.trim(), detail: rest.join("|").trim()};
    }
    return {name: line.name || "", detail: line.detail || ""};
}

function customSlide(custom) {
    switch (custom.kind) {
        case "list":
            return {
                kind: "ranked",
                style: "plain",
                title: caps(custom.title || ""),
                items: (custom.lines || []).map(listLine).filter((line) => line.name).slice(0, MAX_LINES)
                    .map((line) => ({label: line.name, sub: line.detail})),
                ranks: custom.ranks !== false,
            };
        case "text":
            return {
                kind: "text",
                title: caps(custom.title || ""),
                paragraphs: String(custom.text || "").split(/\n\s*\n/).map((p) => p.trim()).filter(Boolean),
            };
        default:
            return {
                kind: "photo",
                title: caps(custom.title || ""),
                caption: custom.caption || "",
                photos: custom.photos || [],
            };
    }
}
