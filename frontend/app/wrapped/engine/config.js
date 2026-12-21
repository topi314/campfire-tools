// Where Wrapped finds its files and the numbers of a club. Fonts, music and the creatures ship with the website, the
// numbers come from the website API.

// STATIC is where the website has the fonts, music and pictures of Wrapped.
export const STATIC = "";

// API is the website API of the backend.
export const API = "/api/web";

// staticURL returns the address of a file under STATIC, path without a leading slash.
export const staticURL = (path) => `${STATIC}/${path}`;

// clubWrappedURL returns the base address of a club's Wrapped in the API.
export const clubWrappedURL = (clubID) => `${API}/clubs/${encodeURIComponent(clubID)}/wrapped`;

// Tracks from the music folder were served under the tracker before, and saved projects still name them that way.
const LEGACY_MUSIC = "/tracker/wrapped/music/";
const MUSIC = `${API}/wrapped/music/`;

// The built-in tracks were served by the backend under /static before, and saved projects still name them that way.
const LEGACY_STATIC = "/static/";

// trackID returns the name a project uses for a track, the same for old and new projects.
export const trackID = (track) => {
    if (typeof track !== "string") return track;
    if (track.startsWith(LEGACY_MUSIC)) return MUSIC + track.slice(LEGACY_MUSIC.length);
    if (track.startsWith(LEGACY_STATIC)) return staticURL(track.slice(LEGACY_STATIC.length));
    return track;
};
