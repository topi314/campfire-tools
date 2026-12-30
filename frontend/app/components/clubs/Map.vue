<script setup lang="ts">
/// <reference types="leaflet.markercluster" />
import type * as Leaflet from "leaflet";
import type { ClubListItem } from "~/types/clubs";
import "leaflet/dist/leaflet.css";
import "leaflet.markercluster/dist/MarkerCluster.css";

// Map shows clubs at their locations. Clubs close to each other merge into a bubble with their count until zoomed in.
const props = defineProps<{ clubs: ClubListItem[] }>();

const colorMode = useColorMode();
const container = useTemplateRef<HTMLElement>("container");

let L: typeof Leaflet;
let map: Leaflet.Map | undefined;
let tiles: Leaflet.LayerGroup | undefined;
let cluster: Leaflet.MarkerClusterGroup | undefined;

const located = computed(() => props.clubs.filter((club) => club.lat != null && club.lng != null));

const { me } = useAuth();

// The map is Positron in the light theme and Dark Matter in the dark one. Satellite can be picked in either.
type BaseMap = "map" | "satellite";
const baseMapItems = [
  { label: "Map", value: "map", icon: "i-lucide-map" },
  { label: "Satellite", value: "satellite", icon: "i-lucide-satellite" },
];
const storedBaseMap = useLocalStorage<string>("campfire-tools-club-map-base", "map");
// Anything else in the storage is the map.
const baseMap = computed<BaseMap>({
  get: () => (storedBaseMap.value === "satellite" ? "satellite" : "map"),
  set: (value) => (storedBaseMap.value = value),
});

const OSM_ATTRIBUTION = '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors';

interface TileLayerOptions {
  url: string;
  attribution: string;
  subdomains: string;
}

// Satellite is Esri's imagery with its borders and place names on top, but not its roads, which hide the imagery. With
// the key of the server the tiles come from Esri's service for accounts, which takes it as a token.
function satelliteLayers(): TileLayerOptions[] {
  const key = me.value?.esriApiKey?.trim();
  const base = key ? "https://ibasemaps-api.arcgis.com/arcgis/rest/services" : "https://server.arcgisonline.com/ArcGIS/rest/services";
  const token = key ? `?token=${encodeURIComponent(key)}` : "";
  return ["World_Imagery", "Reference/World_Boundaries_and_Places"].map((service, i) => ({
    url: `${base}/${service}/MapServer/tile/{z}/{y}/{x}${token}`,
    attribution: i ? "" : "&copy; Esri, Maxar, Earthstar Geographics",
    subdomains: "abc",
  }));
}

// The map is CARTO's Positron and Dark Matter. CARTO watermarks its tiles without the key of the server.
function tileLayers(): TileLayerOptions[] {
  if (baseMap.value === "satellite") return satelliteLayers();
  const key = me.value?.cartoApiKey?.trim();
  const style = colorMode.value === "dark" ? "dark_all" : "light_all";
  return [
    {
      url: `https://{s}.basemaps.cartocdn.com/${style}/{z}/{x}/{y}{r}.png${key ? `?key=${encodeURIComponent(key)}` : ""}`,
      attribution: `${OSM_ATTRIBUTION} &copy; <a href="https://carto.com/attributions">CARTO</a>`,
      subdomains: "abcd",
    },
  ];
}

function showTiles() {
  if (!map) return;
  tiles?.remove();
  tiles = L.layerGroup(tileLayers().map(({ url, ...options }) => L.tileLayer(url, { ...options, maxZoom: 19 }))).addTo(map);
}

