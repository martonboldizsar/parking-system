

export const index = 0;
let component_cache;
export const component = async () => component_cache ??= (await import('../entries/pages/_layout.svelte.js')).default;
export const imports = ["_app/immutable/nodes/0.Cx8BJ0QG.js","_app/immutable/chunks/DuLAg2he.js","_app/immutable/chunks/D9FQP20W.js"];
export const stylesheets = ["_app/immutable/assets/0.ubWh-4aP.css"];
export const fonts = ["_app/immutable/assets/remixicon.CZw4FkzQ.woff2","_app/immutable/assets/remixicon.S6an_USy.woff","_app/immutable/assets/remixicon.sqouR8Ox.ttf"];
