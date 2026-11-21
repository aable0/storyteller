// Render every page in the browser only (no server-side rendering).
//
// Login state lives in the backend's httpOnly cookie, which only the
// browser sends, so the SvelteKit server couldn't know who is logged in
// anyway. It also makes the module-level session state in
// $lib/session.svelte.ts safe: on a server, one copy of that module
// would be shared by every visitor. See docs/decisions.md.
export const ssr = false;