function escapeHTML(text: string) {
  return text.replace(/[&<>"']/g, (char) => `&#${char.charCodeAt(0)};`);
}

// The external-link icon of Lucide, which the icon components can't render into Leaflet's HTML.
const EXTERNAL_ICON =
  '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h3"/></svg>';

// popup is a club's name and some facts, with links that open the club in a new tab, so the map stays as it is.
function popup(club: ClubListItem) {
  const url = `/clubs/${club.id}`;
  const country = countryName(club);
  // Each fact as HTML. The address links to Google Maps, like on the page of the club.
  const address = club.address && escapeHTML(club.address);
  const facts = [
    ["Members", club.members ? club.members.toLocaleString() : ""],
    ["Events", club.events.toLocaleString()],
    ["Country", country && escapeHTML(`${countryFlag(club.country)} ${country}`)],
    ["Address", address && club.mapUrl ? `<a class="club-map-popup-link" href="${escapeHTML(club.mapUrl)}" target="_blank" rel="noopener">${address}</a>` : address],
  ].filter(([, value]) => value);

  const el = document.createElement("div");
  el.className = "club-map-popup";
  el.innerHTML = `
    <a class="club-map-popup-head" href="${url}" target="_blank" rel="noopener">
      <img src="${escapeHTML(club.avatarUrl || "/default.png")}" alt="" onerror="this.onerror=null;this.src='/default.png'" />
      <strong>${escapeHTML(club.name)}</strong>
      ${club.createdByCommunityAmbassador ? '<img class="club-map-popup-ca" src="/community-ambassador.png" alt="Community Ambassador" title="Community Ambassador" />' : ""}
    </a>
    ${club.unavailableAt ? '<p class="club-map-popup-warning">Campfire no longer returns this club.</p>' : ""}
    <dl>${facts.map(([label, value]) => `<dt>${label}</dt><dd>${value}</dd>`).join("")}</dl>
    <a class="club-map-popup-open" href="${url}" target="_blank" rel="noopener">Open club ${EXTERNAL_ICON}</a>`;
  return el;
}

function marker(club: ClubListItem) {
  const icon = L.divIcon({
    className: "club-map-marker",
    // Some avatars are gone at Campfire, which shows the default picture.
    // Clubs of Community Ambassadors get their badge, like in the list.
    html: `<img src="${escapeHTML(club.avatarUrl || "/default.png")}" alt="" loading="lazy" onerror="this.onerror=null;this.src='/default.png'" />${club.createdByCommunityAmbassador ? '<img class="club-map-ca" src="/community-ambassador.png" alt="Community Ambassador" />' : ""}`,
    iconSize: [32, 32],
    iconAnchor: [16, 16],
    popupAnchor: [0, -16],
  });
  return L.marker([club.lat!, club.lng!], { icon, title: club.name, alt: club.name }).bindPopup(() => popup(club), { minWidth: 240, maxWidth: 320 });
}

// fitClubs moves the map to show all clubs, or the whole world without any.
function fitClubs(animate: boolean) {
  if (!map) return;
  const bounds = L.latLngBounds(located.value.map((club) => [club.lat!, club.lng!]));
  if (bounds.isValid()) map.fitBounds(bounds, { padding: [32, 32], maxZoom: 12, animate });
  else map.setView([30, 0], 2, { animate });
}

// The pins by club. A club of the same list keeps its pin through filtering, so a change of the filters only adds and
// removes the pins that differ, instead of building all of them again.
const pins = new WeakMap<ClubListItem, Leaflet.Marker>();
const pinOf = (club: ClubListItem) => {
  let pin = pins.get(club);
  if (!pin) {
    pin = marker(club);
    pins.set(club, pin);
  }
  return pin;
};
let shown = new Set<Leaflet.Marker>();

// showClubs puts the pins of the located clubs on the map, and moves it to them when they changed.
function showClubs(fit: boolean) {
  if (!map || !cluster) return;
  const next = new Set(located.value.map(pinOf));
  const removed = [...shown].filter((pin) => !next.has(pin));
  const added = [...next].filter((pin) => !shown.has(pin));
  shown = next;
  if (!removed.length && !added.length) return;
  cluster.removeLayers(removed);
  cluster.addLayers(added);
  if (fit) fitClubs(true);
}

onMounted(async () => {
  L = (await import("leaflet")).default;
  // markercluster adds itself to the global L.
  (globalThis as unknown as { L: typeof Leaflet }).L = L;
  await import("leaflet.markercluster");
  if (!container.value) return;

  map = L.map(container.value, { worldCopyJump: true, minZoom: 2 });
  // Leaflet's licence doesn't ask for its name on the map, unlike the map data and tiles.
  map.attributionControl.setPrefix(false);
  // The map starts at the clubs. Zooming there from the world would show the tiles of the world stretched until the
  // closer ones load.
  fitClubs(false);
  showTiles();
  cluster = L.markerClusterGroup({
    showCoverageOnHover: false,
    // Only pins that would cover each other merge, and none from about the zoom of a region on.
    maxClusterRadius: 24,
    disableClusteringAtZoom: 9,
    iconCreateFunction: (group) => {
      const count = group.getChildCount();
      const size = count < 10 ? 32 : count < 100 ? 40 : 48;
      return L.divIcon({ className: "club-map-cluster", html: `<span>${count}</span>`, iconSize: [size, size] });
    },
  });
  map.addLayer(cluster);
  showClubs(false);
});

// The map fills the space left by the filters, which changes with them and the screen.
useResizeObserver(container, () => map?.invalidateSize());

onBeforeUnmount(() => {
  map?.remove();
  map = undefined;
});

// While someone types in the search, the map waits for a pause instead of moving with every letter.
watchDebounced(located, () => showClubs(true), { debounce: 250 });
watch([baseMap, () => colorMode.value, () => me.value?.cartoApiKey, () => me.value?.esriApiKey], showTiles);
</script>

<template>
  <!-- Fills the rest of the page below the filters, however many rows they take. -->
  <div class="relative min-h-80 flex-1">
    <div ref="container" class="club-map h-full w-full overflow-hidden rounded-lg border border-default" />
    <!-- Above the panes and controls of Leaflet. -->
    <UTabs
      v-model="baseMap"
      :items="baseMapItems"
      :content="false"
      size="sm"
      class="absolute top-3 right-3 z-1000 w-auto rounded-lg shadow-md"
      aria-label="Base map"
    />
  </div>
</template>

<style>
.club-map {
  background: var(--ui-bg-muted);
  font: inherit;
  z-index: 0;
}

.club-map .leaflet-popup-content-wrapper,
.club-map .leaflet-popup-tip {
  background: var(--ui-bg-elevated);
  color: var(--ui-text);
}

.club-map .leaflet-popup-content {
  margin: 12px 14px;
}

/* The zoom buttons in the colors of the site, like the base map select next to them. */
.club-map .leaflet-bar {
  border: 1px solid var(--ui-border-accented);
  border-radius: calc(var(--ui-radius) * 1.5);
  box-shadow: 0 4px 6px -1px rgb(0 0 0 / 0.1), 0 2px 4px -2px rgb(0 0 0 / 0.1);
  overflow: hidden;
}

.club-map .leaflet-bar a {
  width: 30px;
  height: 30px;
  line-height: 30px;
  background: var(--ui-bg);
  color: var(--ui-text-highlighted);
  border-bottom: 1px solid var(--ui-border);
  border-radius: 0 !important;
}

.club-map .leaflet-bar a:last-child {
  border-bottom: none;
}

.club-map .leaflet-bar a:hover {
  background: var(--ui-bg-elevated);
}

.club-map .leaflet-bar a.leaflet-disabled {
  background: var(--ui-bg);
  color: var(--ui-text-dimmed);
}

/* The credits of the map data and tiles, which have to stay, small in the corner. */
.club-map .leaflet-control-attribution {
  padding: 1px 6px;
  border-top-left-radius: 4px;
  background: color-mix(in oklab, var(--ui-bg) 75%, transparent);
  color: var(--ui-text-muted);
  font-size: 10px;
  line-height: 1.5;
}

.club-map .leaflet-control-attribution a {
  color: var(--ui-text);
}

.club-map-popup {
  display: flex;
  flex-direction: column;
  gap: 10px;
  font-size: 13px;
}

.club-map-popup a {
  color: inherit;
  text-decoration: none;
}

.club-map-popup-head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-right: 12px;
}

.club-map-popup-head img {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 9999px;
  object-fit: cover;
}

.club-map-popup-head .club-map-popup-ca {
  width: 16px;
  height: 16px;
  border-radius: 0;
}

.club-map-popup-head strong {
  color: var(--ui-text-highlighted);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.3;
}

.club-map-popup-head:hover strong {
  color: var(--ui-primary);
}

.club-map-popup-warning {
  margin: 0 !important;
  color: var(--ui-warning);
}

.club-map-popup dl {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 2px 12px;
  margin: 0;
}

.club-map-popup dt {
  color: var(--ui-text-muted);
}

.club-map-popup dd {
  margin: 0;
  color: var(--ui-text);
}

.club-map-popup .club-map-popup-link {
  color: var(--ui-primary);
}

.club-map-popup .club-map-popup-link:hover {
  text-decoration: underline;
}

.club-map-popup .club-map-popup-open {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 6px 10px;
  border-radius: calc(var(--ui-radius) * 1.5);
  background: var(--ui-primary);
  color: var(--ui-bg);
  font-weight: 500;
}

.club-map-popup .club-map-popup-open:hover {
  opacity: 0.9;
}

.club-map-popup-open svg {
  width: 14px;
  height: 14px;
}

.club-map .leaflet-popup-close-button {
  color: var(--ui-text-muted) !important;
}

/* Stronger than the "width: auto" of Leaflet for images of markers. */
.club-map .leaflet-marker-pane .club-map-marker img {
  width: 32px;
  height: 32px;
  border-radius: 9999px;
  border: 2px solid var(--ui-bg);
  box-shadow: 0 0 0 2px var(--ui-primary);
  object-fit: cover;
  background: var(--ui-bg-muted);
}

/* The Community Ambassador badge at the top left of a pin, stronger than the size of the avatar. */
.club-map .leaflet-marker-pane .club-map-marker img.club-map-ca {
  position: absolute;
  top: -5px;
  left: -5px;
  width: 16px;
  height: 16px;
  border: none;
  border-radius: 0;
  box-shadow: none;
  background: none;
  filter: drop-shadow(0 0 1px var(--ui-bg)) drop-shadow(0 1px 1px rgb(0 0 0 / 0.4));
}

.club-map-cluster {
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 9999px;
  background: color-mix(in oklab, var(--ui-primary) 35%, transparent);
}

.club-map-cluster span {
  display: flex;
  align-items: center;
  justify-content: center;
  width: calc(100% - 8px);
  height: calc(100% - 8px);
  border-radius: 9999px;
  background: var(--ui-primary);
  color: var(--ui-bg);
  font-weight: 600;
  font-size: 13px;
}
</style>
