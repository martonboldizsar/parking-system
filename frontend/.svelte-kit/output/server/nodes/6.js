import * as server from '../entries/pages/(app)/dashboard/_page.server.ts.js';

export const index = 6;
let component_cache;
export const component = async () => component_cache ??= (await import('../entries/pages/(app)/dashboard/_page.svelte.js')).default;
export { server };
export const server_id = "src/routes/(app)/dashboard/+page.server.ts";
export const imports = ["_app/immutable/nodes/6.D10bKPas.js","_app/immutable/chunks/DuLAg2he.js","_app/immutable/chunks/D9FQP20W.js","_app/immutable/chunks/Cm3R24yO.js"];
export const stylesheets = [];
export const fonts = [];
