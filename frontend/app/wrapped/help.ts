// What every slide shows and how its numbers are counted, for the help buttons in the editor.

import type { WrappedCatalogEntry } from "~/types/wrapped";

const HELP: Record<string, string> = {
  intro: "The opening with the year, the club's name and its picture.",
  stats: "The whole year in numbers: events, check-ins, different trainers, and the check-ins of the five most popular types of event.",
  growth: "How much events, check-ins, trainers and new trainers changed compared to the whole year before.",
  months: "Check-ins in every month. The month with the most is highlighted.",
  times: "Check-ins by day of the week, and the hour most check-ins of the best day were at. Uses the start time of the events.",
  hours: "How long every event took, times the trainers who checked in, all added up. A single event counts for 12 hours at most.",
  showUp: "How many of the people who said they would come also checked in. Only counts events that are over.",
  bigEvents: "All check-ins at GO Tour, GO Fest, the GO Fest Finale and GO Wild Area, one total for each.",
  bigMeets: "Every single event of GO Tour, GO Fest, the GO Fest Finale and GO Wild Area with its check-ins. Takes more than one slide when there are more than six.",
  topEvents: "The five events with the most check-ins. The big four are left out, because they would win every year.",
  bestMeets: "The types of event with the most check-ins on average. A type needs at least two events, and the big four are left out.",
  spots: "The places with the most events. Uses the first part of the address, so one place written in two ways counts as two.",
  hosts: "Who created the most events that somebody checked in at, as a thank you.",
  newbies: "Trainers whose first check-in at any event of the club was this year, and the five of them who came most often.",
  loyalty: "How many trainers came once, a few times or very often. The percentage are those who came at least 10 times, or at least twice when nobody came that often.",
  comebacks: "Trainers who came back after at least half a year away, with the longest breaks first.",
  milestones: "Trainers who reached a round number of check-ins this year, like their 50th or 100th. Counts all years. The club's own milestone comes first.",
  specialists: "Who checked in most often at each type of event, for the six most popular types. Needs at least three check-ins.",
  dreamTeams: "Pairs who were at the most events together. Everybody is only in one pair.",
  streaks: "Who came to the most event days in a row. Days without an event don't end a streak.",
  topTrainers: "The trainers with the most check-ins. You can pick how many are shown, with ten on each slide.",
  flaky: "Trainers who most often said they would come and then didn't check in, in percent. Needs at least five RSVPs. This can hurt feelings, so think twice or show it anonymously.",
  noShows: "Trainers with the most RSVPs without a check-in, as a number. This can hurt feelings, so think twice or show it anonymously.",
  member: "Announces who you pick under Member of the year, with their numbers and your message. Takes two slides. With two or three trainers each one gets a slide that shows the numbers first and then who it is, and the podium comes last.",
  fireworks: "A goodbye with fireworks at the end. Change the big text with \"Title & text\" and add your own line below it, like a happy new year.",
  summary: "The whole year on one picture to share. Trainers are only named here when their own slide is on.",
};

const CUSTOM_HELP: Record<string, string> = {
  list: "Your own list of names or things, with or without numbers in front.",
  text: "Your own text, for example a thank you or quotes.",
  photo: "Up to four of your own photos.",
};

// slideHelp returns the explanation of a slide from the catalog.
export function slideHelp(entry: WrappedCatalogEntry): string {
  if (entry.custom) {
    return CUSTOM_HELP[entry.kind ?? ""] ?? "";
  }
  if (entry.id.startsWith("cat:")) {
    return `The ${entry.id.slice(4)} events with the most check-ins, up to five.`;
  }
  return HELP[entry.id] ?? "";
}
