// The slides about habits and people: streaks, regulars, comebacks, teams and more.

import {caps, count, date, isEnglish, number as n, plural, t} from "./i18n.js";

// Only to read the days, they are shown in the language of the slides.
const WEEKDAYS = ["MONDAY", "TUESDAY", "WEDNESDAY", "THURSDAY", "FRIDAY", "SATURDAY", "SUNDAY"];
const REGULAR = 10;

// insightSlides lists them, see statSlides for what is in there.
export function insightSlides(data) {
    const i = data.insights;
    return [
        {id: "spots", label: "Favorite spots", available: i.spots.length > 1},
        {id: "hosts", label: "Hosts", available: i.hosts.length > 0},
        {id: "times", label: "Best weekday and time", available: i.times.length > 0},
        {id: "hours", label: "Hours spent together", available: i.personHours > 0},
        {id: "showUp", label: "Show-up rate", available: i.showUpRate !== null},
        {id: "loyalty", label: "Regulars and one-timers", available: data.totals.uniqueTrainers > 0},
        {id: "comebacks", label: "Comebacks", available: i.comebacks.length > 0},
        {id: "streaks", label: "Longest streaks", available: i.streaks.length > 0},
        {id: "dreamTeams", label: "Dream teams", available: i.dreamTeams.length > 0},
        {id: "specialists", label: "Specialists", available: i.specialists.length > 0},
        {id: "milestones", label: "Milestones", available: i.milestones.length > 0 || !!i.clubMilestone},
    ];
}

// weekday writes the name of a day, 0 is Monday.
const weekday = (day, length) => date(Date.UTC(2024, 0, 1 + day), {weekday: length});

// people makes a list of names with large numbers on the right.
const people = (title, subtitle, items, ranks = true) => ({kind: "ranked", style: "avatars", values: true, ranks, title, subtitle, items});

// insightSlide returns what one of them shows, or null for any other slide.
export function insightSlide(id, data, project) {
    const i = data.insights;
    const person = (p, value, unit) => ({label: p.displayName, image: p.avatarURL, value: n(value), unit, sub: `${n(value)} ${unit}`, amount: value});
    switch (id) {
        case "streaks":
            return people(t("streaks"), t("streaksSub"), i.streaks.map((s) => person(s, s.count, t("inARow"))));
        case "dreamTeams":
            return {
                ...people(t("dreamTeams"), t("teamsSub"), i.dreamTeams.map((team) => ({
                    ...person(team.first, team.meets, plural(team.meets, "together")), label: `${team.first.displayName} & ${team.second.displayName}`, image: undefined,
                }))),
                style: "plain",
            };
        case "comebacks":
            return people(t("comebacks"), plural(i.comebackCount, "comebacksSub"), i.comebacks.map((c) => {
                const months = Math.round(c.count / 30.4);
                return person(c, months, plural(months, "monthsAway"));
            }), false);
        case "specialists":
            return people(t("specialists"), t("specialistsSub"), i.specialists.map((s) => ({...person(s, s.checkIns, s.category), sub: `${s.category}: ${count(s.checkIns, "checkIn")}`})), false);
        case "milestones": {
            const club = i.clubMilestone && {...i.clubMilestone, displayName: project.clubName || data.club.name, avatarURL: data.club.avatarURL};
            return people(t("milestones"), t("milestonesSub", {year: data.year}), [...(club ? [club] : []), ...i.milestones].slice(0, 6).map((m) => {
                const day = date(m.time, {month: "short", day: "numeric", timeZone: project.timeZone});
                return {...person(m, m.checkIns, m.event ? `${day} · ${m.event}` : day), sub: `${count(m.checkIns, "checkIn")} · ${day}`};
            }), false);
        }
        case "hosts":
            return people(t("hosts"), "", i.hosts.map((h) => person(h, h.meets, `${plural(h.meets, "meet")} · ${count(h.checkIns, "checkIn")}`)), false);
        case "spots":
            return {
                kind: "ranked", style: "plain", values: true, title: t("spots"), subtitle: t("spotsSub"),
                items: i.spots.map((s) => {
                    const unit = `${plural(s.meets, "meet")} · ${count(s.checkIns, "checkIn")}`;
                    return {label: s.name, value: n(s.meets), unit, sub: `${n(s.meets)} ${unit}`, amount: s.meets};
                }),
            };
        case "hours": {
            const days = i.personHours / 24;
            const long = days >= 730 ? count(Math.round(days / 36.5) / 10, "years") : count(Math.round(days), "day");
            return {kind: "newbies", title: t("hours"), number: i.personHours, numberLabel: t("hoursLabel"), sub: days >= 1 ? t("thats", {time: long}) : "", items: []};
        }
        case "showUp": {
            const [now, before] = [i.showUpRate, i.prevShowUpRate];
            const change = before === null ? "" : t(now === before ? "sameAs" : now > before ? "up" : "down", {n: before, year: data.prevYear});
            return {kind: "newbies", title: t("showUp"), number: now, suffix: "%", numberLabel: t("showUpLabel"), sub: change, items: []};
        }
        case "loyalty": {
            const total = i.loyalty.reduce((sum, g) => sum + g.trainers, 0);
            const from = i.loyalty.some((g) => g.min >= REGULAR && g.trainers) ? REGULAR : 2;
            const regular = i.loyalty.reduce((sum, g) => sum + (g.min >= from ? g.trainers : 0), 0);
            return {
                kind: "months",
                title: t("regulars"),
                highlight: `${Math.round((regular / Math.max(total, 1)) * 100)}%`,
                sub: plural(total, "regularsSub", {min: from}),
                months: i.loyalty.map((g) => g.trainers),
                letters: i.loyalty.map((g) => (g.min === g.max ? `${g.min}×` : g.max ? `${g.min}–${g.max}×` : `${g.min}+`)),
                unit: "trainer",
                best: i.loyalty.flatMap((g, k) => (g.min >= from ? [k] : [])),
            };
        }
        case "times": {
            const format = new Intl.DateTimeFormat("en-US", {weekday: "long", hour: "numeric", hourCycle: "h23", timeZone: project.timeZone});
            const days = WEEKDAYS.map(() => 0);
            const hours = WEEKDAYS.map(() => new Map());
            for (const {time, checkIns} of i.times) {
                const parts = Object.fromEntries(format.formatToParts(new Date(time)).map((p) => [p.type, p.value]));
                const day = WEEKDAYS.indexOf(parts.weekday.toUpperCase());
                days[day] += checkIns;
                hours[day].set(parts.hour, (hours[day].get(parts.hour) || 0) + checkIns);
            }
            const best = days.indexOf(Math.max(...days));
            const [hour] = [...hours[best]].sort((a, b) => b[1] - a[1])[0];
            return {
                kind: "months",
                title: t("favoriteDay"),
                highlight: caps(weekday(best, "long")),
                sub: `${t("hourSub", {time: hour.padStart(2, "0") + ":00"})} · ${count(days[best], "checkIn")}`,
                months: days,
                letters: WEEKDAYS.map((day, k) => (isEnglish() ? day.slice(0, 2) : weekday(k, "short").replace(".", ""))),
                best,
            };
        }
        default:
            return null;
    }
}
