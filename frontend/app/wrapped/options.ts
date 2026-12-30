// Options of the selects in the Wrapped editor.

import type { SelectItem } from "@nuxt/ui";
import { ELEMENTS } from "./engine/designs/palettes.js";
import { isMix, TRANSITION_CHOICES } from "./engine/transitions.js";

// DEFAULT stands for "no own choice" in selects, which can't have an empty value.
export const DEFAULT = "default";

// transitionItems returns the transitions in groups, filter leaves some out.
export function transitionItems(filter: (value: string) => boolean = () => true, first: SelectItem[] = []): SelectItem[][] {
  const groups = TRANSITION_CHOICES.map(([group, choices]) => {
    const items = choices.filter(([value]) => filter(value)).map(([value, label]) => ({ value, label }));
    return items.length ? [...(group ? [{ type: "label" as const, label: group }] : []), ...items] : [];
  }).filter((group) => group.length);
  return first.length ? [first, ...groups] : groups;
}

// slideTransitionItems are the transitions a single slide can have: all but the mixes, and the default.
export const slideTransitionItems = (defaultLabel: string) => transitionItems((value) => !isMix(value), [{ value: DEFAULT, label: defaultLabel }]);

export const CREATURE_MOVES = [
  { value: "hop", label: "Only hop" },
  { value: "evolve", label: "Evolve when they come in" },
];

export const CREATURE_ENTER = [
  { value: "below", label: "Jumping up from below" },
  { value: "side", label: "Running in from the side" },
  { value: "above", label: "Falling from above" },
  { value: "mix", label: "A different way on every slide" },
];

// INTRO_ELEMENTS are the elements the first slide of the evolutions designs can have.
export const INTRO_ELEMENTS = Object.entries(ELEMENTS).map(([value, e]) => ({ value, label: e.label }));

export const LOGO = [
  { value: "design", label: "Matching the design" },
  { value: "square", label: "Rounded square" },
  { value: "whole", label: "Whole logo, nothing cut off" },
];

export const PICTURES = [
  { value: "design", label: "Matching the design" },
  { value: "square", label: "Rounded squares" },
];

export const REVEAL = [
  { value: "spotlight", label: "Spotlight show" },
  { value: "design", label: "Matching the design" },
];

export const PLACES = [
  { value: 0, label: "1st place" },
  { value: 1, label: "2nd place" },
  { value: 2, label: "3rd place" },
];
