import * as server from '../entries/pages/(app)/bookings/_page.server.ts.js';

export const index = 5;
let component_cache;
export const component = async () => component_cache ??= (await import('../entries/pages/(app)/bookings/_page.svelte.js')).default;
export { server };
export const server_id = "src/routes/(app)/bookings/+page.server.ts";
export const imports = ["_app/immutable/nodes/5.DMDG9zjq.js","_app/immutable/chunks/DuLAg2he.js","_app/immutable/chunks/D9FQP20W.js","_app/immutable/chunks/Cm3R24yO.js"];
export const stylesheets = [];
export const fonts = [];
