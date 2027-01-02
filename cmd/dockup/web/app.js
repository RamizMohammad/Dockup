(() => {
'use strict';

// =====================================================================
//  DOM helpers
// =====================================================================
// Element.append() stringifies arrays and null ("[object HTMLDivElement]",
// "null"). The UI composes optional and list children everywhere, so append
// is made to flatten arrays and skip null/undefined/false, like h() does.
(() => {
  const native = Element.prototype.append;
  Element.prototype.append = function (...kids) {
    const out = [];
    const walk = (k) => { if (k === null || k === undefined || k === false) return; if (Array.isArray(k)) k.forEach(walk); else out.push(k); };
    kids.forEach(walk);
    return native.apply(this, out);
  };
})();
const SVGNS = 'http://www.w3.org/2000/svg';
const ICONS = {
  // Dockup icons v3: 24px grid, round caps and joins. Names the app used before map to the new drawings.
  logo: '<polyline points="16 18 22 12 16 6"/><polyline points="8 6 2 12 8 18"/>',
  grid: "<rect x=\"3.5\" y=\"3.5\" width=\"7\" height=\"9\" rx=\"1.5\"/><rect x=\"13.5\" y=\"3.5\" width=\"7\" height=\"5\" rx=\"1.5\"/><rect x=\"13.5\" y=\"11.5\" width=\"7\" height=\"9\" rx=\"1.5\"/><rect x=\"3.5\" y=\"15.5\" width=\"7\" height=\"5\" rx=\"1.5\"/>",
  folder: "<path d=\"M3.5 7.5a2 2 0 0 1 2-2h3.6a1.5 1.5 0 0 1 1.1.5l1.6 1.5h6.7a2 2 0 0 1 2 2v8.5a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2z\"/><path d=\"M3.5 10.5h17\"/>",
  terminal: "<rect x=\"3\" y=\"4.5\" width=\"18\" height=\"15\" rx=\"2\"/><path d=\"m7 10 2.5 2.5L7 15M12 15h5\"/>",
  server: "<rect x=\"3.5\" y=\"4\" width=\"17\" height=\"7\" rx=\"1.75\"/><rect x=\"3.5\" y=\"13\" width=\"17\" height=\"7\" rx=\"1.75\"/><path d=\"M11 7.5h6M11 16.5h6\"/><circle cx=\"7\" cy=\"7.5\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/><circle cx=\"7\" cy=\"16.5\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/>",
  key: "<circle cx=\"8\" cy=\"15.5\" r=\"4.5\"/><path d=\"M11.2 12.3 20 3.5M16.5 7l2.5 2.5M14 9.5l2 2\"/>",
  users: "<circle cx=\"9\" cy=\"8\" r=\"3.5\"/><path d=\"M2.5 20a6.5 6.5 0 0 1 13 0\"/><path d=\"M15.5 4.6a3.5 3.5 0 0 1 0 6.8M18 14.3a6.5 6.5 0 0 1 3.5 5.7\"/>",
  sliders: "<path d=\"M4 7h9M17 7h3M4 17h3M11 17h9\"/><circle cx=\"15\" cy=\"7\" r=\"2\"/><circle cx=\"9\" cy=\"17\" r=\"2\"/>",
  list: "<path d=\"M9 6.5h11M9 12h11M9 17.5h11\"/><circle cx=\"4.75\" cy=\"6.5\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/><circle cx=\"4.75\" cy=\"12\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/><circle cx=\"4.75\" cy=\"17.5\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/>",
  search: "<circle cx=\"11\" cy=\"11\" r=\"6.5\"/><path d=\"m16 16 4.5 4.5\"/>",
  moon: "<path d=\"M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z\"/>",
  sun: "<circle cx=\"12\" cy=\"12\" r=\"4\"/><path d=\"M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4\"/>",
  plus: "<path d=\"M12 5v14M5 12h14\"/>",
  rocket: "<path d=\"M12 14.5V3.5M7.5 8 12 3.5 16.5 8\"/><path d=\"M4 13v5.5a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V13\"/>",
  refresh: "<path d=\"M20 12a8 8 0 0 1-14 5.3M4 12a8 8 0 0 1 14-5.3\"/><path d=\"M18.5 3v4h-4M5.5 21v-4h4\"/>",
  download: "<path d=\"M12 4v11M7.5 10.5 12 15l4.5-4.5\"/><path d=\"M4 16.5v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2\"/>",
  pause: "<rect x=\"6\" y=\"5\" width=\"4\" height=\"14\" rx=\"1\"/><rect x=\"14\" y=\"5\" width=\"4\" height=\"14\" rx=\"1\"/>",
  stop: "<rect x=\"5.5\" y=\"5.5\" width=\"13\" height=\"13\" rx=\"2\"/>",
  trash: "<path d=\"M4 6.5h16M9.5 6.5v-2a1 1 0 0 1 1-1h3a1 1 0 0 1 1 1v2\"/><path d=\"m6 6.5 1 12.2a2 2 0 0 0 2 1.8h6a2 2 0 0 0 2-1.8l1-12.2\"/><path d=\"M10 10.5v6M14 10.5v6\"/>",
  history: "<path d=\"M3.5 4.5V9H8\"/><path d=\"M4 9a8.5 8.5 0 1 1-.3 4.5\"/><path d=\"M12 8v4l3 2\"/>",
  columns: "<rect x=\"3.5\" y=\"4\" width=\"17\" height=\"16\" rx=\"2\"/><path d=\"M9.5 4v16M14.5 4v16\"/>",
  webhook: "<circle cx=\"12\" cy=\"6\" r=\"2.5\"/><circle cx=\"5.5\" cy=\"17.5\" r=\"2.5\"/><circle cx=\"18.5\" cy=\"17.5\" r=\"2.5\"/><path d=\"M10.8 8.2 7 15M13.2 8.2 17 15M8 17.5h8\"/>",
  check: "<path d=\"m5 12.5 4.5 4.5L19 7.5\"/>",
  x: "<path d=\"M6 6l12 12M18 6 6 18\"/>",
  menu: "<path d=\"M4 7h16M4 12h16M4 17h16\"/>",
  loader: "<path d=\"M20.5 12a8.5 8.5 0 1 1-5.9-8.1\"/>",
  down: "<path d=\"m6 9 6 6 6-6\"/>",
  right: "<path d=\"m9 6 6 6-6 6\"/>",
  left: "<path d=\"M19 12H5M11 6l-6 6 6 6\"/>",
  copy: "<rect x=\"8.5\" y=\"8.5\" width=\"12\" height=\"12\" rx=\"2\"/><path d=\"M15.5 8.5v-3a2 2 0 0 0-2-2h-8a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h3\"/>",
  eye: "<path d=\"M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z\"/><circle cx=\"12\" cy=\"12\" r=\"3\"/>",
  eyeoff: "<path d=\"M9.9 5.8a9.8 9.8 0 0 1 2.1-.3c6 0 9.5 6.5 9.5 6.5a16 16 0 0 1-2.4 3.2M6.3 7.1C3.9 8.8 2.5 12 2.5 12S6 18.5 12 18.5c1.7 0 3.2-.5 4.5-1.2\"/><path d=\"M9.9 9.9a3 3 0 0 0 4.2 4.2M3.5 3.5l17 17\"/>",
  alert: "<path d=\"M10.3 4.4 3 17.2a2 2 0 0 0 1.7 3h14.6a2 2 0 0 0 1.7-3L13.7 4.4a2 2 0 0 0-3.4 0z\"/><path d=\"M12 9.5v4\"/><circle cx=\"12\" cy=\"16.8\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/>",
  info: "<circle cx=\"12\" cy=\"12\" r=\"8.5\"/><path d=\"M12 11v5.5\"/><circle cx=\"12\" cy=\"7.9\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/>",
  google: '<g stroke="none" transform="scale(.5)"><path fill="#EA4335" d="M24 9.5c3.54 0 6.71 1.22 9.21 3.6l6.85-6.85C35.9 2.38 30.47 0 24 0 14.62 0 6.51 5.38 2.56 13.22l7.98 6.19C12.43 13.72 17.74 9.5 24 9.5z"/><path fill="#4285F4" d="M46.98 24.55c0-1.57-.15-3.09-.38-4.55H24v9.02h12.94c-.58 2.96-2.26 5.48-4.78 7.18l7.73 6c4.51-4.18 7.09-10.36 7.09-17.65z"/><path fill="#FBBC05" d="M10.53 28.59c-.48-1.45-.76-2.99-.76-4.59s.27-3.14.76-4.59l-7.98-6.19C.92 16.46 0 20.12 0 24c0 3.88.92 7.54 2.56 10.78l7.97-6.19z"/><path fill="#34A853" d="M24 48c6.48 0 11.93-2.13 15.89-5.81l-7.73-6c-2.15 1.45-4.92 2.3-8.16 2.3-6.26 0-11.57-4.22-13.47-9.91l-7.98 6.19C6.51 42.62 14.62 48 24 48z"/></g>',
  github: '<path stroke="none" fill="currentColor" d="M12 .5C5.65.5.5 5.65.5 12c0 5.08 3.29 9.39 7.86 10.91.58.1.79-.25.79-.56v-1.96c-3.2.7-3.87-1.54-3.87-1.54-.52-1.33-1.28-1.69-1.28-1.69-1.04-.71.08-.7.08-.7 1.16.08 1.77 1.19 1.77 1.19 1.03 1.76 2.7 1.25 3.35.96.1-.75.4-1.25.73-1.54-2.55-.29-5.24-1.28-5.24-5.68 0-1.26.45-2.28 1.19-3.09-.12-.29-.52-1.46.11-3.05 0 0 .97-.31 3.17 1.18a11 11 0 0 1 5.77 0c2.2-1.49 3.17-1.18 3.17-1.18.63 1.59.23 2.76.11 3.05.74.81 1.19 1.83 1.19 3.09 0 4.41-2.69 5.38-5.25 5.67.41.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.56A11.5 11.5 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5z"/>',
  git: "<circle cx=\"6.5\" cy=\"5.5\" r=\"2\"/><circle cx=\"6.5\" cy=\"18.5\" r=\"2\"/><circle cx=\"17.5\" cy=\"7.5\" r=\"2\"/><path d=\"M6.5 7.5v9M17.5 9.5c0 3.5-2.4 5-5.5 5s-5.5.5-5.5 2\"/>",
  clock: "<circle cx=\"12\" cy=\"12\" r=\"8.5\"/><path d=\"M12 7.5V12l3 2\"/>",
  logout: "<path d=\"M9.5 20.5H6a2 2 0 0 1-2-2v-13a2 2 0 0 1 2-2h3.5\"/><path d=\"M15.5 16.5 20 12l-4.5-4.5M20 12H9.5\"/>",
  user: "<circle cx=\"12\" cy=\"8\" r=\"4\"/><path d=\"M4.5 20.5a7.5 7.5 0 0 1 15 0\"/>",
  shield: "<path d=\"M12 3 19.5 6v5.5c0 4.5-3.2 7.7-7.5 9.5-4.3-1.8-7.5-5-7.5-9.5V6z\"/><path d=\"m9 12 2 2 4-4\"/>",
  more: "<circle cx=\"5.5\" cy=\"12\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/><circle cx=\"12\" cy=\"12\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/><circle cx=\"18.5\" cy=\"12\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/>",
  edit: "<path d=\"M4 20h4L19 9a2.8 2.8 0 0 0-4-4L4 16z\"/><path d=\"m13.5 6.5 4 4\"/>",
  arrowdown: "<path d=\"M12 5v14M6 13l6 6 6-6\"/>",
  arrowup: "<path d=\"M12 19V5M6 11l6-6 6 6\"/>",
  globe: "<circle cx=\"12\" cy=\"12\" r=\"8.5\"/><path d=\"M3.5 12h17M12 3.5c2.5 2.6 3.5 5.4 3.5 8.5s-1 5.9-3.5 8.5c-2.5-2.6-3.5-5.4-3.5-8.5s1-5.9 3.5-8.5z\"/>",
  lock: "<rect x=\"4.5\" y=\"10.5\" width=\"15\" height=\"10\" rx=\"2\"/><path d=\"M8 10.5v-3a4 4 0 0 1 8 0v3M12 14.5v2\"/>",
  play: "<path d=\"M7.5 5.3v13.4a1 1 0 0 0 1.5.86l10.7-6.7a1 1 0 0 0 0-1.72L9 4.44a1 1 0 0 0-1.5.86z\"/>",
  rollback: "<path d=\"M3.5 4.5v5h5\"/><path d=\"M4.2 9.5A8 8 0 1 1 4.5 15\"/>",
  power: "<path d=\"M12 3.5v8\"/><path d=\"M7 6.3a7.5 7.5 0 1 0 10 0\"/>",
  layers: "<path d=\"m12 3.5 8.5 4.5-8.5 4.5L3.5 8z\"/><path d=\"m3.5 12 8.5 4.5 8.5-4.5M3.5 16l8.5 4.5 8.5-4.5\"/>",
  box: "<path d=\"M12 3 20 7.5v9L12 21l-8-4.5v-9z\"/><path d=\"M4 7.5 12 12l8-4.5M12 12v9\"/>",
  activity: "<path d=\"M3 12h4l2.5-6 5 12 2.5-6h4\"/>",
  book: "<path d=\"M12 6.5C10.5 5 8 4.5 3.5 4.5v14c4.5 0 7 .5 8.5 2 1.5-1.5 4-2 8.5-2v-14c-4.5 0-7 .5-8.5 2z\"/><path d=\"M12 6.5v14\"/>",
  help: "<circle cx=\"12\" cy=\"12\" r=\"8.5\"/><path d=\"M9.6 9.6a2.5 2.5 0 1 1 3.4 2.3c-.6.3-1 .8-1 1.5v.3\"/><circle cx=\"12\" cy=\"16.8\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/>",
  file: "<path d=\"M14 3.5H7a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-10z\"/><path d=\"M14 3.5v5h5\"/>",
  telegram: "<path d=\"M20.5 3.5 10 14M20.5 3.5 14 20.5l-4-6.5-6.5-4z\"/>",
  chat: "<path d=\"M4 19V6.5a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H8z\"/><path d=\"M8.5 10.5h7\"/>",
  hash: "<path d=\"M4.5 9h15M4.5 15h15M10 4 8 20M16 4l-2 16\"/>",
  send: "<path d=\"M20.5 3.5 10 14M20.5 3.5 14 20.5l-4-6.5-6.5-4z\"/>",
  mail: "<rect x=\"3\" y=\"5\" width=\"18\" height=\"14\" rx=\"2\"/><path d=\"m3.5 6.5 8.5 6.5 8.5-6.5\"/>",
  dashboard: "<rect x=\"3.5\" y=\"3.5\" width=\"7\" height=\"9\" rx=\"1.5\"/><rect x=\"13.5\" y=\"3.5\" width=\"7\" height=\"5\" rx=\"1.5\"/><rect x=\"13.5\" y=\"11.5\" width=\"7\" height=\"9\" rx=\"1.5\"/><rect x=\"3.5\" y=\"15.5\" width=\"7\" height=\"5\" rx=\"1.5\"/>",
  projects: "<path d=\"M3.5 7.5a2 2 0 0 1 2-2h3.6a1.5 1.5 0 0 1 1.1.5l1.6 1.5h6.7a2 2 0 0 1 2 2v8.5a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2z\"/><path d=\"M3.5 10.5h17\"/>",
  builds: "<rect x=\"3\" y=\"4.5\" width=\"18\" height=\"15\" rx=\"2\"/><path d=\"m7 10 2.5 2.5L7 15M12 15h5\"/>",
  logs: "<rect x=\"4\" y=\"3.5\" width=\"16\" height=\"17\" rx=\"2\"/><path d=\"M8 8h8M8 12h8M8 16h4.5\"/>",
  servers: "<rect x=\"3.5\" y=\"4\" width=\"17\" height=\"7\" rx=\"1.75\"/><rect x=\"3.5\" y=\"13\" width=\"17\" height=\"7\" rx=\"1.75\"/><path d=\"M11 7.5h6M11 16.5h6\"/><circle cx=\"7\" cy=\"7.5\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/><circle cx=\"7\" cy=\"16.5\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/>",
  credentials: "<circle cx=\"8\" cy=\"15.5\" r=\"4.5\"/><path d=\"M11.2 12.3 20 3.5M16.5 7l2.5 2.5M14 9.5l2 2\"/>",
  settings: "<path d=\"M4 7h9M17 7h3M4 17h3M11 17h9\"/><circle cx=\"15\" cy=\"7\" r=\"2\"/><circle cx=\"9\" cy=\"17\" r=\"2\"/>",
  audit: "<path d=\"M9 4.5H7a2 2 0 0 0-2 2V19a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V6.5a2 2 0 0 0-2-2h-2\"/><rect x=\"9\" y=\"3\" width=\"6\" height=\"3\" rx=\"1\"/><path d=\"m9 13.5 2 2 4-4\"/>",
  guide: "<path d=\"M12 6.5C10.5 5 8 4.5 3.5 4.5v14c4.5 0 7 .5 8.5 2 1.5-1.5 4-2 8.5-2v-14c-4.5 0-7 .5-8.5 2z\"/><path d=\"M12 6.5v14\"/>",
  alerts: "<path d=\"M6 16.5V11a6 6 0 0 1 12 0v5.5l1.5 2h-15z\"/><path d=\"M10 21a2.2 2.2 0 0 0 4 0\"/>",
  webhooks: "<circle cx=\"12\" cy=\"6\" r=\"2.5\"/><circle cx=\"5.5\" cy=\"17.5\" r=\"2.5\"/><circle cx=\"18.5\" cy=\"17.5\" r=\"2.5\"/><path d=\"M10.8 8.2 7 15M13.2 8.2 17 15M8 17.5h8\"/>",
  stacks: "<path d=\"m12 3.5 8.5 4.5-8.5 4.5L3.5 8z\"/><path d=\"m3.5 12 8.5 4.5 8.5-4.5M3.5 16l8.5 4.5 8.5-4.5\"/>",
  board: "<rect x=\"3.5\" y=\"4\" width=\"17\" height=\"16\" rx=\"2\"/><path d=\"M9.5 4v16M14.5 4v16\"/>",
  deploy: "<path d=\"M12 14.5V3.5M7.5 8 12 3.5 16.5 8\"/><path d=\"M4 13v5.5a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V13\"/>",
  rerun: "<path d=\"M20 12a8 8 0 0 1-14 5.3M4 12a8 8 0 0 1 14-5.3\"/><path d=\"M18.5 3v4h-4M5.5 21v-4h4\"/>",
  update: "<circle cx=\"12\" cy=\"12\" r=\"8.5\"/><path d=\"M12 16V8M8.5 11.5 12 8l3.5 3.5\"/>",
  add: "<path d=\"M12 5v14M5 12h14\"/>",
  filter: "<path d=\"M4 5h16l-6.2 7.5V18l-3.6 2v-7.5z\"/>",
  external: "<path d=\"M13.5 4.5h6v6M19.5 4.5 11 13\"/><path d=\"M17 14v4.5a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V9.5a2 2 0 0 1 2-2h4.5\"/>",
  link: "<path d=\"M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1\"/><path d=\"M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1\"/>",
  close: "<path d=\"M6 6l12 12M18 6 6 18\"/>",
  success: "<circle cx=\"12\" cy=\"12\" r=\"8.5\"/><path d=\"m8.5 12.3 2.4 2.4 4.6-4.9\"/>",
  failed: "<circle cx=\"12\" cy=\"12\" r=\"8.5\"/><path d=\"m9.2 9.2 5.6 5.6M14.8 9.2l-5.6 5.6\"/>",
  warning: "<path d=\"M10.3 4.4 3 17.2a2 2 0 0 0 1.7 3h14.6a2 2 0 0 0 1.7-3L13.7 4.4a2 2 0 0 0-3.4 0z\"/><path d=\"M12 9.5v4\"/><circle cx=\"12\" cy=\"16.8\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/>",
  running: "<circle cx=\"12\" cy=\"12\" r=\"8.5\" opacity=\".28\"/><path d=\"M12 3.5a8.5 8.5 0 0 1 8.5 8.5\"/><path d=\"M10.5 9.3v5.4l4.2-2.7z\" fill=\"currentColor\"/>",
  queued: "<circle cx=\"12\" cy=\"12\" r=\"8.5\" stroke-dasharray=\"2.4 2.9\"/><path d=\"M12 8v4l2.6 1.6\"/>",
  cancelled: "<circle cx=\"12\" cy=\"12\" r=\"8.5\"/><path d=\"m6 18 12-12\"/>",
  skipped: "<circle cx=\"12\" cy=\"12\" r=\"8.5\"/><path d=\"m9 8.8 3.4 3.2L9 15.2M14.8 8.8v6.4\"/>",
  paused: "<circle cx=\"12\" cy=\"12\" r=\"8.5\"/><path d=\"M10 9v6M14 9v6\"/>",
  container: "<rect x=\"3\" y=\"6.5\" width=\"18\" height=\"11\" rx=\"1.5\"/><path d=\"M7.5 9.5v5M10.5 9.5v5M13.5 9.5v5M16.5 9.5v5\"/>",
  image: "<path d=\"M12 3 20 7.5v9L12 21l-8-4.5v-9z\"/><path d=\"M4 7.5 12 12l8-4.5M12 12v9\"/>",
  compose: "<path d=\"M14 3.5H7a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-10z\"/><path d=\"M14 3.5v5h5M8.5 13h7M8.5 16.5h4\"/>",
  branch: "<circle cx=\"6.5\" cy=\"5.5\" r=\"2\"/><circle cx=\"6.5\" cy=\"18.5\" r=\"2\"/><circle cx=\"17.5\" cy=\"7.5\" r=\"2\"/><path d=\"M6.5 7.5v9M17.5 9.5c0 3.5-2.4 5-5.5 5s-5.5.5-5.5 2\"/>",
  commit: "<circle cx=\"12\" cy=\"12\" r=\"3.5\"/><path d=\"M3 12h5.5M15.5 12H21\"/>",
  tag: "<path d=\"M3.5 12.4V4.5a1 1 0 0 1 1-1h7.9a1 1 0 0 1 .7.3l7.6 7.6a1 1 0 0 1 0 1.4l-7.9 7.9a1 1 0 0 1-1.4 0l-7.6-7.6a1 1 0 0 1-.3-.7z\"/><circle cx=\"8\" cy=\"8\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/>",
  variables: "<path d=\"M8.5 4H8a2 2 0 0 0-2 2v3.5L4 12l2 2.5V18a2 2 0 0 0 2 2h.5M15.5 4h.5a2 2 0 0 1 2 2v3.5l2 2.5-2 2.5V18a2 2 0 0 1-2 2h-.5\"/>",
  agent: "<rect x=\"3.5\" y=\"12\" width=\"11\" height=\"8.5\" rx=\"1.75\"/><path d=\"M10 16.25h1.5M13 9.5 20 3.5M15.5 3.5H20V8\"/><circle cx=\"7\" cy=\"16.25\" r=\"1.25\" fill=\"currentColor\" stroke=\"none\"/>",
  loadbalancer: "<circle cx=\"12\" cy=\"5\" r=\"2\"/><path d=\"M12 7v8M5.5 15v-1.5a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2V15\"/><rect x=\"3.5\" y=\"15\" width=\"4\" height=\"5\" rx=\"1\"/><rect x=\"10\" y=\"15\" width=\"4\" height=\"5\" rx=\"1\"/><rect x=\"16.5\" y=\"15\" width=\"4\" height=\"5\" rx=\"1\"/>",
  autoscale: "<rect x=\"3.5\" y=\"12.5\" width=\"8\" height=\"8\" rx=\"1.5\"/><path d=\"M8 8.5V7a2 2 0 0 1 2-2h1M15 5h3.5a2 2 0 0 1 2 2v3.5M20.5 14v2.5a2 2 0 0 1-2 2H15\"/><path d=\"m13 11 4.5-4.5M14 6.5h3.5V10\"/>",
  cache: "<ellipse cx=\"12\" cy=\"6\" rx=\"7.5\" ry=\"2.5\"/><path d=\"M4.5 6v12c0 1.4 3.4 2.5 7.5 2.5s7.5-1.1 7.5-2.5V6M4.5 12c0 1.4 3.4 2.5 7.5 2.5s7.5-1.1 7.5-2.5\"/>",
  cpu: "<rect x=\"6.5\" y=\"6.5\" width=\"11\" height=\"11\" rx=\"1.5\"/><path d=\"M9.5 3.5v3M14.5 3.5v3M9.5 17.5v3M14.5 17.5v3M3.5 9.5h3M3.5 14.5h3M17.5 9.5h3M17.5 14.5h3\"/>",
  memory: "<rect x=\"3\" y=\"6.5\" width=\"18\" height=\"10.5\" rx=\"1.5\"/><path d=\"M7 17v3M12 17v3M17 17v3M7 10v3.5M12 10v3.5M17 10v3.5\"/>",
  calendar: "<rect x=\"3.5\" y=\"5\" width=\"17\" height=\"15.5\" rx=\"2\"/><path d=\"M3.5 10h17M8 3v4M16 3v4\"/>",
  "chevron-down": "<path d=\"m6 9 6 6 6-6\"/>",
  "chevron-right": "<path d=\"m9 6 6 6-6 6\"/>",
  "arrow-left": "<path d=\"M19 12H5M11 6l-6 6 6 6\"/>",
  "arrow-up": "<path d=\"M12 19V5M6 11l6-6 6 6\"/>",
  "arrow-down": "<path d=\"M12 5v14M6 13l6 6 6-6\"/>",
};

function icon(name, cls) {
  const s = document.createElementNS(SVGNS, 'svg');
  s.setAttribute('viewBox', '0 0 24 24');
  s.setAttribute('class', 'i' + (cls ? ' ' + cls : ''));
  s.setAttribute('aria-hidden', 'true');
  s.innerHTML = ICONS[name] || ''; // constant markup only
  return s;
}

// The Dockup logo: Dockhand, a dock worker in a blue hard hat. The square
// mark (his head on an ink tile) is for small sizes; the round badge is for
// places with room (48 px and up). Constant markup only.
const BRAND_MARK = '<rect width="64" height="64" rx="15" fill="#101828"/><circle cx="32" cy="39" r="15" fill="#F2C29B"/><path d="M15 32A17 17 0 0 1 49 32Z" fill="#2563EB"/><rect x="10" y="30" width="44" height="6" rx="3" fill="#2563EB"/><path d="M28 22l4-4 4 4" fill="none" stroke="#FFFFFF" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/><circle cx="26.5" cy="43" r="2.4" fill="#101828"/><circle cx="37.5" cy="43" r="2.4" fill="#101828"/><path d="M27 48.5Q32 52 37 48.5" fill="none" stroke="#101828" stroke-width="2.4" stroke-linecap="round"/>';
const BRAND_BADGE = '<defs><clipPath id="CID"><circle cx="64" cy="64" r="56"/></clipPath></defs><circle class="o" cx="64" cy="64" r="63" fill="#101828"/><circle cx="64" cy="64" r="60" fill="#101828"/><circle cx="64" cy="64" r="56" fill="#EFF4FF"/><g clip-path="url(#CID)"><rect x="0" y="96" width="128" height="40" fill="#B4F02C" opacity=".18"/><path d="M22 132C22 104 38 92 64 92S106 104 106 132Z" fill="#B4F02C"/><path d="M48 94L56 132H48L40 98ZM80 94L72 132H80L88 98Z" fill="#2563EB"/><path d="M57 92H71L64 102Z" fill="#F2C29B"/><rect x="57" y="80" width="14" height="14" rx="4" fill="#F2C29B"/><circle cx="64" cy="64" r="22" fill="#F2C29B"/><circle cx="42.5" cy="66" r="4" fill="#F2C29B"/><circle cx="85.5" cy="66" r="4" fill="#F2C29B"/><circle cx="56" cy="66" r="2.8" fill="#101828"/><circle cx="72" cy="66" r="2.8" fill="#101828"/><circle cx="51" cy="73" r="3.6" fill="#FF63EA" opacity=".35"/><circle cx="77" cy="73" r="3.6" fill="#FF63EA" opacity=".35"/><path d="M57 74Q64 80.5 71 74" fill="none" stroke="#101828" stroke-width="3" stroke-linecap="round"/><path d="M40 56A24 24 0 0 1 88 56Z" fill="#2563EB"/><rect x="34" y="53" width="60" height="7" rx="3.5" fill="#2563EB" stroke="#101828" stroke-width="2"/><path d="M40 56A24 24 0 0 1 88 56" fill="none" stroke="#101828" stroke-width="2"/><path d="M58 46l6-6 6 6" fill="none" stroke="#101828" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round"/></g>';
let brandSeq = 0;
function brandMark(cls) {
  const big = /(^| )badge( |$)/.test(cls || '');
  const tile = document.createElement('span');
  tile.className = (big ? 'logo-badge' : 'logo-mark') + (cls ? ' ' + cls : '');
  tile.setAttribute('aria-hidden', 'true');
  const s = document.createElementNS(SVGNS, 'svg');
  s.setAttribute('viewBox', big ? '0 0 128 128' : '0 0 64 64');
  s.innerHTML = big ? BRAND_BADGE.replace(/CID/g, 'dh-clip-' + (++brandSeq)) : BRAND_MARK;
  tile.append(s);
  return tile;
}
// Dockhand, the mascot, for empty states and a few result panels. One small
// head-and-shoulders drawing with a mood, plus a chip that keeps the page's own
// icon, so the meaning stays clear. Constant markup only.
const DH_FACE = {
  happy: '<circle cx="28" cy="35" r="1.5"/><circle cx="36" cy="35" r="1.5"/><path class="s" d="M28.5 39.5Q32 42.5 35.5 39.5"/>',
  calm: '<circle cx="28" cy="35" r="1.5"/><circle cx="36" cy="35" r="1.5"/><path class="s" d="M29.5 40.2Q32 41.4 34.5 40.2"/>',
  sleepy: '<path class="s" d="M26.6 35.4q1.4 1.1 2.8 0M34.6 35.4q1.4 1.1 2.8 0"/><path class="s" d="M30.6 40.4h2.8"/>',
  busy: '<circle cx="28" cy="35.6" r="1.5"/><circle cx="36" cy="35.6" r="1.5"/><path class="s" d="M26.6 32.6h2.8M34.6 32.6h2.8M29.6 40.4h4.8"/><path d="M45.5 26.5q1.6 2.4 0 3.6q-1.6-1.2 0-3.6z" fill="#93C5FD"/>',
  worried: '<circle cx="28" cy="35.4" r="1.5"/><circle cx="36" cy="35.4" r="1.5"/><path class="s" d="M26.4 32.4l3-1M37.6 32.4l-3-1M29 41.4Q32 39 35 41.4"/>',
  cheer: '<path class="s" d="M26.6 35.6q1.4-1.6 2.8 0M34.6 35.6q1.4-1.6 2.8 0"/><path d="M28.2 39h7.6q-.6 4.2-3.8 4.2T28.2 39z"/>',
};
let dhSeq = 0;
function mascot(mood, ic, cls) {
  const id = 'dh-m' + (++dhSeq);
  const wrap = h('span', { class: 'dh-mascot' + (cls ? ' ' + cls : ''), 'aria-hidden': 'true' });
  const s = document.createElementNS(SVGNS, 'svg');
  s.setAttribute('viewBox', '0 0 64 64');
  s.innerHTML = '<defs><clipPath id="' + id + '"><circle cx="32" cy="32" r="30"/></clipPath></defs><circle class="f" cx="32" cy="32" r="30"/>' +
    '<g clip-path="url(#' + id + ')"><path d="M11 70C11 55 19 49 32 49S53 55 53 70Z" fill="#B4F02C"/>' +
    '<path d="M24.5 50L28.5 70H24.5L20.5 52.5ZM39.5 50L35.5 70H39.5L43.5 52.5Z" fill="#2563EB"/>' +
    '<rect x="28.5" y="43" width="7" height="7" rx="2" fill="#F2C29B"/><circle cx="20.6" cy="35.5" r="2.2" fill="#F2C29B"/><circle cx="43.4" cy="35.5" r="2.2" fill="#F2C29B"/>' +
    '<circle cx="32" cy="34.5" r="11.5" fill="#F2C29B"/>' +
    '<path d="M19.5 30A12.5 12.5 0 0 1 44.5 30Z" fill="#2563EB"/><rect x="16.5" y="28.5" width="31" height="4" rx="2" fill="#2563EB"/>' +
    '<path d="M29.4 24.2l2.6-2.6 2.6 2.6" fill="none" stroke="#FFFFFF" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>' +
    '<g class="face" fill="#101828">' + (DH_FACE[mood] || DH_FACE.happy) + '</g></g>';
  wrap.append(s);
  if (ic) wrap.append(h('span', { class: 'dh-chip' }, icon(ic)));
  return wrap;
}
// A project's own logo, set in Configure. projIcon draws it, or the fallback
// (Dockhand or an icon) when there is none or the picture fails to load.
function projLogoUrl(p) {
  return p && p.id && /^[0-9a-f]{12}$/.test(p.logo || '') ? '/api/projects/' + encodeURIComponent(p.id) + '/logo?v=' + p.logo : null;
}
function projIcon(p, cls, fallback) {
  const u = projLogoUrl(p);
  if (!u) return fallback ? fallback() : null;
  const img = h('img', { src: u, alt: '', loading: 'lazy', decoding: 'async', draggable: 'false' });
  const wrap = h('span', { class: 'proj-logo' + (cls ? ' ' + cls : ''), 'aria-hidden': 'true' }, img);
  img.addEventListener('error', () => { const fb = fallback ? fallback() : null; if (fb) wrap.replaceWith(fb); else wrap.remove(); }, { once: true });
  return wrap;
}
const logoOf = (id) => { const p = summary && summary.projects.find((x) => x.id === id); return p && p.logo ? p : null; };
const DH_MOOD = { alert: 'worried', x: 'worried', lock: 'calm', shield: 'calm', history: 'sleepy', terminal: 'sleepy', list: 'sleepy', columns: 'sleepy', check: 'happy' };
const wordmark = (cls) => h('span', { class: 'wordmark' + (cls ? ' ' + cls : '') }, 'dock', h('span', {}, 'up'));

function h(tag, attrs, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v === null || v === undefined || v === false) continue;
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'class') el.className = v;
    // custom properties (--x) need setProperty: plain assignment ignores them
    else if (k === 'style' && typeof v === 'object') { for (const [sk, sv] of Object.entries(v)) { if (sk.startsWith('--')) el.style.setProperty(sk, sv); else el.style[sk] = sv; } }
    else if (k === 'value' || k === 'checked' || k === 'disabled' || k === 'selected' || k === 'indeterminate') el[k] = v;
    else if (k === 'dataset') Object.assign(el.dataset, v);
    else el.setAttribute(k, v === true ? '' : v);
  }
  const add = (c) => {
    if (c === null || c === undefined || c === false) return;
    if (Array.isArray(c)) return c.forEach(add);
    el.append(c.nodeType ? c : document.createTextNode(String(c)));
  };
  kids.forEach(add);
  return el;
}
// kpi is a headline card. tone carries status, never decoration:
// ok = healthy, bad = broken now, warn = needs attention, info = neutral fact.
// kpi is the same tile as dtile everywhere (Dashboard, project page, sync
// page, Credentials, Users), so every page shares one look and one set of
// solid status colours. 'live' maps to the blue busy colour.
function kpi(o) { return dtile(Object.assign({}, o, { tone: o.tone === 'live' ? 'info' : o.tone })); }
// dtile is the one headline tile on every page: a solid colour card with
// white text (blue for a plain count, green healthy, amber needs a look, red
// failing), a large icon and Dockhand in the corner with a fitting face.
const DT_MOOD = { ok: 'happy', info: 'calm', warn: 'worried', bad: 'worried' };
function dtile(o) {
  const tone = o.tone || 'info';
  return h('div', { class: 'dt t-' + tone, title: o.title || null },
    h('div', { class: 'dt-h' }, h('span', { class: 'dt-ic' }, icon(o.ic || 'info')), h('span', { class: 'dt-k' }, o.label),
      o.chip ? h('span', { class: 'dt-chip' }, o.chip) : null),
    h('div', { class: 'dt-v' }, h('b', { title: typeof o.value === 'string' ? o.value : null }, o.value), o.sub ? h('span', {}, o.sub) : null, o.spark || null),
    o.body ? h('div', { class: 'dt-body' }, o.body) : null,
    o.foot ? h('div', { class: 'dt-f', title: typeof o.foot === 'string' ? o.foot : null }, o.foot) : null,
    mascot(o.dh || DT_MOOD[tone] || 'calm', null, 'dt-dh'));
}
const rateTone = (r, good, ok) => (r === null ? null : r >= good ? 'ok' : r >= ok ? 'warn' : 'bad');
const clear = (el) => { while (el.firstChild) el.removeChild(el.firstChild); return el; };
const $ = (sel, root) => (root || document).querySelector(sel);

// =====================================================================
//  API
// =====================================================================
class ApiError extends Error { constructor(msg, status) { super(msg); this.status = status; } }
// ---------- page data cache (in the browser only) ----------
// Pages draw at once from the last answer they saw, then ask the hub again
// and redraw if it changed. The last answers live in memory for this tab and,
// for the busy page reads, in localStorage so a new tab or a reload starts
// from them too. Keys carry the account id and the hub version, so accounts
// never share data and an upgrade starts clean; signing out clears them.
// The HTTP side uses ETags: the browser revalidates and the hub answers 304
// when nothing changed, so an unchanged list is not sent twice.
const CACHE_KEEP = [/^\/api\/dashboard$/, /^\/api\/builds\?limit=\d+$/, /^\/api\/syncs$/, /^\/api\/syncs\/[\w-]+$/];
const CACHE_MEM = [/^\/api\/builds\?/, /^\/api\/audit\?q=/, /^\/api\/projects\/[\w-]+$/, /^\/api\/projects\/[\w-]+\/builds/];
const memCache = new Map();
const cachePrefix = () => 'dockup-c:' + (boot.user ? boot.user.id : '-') + ':' + (boot.version || 'dev') + ':';
function cached(path) {
  if (!boot.user) return null;
  const k = cachePrefix() + path;
  if (memCache.has(k)) return memCache.get(k);
  if (!CACHE_KEEP.some((re) => re.test(path))) return null;
  try { const v = JSON.parse(localStorage.getItem(k) || 'null'); if (v !== null) memCache.set(k, v); return v; } catch (e) { return null; }
}
function cachePut(path, data) {
  if (!boot.user || data === null || data === undefined) return;
  const keep = CACHE_KEEP.some((re) => re.test(path));
  if (!keep && !CACHE_MEM.some((re) => re.test(path))) return;
  const k = cachePrefix() + path;
  memCache.set(k, data);
  if (memCache.size > 80) memCache.delete(memCache.keys().next().value);
  if (!keep) return;
  try { const txt = JSON.stringify(data); if (txt.length < 1500000) localStorage.setItem(k, txt); } catch (e) { /* full or blocked: memory only */ }
}
// cacheClear drops this browser's cached page data: all of it, or every
// account's but the one given (after a sign-in as someone else)
function cacheClear(keepUser) {
  memCache.clear();
  try {
    const drop = [];
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i);
      if (k && k.startsWith('dockup-c:') && !(keepUser && k.startsWith('dockup-c:' + keepUser + ':' + (boot.version || 'dev') + ':'))) drop.push(k);
    }
    drop.forEach((k) => localStorage.removeItem(k));
  } catch (e) { /* storage blocked */ }
}

async function api(method, path, body) {
  const raw = body instanceof Blob; // a file is sent as it is (project logos)
  const r = await fetch(path, {
    method, credentials: 'same-origin', cache: method === 'GET' ? 'no-cache' : 'no-store',
    headers: { 'X-Dockup': '1', ...(body !== undefined ? { 'Content-Type': raw ? (body.type || 'application/octet-stream') : 'application/json' } : {}) },
    body: body !== undefined ? (raw ? body : JSON.stringify(body)) : undefined,
  });
  const ct = r.headers.get('content-type') || '';
  const data = ct.includes('json') ? await r.json().catch(() => null) : await r.text();
  if (r.status === 401 && !path.startsWith('/api/login') && path !== '/api/boot') {
    if (!sess.note && sess.exp && Date.now() >= sess.exp - 10000) sess.note = 'You were signed out after ' + idleText(sess.idle) + ' without activity.';
    boot.user = null; renderAuth(); throw new ApiError('signed out', 401);
  }
  if (!r.ok) throw new ApiError((data && data.error) || r.statusText || ('HTTP ' + r.status), r.status);
  if (method === 'GET') cachePut(path, data);
  return data;
}

// =====================================================================
//  formatting
// =====================================================================
const T0 = '0001-01-01T00:00:00Z';
const isZero = (t) => !t || t === T0 || t.startsWith('0001-');
function ago(t) {
  if (isZero(t)) return 'never';
  const s = Math.round((Date.now() - new Date(t).getTime()) / 1000);
  if (s < 0) return 'in ' + dur(-s * 1000);
  if (s < 10) return 'just now';
  if (s < 60) return s + 's ago';
  if (s < 3600) return Math.floor(s / 60) + 'm ago';
  if (s < 86400) return Math.floor(s / 3600) + 'h ago';
  if (s < 172800) return 'yesterday';
  if (s < 30 * 86400) return Math.floor(s / 86400) + 'd ago';
  return new Date(t).toLocaleDateString();
}
function dur(ms) {
  if (ms < 0 || !isFinite(ms)) return '–';
  const s = Math.round(ms / 1000);
  if (s < 60) return s + 's';
  const m = Math.floor(s / 60);
  if (m < 60) return m + 'm ' + String(s % 60).padStart(2, '0') + 's';
  return Math.floor(m / 60) + 'h ' + String(m % 60).padStart(2, '0') + 'm';
}
function buildDur(b) {
  if (isZero(b.started)) return null;
  const end = isZero(b.finished) ? Date.now() : new Date(b.finished).getTime();
  return end - new Date(b.started).getTime();
}
const fmtDate = (t) => isZero(t) ? '–' : new Date(t).toLocaleString(undefined, { year: 'numeric', month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit' });
const short = (c) => (c || '').slice(0, 7);
// An avatar shows the Google profile picture when there is one, and the
// initials otherwise or if the picture fails to load.
function avatarFace(u, el) {
  if (!u.avatar || !/^https:\/\/([a-z0-9-]+\.)*googleusercontent\.com\//i.test(u.avatar)) return initials(u);
  const img = h('img', { src: u.avatar, alt: '', referrerpolicy: 'no-referrer', loading: 'lazy', decoding: 'async' });
  img.addEventListener('error', () => { const box = img.parentNode; img.remove(); if (box) { box.classList.remove('has-img'); box.append(initials(u)); } });
  if (el) el.classList.add('has-img');
  return img;
}
const initials = (u) => ((u.name || u.login || '?').split(/[\s._@-]+/).filter(Boolean).slice(0, 2).map((s) => s[0]).join('') || '?').toUpperCase();
const STATUS = {
  success: ['ok', 'Success'], failed: ['bad', 'Failed'], running: ['run', 'Running'], queued: ['warn', 'Queued'], cancelled: ['mute', 'Cancelled'],
  awaiting: ['warn', 'Awaiting approval'],
};
function badge(status) {
  const [c, label] = STATUS[status] || ['mute', status];
  return h('span', { class: 'badge ' + c }, status === 'running' ? icon('loader', 'spin') : null, label);
}
function dot(status) {
  const c = { success: 'ok', failed: 'bad', running: 'run pulse', queued: 'warn pulse', awaiting: 'warn' }[status] || '';
  return h('span', { class: 'dot ' + c });
}
const stc = (s) => ({ success: 'okc', failed: 'badc', running: 'runc', queued: 'warnc' }[s] || 'mute');
const TRIGGER = { manual: 'manual', webhook: 'webhook', schedule: 'cron', scm: 'git poll', github: 'pull request', 'auto-rollback': 'auto rollback', chain: 'deploy chain' };
// waitTxt says why a queued build has not started: no free build slot on
// its server, or the usual wait for the server.
const waitTxt = (b) => b.wait ? b.wait.charAt(0).toUpperCase() + b.wait.slice(1) : 'Waiting for ' + (b.server || 'server');
// prTag marks a build of a pull request preview.
const prTag = (b) => b && b.preview ? h('span', { class: 'badge run', title: 'Pull request preview' }, 'PR #' + b.preview) : null;
// a one-off deploy of a branch other than the project's saved one
const branchTag = (b) => b && b.branch ? h('span', { class: 'badge warn br-tag', title: 'One-off deploy of branch ' + b.branch + '. The project\'s saved branch was not changed.' }, icon('branch'), b.branch) : null;
// a deploy of a tag that the project's trigger rules let through
const tagTag = (b) => b && b.tag ? h('span', { class: 'badge ok br-tag', title: 'Deploy of tag ' + b.tag + (b.tagCommit ? ' (' + short(b.tagCommit) + ')' : '') }, icon('tag'), b.tag) : null;
// effTrig: the trigger rules in force, and whether dockup.yml set them
const effTrig = (p) => p.repoConfig && p.repoConfig.enabled && p.repoFile && p.repoFile.triggers ? { t: p.repoFile.triggers, file: true } : { t: p.triggers || null, file: false };
function trigDesc(t, branch) {
  const tags = t && (t.tags || []).length ? 'tags ' + t.tags.join(', ') : 'any tag';
  if (t && t.on === 'tags') return tags + ' only';
  if (t && t.on === 'both') return 'pushes to ' + branch + ' and ' + tags;
  return 'pushes to ' + branch;
}
function pathDesc(t) {
  if (!t || (!(t.paths || []).length && !(t.ignore || []).length)) return 'every changed file counts';
  return [(t.paths || []).length ? 'only ' + t.paths.join(', ') : null, (t.ignore || []).length ? 'never ' + t.ignore.join(', ') : null].filter(Boolean).join(' · ');
}

// =====================================================================
//  state, roles, cleanup
// =====================================================================
let boot = { providers: [] };
let summary = null; // last /api/dashboard
let cleanups = [];
// vTag prints a version with one leading v, whether or not it already has one
const vTag = (x) => 'v' + String(x).replace(/^v/i, '');
const verLabel = () => vTag(boot.version || 'dev');
const ROLE_NAME = { admin: 'Admin', operator: 'Operator', viewer: 'Viewer' };
const RANK = { viewer: 1, operator: 2, admin: 3 };
// can is for the hub as a whole (servers, users, settings, new projects): an
// account limited to some projects only reads there. canP is for one project.
const can = (role) => !!boot.user && (boot.user.limited ? role === 'viewer' : (RANK[boot.user.role] || 0) >= (RANK[role] || 9));
const projectRole = (pid) => !boot.user ? '' : !boot.user.limited ? boot.user.role : ((boot.user.access || []).find((a) => a.project === pid) || {}).role || '';
const canP = (pid, role) => (RANK[projectRole(pid)] || 0) >= (RANK[role] || 9);
// the highest role an account holds anywhere, for its badge and idle time
const topRole = (u) => !u.limited ? u.role : (u.access || []).concat(u.servers || []).reduce((t, a) => (RANK[a.role] > RANK[t] ? a.role : t), 'viewer');
const countOf = (n, one) => n + ' ' + one + (n === 1 ? '' : 's');
const roleLabel = (u) => u.limited ? [(u.servers || []).length ? countOf(u.servers.length, 'server') : '', (u.access || []).length || !(u.servers || []).length ? countOf((u.access || []).length, 'project') : ''].filter(Boolean).join(', ') : (ROLE_NAME[u.role] || u.role);
function onCleanup(fn) { cleanups.push(fn); }
function every(ms, fn) {
  const id = setInterval(() => { if (!document.hidden) fn(); }, ms);
  onCleanup(() => clearInterval(id));
}
function runCleanups() { cleanups.forEach((f) => { try { f(); } catch (e) { /* ignore */ } }); cleanups = []; }

// =====================================================================
//  toasts, menus, modals
// =====================================================================
// Toasts: success, error, warning and info, stacked top right, newest last.
// They close by themselves (errors stay longer) and pause while hovered or
// focused; a close button is always there.
const TOAST_IC = { ok: 'success', bad: 'failed', warn: 'warning', info: 'info' };
function toast(msg, kind, opts) {
  kind = { success: 'ok', error: 'bad', warning: 'warn' }[kind] || kind || 'ok';
  opts = opts || {};
  const box = $('#toasts'); if (!box) return () => {};
  const ms = opts.ms !== undefined ? opts.ms : kind === 'bad' ? 8000 : kind === 'warn' ? 6000 : 4000;
  const x = h('button', { type: 'button', class: 'x', 'aria-label': 'Dismiss' }, icon('x'));
  const bar = ms ? h('i', { class: 't-bar', style: { animationDuration: ms + 'ms' } }) : null;
  // opts.action = { label, run }: one button in the toast, which closes it
  const act = opts.action ? h('button', { type: 'button', class: 'btn xs primary t-act', onclick: () => { remove(); opts.action.run(); } }, opts.action.label) : null;
  const el = h('div', { class: 'toast ' + kind, role: kind === 'bad' || kind === 'warn' ? 'alert' : 'status' },
    h('span', { class: 't-ic' }, icon(TOAST_IC[kind] || 'info')),
    h('div', { class: 'grow t-body' }, opts.title ? h('b', { class: 't-title' }, opts.title) : null, h('div', { class: 't-msg' }, msg), act), x, bar);
  let left = ms, started = 0, timer = null, paused = true;
  const remove = () => { clearTimeout(timer); if (el.classList.contains('out')) return; el.classList.add('out'); setTimeout(() => el.remove(), 200); };
  const run = () => { if (!ms || !paused) return; paused = false; started = Date.now(); timer = setTimeout(remove, left); el.classList.remove('paused'); };
  const pause = () => { if (!ms || paused) return; paused = true; clearTimeout(timer); left -= Date.now() - started; el.classList.add('paused'); };
  x.addEventListener('click', remove);
  el.addEventListener('mouseenter', pause); el.addEventListener('mouseleave', run);
  el.addEventListener('focusin', pause); el.addEventListener('focusout', run);
  box.append(el);
  while (box.children.length > 4) box.firstElementChild.remove();
  run();
  return remove;
}
const fail = (e) => { if (e && e.status !== 401) toast(e.message || String(e), 'bad'); };

async function copy(text, what) {
  try { await navigator.clipboard.writeText(text); toast((what || 'Copied') + ' to clipboard'); }
  catch (e) {
    const ta = h('textarea', { style: { position: 'fixed', opacity: '0' } }, text);
    document.body.append(ta); ta.select();
    try { document.execCommand('copy'); toast((what || 'Copied') + ' to clipboard'); } catch (e2) { toast('Copy failed: select and copy manually', 'bad'); }
    ta.remove();
  }
}
const copyBtn = (text, what) => h('button', { class: 'btn sm', type: 'button', onclick: (e) => { e.stopPropagation(); copy(typeof text === 'function' ? text() : text, typeof what === 'function' ? what() : what); } }, icon('copy'), 'Copy');

// ---------------------------------------------------------------------
// Custom dropdowns. Every native <select> in the app is upgraded: the select
// stays in the page (hidden) and keeps its value and change events, so form
// code reads and listens to it as before; a themed button and list stand in
// for it on screen. Keyboard: arrows, Home/End, Enter/Space, Esc, Tab and
// type-ahead.
// ---------------------------------------------------------------------
let ddOpen = null;
function ddClose(focus) {
  if (!ddOpen) return;
  const o = ddOpen; ddOpen = null;
  o.menu.remove();
  o.btn.setAttribute('aria-expanded', 'false');
  o.btn.classList.remove('open');
  document.removeEventListener('pointerdown', o.outside, true);
  window.removeEventListener('resize', o.place);
  window.removeEventListener('scroll', o.place, true);
  if (focus && o.btn.isConnected) o.btn.focus();
}
let ddSeq = 0;
function upgradeSelect(sel) {
  if (sel.dataset.dd || sel.multiple || (sel.size && sel.size > 1)) return;
  sel.dataset.dd = '1';
  const id = 'dd' + (++ddSeq);
  const label = h('span', { class: 'dd-label' });
  const btn = h('button', { type: 'button', class: 'dd-btn', 'aria-haspopup': 'listbox', 'aria-expanded': 'false', 'aria-controls': id + '-list' }, label, icon('down', 'dd-chev'));
  sel.classList.add('dd-native');
  sel.tabIndex = -1;
  sel.setAttribute('aria-hidden', 'true');
  const opts = () => [...sel.options];
  const sync = () => {
    btn.className = 'dd-btn ' + [...sel.classList].filter((c) => c !== 'dd-native').join(' ') + (ddOpen && ddOpen.btn === btn ? ' open' : '');
    btn.disabled = sel.disabled;
    if (sel.title) btn.title = sel.title; else btn.removeAttribute('title');
    const o = sel.options[sel.selectedIndex];
    label.textContent = o ? o.textContent : '';
    label.classList.toggle('ph', !o || o.value === '');
    if (ddOpen && ddOpen.btn === btn) ddOpen.render();
  };
  // programmatic sel.value = … / selectedIndex = … update the button too
  for (const k of ['value', 'selectedIndex']) {
    const d = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, k);
    Object.defineProperty(sel, k, { configurable: true, get() { return d.get.call(this); }, set(v) { d.set.call(this, v); sync(); } });
  }
  new MutationObserver(sync).observe(sel, { childList: true, subtree: true, attributes: true, characterData: true });
  sel.addEventListener('change', sync);
  const choose = (i) => {
    const o = sel.options[i];
    if (!o || o.disabled) return;
    if (sel.selectedIndex !== i) {
      sel.selectedIndex = i;
      sel.dispatchEvent(new Event('input', { bubbles: true }));
      sel.dispatchEvent(new Event('change', { bubbles: true }));
    }
    ddClose(true);
  };
  let typed = '', typedT = null;
  const typeAhead = (ch, from) => {
    clearTimeout(typedT); typedT = setTimeout(() => { typed = ''; }, 700);
    typed += ch.toLowerCase();
    const list = opts();
    for (let n = 1; n <= list.length; n++) {
      const i = (from + (typed.length > 1 ? 0 : n)) % list.length;
      if (!list[i].disabled && list[i].textContent.trim().toLowerCase().startsWith(typed)) return i;
    }
    return -1;
  };
  const open = () => {
    if (sel.disabled) return;
    ddClose();
    const menu = h('div', { class: 'dd-menu', id: id + '-list', role: 'listbox', tabindex: '-1' });
    let active = Math.max(0, sel.selectedIndex);
    const o = { btn, menu };
    o.render = () => {
      clear(menu);
      let group = null;
      opts().forEach((op, i) => {
        const g = op.parentElement && op.parentElement.tagName === 'OPTGROUP' ? op.parentElement : null;
        if (g && g !== group) { group = g; menu.append(h('div', { class: 'dd-group' }, g.label)); }
        const on = i === sel.selectedIndex;
        menu.append(h('div', { class: 'dd-opt' + (on ? ' on' : '') + (i === active ? ' act' : '') + (op.disabled ? ' off' : ''), role: 'option', id: id + '-o' + i,
          'aria-selected': on ? 'true' : 'false', 'aria-disabled': op.disabled ? 'true' : null,
          onpointermove: () => { if (active !== i && !op.disabled) { active = i; mark(); } },
          onclick: () => choose(i) }, h('span', { class: 'dd-opt-t' }, op.textContent), on ? icon('check') : null));
      });
      if (!sel.options.length) menu.append(h('div', { class: 'dd-empty' }, 'Nothing to choose'));
      mark();
    };
    const mark = () => {
      menu.querySelectorAll('.dd-opt').forEach((el) => el.classList.toggle('act', el.id === id + '-o' + active));
      const el = menu.querySelector('#' + id + '-o' + active);
      btn.setAttribute('aria-activedescendant', el ? el.id : '');
      if (el) { const t = el.offsetTop, b = t + el.offsetHeight; if (t < menu.scrollTop) menu.scrollTop = t - 4; else if (b > menu.scrollTop + menu.clientHeight) menu.scrollTop = b - menu.clientHeight + 4; }
    };
    o.move = (d) => {
      const list = opts(); if (!list.length) return;
      let i = active;
      for (let n = 0; n < list.length; n++) { i = d === 'home' ? n : d === 'end' ? list.length - 1 - n : (i + d + list.length) % list.length; if (!list[i].disabled) break; }
      active = i; mark();
    };
    o.pick = () => choose(active);
    o.type = (ch) => { const i = typeAhead(ch, active); if (i >= 0) { active = i; mark(); } };
    o.place = () => {
      if (!btn.isConnected) { ddClose(); return; }
      const r = btn.getBoundingClientRect(), vh = window.innerHeight, vw = window.innerWidth;
      const below = vh - r.bottom - 8, above = r.top - 8;
      const want = Math.min(menu.scrollHeight + 2, 320);
      const up = below < Math.min(want, 180) && above > below;
      const maxH = Math.max(120, Math.min(320, up ? above : below));
      menu.style.maxHeight = maxH + 'px';
      const w = Math.min(Math.max(r.width, 180), vw - 16);
      menu.style.minWidth = w + 'px';
      menu.style.maxWidth = Math.max(w, Math.min(420, vw - 16)) + 'px';
      const mw = menu.offsetWidth;
      menu.style.left = Math.max(8, Math.min(r.left, vw - mw - 8)) + 'px';
      menu.style.top = (up ? Math.max(8, r.top - Math.min(want, maxH) - 4) : r.bottom + 4) + 'px';
      menu.classList.toggle('up', up);
    };
    o.outside = (e) => { if (!menu.contains(e.target) && !btn.contains(e.target)) ddClose(); };
    ddOpen = o;
    o.render();
    document.body.append(menu);
    o.place();
    mark();
    btn.setAttribute('aria-expanded', 'true');
    btn.classList.add('open');
    document.addEventListener('pointerdown', o.outside, true);
    window.addEventListener('resize', o.place);
    window.addEventListener('scroll', o.place, true);
  };
  btn.addEventListener('click', () => { if (ddOpen && ddOpen.btn === btn) ddClose(); else open(); });
  btn.addEventListener('keydown', (e) => {
    const isOpen = ddOpen && ddOpen.btn === btn;
    const k = e.key;
    if (!isOpen) {
      if (k === 'ArrowDown' || k === 'ArrowUp' || k === 'Enter' || k === ' ' || (k === 'ArrowDown' && e.altKey)) { e.preventDefault(); open(); return; }
      if (k.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
        const i = typeAhead(k, Math.max(0, sel.selectedIndex));
        if (i >= 0 && i !== sel.selectedIndex) { sel.selectedIndex = i; sel.dispatchEvent(new Event('input', { bubbles: true })); sel.dispatchEvent(new Event('change', { bubbles: true })); }
      }
      return;
    }
    if (k === 'Escape') { e.preventDefault(); e.stopPropagation(); ddClose(true); }
    else if (k === 'Tab') ddClose();
    else if (k === 'ArrowDown') { e.preventDefault(); ddOpen.move(1); }
    else if (k === 'ArrowUp') { e.preventDefault(); ddOpen.move(-1); }
    else if (k === 'Home' || k === 'PageUp') { e.preventDefault(); ddOpen.move('home'); }
    else if (k === 'End' || k === 'PageDown') { e.preventDefault(); ddOpen.move('end'); }
    else if (k === 'Enter' || k === ' ') { e.preventDefault(); ddOpen.pick(); }
    else if (k.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) { e.preventDefault(); ddOpen.type(k); }
  });
  // a label around the select opens the dropdown instead of the hidden select
  const lab = sel.closest('label');
  if (lab) lab.addEventListener('click', (e) => { if (e.target === lab || (!btn.contains(e.target) && !e.target.closest('input,textarea,button,a,select'))) { e.preventDefault(); btn.focus(); } });
  sel.after(btn);
  sync();
}
// multiPick is the custom dropdown for picking several items. items are
// { v, t, sub }; picked is the array of chosen values, changed in place.
function multiPick(items, picked, onChange, o) {
  o = o || {};
  const id = 'dd' + (++ddSeq);
  const label = h('span', { class: 'dd-label' });
  const btn = h('button', { type: 'button', class: 'dd-btn inp', 'aria-haspopup': 'listbox', 'aria-expanded': 'false', 'aria-controls': id + '-list' }, label, icon('down', 'dd-chev'));
  const sync = () => {
    const names = items.filter((x) => picked.includes(x.v)).map((x) => x.t);
    label.textContent = names.length ? names.join(', ') : (o.placeholder || 'Choose');
    label.classList.toggle('ph', !names.length);
  };
  const rows = () => items.map((x) => ({ x })).concat(o.add ? [{ add: true }] : []);
  const act = (r) => {
    if (r.add) { ddClose(); o.add.run(); return; }
    const i = picked.indexOf(r.x.v);
    if (i >= 0) picked.splice(i, 1); else if (picked.length < (o.max || 10)) picked.push(r.x.v);
    sync(); onChange(picked);
    if (ddOpen && ddOpen.btn === btn) ddOpen.render();
  };
  const open = () => {
    ddClose();
    const menu = h('div', { class: 'dd-menu dd-multi', id: id + '-list', role: 'listbox', 'aria-multiselectable': 'true', tabindex: '-1' });
    let active = 0;
    const ob = { btn, menu };
    const mark = () => {
      menu.querySelectorAll('.dd-opt').forEach((el) => el.classList.toggle('act', el.id === id + '-o' + active));
      const el = menu.querySelector('#' + id + '-o' + active);
      btn.setAttribute('aria-activedescendant', el ? el.id : '');
    };
    ob.render = () => {
      clear(menu);
      if (!items.length) menu.append(h('div', { class: 'dd-empty' }, o.empty || 'Nothing saved yet'));
      rows().forEach((r, i) => {
        const on = !r.add && picked.includes(r.x.v);
        menu.append(h('div', { class: 'dd-opt' + (r.add ? ' dd-add' : '') + (on ? ' on' : ''), role: 'option', id: id + '-o' + i, 'aria-selected': r.add ? null : on ? 'true' : 'false',
          onpointermove: () => { if (active !== i) { active = i; mark(); } }, onclick: () => act(r) },
        r.add ? icon('plus') : h('span', { class: 'dd-box' }, on ? icon('check') : null),
        h('span', { class: 'dd-opt-t' }, r.add ? o.add.label : r.x.t, !r.add && r.x.sub ? h('small', {}, r.x.sub) : null)));
      });
      mark();
    };
    ob.move = (d) => { const n = rows().length; if (n) { active = d === 'home' ? 0 : d === 'end' ? n - 1 : (active + d + n) % n; mark(); } };
    ob.pick = () => { const r = rows()[active]; if (r) act(r); };
    ob.type = () => {};
    ob.place = () => {
      if (!btn.isConnected) { ddClose(); return; }
      const r = btn.getBoundingClientRect(), vh = window.innerHeight, vw = window.innerWidth;
      const below = vh - r.bottom - 8, above = r.top - 8;
      const want = Math.min(menu.scrollHeight + 2, 320);
      const up = below < Math.min(want, 180) && above > below;
      const maxH = Math.max(120, Math.min(320, up ? above : below));
      menu.style.maxHeight = maxH + 'px';
      const w = Math.min(Math.max(r.width, 220), vw - 16);
      menu.style.minWidth = w + 'px';
      menu.style.maxWidth = Math.max(w, Math.min(460, vw - 16)) + 'px';
      menu.style.left = Math.max(8, Math.min(r.left, vw - menu.offsetWidth - 8)) + 'px';
      menu.style.top = (up ? Math.max(8, r.top - Math.min(want, maxH) - 4) : r.bottom + 4) + 'px';
      menu.classList.toggle('up', up);
    };
    ob.outside = (e) => { if (!menu.contains(e.target) && !btn.contains(e.target)) ddClose(); };
    ddOpen = ob;
    ob.render();
    document.body.append(menu);
    ob.place();
    btn.setAttribute('aria-expanded', 'true');
    btn.classList.add('open');
    document.addEventListener('pointerdown', ob.outside, true);
    window.addEventListener('resize', ob.place);
    window.addEventListener('scroll', ob.place, true);
  };
  btn.addEventListener('click', () => { if (ddOpen && ddOpen.btn === btn) ddClose(); else open(); });
  btn.addEventListener('keydown', (e) => {
    const k = e.key;
    if (!(ddOpen && ddOpen.btn === btn)) {
      if (k === 'ArrowDown' || k === 'ArrowUp' || k === 'Enter' || k === ' ') { e.preventDefault(); open(); }
      return;
    }
    if (k === 'Escape') { e.preventDefault(); e.stopPropagation(); ddClose(true); }
    else if (k === 'Tab') ddClose();
    else if (k === 'ArrowDown') { e.preventDefault(); ddOpen.move(1); }
    else if (k === 'ArrowUp') { e.preventDefault(); ddOpen.move(-1); }
    else if (k === 'Home') { e.preventDefault(); ddOpen.move('home'); }
    else if (k === 'End') { e.preventDefault(); ddOpen.move('end'); }
    else if (k === 'Enter' || k === ' ') { e.preventDefault(); ddOpen.pick(); }
  });
  sync();
  return btn;
}
function upgradeSelects(root) {
  if (root.tagName === 'SELECT') upgradeSelect(root);
  else if (root.querySelectorAll) root.querySelectorAll('select').forEach(upgradeSelect);
}
new MutationObserver((muts) => { for (const m of muts) m.addedNodes.forEach((n) => { if (n.nodeType === 1) upgradeSelects(n); }); })
  .observe(document.documentElement, { childList: true, subtree: true });
window.addEventListener('hashchange', () => ddClose());

let openMenuEl = null;
function closeMenu() { if (openMenuEl) { openMenuEl.remove(); openMenuEl = null; } }
function menu(anchor, items) {
  closeMenu();
  const m = h('div', { class: 'menu', role: 'menu' });
  for (const it of items) {
    if (!it) continue;
    if (it === '-') { m.append(h('hr')); continue; }
    if (it.header) { m.append(h('div', { class: 'mh' }, it.header)); continue; }
    m.append(h('button', { type: 'button', class: it.danger ? 'danger' : '', onclick: () => { closeMenu(); it.run(); } }, it.icon ? icon(it.icon) : null, it.label));
  }
  document.body.append(m);
  const r = anchor.getBoundingClientRect();
  const mw = m.offsetWidth, mh = m.offsetHeight;
  let left = r.right - mw; if (left < 8) left = r.left;
  left = Math.min(left, window.innerWidth - mw - 8);
  let top = r.bottom + 4; if (top + mh > window.innerHeight - 8) top = r.top - mh - 4;
  m.style.left = Math.max(8, left) + 'px'; m.style.top = Math.max(8, top) + 'px';
  openMenuEl = m;
  setTimeout(() => document.addEventListener('click', closeMenu, { once: true }), 0);
}
window.addEventListener('scroll', closeMenu, true);
window.addEventListener('resize', closeMenu);

const MODAL_TONE = { danger: 'warning', warn: 'warning', info: 'info', ok: 'success' };
function modal(opts) {
  // opts: title, sub, body (node|array), actions: [{label, kind, run(close) -> bool|Promise}], wide, onclose
  const prev = document.activeElement;
  const ov = h('div', { class: 'overlay' + (opts.side ? ' side' : ''), onmousedown: (e) => { if (e.target === ov && !opts.sticky) close(); } });
  const close = () => { ov.remove(); document.removeEventListener('keydown', esc); if (opts.onclose) opts.onclose(); if (prev && prev.focus) prev.focus(); };
  const esc = (e) => {
    const all = document.querySelectorAll('.overlay');
    if (all[all.length - 1] !== ov) return; // only the top dialog reacts
    if (e.key === 'Escape' && !opts.sticky) { e.preventDefault(); close(); return; }
    if (e.key !== 'Tab') return;
    // keep keyboard focus inside the dialog
    const f = [...form.querySelectorAll('button:not(:disabled),a[href],input:not(:disabled):not([type=hidden]),select:not(:disabled):not(.dd-native),textarea:not(:disabled),[tabindex]:not([tabindex="-1"])')]
      .filter((n) => n.offsetParent !== null);
    if (!f.length) { e.preventDefault(); return; }
    const first = f[0], last = f[f.length - 1];
    if (!form.contains(document.activeElement)) { e.preventDefault(); first.focus(); }
    else if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
    else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
  };
  document.addEventListener('keydown', esc);
  const titleId = 'dlg-' + Date.now().toString(36) + Math.random().toString(36).slice(2, 6);
  const foot = h('div', { class: 'modal-f' });
  const errEl = h('div', { class: 'err hidden' });
  const setBusy = (b) => foot.querySelectorAll('button').forEach((x) => { x.disabled = b; });
  for (const a of (opts.actions || [{ label: 'Close', run: () => true }])) {
    const btn = h('button', { type: a.submit ? 'submit' : 'button', class: 'btn ' + (a.kind || '') }, a.icon ? icon(a.icon) : null, a.label);
    btn.addEventListener('click', async (e) => {
      e.preventDefault();
      errEl.classList.add('hidden');
      try {
        setBusy(true);
        const r = a.run ? a.run(close) : true;
        if (r && typeof r.then === 'function') busy(btn, true, a.label);
        const res = await r;
        if (res !== false) close();
      } catch (err) {
        if (err && err.status === 401) return close();
        errEl.textContent = err.message || String(err); errEl.classList.remove('hidden');
      } finally { busy(btn, false); setBusy(false); }
    });
    foot.append(btn);
  }
  const form = h('form', { class: 'modal' + (opts.wide ? ' wide' : '') + (opts.side ? ' side' : '') + (opts.tone ? ' toned' : ''), role: opts.tone === 'danger' ? 'alertdialog' : 'dialog', 'aria-modal': 'true', 'aria-labelledby': titleId, onsubmit: (e) => {
    e.preventDefault(); const p = foot.querySelector('.btn.primary,.btn.go,.btn.danger.solid'); if (p) p.click();
  } },
  h('div', { class: 'modal-h' }, opts.tone ? h('span', { class: 'modal-tone ' + opts.tone, 'aria-hidden': 'true' }, icon(MODAL_TONE[opts.tone] || 'info')) : null,
    h('div', { class: 'grow' }, h('h3', { id: titleId }, opts.title), opts.sub ? h('div', { class: 'sub' }, opts.sub) : null),
    h('button', { type: 'button', class: 'icon-btn', 'aria-label': 'Close', onclick: close }, icon('x'))),
  h('div', { class: 'modal-b' }, opts.body, errEl), foot);
  ov.append(form);
  document.body.append(ov);
  setTimeout(() => {
    const first = form.querySelector('.modal-b input:not([type=checkbox]):not([readonly]),.modal-b .dd-btn,.modal-b select:not(.dd-native),.modal-b textarea');
    const btns = [...foot.querySelectorAll('button')];
    const pick = first || (opts.focus === 'cancel' ? btns[0] : opts.focus === 'primary' ? btns[btns.length - 1] : null) || form.querySelector('.modal-h .icon-btn');
    if (pick) pick.focus();
  }, 30);
  return { close, el: form, foot };
}

// Confirm: resolves true or false. Danger confirms (deletes, removals) get a
// red header icon and start with Cancel focused.
function confirmDialog(title, text, opts) {
  opts = opts || {};
  return new Promise((resolve) => {
    let done = false;
    const typed = opts.typeToConfirm ? h('input', { class: 'inp mono', placeholder: opts.typeToConfirm, autocomplete: 'off' }) : null;
    modal({
      title, tone: opts.tone || (opts.danger ? 'danger' : null), focus: opts.danger ? 'cancel' : 'primary',
      body: [h('div', { class: 'sub', style: { marginTop: 0 } }, text),
        typed ? h('label', { class: 'f' }, h('span', {}, 'Type ', h('b', { class: 'mono' }, opts.typeToConfirm), ' to confirm'), typed) : null],
      onclose: () => { if (!done) resolve(false); },
      actions: [{ label: opts.cancel || 'Cancel', run: () => true },
        { label: opts.ok || 'Confirm', kind: opts.danger ? 'danger solid' : 'primary', run: () => {
          if (typed && typed.value !== opts.typeToConfirm) throw new Error('Confirmation text does not match');
          done = true; resolve(true); return true;
        } }],
    });
  });
}
// Prompt: resolves the text entered, or null when cancelled.
function promptDialog(title, text, opts) {
  opts = opts || {};
  return new Promise((resolve) => {
    let done = false;
    const inp = h('input', { class: 'inp', value: opts.value || '', placeholder: opts.placeholder || '', autocomplete: 'off', maxlength: opts.max || 200 });
    modal({
      title, tone: opts.tone || null,
      body: [text ? h('div', { class: 'sub', style: { marginTop: 0 } }, text) : null, h('label', { class: 'f' }, opts.label ? h('span', {}, opts.label) : null, inp)],
      onclose: () => { if (!done) resolve(null); },
      actions: [{ label: 'Cancel', run: () => true },
        { label: opts.ok || 'Save', kind: 'primary', submit: true, run: () => {
          const v = inp.value.trim();
          if (opts.required !== false && !v) throw new Error((opts.label || 'A value') + ' is required');
          done = true; resolve(v); return true;
        } }],
    });
  });
}
// A message with one button, in place of the browser's alert().
function alertDialog(title, text, tone) {
  return new Promise((resolve) => modal({ title, tone: tone || 'info', focus: 'primary', body: h('div', { class: 'sub', style: { marginTop: 0 } }, text),
    onclose: () => resolve(), actions: [{ label: 'OK', kind: 'primary', run: () => true }] }));
}

// Loaders: a spinner, skeleton blocks for cards, rows and KPI tiles, and the
// button state in busy() below.
function spinner(cls) { return h('span', { class: 'spinner' + (cls ? ' ' + cls : ''), role: 'status', 'aria-label': 'Loading' }); }
function skeleton(kind, n) {
  n = n || (kind === 'kpis' ? 4 : kind === 'rows' ? 6 : 3);
  const line = (w) => h('i', { class: 'sk-line', style: { width: w + '%' } });
  const wrap = h('div', { class: 'sk sk-' + kind, 'aria-busy': 'true', 'aria-label': 'Loading' });
  for (let i = 0; i < n; i++) {
    if (kind === 'rows') wrap.append(h('div', { class: 'sk-row' }, h('i', { class: 'sk-dot' }), line(28 + (i * 17) % 30), line(14), line(10)));
    else if (kind === 'kpis') wrap.append(h('div', { class: 'sk-card' }, line(45), h('i', { class: 'sk-big' }), line(60)));
    else wrap.append(h('div', { class: 'sk-card' }, h('div', { class: 'sk-head' }, h('i', { class: 'sk-av' }), line(40)), line(90), line(70), line(55)));
  }
  return wrap;
}

// =====================================================================
//  theme
// =====================================================================
function theme() { return document.documentElement.getAttribute('data-theme') || 'dark'; }
function toggleTheme() {
  const t = theme() === 'dark' ? 'light' : 'dark';
  document.documentElement.setAttribute('data-theme', t);
  try { localStorage.setItem('dockup-theme', t); } catch (e) { /* storage blocked */ }
  document.querySelectorAll('.theme-t').forEach((b) => { clear(b).append(icon(t === 'dark' ? 'sun' : 'moon')); });
  const m = document.querySelector('meta[name="theme-color"]');
  if (m) m.setAttribute('content', t === 'light' ? '#FFFFFF' : '#141A24');
}
const themeBtn = () => h('button', { class: 'icon-btn theme-t', type: 'button', title: 'Toggle theme', 'aria-label': 'Toggle theme', onclick: toggleTheme }, icon(theme() === 'dark' ? 'sun' : 'moon'));

// =====================================================================
//  passkeys (WebAuthn): base64url in JSON, ArrayBuffers for the browser
// =====================================================================
const b64uEnc = (buf) => { let s = ''; new Uint8Array(buf).forEach((b) => { s += String.fromCharCode(b); }); return btoa(s).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, ''); };
const b64uDec = (v) => { const s = atob(v.replace(/-/g, '+').replace(/_/g, '/') + '==='.slice((v.length + 3) % 4)); const out = new Uint8Array(s.length); for (let i = 0; i < s.length; i++) out[i] = s.charCodeAt(i); return out.buffer; };
const passkeySupported = () => !!(window.PublicKeyCredential && navigator.credentials && window.isSecureContext);
function passkeyErr(e) {
  const n = e && e.name;
  return new Error(n === 'NotAllowedError' ? 'The passkey prompt was closed or timed out'
    : n === 'InvalidStateError' ? 'This device already has a passkey for your account'
    : n === 'SecurityError' ? 'This browser will not use passkeys for this address: open Dockup at its https:// address'
    : (e && e.message) || 'The passkey did not work');
}
// Options are fetched ahead of the click: Safari only shows the passkey
// prompt when it opens straight from the click. They are kept fresh while the
// page stays open (an installed app can sit on the sign-in page for hours).
const pkPre = { login: null, create: null };
async function passkeyOpts(kind) {
  const c = pkPre[kind];
  pkPre[kind] = null;
  if (c && Date.now() - c.at < 4 * 60000) return c.o;
  return api('POST', kind === 'login' ? '/api/login/passkey/options' : '/api/me/passkeys/options');
}
function passkeyPrefetch(kind) {
  api('POST', kind === 'login' ? '/api/login/passkey/options' : '/api/me/passkeys/options').then((o) => { pkPre[kind] = { o, at: Date.now() }; }).catch(() => {});
}
// keepPasskeyFresh refetches the options when they are near their end, while
// el is on the page: on a timer and when the window comes back into view.
function keepPasskeyFresh(kind, el) {
  passkeyPrefetch(kind);
  const check = () => {
    if (!el.isConnected) { clearInterval(t); window.removeEventListener('focus', check); document.removeEventListener('visibilitychange', check); return; }
    if (document.visibilityState === 'hidden') return;
    const c = pkPre[kind];
    if (!c || Date.now() - c.at > 3 * 60000) passkeyPrefetch(kind);
  };
  const t = setInterval(check, 60000);
  window.addEventListener('focus', check);
  document.addEventListener('visibilitychange', check);
}
// Dockup opened as an installed app (Chrome "Install", Safari "Add to Dock",
// Home Screen) rather than in a browser tab.
const installedApp = () => !!((window.matchMedia && (window.matchMedia('(display-mode: standalone)').matches || window.matchMedia('(display-mode: window-controls-overlay)').matches)) || navigator.standalone);
const pkHelp = () => 'This window found no passkey for ' + (boot.pkRpId || location.hostname) + '. ' + (installedApp()
  ? 'An installed app only sees the passkeys of the browser and the Chrome profile it was installed from, at the address it was installed from. Check that the passkey shows in that profile\'s password manager, or sign in with your password here once and add a passkey on your Account page.'
  : 'Passkeys are kept per browser and Chrome profile: use the one where you added it, or sign in with your password and add one here.');
// pkElsewhere says when this page is on another address than the one the
// hub's passkeys belong to (DOCKUP_URL), where the browser can offer none.
const pkElsewhere = () => !!(boot.pkOrigin && location.origin !== boot.pkOrigin);
// Only one passkey request can be open at a time: the username field's
// autofill request (conditional) is cancelled before any other.
let pkCond = null;
function stopPasskeyAutofill() { if (pkCond) { try { pkCond.abort(); } catch (e) { /* already done */ } pkCond = null; } }
async function passkeyFinish(cred) {
  if (!cred) throw new Error('No passkey was chosen');
  const r = cred.response;
  await api('POST', '/api/login/passkey', { id: cred.id, clientDataJSON: b64uEnc(r.clientDataJSON), authenticatorData: b64uEnc(r.authenticatorData), signature: b64uEnc(r.signature) });
}
async function passkeySignIn() {
  const o = await passkeyOpts('login');
  stopPasskeyAutofill();
  let cred;
  try {
    cred = await navigator.credentials.get({ publicKey: { challenge: b64uDec(o.challenge), rpId: o.rpId, userVerification: o.userVerification, timeout: o.timeout, allowCredentials: [] } });
  } catch (e) {
    const x = passkeyErr(e);
    if (e && e.name === 'NotAllowedError') x.message += '. ' + (pkElsewhere() ? 'Passkeys for this Dockup work at ' + boot.pkOrigin + ', not here.' : pkHelp());
    throw x;
  }
  await passkeyFinish(cred);
}
// passkeyAutofill offers this device's passkeys in the username field's
// suggestions, where the browser supports it. done runs after a sign-in.
async function passkeyAutofill(onDone, onErr, again) {
  try {
    if (!window.PublicKeyCredential || !PublicKeyCredential.isConditionalMediationAvailable || !(await PublicKeyCredential.isConditionalMediationAvailable())) return;
  } catch (e) { return; }
  stopPasskeyAutofill();
  const ctl = new AbortController();
  pkCond = ctl;
  let cred;
  const t0 = Date.now();
  try {
    const o = await api('POST', '/api/login/passkey/options');
    if (ctl.signal.aborted) return;
    cred = await navigator.credentials.get({ mediation: 'conditional', signal: ctl.signal,
      publicKey: { challenge: b64uDec(o.challenge), rpId: o.rpId, userVerification: o.userVerification, timeout: o.timeout, allowCredentials: [] } });
  } catch (e) {
    // cancelled or not offered: the button still works. A request that ran
    // its full time is started again so the suggestion stays while the page is open.
    if (pkCond === ctl) pkCond = null;
    if (!ctl.signal.aborted && again && Date.now() - t0 > 60000) again();
    return;
  } finally { if (pkCond === ctl) pkCond = null; }
  try { await passkeyFinish(cred); onDone(); } catch (e) { onErr(e); }
}
async function passkeyCreate(name) {
  const o = await passkeyOpts('create');
  stopPasskeyAutofill();
  const pub = Object.assign({}, o, { challenge: b64uDec(o.challenge), user: Object.assign({}, o.user, { id: b64uDec(o.user.id) }),
    excludeCredentials: (o.excludeCredentials || []).map((c) => ({ type: c.type, id: b64uDec(c.id) })) });
  let cred;
  try { cred = await navigator.credentials.create({ publicKey: pub }); } catch (e) { throw passkeyErr(e); }
  if (!cred) throw new Error('No passkey was made');
  const r = cred.response;
  if (!r.getPublicKey || !r.getAuthenticatorData || !r.getPublicKeyAlgorithm) throw new Error('This browser is too old to add passkeys: update it and try again');
  const key = r.getPublicKey();
  if (!key) throw new Error('This device made a kind of passkey Dockup cannot read: try another device or browser');
  return api('POST', '/api/me/passkeys', { name, id: cred.id, clientDataJSON: b64uEnc(r.clientDataJSON), authenticatorData: b64uEnc(r.getAuthenticatorData()),
    publicKey: b64uEnc(key), alg: r.getPublicKeyAlgorithm() });
}

// =====================================================================
//  session idle time
// =====================================================================
// The hub signs a session out after a stretch without activity that depends
// on the role: by default 1 hour for admins, 30 minutes for operators and 15
// for viewers. Clicks, taps and key presses here count: the page reports
// them at most once a minute. Pages refreshing themselves do not count. Two
// minutes before the end a warning offers to stay signed in.
const sess = { exp: 0, idle: 0, sent: 0, warn: null, checking: false, note: '' };
const idleText = (sec) => (sec >= 3600 && sec % 3600 === 0 ? (sec / 3600) + (sec === 3600 ? ' hour' : ' hours') : Math.max(1, Math.round(sec / 60)) + ' minutes');
function sessionSet(s) {
  if (!s || !s.expires) return;
  sess.exp = new Date(s.expires).getTime();
  sess.idle = s.idle || sess.idle;
  if (sess.warn && sess.exp - Date.now() > 120000) { sess.warn(); sess.warn = null; }
}
async function sessionPing() {
  sess.sent = Date.now();
  try { sessionSet(await api('POST', '/api/me/session')); } catch (e) { /* a 401 shows the sign-in page */ }
}
function sessionActive() {
  if (boot.user && sess.exp && Date.now() - sess.sent > 60000) sessionPing();
}
async function sessionTick() {
  if (!boot.user || !sess.exp || sess.checking || sess.exp - Date.now() > 120000) return;
  // another tab may have kept the session going: ask the hub before warning
  sess.checking = true;
  sess.note = 'You were signed out after ' + idleText(sess.idle) + ' without activity.';
  try { sessionSet(await api('GET', '/api/me/session')); sess.note = ''; } catch (e) { return; } finally { sess.checking = false; }
  const left = sess.exp - Date.now();
  if (left > 120000 || sess.warn) return;
  sess.warn = toast('You will be signed out in about ' + Math.max(1, Math.round(left / 60000)) + ' min, after ' + idleText(sess.idle) + ' without activity.', 'warn',
    { title: 'Still there?', ms: 0, action: { label: 'Stay signed in', run: () => { sess.warn = null; sessionPing(); } } });
}
let sessWatching = false;
function sessionWatch(s) {
  sessionSet(s);
  if (sessWatching) return;
  sessWatching = true;
  ['pointerdown', 'keydown', 'wheel', 'touchstart'].forEach((ev) => window.addEventListener(ev, sessionActive, { passive: true, capture: true }));
  setInterval(sessionTick, 5000);
  document.addEventListener('visibilitychange', () => { if (!document.hidden) sessionTick(); });
}

// =====================================================================
//  auth screen
// =====================================================================
function renderAuth() {
  runCleanups();
  const app = clear($('#app'));
  if (sess.warn) { sess.warn(); sess.warn = null; }
  sess.exp = 0;
  const note = sess.note; sess.note = '';
  const q = new URLSearchParams(location.search).get('error');
  if (q) history.replaceState(null, '', location.pathname + location.hash);
  let mode = boot.mfa ? 'mfa' : boot.needSetup ? 'setup' : 'signin';
  let setupWay = /restore/.test(location.hash) ? 'restore' : 'new';
  const panel = h('div', { class: 'auth-panel' });
  const draw = () => {
    clear(panel);
    const setup = mode === 'setup', two = mode === 'mfa', forgot = mode === 'forgot';
    panel.append(h('div', { class: 'auth-head' },
      h('div', {}, h('div', { class: 'auth-mark' }, brandMark()),
        h('h1', {}, setup ? 'Set up Dockup' : two ? 'Enter your code' : forgot ? 'Forgot your password?' : 'Sign in to Dockup'),
        h('div', { class: 'sub' }, setup ? 'Create the first admin account for this instance.'
          : two ? (boot.mfa.methodLabel || 'Password') + ' accepted' + (boot.mfa.name ? ' for ' + boot.mfa.name : '') + '. Now enter the 6-digit code from your authenticator app.'
          : forgot ? 'Set a new one with a code from your authenticator app or from the server.'
          : boot.providers.length ? 'Use your workspace account or a Dockup password.' : 'Use your Dockup username and password.')),
      themeBtn()));
    if (note) panel.append(h('div', { class: 'callout info' }, icon('clock'), h('div', {}, note)));
    if (two) {
      panel.append(mfaForm());
    } else if (forgot) {
      panel.append(forgotForm(() => { mode = 'signin'; draw(); }));
    } else {
    if (boot.needSetup && boot.providers.length) { // sign-in only makes sense for an invited SSO admin
      panel.append(h('div', { class: 'seg', style: { width: '100%' } },
        h('button', { type: 'button', class: mode === 'signin' ? 'on' : '', style: { flex: 1, justifyContent: 'center' }, onclick: () => { mode = 'signin'; draw(); } }, 'Sign in'),
        h('button', { type: 'button', class: setup ? 'on' : '', style: { flex: 1, justifyContent: 'center' }, onclick: () => { mode = 'setup'; draw(); } }, 'First-run setup')));
    }
    if (q) panel.append(h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, q)));
    if (setup) {
      panel.append(h('div', { class: 'seg', style: { width: '100%' } },
        h('button', { type: 'button', class: setupWay === 'new' ? 'on' : '', style: { flex: 1, justifyContent: 'center' }, onclick: () => { setupWay = 'new'; draw(); } }, 'Start fresh'),
        h('button', { type: 'button', class: setupWay === 'restore' ? 'on' : '', style: { flex: 1, justifyContent: 'center' }, onclick: () => { setupWay = 'restore'; draw(); } }, 'Restore from backup')));
    }
    panel.append(setup ? (setupWay === 'restore' ? restoreForm(panel) : setupForm()) : signinForm(() => { mode = 'forgot'; draw(); }));
    }
    panel.append(h('div', { class: 'auth-foot' },
      boot.tls ? h('span', { class: 'okc' }, icon('lock'), 'Encrypted connection')
        : h('span', { class: 'warnc', title: 'Put a TLS reverse proxy in front and set DOCKUP_URL' }, icon('alert'), 'Not encrypted (http)'),
      h('span', {}, 'Self-hosted: your code and secrets stay on your servers')));
  };
  draw();
  const unbusy = (e) => { if (e.persisted) panel.querySelectorAll('.sso .btn.loading').forEach((a) => { a.classList.remove('loading'); a.removeAttribute('aria-busy'); }); };
  window.addEventListener('pageshow', unbusy); onCleanup(() => window.removeEventListener('pageshow', unbusy));
  app.append(h('div', { class: 'auth' }, authBrand(), h('main', { class: 'auth-main' }, h('div', { class: 'am-bg', 'aria-hidden': 'true' }), panel)));
}

// A button shows a spinner and a short label while its request runs.
function busy(btn, on, label) {
  if (on) {
    if (btn._kids) return;
    btn._kids = [...btn.childNodes]; btn.disabled = true; btn.classList.add('loading'); btn.setAttribute('aria-busy', 'true');
    clear(btn).append(h('span', { class: 'btn-spin', 'aria-hidden': 'true' }), label);
  } else if (btn._kids) {
    clear(btn).append(...btn._kids); btn._kids = null; btn.disabled = false; btn.classList.remove('loading'); btn.removeAttribute('aria-busy');
  }
}
const shake = (el) => { el.classList.remove('shake'); void el.offsetWidth; el.classList.add('shake'); };

// Decorative example of one push going live, looping on the brand half.
function authDemo() {
  const STAGES = [['github', 'Push'], ['box', 'Build'], ['server', 'Ship'], ['check', 'Healthy']];
  const LINES = [['$', 'git push origin main'], ['dockup', 'webhook received, build queued'], ['build', 'docker compose build'],
    ['ship', 'agent pulls the new images'], ['health', 'all services healthy']];
  const AT = [0, 1, 1, 2, 3]; // stage each log line belongs to
  const stages = STAGES.map(([ic, l]) => h('span', { class: 'ad-st' }, h('i', {}, icon(ic)), h('span', {}, l)));
  const lines = LINES.map(([k, t], i) => h('div', { class: 'ad-ln' + (i === LINES.length - 1 ? ' ok' : '') }, h('span', { class: 'k' }, k), h('span', { class: 't' }, t)));
  const el = h('div', { class: 'ab-demo', 'aria-hidden': 'true' },
    h('div', { class: 'ad-bar' }, h('span', { class: 'ad-dots' }, h('i'), h('i'), h('i')), h('span', { class: 'ad-title' }, 'Example run'), h('span', { class: 'ad-tag' }, 'main')),
    h('div', { class: 'ad-flow' }, h('span', { class: 'ad-track' }, h('b')), stages),
    h('div', { class: 'ad-log' }, lines));
  let n = 0, t = null;
  const paint = () => {
    const end = n === LINES.length, cur = n ? AT[n - 1] : -1;
    stages.forEach((st, i) => { st.className = 'ad-st' + (end || i < cur ? ' done' : i === cur ? ' on' : ''); });
    lines.forEach((ln, i) => { ln.classList.toggle('in', i < n); ln.classList.toggle('cur', i === n - 1 && !end); });
    el.style.setProperty('--p', String(cur < 0 ? 0 : cur / (STAGES.length - 1)));
    el.classList.toggle('end', end);
  };
  const tick = () => {
    if (!el.isConnected) return;
    n = n >= LINES.length ? 0 : n + 1; paint();
    t = setTimeout(tick, n === LINES.length ? 2800 : n === 0 ? 600 : 1000);
  };
  if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) { n = LINES.length; paint(); }
  else { paint(); t = setTimeout(tick, 1600); onCleanup(() => clearTimeout(t)); }
  return el;
}

// Left half of the sign-in screen: always dark, in both themes.
function authBrand() {
  const tile = (tone, k, v, s) => h('div', { class: 'ab-tile ' + tone }, h('span', { class: 'k' }, k), h('b', {}, v), h('span', { class: 's' }, s));
  return h('aside', { class: 'auth-brand' },
    h('div', { class: 'ab-bg', 'aria-hidden': 'true' }, h('i', { class: 'o1' }), h('i', { class: 'o2' }), h('i', { class: 'o3' }),
      h('span', { class: 'ab-ring' }, h('i')), h('span', { class: 'ab-ring r2' }, h('i'))),
    h('div', { class: 'ab-top' },
      h('div', { class: 'ab-logo' }, brandMark(), wordmark(), h('span', { class: 'ab-ver' }, verLabel())),
      h('span', { class: 'ab-host', title: 'This instance' }, boot.instance || location.host)),
    h('div', { class: 'ab-hero' },
      brandMark('badge ab-badge'),
      h('p', { class: 'ab-was' }, h('del', {}, 'It runs on my machine.')),
      h('p', { class: 'ab-now' }, 'Now it runs on ', h('em', {}, 'everyone’s'), ' machine.'),
      h('p', { class: 'ab-sub' }, 'Self-hosted push-to-deploy for Docker Compose. Build on every push, ship to your servers through outbound-only agents and watch each log as it streams.'),
      authDemo(),
      h('div', { class: 'ab-tiles' },
        tile('info', 'Agents', 'Outbound only', 'No open ports on your servers'),
        tile('ok', 'Secrets', 'AES-256', 'Credentials sealed at rest'),
        tile('warn', 'Access', '3 roles', 'Admin, operator, viewer, audited'))),
    h('div', { class: 'ab-foot' },
      h('span', {}, 'Protected by role-based access and outbound-only agent tunnels.'),
      h('span', { class: 'ab-quip' }, 'Friday deploys: no longer a dare.')));
}

function signinForm(onForgot) {
  const pkOn = !!(boot.passkeys && passkeySupported());
  const login = h('input', { class: 'inp', autocomplete: pkOn ? 'username webauthn' : 'username', required: true, autofocus: true });
  const pw = h('input', { class: 'inp', id: 'auth-pw', type: 'password', autocomplete: 'current-password', required: true });
  const eye = h('button', { type: 'button', class: 'pw-eye', title: 'Show password', 'aria-label': 'Show password', 'aria-pressed': 'false',
    onclick: () => {
      const show = pw.type === 'password';
      pw.type = show ? 'text' : 'password';
      eye.title = show ? 'Hide password' : 'Show password';
      eye.setAttribute('aria-label', eye.title); eye.setAttribute('aria-pressed', String(show));
      clear(eye).append(icon(show ? 'eyeoff' : 'eye'));
    } }, icon('eye'));
  const err = h('div', { class: 'err', role: 'alert' });
  const caps = h('div', { class: 'caps hidden' }, icon('alert'), 'Caps Lock is on');
  const capsCheck = (e) => { if (e.getModifierState) caps.classList.toggle('hidden', !e.getModifierState('CapsLock')); };
  pw.addEventListener('keydown', capsCheck); pw.addEventListener('keyup', capsCheck);
  pw.addEventListener('blur', () => caps.classList.add('hidden'));
  const btn = h('button', { class: 'btn primary auth-go', type: 'submit' }, 'Sign in', icon('right'));
  const f = h('form', { class: 'stack', onsubmit: async (e) => {
    e.preventDefault(); err.textContent = ''; busy(btn, true, 'Signing in…');
    try { await api('POST', '/api/login', { login: login.value.trim(), password: pw.value }); stopPasskeyAutofill(); await start(); } // with an authenticator app, start() shows the code step
    catch (x) { err.textContent = x.message; shake(f); pw.select(); } finally { busy(btn, false); }
  } },
  h('label', { class: 'f' }, 'Username', h('div', { class: 'inp-ic' }, icon('user'), login)),
  h('div', { class: 'f' }, h('div', { class: 'f-top' }, h('label', { for: 'auth-pw' }, 'Password'),
    onForgot ? h('button', { type: 'button', class: 'auth-link', onclick: () => { stopPasskeyAutofill(); onForgot(); } }, 'Forgot password?') : null),
    h('div', { class: 'pw-wrap inp-ic' }, icon('lock'), pw, eye), caps), err, btn);
  // passkeys: offered when the hub is on https (or localhost) and the browser can do them
  let pk = null;
  if (pkOn) {
    const pkErr = h('div', { class: 'err', role: 'alert' });
    const autofill = () => { if (login.isConnected) passkeyAutofill(() => start(), (x) => { pkErr.textContent = x.message; autofill(); }, autofill); };
    const pkBtn = h('button', { type: 'button', class: 'btn sso-pk', onclick: async () => {
      pkErr.textContent = ''; busy(pkBtn, true, 'Waiting for your passkey…');
      try { await passkeySignIn(); await start(); }
      catch (x) { pkErr.textContent = x.message; passkeyPrefetch('login'); autofill(); } finally { busy(pkBtn, false); }
    } }, h('span', { class: 'sso-ic' }, icon('key')), h('span', {}, 'Sign in with a passkey'), icon('right', 'go'));
    pk = h('div', { class: 'sso auth-pk-wrap' }, pkElsewhere() ? h('div', { class: 'callout' }, icon('info'), h('div', {},
      'This window is on ' + location.origin + ', but passkeys for this Dockup belong to ', h('a', { href: boot.pkOrigin + '/' }, boot.pkOrigin),
      '. The browser offers none here.' + (installedApp() ? ' Remove this app and install it again from that address.' : ''))) : null, pkBtn, pkErr);
    keepPasskeyFresh('login', pkBtn);
    setTimeout(autofill, 0);
  }
  if (!boot.providers.length) return pk ? [pk, h('div', { class: 'or' }, 'or sign in with a password'), f] : [f];
  const provIcon = (k) => k === 'github' ? 'github' : k === 'google' ? 'google' : 'shield';
  return [h('div', { class: 'sso' }, boot.providers.map((p) => {
      const a = h('a', { class: 'btn sso-' + (p.kind || 'oidc'), href: '/auth/' + encodeURIComponent(p.id) + '/login',
        onclick: (e) => { if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button) return; a.classList.add('loading'); a.setAttribute('aria-busy', 'true'); } },
        h('span', { class: 'sso-ic' }, icon(provIcon(p.kind)), h('span', { class: 'btn-spin', 'aria-hidden': 'true' })), h('span', {}, 'Continue with ' + p.name), icon('right', 'go'));
      return a;
    })),
    pk, h('div', { class: 'or' }, 'or sign in with a password'), f];
}

// Second step: the code from the authenticator app, or a recovery code.
function mfaForm() {
  let rec = false;
  const inp = h('input', { class: 'inp mono otp-inp', inputmode: 'numeric', autocomplete: 'one-time-code', maxlength: '7', placeholder: '123456', required: true, autofocus: true, 'aria-label': 'Authenticator code' });
  const lbl = h('span', {}, 'Authenticator code');
  const err = h('div', { class: 'err', role: 'alert' });
  const btn = h('button', { class: 'btn primary auth-go', type: 'submit' }, 'Verify', icon('right'));
  const swap = h('button', { type: 'button', class: 'btn sm ghost', onclick: () => {
    rec = !rec; inp.value = ''; err.textContent = '';
    lbl.textContent = rec ? 'Recovery code' : 'Authenticator code';
    inp.setAttribute('aria-label', lbl.textContent);
    inp.placeholder = rec ? 'xxxx-xxxx-xxxx' : '123456';
    inp.maxLength = rec ? 14 : 7;
    inp.inputMode = rec ? 'text' : 'numeric';
    inp.autocomplete = rec ? 'off' : 'one-time-code';
    swap.textContent = rec ? 'Use the authenticator app' : 'Use a recovery code';
    inp.focus();
  } }, 'Use a recovery code');
  const back = h('button', { type: 'button', class: 'btn sm ghost', onclick: async () => {
    try { await api('POST', '/api/login/mfa/cancel'); } catch (e) { /* start over anyway */ }
    boot.mfa = null; start();
  } }, icon('left'), 'Start over');
  const f = h('form', { class: 'stack', onsubmit: async (e) => {
    e.preventDefault(); err.textContent = ''; busy(btn, true, 'Checking…');
    try {
      const r = await api('POST', '/api/login/mfa', { code: inp.value.trim() });
      boot.mfa = null;
      await start();
      if (r && r.recovery) toast('You used a recovery code: ' + r.left + ' left. You can make new ones on your Account page.', 'warn', { ms: 12000 });
    } catch (x) {
      if (x.status === 401) { sess.note = x.message; boot.mfa = null; renderAuth(); return; }
      err.textContent = x.message; shake(f); inp.select();
    } finally { busy(btn, false); }
  } },
  h('label', { class: 'f' }, lbl, h('div', { class: 'inp-ic' }, icon('shield'), inp)), err, btn,
  h('div', { class: 'flex', style: { justifyContent: 'space-between' } }, back, (boot.mfa && boot.mfa.recovery === false) ? null : swap));
  // six digits typed or pasted: send at once
  inp.addEventListener('input', () => { if (!rec && /^\d{6}$/.test(inp.value.replace(/\s/g, '')) && !btn.disabled) f.requestSubmit(); });
  return f;
}

// ---------- forgot password ----------
function forgotForm(back) {
  const box = h('div', { class: 'stack' });
  const login = h('input', { class: 'inp', autocomplete: 'username', required: true, autofocus: true });
  const err = h('div', { class: 'err', role: 'alert' });
  const btn = h('button', { class: 'btn primary auth-go', type: 'submit' }, 'Continue', icon('right'));
  const backBtn = () => h('button', { type: 'button', class: 'auth-link auth-back', onclick: back }, icon('left'), 'Back to sign in');
  const f = h('form', { class: 'stack', onsubmit: async (e) => {
    e.preventDefault(); err.textContent = ''; busy(btn, true, 'One moment…');
    try {
      const name = login.value.trim();
      const r = await api('POST', '/api/login/forgot', { login: name });
      clear(box).append(forgotDone(name, r, backBtn()));
    } catch (x) { err.textContent = x.message; shake(f); } finally { busy(btn, false); }
  } },
  h('label', { class: 'f' }, 'Username or email', h('div', { class: 'inp-ic' }, icon('user'), login)),
  h('div', { class: 'hint' }, 'Next you type a code: the 6-digit code from your authenticator app, or a one-time reset code Dockup puts on the server.'),
  err, btn);
  box.append(f, backBtn());
  return box;
}
// After Forgot password: one box takes the authenticator code or the reset
// code; then the new password.
function forgotDone(name, r, backBtn) {
  const box = h('div', { class: 'stack' });
  const code = h('input', { class: 'inp mono', placeholder: '123456 or XXXX-XXXX-XXXX', autocomplete: 'one-time-code', autocapitalize: 'characters', spellcheck: 'false', maxlength: '20', required: true, autofocus: true, 'aria-label': 'Code' });
  const err = h('div', { class: 'err', role: 'alert' });
  const btn = h('button', { class: 'btn primary auth-go', type: 'submit' }, 'Continue', icon('right'));
  const f = h('form', { class: 'stack', onsubmit: async (e) => {
    e.preventDefault(); err.textContent = ''; busy(btn, true, 'Checking…');
    try {
      const info = await api('POST', '/api/login/reset/check', { login: name, code: code.value.trim() });
      clear(box).append(resetStep(info, backBtn));
    } catch (x) { err.textContent = x.message; shake(f); code.select(); } finally { busy(btn, false); }
  } },
  h('label', { class: 'f' }, 'Code for ' + name, h('div', { class: 'inp-ic' }, icon('key'), code)), err, btn);
  const way = (ic, t, d, extra) => h('div', { class: 'rs-way' }, h('span', { class: 'rs-ic' }, icon(ic)), h('div', { class: 'grow' }, h('b', {}, t), h('div', { class: 'sub' }, d), extra || null));
  const cmd = (r.commands || [])[0];
  box.append(f,
    h('div', { class: 'rs-ways' },
      way('shield', 'Authenticator app', 'If your account has one, type its current 6-digit code, or one of your recovery codes.'),
      way('key', 'Reset code', 'A one-time code for this account, valid ' + (r.minutes || 15) + ' minutes. It is sent to your own Telegram chat or email if you set that up on your Account page, and is always on the server:',
        cmd ? h('div', { class: 'code-box' }, h('code', {}, cmd.cmd), copyBtn(cmd.cmd, 'Command')) : null)),
    boot.passkeys ? h('div', { class: 'hint' }, 'Have a passkey for this account? Go back and sign in with it instead.') : null,
    backBtn);
  return box;
}
function resetStep(info, backBtn) {
  const box = h('div', { class: 'stack' });
  const pw = h('input', { class: 'inp', type: 'password', autocomplete: 'new-password', required: true, minlength: '10', autofocus: true });
  const pw2 = h('input', { class: 'inp', type: 'password', autocomplete: 'new-password', required: true });
  let rec = false;
  const totp = h('input', { class: 'inp mono otp-inp', inputmode: 'numeric', autocomplete: 'one-time-code', maxlength: '7', placeholder: '123456' });
  const totpLbl = h('span', {}, 'Authenticator code');
  const swap = h('button', { type: 'button', class: 'auth-link', onclick: () => {
    rec = !rec; totp.value = '';
    totpLbl.textContent = rec ? 'Recovery code' : 'Authenticator code';
    totp.placeholder = rec ? 'xxxx-xxxx-xxxx' : '123456'; totp.maxLength = rec ? 14 : 7; totp.inputMode = rec ? 'text' : 'numeric';
    swap.textContent = rec ? 'Use the authenticator app' : 'Use a recovery code';
    totp.focus();
  } }, 'Use a recovery code');
  const err = h('div', { class: 'err', role: 'alert' });
  const btn = h('button', { class: 'btn primary auth-go', type: 'submit' }, 'Set new password', icon('right'));
  const f = h('form', { class: 'stack', onsubmit: async (e) => {
    e.preventDefault(); err.textContent = '';
    if (pw.value.length < 10) { err.textContent = 'Use at least 10 characters'; return; }
    if (pw.value !== pw2.value) { err.textContent = 'Passwords do not match'; return; }
    if (info.code && !totp.value.trim()) { err.textContent = 'Enter the code from your authenticator app'; return; }
    busy(btn, true, 'Saving…');
    try {
      await api('POST', '/api/login/reset', { ticket: info.ticket, password: pw.value, totp: totp.value.trim() });
      clear(box).append(h('div', { class: 'callout ok' }, icon('check'), h('div', {}, 'Password changed. Every session of ' + (info.name || info.login) + ' was signed out. Sign in with the new password' + (info.code ? ' and your authenticator code' : '') + '.')),
        h('button', { class: 'btn primary auth-go', type: 'button', onclick: () => backBtn.click() }, 'Sign in', icon('right')));
    } catch (x) {
      if (x.status === 410) { clear(box).append(h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, x.message)), backBtn); return; }
      err.textContent = x.message; shake(f);
    } finally { busy(btn, false); }
  } },
  h('label', { class: 'f' }, 'New password', pw),
  h('label', { class: 'f' }, 'Confirm new password', pw2),
  h('div', { class: 'hint' }, 'At least 10 characters. A passphrase works well.'),
  info.code ? h('div', { class: 'f' }, h('div', { class: 'f-top' }, totpLbl, info.recovery ? swap : null), h('div', { class: 'inp-ic' }, icon('shield'), totp)) : null,
  err, btn);
  const until = new Date(info.expires).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });
  box.append(
    h('div', { class: 'callout ok' }, icon('check'), h('div', {}, (info.method === 'authenticator code' ? 'Authenticator code accepted' : /^recovery/.test(info.method || '') ? 'Recovery code accepted' : 'Reset code accepted') +
      ' for ' + (info.name || info.login) + '. Set a new password before ' + until + '.')),
    info.skipped ? h('div', { class: 'callout' }, icon('alert'), h('div', {}, 'Dev mode is on (DOCKUP_DEV_MODE=1), so the authenticator code is skipped.')) : null,
    f, backBtn);
  return box;
}

function setupForm() {
  const code = h('input', { class: 'inp mono', placeholder: 'XXXX-XXXX-XXXX', autocomplete: 'off', required: true, autofocus: true });
  const login = h('input', { class: 'inp', autocomplete: 'username', required: true, value: 'admin' });
  const name = h('input', { class: 'inp', autocomplete: 'name' });
  const email = h('input', { class: 'inp', type: 'email', autocomplete: 'email' });
  const pw = h('input', { class: 'inp', type: 'password', autocomplete: 'new-password', required: true, minlength: '10' });
  const pw2 = h('input', { class: 'inp', type: 'password', autocomplete: 'new-password', required: true });
  const err = h('div', { class: 'err' });
  const btn = h('button', { class: 'btn primary auth-go', type: 'submit' }, 'Create admin account', icon('right'));
  return h('form', { class: 'stack', onsubmit: async (e) => {
    e.preventDefault(); err.textContent = '';
    if (pw.value !== pw2.value) { err.textContent = 'Passwords do not match'; return; }
    if (pw.value.length < 10) { err.textContent = 'Use at least 10 characters'; return; }
    busy(btn, true, 'Creating account…');
    try {
      await api('POST', '/api/setup', { code: code.value, login: login.value.trim(), name: name.value.trim(), email: email.value.trim(), password: pw.value });
      history.replaceState(null, '', location.pathname + '#/welcome');
      await start();
    } catch (x) { err.textContent = x.message; shake(err.closest('form') || err); } finally { busy(btn, false); }
  } },
  h('div', { class: 'callout info' }, icon('lock'), h('div', {}, 'Enter the one-time setup code printed in the hub log (',
    h('code', {}, 'journalctl -u dockup'), ' or ', h('code', {}, 'docker logs dockup'), ') and stored in ', h('code', {}, '<data dir>/setup-code'), '.')),
  h('label', { class: 'f' }, 'Setup code', code),
  h('div', { class: 'fgrid' }, h('label', { class: 'f' }, 'Username', login), h('label', { class: 'f' }, 'Display name', name)),
  h('label', { class: 'f' }, h('span', {}, 'Email ', h('span', { class: 'hint' }, '(optional, lets you link SSO later)')), email),
  h('div', { class: 'fgrid' }, h('label', { class: 'f' }, 'Password', pw), h('label', { class: 'f' }, 'Confirm', pw2)),
  h('div', { class: 'hint' }, 'At least 10 characters. A passphrase works well.'), err, btn,
  h('div', { class: 'hint', style: { textAlign: 'center' } }, 'Next: a two-minute guided setup to get your first stack live.'));
}

// Restore a backup into this fresh hub. The file goes up as it is, with the
// setup code and the passphrase in headers; the answer says what came back.
function restoreForm(panel) {
  const code = h('input', { class: 'inp mono', placeholder: 'XXXX-XXXX-XXXX', autocomplete: 'off', required: true });
  const file = h('input', { class: 'inp', type: 'file', accept: '.dockup', required: true });
  const pass = h('input', { class: 'inp', type: 'password', autocomplete: 'off', required: true });
  const err = h('div', { class: 'err' });
  const prog = h('div', { class: 'hint' });
  const btn = h('button', { class: 'btn primary auth-go', type: 'submit' }, 'Restore backup', icon('right'));
  const send = (f) => new Promise((resolve, reject) => {
    const x = new XMLHttpRequest();
    x.open('POST', '/api/restore');
    x.setRequestHeader('X-Dockup', '1');
    x.setRequestHeader('X-Setup-Code', code.value.trim());
    x.setRequestHeader('X-Passphrase', btoa(String.fromCharCode(...new TextEncoder().encode(pass.value))));
    x.setRequestHeader('Content-Type', 'application/octet-stream');
    x.upload.onprogress = (e) => { if (e.lengthComputable) prog.textContent = e.loaded < e.total ? 'Uploading ' + Math.round(100 * e.loaded / e.total) + '%' : 'Unpacking and checking the backup…'; };
    x.onload = () => {
      let d = null; try { d = JSON.parse(x.responseText); } catch (e) { /* not JSON */ }
      if (x.status === 200 && d) resolve(d);
      else reject(new Error(x.status === 413 ? 'The file is larger than your reverse proxy accepts: raise its upload limit (nginx: client_max_body_size) or restore with dockup restore on the server'
        : (d && d.error) || x.statusText || ('HTTP ' + x.status)));
    };
    x.onerror = () => reject(new Error('The upload did not reach the hub'));
    x.send(f);
  });
  return h('form', { class: 'stack', onsubmit: async (e) => {
    e.preventDefault(); err.textContent = '';
    const f = file.files && file.files[0];
    if (!f) { err.textContent = 'Choose the backup file'; return; }
    busy(btn, true, 'Restoring…');
    try {
      const rep = await send(f);
      clear(panel).append(restoreDone(rep));
    } catch (x) { err.textContent = x.message; prog.textContent = ''; shake(err.closest('form') || err); } finally { busy(btn, false); }
  } },
  h('div', { class: 'callout info' }, icon('lock'), h('div', {}, 'Moving a hub? Make a backup on the old one under System Settings > Backup & move, then bring it here. Enter this hub\'s setup code from its log (',
    h('code', {}, 'docker logs dockup'), ').')),
  h('label', { class: 'f' }, 'Setup code', code),
  h('label', { class: 'f' }, 'Backup file', file),
  h('label', { class: 'f' }, 'Backup passphrase', pass),
  err, prog, btn,
  h('div', { class: 'hint', style: { textAlign: 'center' } }, 'Everyone signs in again afterwards, with the same accounts as before.'));
}

// After a restore: what came back, the old hub's settings, and what to do next.
function restoreDone(rep) {
  const lw = rep.local;
  const envBlob = rep.env ? URL.createObjectURL(new Blob([rep.env], { type: 'text/plain' })) : null;
  return h('div', { class: 'stack' },
    h('div', { class: 'auth-head' }, h('div', {}, h('div', { class: 'auth-mark' }, brandMark()),
      h('h1', {}, 'Welcome back'),
      h('div', { class: 'sub' }, 'This hub now holds the backup of ', h('b', {}, rep.host || 'the old hub'), ' from ', fmtDate(rep.created), ' (Dockup ', rep.version, ').'))),
    lw ? h('div', { class: 'callout info' }, icon('file'), h('div', {}, 'Server files: ', (lw.written || []).length, ' written, ', lw.same || 0, ' already here',
      (lw.kept || []).length ? ', ' + lw.kept.length + ' left as they were because this server has its own copy' : '', '.',
      (lw.failed || []).length ? h('div', { class: 'hint' }, 'Could not write: ', lw.failed.join('; ')) : null)) : null,
    (rep.warnings || []).map((w) => h('div', { class: 'callout' }, icon('alert'), h('div', {}, w))),
    rep.env ? h('div', { class: 'stack', style: { gap: '6px' } }, h('b', {}, 'The old hub\'s settings'),
      h('div', { class: 'hint' }, 'DOCKUP_URL and sign-in provider secrets live in the hub\'s environment, not its data. Put these in this hub\'s env file and restart it, after checking DOCKUP_URL.'),
      h('div', { class: 'flex' }, h('a', { class: 'btn sm', href: envBlob, download: 'dockup.env' }, icon('download'), 'Download dockup.env'), copyBtn(rep.env, 'Settings'))) : null,
    h('div', { class: 'callout' }, icon('pause'), h('div', {}, 'Scheduled and webhook builds stay paused until an admin opens System Settings > Backup & move and finishes the move.')),
    h('button', { class: 'btn primary auth-go', type: 'button', onclick: () => { history.replaceState(null, '', location.pathname + '#/move'); start(); } }, 'Sign in', icon('right')));
}

// =====================================================================
//  shell
// =====================================================================
const NAV = [
  { h: 'Views' },
  { id: 'dashboard', href: '#/', icon: 'grid', label: 'Dashboard', live: () => summary && summary.stats.running > 0 },
  { id: 'projects', href: '#/projects', icon: 'folder', label: 'Projects & Sync', n: () => summary && summary.stats.projects,
    subs: () => [{ href: '#/projects', label: 'Projects', icon: 'list' }]
      .concat(boot.user && boot.user.limited ? [] : [{ href: '#/sync', prefix: true, label: 'Sync', icon: 'refresh' }])
      .concat((summary ? summary.projects : []).slice().sort((a, b) => a.name.localeCompare(b.name)).slice(0, 8).map((p) => ({
        href: '#/projects/' + p.id, prefix: true, label: p.name, logo: projLogoUrl(p) ? p : null,
        dot: p.running ? 'run pulse' : p.last ? (p.last.status === 'success' ? 'ok' : p.last.status === 'failed' ? 'bad' : '') : '' })))
      .concat(can('admin') ? [{ href: '#/projects/new', label: 'New project', icon: 'plus' }] : []) },
  { id: 'logs', href: '#/logs', icon: 'terminal', label: 'Activity & Logs', live: () => summary && summary.stats.running > 0,
    n: () => (summary && summary.stats.awaiting) || null,
    subs: () => LOG_TABS.filter(logTabOn).map(([k, l, ic]) => ({ href: '#/logs' + (k === 'live' ? '' : '/' + k), label: l, icon: ic, prefix: k !== 'live',
      live: k === 'live' ? () => summary && summary.stats.running > 0 : null, alt: k === 'builds' ? '#/builds/' : null,
      n: k === 'builds' ? () => (summary && summary.stats.queued) || null : null })) },
  { id: 'servers', href: '#/servers', icon: 'server', label: 'Servers', n: () => summary && (summary.stats.online + '/' + summary.stats.servers), ok: true,
    subs: () => [{ href: '#/servers', label: 'All servers', icon: 'list' }].concat(can('admin') ? [{ href: '#/servers?add=1', label: 'Add server', icon: 'plus' }] : []) },
  { h: 'Administration', role: 'admin' },
  { id: 'credentials', href: '#/credentials', icon: 'key', label: 'Credentials', role: 'admin' },
  { id: 'users', href: '#/users', icon: 'users', label: 'Users & Roles', role: 'admin' },
  { id: 'settings', href: '#/settings', icon: 'sliders', label: 'System Settings', role: 'admin',
    subs: () => [{ href: '#/settings?sec=github-app', label: 'GitHub App', icon: 'git' }, { href: '#/settings?sec=sso', label: 'Sign-in providers', icon: 'shield' },
      { href: '#/settings?sec=signup', label: 'Auto sign-up', icon: 'users' }, { href: '#/settings?sec=instance', label: 'Instance', icon: 'info' },
      { href: '#/settings?sec=backup', label: 'Backup & move', icon: 'download' }] },
  { h: 'Help' },
  { id: 'guide', href: '#/guide', icon: 'book', label: 'Guide & tutorial',
    subs: () => GUIDE.map((g) => ({ href: '#/guide/' + g.id, label: (g.n ? g.n + '. ' : '') + g.title, icon: g.n ? null : g.icon })) },
];

// The header and the side panel stay mounted while you move between pages.
// Navigation updates them in place (selection, badges, open groups) and swaps
// only <main>, so the side panel keeps its scroll position, its open groups
// and any animation in flight. The frame is rebuilt only when it is gone
// (sign-in screen, welcome flow).
let shellEls = null;
const navOpen = new Map();
let lastOnEl = null, lastHere = null, routeGen = 0;

function buildFrame() {
  const nav = h('div'), cap = h('div', { class: 'capacity' });
  const side = h('aside', { class: 'side', id: 'side-nav', 'aria-label': 'Main menu' }, nav, cap);
  // on a phone the side panel slides in over the page; tapping a link or
  // the dimmed page closes it again
  side.addEventListener('click', (e) => { if (e.target.closest('a[href]')) setNavOpen(false); });
  const scrim = h('div', { class: 'side-scrim', 'aria-hidden': 'true', onclick: () => setNavOpen(false) });
  const frame = h('div', { class: 'frame' }, side, scrim);
  const top = h('header', { class: 'top' });
  const tabs = h('nav', { class: 'tabbar', 'aria-label': 'Quick navigation' });
  // the selected item zooms in once; drop the class after so it can replay
  nav.addEventListener('animationend', (e) => { if (e.animationName === 'nav-pop') e.target.classList.remove('pop'); });
  clear($('#app')).append(top, frame, tabs);
  setNavOpen(false);
  shellEls = { top, nav, cap, frame, tabs, main: null, pending: null, active: null, nodes: new Map(), topSig: null, capSig: null, pill: null, pillQ: null, tabSig: null, navBtn: null };
  lastOnEl = null;
}

// phone layout: the side panel as a drawer, opened from the top bar or the
// Menu tab. It is closed on every page change.
function setNavOpen(open) {
  document.body.classList.toggle('nav-open', !!open);
  const b = shellEls && shellEls.navBtn;
  if (b) { b.setAttribute('aria-expanded', open ? 'true' : 'false'); b.setAttribute('aria-label', open ? 'Close menu' : 'Open menu'); }
  const mt = document.querySelector('.tabbar .tab-menu');
  if (mt) mt.classList.toggle('on', !!open);
}
document.addEventListener('keydown', (e) => { if (e.key === 'Escape' && document.body.classList.contains('nav-open')) setNavOpen(false); });
window.matchMedia('(min-width: 861px)').addEventListener('change', (e) => { if (e.matches) setNavOpen(false); });

function shell(active) {
  const fresh = !shellEls || !shellEls.frame || !shellEls.frame.isConnected;
  if (fresh) buildFrame();
  setNavOpen(false);
  const s = shellEls;
  const here = location.hash || '#/';
  // page content rises in on navigation only, not when a page re-renders itself
  const enter = fresh || active !== s.active || here !== lastHere;
  lastHere = here;
  s.active = active;
  syncChrome();
  // every page shares one frame: the same padding and one 16px gap between blocks
  const main = h('main', { class: 'main gap-page' });
  main._enter = enter;
  if (boot.move && can('admin')) main.append(moveBanner());
  if (s.pending) { clearTimeout(s.pending._timer); s.pending.remove(); s.pending = null; }
  const old = s.main;
  if (!old || !old.isConnected) { s.frame.append(main); s.main = main; showMain(main); return main; }
  // keep the page you are leaving on screen until the new one is ready (or a
  // moment has passed) instead of flashing an empty page while it loads
  main.classList.add('pending');
  main.style.left = old.offsetLeft + 'px'; main.style.width = old.offsetWidth + 'px';
  old.before(main);
  old.classList.add('leaving');
  s.pending = main;
  main._timer = setTimeout(() => revealMain(main, true), 1200);
  document.body.classList.add('routing');
  return main;
}
// Shown to admins on every page while a move is under way.
function moveBanner() {
  const m = boot.move;
  const text = m.to ? 'This hub has moved to ' + m.to + '. Its agents were sent there; stop this hub once they show online on the new one.'
    : m.why === 'moving' ? 'This hub is moving: scheduled and webhook builds are paused. Make the backup, restore it on the new server, then point the agents to it.'
    : 'This hub was moved' + (m.from ? ' from ' + m.from : '') + '. Scheduled and webhook builds are paused until you finish the move.';
  return h('div', { class: 'callout move-banner', role: 'status' }, icon('alert'), h('div', { class: 'grow' }, text),
    h('a', { class: 'btn xs primary', href: m.to || m.why === 'moving' ? '#/settings?sec=backup' : '#/move' }, m.to || m.why === 'moving' ? 'Open' : 'Finish move'));
}
function revealMain(main, slow) {
  const s = shellEls;
  if (!s || s.pending !== main || !s.frame.isConnected) return;
  clearTimeout(main._timer);
  document.body.classList.remove('routing');
  // still loading after a moment: show a page skeleton until content arrives
  if (slow && !main.childElementCount) main.append(skeleton('page', 3));
  s.pending = null;
  main.classList.remove('pending'); main.style.left = ''; main.style.width = '';
  if (s.main && s.main !== main) s.main.remove();
  s.main = main;
  showMain(main);
}
function showMain(main) {
  window.scrollTo(0, 0);
  if (main._enter) { main.classList.add('enter'); setTimeout(() => main.classList.remove('enter'), 900); }
}
// called when the page function has finished its first render
function settleShell() { if (shellEls && shellEls.pending) revealMain(shellEls.pending); }

function syncChrome() { syncTop(); syncNav(shellEls.active); syncCap(); syncTabs(); }

function syncTop() {
  const s = shellEls, u = boot.user;
  const sig = [u.name, u.login, u.email, u.role, u.avatar, boot.instance, boot.version, JSON.stringify([u.limited, u.access])].join('\u0001');
  if (sig !== s.topSig) {
    s.topSig = sig;
    const userBtn = h('button', { class: 'user-btn', type: 'button', title: (u.name || u.login) + ' · ' + roleLabel(u), 'aria-label': 'Account menu', 'aria-haspopup': 'menu', onclick: (e) => {
      e.stopPropagation();
      menu(e.currentTarget, [{ header: (u.name || u.login) + (u.email ? ' · ' + u.email : '') },
        { label: 'Account & API tokens', icon: 'user', run: () => go('#/account') },
        can('admin') ? { label: 'Getting started guide', icon: 'play', run: async () => { await setDismissed(false); go('#/welcome'); } } : null,
        { label: theme() === 'dark' ? 'Light theme' : 'Dark theme', icon: theme() === 'dark' ? 'sun' : 'moon', run: toggleTheme },
        '-', { label: 'Sign out', icon: 'logout', run: signOut }]);
    } });
    const face = h('span', { class: 'avatar' });
    face.append(avatarFace(u, face));
    const first = (u.name || u.login || '').trim().split(/\s+/)[0];
    userBtn.append(face, h('span', { class: 'who' }, h('b', {}, first), h('span', { class: 'role ' + topRole(u) }, roleLabel(u))), icon('down', 'chev'));
    s.pill = h('a', { class: 'pill', href: '#/logs', title: 'Running and queued builds' });
    s.pillQ = null;
    s.navBtn = h('button', { class: 'icon-btn nav-btn', type: 'button', 'aria-controls': 'side-nav', 'aria-expanded': 'false', 'aria-label': 'Open menu',
      onclick: (e) => { e.stopPropagation(); setNavOpen(!document.body.classList.contains('nav-open')); } }, icon('menu'));
    clear(s.top).append(
      h('div', { class: 'left' }, s.navBtn, h('a', { class: 'brand', href: '#/', 'aria-label': 'Dockup home' }, brandMark(), wordmark()),
        h('div', { class: 'vsep' }), h('div', { class: 'instance', title: 'Hub ' + (boot.instance || location.host) + ' · Dockup ' + verLabel() },
          h('span', { class: 'inst-ic', 'aria-hidden': 'true' }, icon('servers')), h('b', {}, boot.instance || location.host), h('span', { class: 'tag' }, verLabel()))),
      h('button', { class: 'search-btn', type: 'button', onclick: openPalette }, h('span', {}, icon('search'), 'Jump to project, build, server…'), h('kbd', {}, isMac ? '⌘K' : 'Ctrl K')),
      h('div', { class: 'right' }, s.pill,
        h('button', { class: 'icon-btn search-ic', type: 'button', title: 'Search', 'aria-label': 'Jump to project, build, server', onclick: openPalette }, icon('search')),
        h('div', { class: 'top-acts' }, h('a', { class: 'icon-btn', href: '#/guide', title: 'Guide & tutorial (?)', 'aria-label': 'Guide and tutorial' }, icon('help')), themeBtn()),
        h('div', { class: 'vsep' }), userBtn));
  }
  // build status: a calm, static icon while idle; only a running build moves
  const run = summary ? summary.stats.running : 0, wait = summary ? summary.stats.queued : 0, appr = summary ? (summary.stats.awaiting || 0) : 0;
  const q = run + ':' + wait + ':' + appr;
  if (q !== s.pillQ) {
    s.pillQ = q;
    const parts = [run ? run + ' running' : null, wait ? wait + ' queued' : null, appr ? appr + ' to approve' : null].filter(Boolean);
    s.pill.className = 'pill build-st ' + (run ? 'is-run' : wait || appr ? 'is-wait' : 'is-idle');
    s.pill.title = parts.length ? parts.join(', ') + ' · open activity' : 'No builds running · open activity';
    // a phone shows the icon and one count; the words come back on wider screens
    clear(s.pill).append(run ? icon('loader', 'spin') : wait ? icon('clock') : appr ? icon('shield') : icon('success'),
      h('span', { class: 'bs-full' }, parts.length ? parts.join(' · ') : 'Idle'), parts.length ? h('span', { class: 'bs-short', 'aria-hidden': 'true' }, String(run || wait || appr)) : null);
  }
}

// Bottom tabs on a phone: the pages you check most, plus the full menu.
function syncTabs() {
  const s = shellEls;
  if (!s.tabs) return;
  const st = summary ? summary.stats : {};
  const appr = st.awaiting || 0, run = st.running || 0;
  const a = s.active;
  const sig = [a, appr, run, st.projects || 0].join('|');
  if (sig === s.tabSig) return;
  s.tabSig = sig;
  const tab = (href, ic, label, on, extra) => h('a', { class: 'tab' + (on ? ' on' : ''), href, 'aria-current': on ? 'page' : null }, h('span', { class: 'tab-ic' }, icon(ic), extra || null), h('span', { class: 'tab-l' }, label));
  const actBadge = appr ? h('i', { class: 'tab-n warn', title: appr + ' to approve' }, appr) : run ? h('i', { class: 'tab-n run', title: run + ' running' }, run) : null;
  clear(s.tabs).append(
    tab('#/', 'grid', 'Home', a === 'dashboard'),
    tab('#/projects', 'folder', 'Projects', a === 'projects'),
    tab('#/logs', appr ? 'shield' : 'terminal', appr ? 'Approve' : 'Logs', a === 'logs', actBadge),
    tab('#/servers', 'server', 'Servers', a === 'servers'),
    h('button', { class: 'tab tab-menu' + (document.body.classList.contains('nav-open') ? ' on' : ''), type: 'button', 'aria-controls': 'side-nav',
      onclick: (e) => { e.stopPropagation(); setNavOpen(!document.body.classList.contains('nav-open')); } }, h('span', { class: 'tab-ic' }, icon('menu')), h('span', { class: 'tab-l' }, 'Menu')));
}

function syncCap() {
  const s = shellEls;
  let sig = '';
  if (summary) { const st = summary.stats; sig = [st.online, st.servers, st.running, st.queued, summary.servers.filter((x) => !x.online).map((x) => x.name).join(',')].join('|'); }
  if (sig === s.capSig) return;
  s.capSig = sig;
  clear(s.cap);
  if (!summary) return;
  const st = summary.stats; const pct = st.servers ? Math.round(st.online / st.servers * 100) : 0;
  const off = summary.servers.filter((x) => !x.online).map((x) => x.name);
  const mood = !st.servers ? 'calm' : off.length ? 'worried' : st.running ? 'busy' : 'happy';
  s.cap.append(h('div', { class: 'cap-dh-row' }, mascot(mood, null, 'cap-dh'), h('div', { class: 'cap-body' },
    h('div', { class: 'row' }, h('span', {}, 'Agents online'), h('b', { class: off.length ? 'warnc' : 'okc' }, st.online + '/' + st.servers)),
    h('div', { class: 'bar' }, h('i', { style: { width: pct + '%', background: off.length ? 'var(--warn)' : 'var(--ok)' } })),
    h('div', { class: 'row', style: { fontSize: '10px' } }, h('span', {}, st.running + ' running · ' + st.queued + ' queued'),
      off.length ? h('span', { class: 'badc ellip', style: { maxWidth: '90px' } }, off[0] + ' off') : null))));
}

// make parent's children exactly kids, in order, moving only what is out of
// place (moving a node restarts its animations)
function syncKids(parent, kids) {
  kids.forEach((k, i) => { if (parent.children[i] !== k) parent.insertBefore(k, parent.children[i] || null); });
  while (parent.children.length > kids.length) parent.lastElementChild.remove();
}

function syncNav(active) {
  const s = shellEls, nodes = s.nodes, seen = new Set();
  const here = location.hash || '#/';
  const get = (key, make) => { seen.add(key); let el = nodes.get(key); if (!el) { el = make(); nodes.set(key, el); } return el; };
  const badge = (x) => {
    if (x.live && x.live()) return ['live', () => h('span', { class: 'n' }, h('span', { class: 'dot run pulse' }))];
    const count = x.n ? x.n() : null;
    if (count !== null && count !== undefined) return ['n' + count, () => h('span', { class: 'n' + (x.ok ? ' ok' : '') }, count)];
    return ['', () => null];
  };
  // one link, kept across renders; only the parts that changed are replaced
  // (a ripple playing inside it is left alone)
  const link = (key, x, on, lead, sub) => {
    const a = get(key, () => h('a', { dataset: { nav: x.href } }));
    if (a.getAttribute('href') !== x.href) { a.setAttribute('href', x.href); a.dataset.nav = x.href; }
    a.classList.toggle('on', !!on);
    if (sub && a.title !== x.label) a.title = x.label;
    const b = badge(x);
    const parts = [['lead', lead[0], lead[1]], ['label', x.label, () => h('span', sub ? { class: 'ellip' } : {}, x.label)], ['badge', b[0], b[1]]];
    a._p = a._p || {};
    let prev = null;
    for (const [k, sig, make] of parts) {
      let p = a._p[k];
      if (!p || p.sig !== sig) {
        const el = make() || document.createComment('');
        if (p) p.el.replaceWith(el); else if (prev) prev.after(el); else a.prepend(el);
        p = a._p[k] = { sig, el };
      }
      prev = p.el;
    }
    return a;
  };
  const top = [], lists = [];
  let list = null;
  for (const n of NAV) {
    if ((n.role && !can(n.role)) || (n.hide && n.hide())) continue;
    if (n.h) {
      list = [];
      top.push(get('h:' + n.h, () => h('div', { class: 'nav-h' }, n.h)));
      const el = get('l:' + n.h, () => h('nav', { class: 'nav' }));
      top.push(el); lists.push([el, list]);
      continue;
    }
    const mod = n.id === active;
    const subs = n.subs ? n.subs() : [];
    const own = ['i' + n.icon, () => icon(n.icon)];
    if (!subs.length) { list.push(link('i:' + n.id, n, mod, own)); continue; }
    // a module opens by itself while you are in it; the chevron opens or
    // closes any module by hand, and that choice is kept between pages
    const open = navOpen.has(n.id) ? navOpen.get(n.id) : mod;
    // the most specific matching link wins (a project over "All projects")
    let best = null;
    for (const x of subs) {
      const hit = here === x.href || (x.prefix && (here.startsWith(x.href + '/') || here.split('?')[0] === x.href)) || (x.alt && here.startsWith(x.alt));
      if (hit && (!best || x.href.length > best.href.length)) best = x;
    }
    if (!best && mod) best = subs.find((x) => x.href === n.href && !x.href.includes('?')) || null;
    const group = get('g:' + n.id, () => {
      const g = h('div', { class: 'nav-group' });
      const chev = h('button', { type: 'button', class: 'nav-chev',
        onclick: (e) => {
          e.preventDefault(); e.stopPropagation();
          const now = !g.classList.contains('open');
          navOpen.set(n.id, now); g._ui.want = now; g.classList.toggle('open', now);
          chev.setAttribute('aria-expanded', now ? 'true' : 'false');
          chev.setAttribute('aria-label', (now ? 'Collapse ' : 'Expand ') + n.label);
        } }, icon('down'));
      const row = h('div', { class: 'nav-row' }), subIn = h('div', { class: 'nav-sub-in' });
      g.append(row, h('div', { class: 'nav-sub' }, subIn));
      g._ui = { row, chev, subIn, fresh: true, want: false };
      return g;
    });
    const ui = group._ui;
    syncKids(ui.row, [link('r:' + n.id, n, mod, own), ui.chev]);
    syncKids(ui.subIn, subs.map((x) => link('s:' + n.id + ':' + x.href, x, x === best,
      x.logo ? ['l' + x.logo.logo + (x.dot || ''), () => h('span', { class: 'nav-logo' }, projIcon(x.logo, 'xs'), h('span', { class: 'dot sm ' + (x.dot || '') }))]
        : x.dot !== undefined ? ['d' + x.dot, () => h('span', { class: 'dot sm ' + x.dot })] : x.icon ? ['i' + x.icon, () => icon(x.icon)] : ['d', () => h('span', { class: 'dot sm' })], true)));
    group.classList.toggle('cur', mod);
    ui.chev.setAttribute('aria-expanded', open ? 'true' : 'false');
    ui.chev.setAttribute('aria-label', (open ? 'Collapse ' : 'Expand ') + n.label);
    ui.want = open;
    // a group that is open when it first appears starts closed and opens on
    // the next frame, so it unfolds instead of popping in; after that the
    // class just flips and the CSS transition does the rest
    if (ui.fresh) { ui.fresh = false; if (open) requestAnimationFrame(() => requestAnimationFrame(() => group.classList.toggle('open', ui.want))); }
    else group.classList.toggle('open', open);
    list.push(group);
  }
  syncKids(s.nav, top);
  lists.forEach(([el, kids]) => syncKids(el, kids));
  for (const k of [...nodes.keys()]) if (!seen.has(k)) nodes.delete(k);
  // the selected item zooms in once, when the selection changes
  const onEl = s.nav.querySelector('.nav-sub a.on') || s.nav.querySelector('.nav a.on');
  if (onEl && onEl !== lastOnEl) onEl.classList.add('pop');
  lastOnEl = onEl || null;
}

// ---------- motion: ripple on press ----------
function ripple(el, x, y, elapsed) {
  const r = el.getBoundingClientRect();
  const size = Math.max(r.width, r.height) * 2.2;
  const dot = h('span', { class: 'ripple', style: { width: size + 'px', height: size + 'px', left: (x - r.left - size / 2) + 'px', top: (y - r.top - size / 2) + 'px',
    animationDelay: elapsed ? -elapsed + 'ms' : '0ms' } });
  el.append(dot);
  setTimeout(() => dot.remove(), 600 - (elapsed || 0));
}
const RIPPLE_ON = '.nav a, .nav-sub a, .btn, .pc-chip, .seg button, .tabs a, .icon-btn, .search-btn, .sv-cell, .sv-build, .row-item, .nav-chev, .bg-head, .bg-more, .ed-step, .cr-new, .um-role';
document.addEventListener('pointerdown', (e) => {
  if (e.button !== 0) return;
  const el = e.target.closest(RIPPLE_ON);
  if (!el || el.disabled || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  ripple(el, e.clientX, e.clientY);
}, true);
const isMac = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent);

let summaryAt = 0;
async function refreshSummary() {
  try { summary = await api('GET', '/api/dashboard'); summaryAt = Date.now(); } catch (e) { /* keep last */ }
  refreshNav(); // the top bar and side panel count the same builds
  return summary;
}
// The top bar and side panel show running and queued builds on every page,
// on any server. Pages such as the dashboard poll the summary themselves; on
// the others (a build, a server, settings) this keeps it fresh. Reads do not
// count as activity, so an idle session still times out.
setInterval(() => {
  if (document.hidden || !boot.user || !shellEls || !shellEls.frame || !shellEls.frame.isConnected) return;
  if (Date.now() - summaryAt < 4500) return;
  refreshSummary();
}, 5000);

function pageHeader(crumbs, title, opts) {
  opts = opts || {};
  return h('div', { class: 'ph' },
    h('div', { class: 'grow' }, crumbs && crumbs.length ? h('div', { class: 'crumbs' }, crumbs.map((c, i) => [i ? h('span', {}, '/') : null, c.href ? h('a', { href: c.href }, c.label) : h('span', {}, c.label)])) : null,
      h('h1', {}, title, opts.badge || null), opts.sub ? h('div', { class: 'sub' }, opts.sub) : null, opts.meta || null),
    opts.actions ? h('div', { class: 'actions' }, opts.actions) : null);
}

async function signOut() {
  try { await api('POST', '/api/logout'); } catch (e) { /* ignore */ }
  cacheClear(); boot.user = null; summary = null; rememberName(null); location.hash = '#/'; renderAuth();
}

// =====================================================================
//  command palette
// =====================================================================
function openPalette() {
  if ($('.palette')) return;
  const input = h('input', { placeholder: 'Type a project, build number, server or action…', autocomplete: 'off', 'aria-label': 'Search' });
  const res = h('div', { class: 'res' });
  const ov = h('div', { class: 'overlay', onmousedown: (e) => { if (e.target === ov) close(); } });
  const close = () => { ov.remove(); };
  let items = [], sel = 0;
  const all = () => {
    const out = [];
    const nav = [['Dashboard', '#/', 'grid'], ['Projects', '#/projects', 'folder'], ['Live activity', '#/logs', 'activity'], ['Build logs', '#/logs/builds', 'terminal'], ['Servers', '#/servers', 'server'], ['Account & API tokens', '#/account', 'user']];
    if (!boot.user.limited) nav.push(['Sync', '#/sync', 'refresh'], ['Sync runs', '#/logs/syncs', 'refresh']);
    nav.push(['Offline & skipped', '#/logs/events', 'alerts']);
    if (can('admin')) nav.push(['Credentials', '#/credentials', 'key'], ['Users & Roles', '#/users', 'users'], ['System Settings', '#/settings', 'sliders'], ['Audit trail', '#/logs/audit', 'list']);
    if (can('admin')) out.push({ g: 'Actions', label: 'New compose project', icon: 'plus', run: () => go('#/projects/new') }, { g: 'Actions', label: 'Add deployment server', icon: 'server', run: () => { go('#/servers'); setTimeout(addServerFlow, 50); } });
    out.push({ g: 'Actions', label: 'Toggle light/dark theme', icon: 'moon', run: toggleTheme });
    for (const p of (summary ? summary.projects : [])) {
      out.push({ g: 'Projects', label: p.name, sub: p.server, icon: 'folder', lead: projLogoUrl(p) ? () => projIcon(p, 'xs', () => icon('folder')) : null, run: () => go('#/projects/' + p.id) });
      if (canP(p.id, 'operator') && !p.disabled) out.push({ g: 'Deploy', label: 'Deploy ' + p.name + (p.server ? ' to ' + p.server : ''), icon: 'rocket', run: () => deployFlow(p) });
    }
    for (const b of (summary ? summary.recent : [])) out.push({ g: 'Recent builds', label: (b.project || '?') + ' #' + b.number + ' (' + b.status + ')', icon: 'terminal', run: () => go('#/builds/' + b.id) });
    for (const s of (summary ? summary.servers : [])) out.push({ g: 'Servers', label: s.name, sub: s.online ? 'online' : 'offline', icon: 'server', run: () => go('#/servers') });
    for (const [l, href, ic] of nav) out.push({ g: 'Go to', label: l, icon: ic, run: () => go(href) });
    for (const x of GUIDE) out.push({ g: 'Guide', label: x.title, sub: 'guide', icon: 'book', run: () => go('#/guide/' + x.id) });
    return out;
  };
  const source = all();
  const draw = () => {
    const q = input.value.trim().toLowerCase();
    const words = q.split(/\s+/).filter(Boolean);
    items = source.filter((it) => words.every((w) => (it.label + ' ' + (it.sub || '') + ' ' + it.g).toLowerCase().includes(w))).slice(0, 40);
    if (sel >= items.length) sel = 0;
    clear(res);
    if (!items.length) { res.append(h('div', { class: 'empty' }, 'No matches')); return; }
    let g = null;
    items.forEach((it, i) => {
      if (it.g !== g) { g = it.g; res.append(h('div', { class: 'grp-t' }, g)); }
      const el = h('div', { class: 'it' + (i === sel ? ' sel' : ''), onmousemove: () => { if (sel !== i) { sel = i; draw(); } }, onclick: () => { close(); it.run(); } },
        it.lead ? it.lead() : icon(it.icon), h('span', { class: 'ellip' }, it.label), it.sub ? h('span', { class: 'faint m' }, it.sub) : null, h('span', { class: 'r' }, i === sel ? '↵' : ''));
      res.append(el);
      if (i === sel) setTimeout(() => el.scrollIntoView({ block: 'nearest' }), 0);
    });
  };
  input.addEventListener('input', () => { sel = 0; draw(); });
  input.addEventListener('keydown', (e) => {
    if (e.key === 'ArrowDown') { sel = Math.min(items.length - 1, sel + 1); draw(); e.preventDefault(); }
    else if (e.key === 'ArrowUp') { sel = Math.max(0, sel - 1); draw(); e.preventDefault(); }
    else if (e.key === 'Enter') { const it = items[sel]; if (it) { close(); it.run(); } }
    else if (e.key === 'Escape') close();
  });
  ov.append(h('div', { class: 'modal palette' }, h('div', { class: 'q' }, icon('search'), input, h('kbd', {}, 'ESC')), res));
  document.body.append(ov);
  draw(); input.focus();
}
document.addEventListener('keydown', (e) => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k' && boot.user) { e.preventDefault(); openPalette(); }
  if (e.key === '/' && boot.user && !/INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName) && !$('.overlay')) { e.preventDefault(); openPalette(); }
  if (e.key === '?' && boot.user && !/INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName) && !$('.overlay')) { e.preventDefault(); go('#/guide'); }
});

// =====================================================================
//  deploy actions
// =====================================================================
const ACTIONS = {
  deploy: { label: 'Deploy', icon: 'rocket' }, restart: { label: 'Restart', icon: 'refresh' }, pull: { label: 'Pull images', icon: 'download' },
  stop: { label: 'Stop', icon: 'pause' }, down: { label: 'Down (remove containers)', icon: 'stop' },
};
async function trigger(pid, action, params, commit, cache, branch) {
  const b = await api('POST', '/api/projects/' + pid + '/builds', { action, params: params || undefined, commit: commit || undefined, cache: cache || undefined, branch: branch || undefined });
  toast((ACTIONS[action] ? ACTIONS[action].label : action) + (b.branch ? ' of branch ' + b.branch : '') + (cache === 'off' ? ' without cache' : cache === 'on' ? ' with cache' : '') + ' queued as #' + b.number);
  return b;
}
// cache: '' follows the project's build cache setting, 'on' or 'off' picks it
// for this one deploy
async function deployFlow(p, action, cache) {
  action = action || 'deploy';
  try {
    const full = await api('GET', '/api/projects/' + p.id);
    if (action === 'deploy' && full.params && full.params.length) return paramsDialog(full, null, cache);
    if (action === 'stop' || action === 'down') {
      const ok = await confirmDialog((action === 'down' ? 'Take down ' : 'Stop ') + full.name + '?',
        action === 'down' ? 'Runs docker compose down: containers and networks of this stack are removed (volumes are kept).' : 'Runs docker compose stop: containers are stopped but kept.',
        { danger: true, ok: action === 'down' ? 'Take down' : 'Stop' });
      if (!ok) return;
    }
    const b = await trigger(full.id, action, null, null, action === 'deploy' ? cache : '');
    go('#/builds/' + b.id);
  } catch (e) { fail(e); }
}
// ---- approvals: a deploy of a project that requires approval waits as
// "awaiting" until an admin of that project approves or rejects it
const isLive = (b) => b.status === 'running' || b.status === 'queued' || b.status === 'awaiting';
// whether this person may approve b; p is the build's project when known
function canApprove(b, p) {
  if (b.canApprove !== undefined) return b.canApprove;
  if (!canP(b.projectId, 'admin')) return false;
  return !!(p && p.selfApprove) || !b.by || !boot.user || b.by.toLowerCase() !== (boot.user.login || '').toLowerCase();
}
function approvalWhy(b, p) {
  if (b.why) return b.why;
  return !canP(b.projectId, 'admin') ? 'Only an admin of this project can approve it.' : 'You started this deploy, so another admin of the project has to approve it.';
}
function leftTxt(t) {
  const ms = new Date(t) - Date.now();
  if (!(ms > 0)) return 'expiring now';
  const hr = Math.floor(ms / 36e5);
  return hr >= 48 ? Math.floor(hr / 24) + ' days left' : hr >= 1 ? hr + 'h left' : Math.max(1, Math.round(ms / 6e4)) + ' min left';
}
const askWhat = (b) => b.action === 'rollback' ? 'Rolls back to ' + short(b.commit) + (b.branch ? ' (branch ' + b.branch + ')' : '')
  : 'Deploys ' + (b.tag ? 'tag ' + b.tag : b.commit ? short(b.commit) : b.branch ? 'the latest commit of branch ' + b.branch + ' once, without changing the saved branch' : 'the latest commit of the branch');
async function approveFlow(b, done) {
  if (!(await confirmDialog('Approve ' + (b.project || 'this deploy') + ' #' + b.number + '?',
    askWhat(b) + ' as soon as the server is free. Requested by ' + (b.by || TRIGGER[b.trigger] || b.trigger) + ' ' + ago(b.queued) + '.', { ok: 'Approve and deploy' }))) return;
  try { await api('POST', '/api/builds/' + b.id + '/approve', {}); toast('Approved #' + b.number); if (done) done(); } catch (e) { fail(e); }
}
async function rejectFlow(b, done) {
  const note = await promptDialog('Reject ' + (b.project || 'this deploy') + ' #' + b.number + '?', 'It will not run. A reason helps the person who asked for it.',
    { label: 'Reason (optional)', required: false, ok: 'Reject', max: 300, tone: 'danger' });
  if (note === null) return;
  try { await api('POST', '/api/builds/' + b.id + '/reject', { note }); toast('Rejected #' + b.number); if (done) done(); } catch (e) { fail(e); }
}
// approveActs: Approve and Reject buttons, or why this person cannot use them
function approveActs(b, p, done, size) {
  const cls = 'btn ' + (size || 'xs');
  if (!canApprove(b, p)) return [h('span', { class: 'faint', style: { fontSize: '12px' }, title: approvalWhy(b, p) }, icon('lock'), ' ', canP(b.projectId, 'admin') ? 'Needs another admin' : 'Needs a project admin')];
  return [h('button', { class: cls + ' primary', type: 'button', onclick: () => approveFlow(b, done) }, icon('check'), 'Approve'),
    h('button', { class: cls + ' danger', type: 'button', onclick: () => rejectFlow(b, done) }, icon('x'), 'Reject')];
}
function approvalsCard(d, done) {
  const list = d.approvals || [];
  const rows = list.map((b) => h('div', { class: 'row-item' },
    h('span', { class: 'dot warn' }),
    h('a', { class: 'ri-main', href: '#/builds/' + b.id }, h('div', { class: 'ri-t' }, h('b', {}, b.project), h('span', { class: 'm faint' }, '#' + b.number),
      b.action !== 'deploy' ? h('span', { class: 'badge mute' }, b.action) : null, branchTag(b), tagTag(b)),
      h('div', { class: 'ri-s' }, (b.commit ? short(b.commit) + ' · ' : '') + (TRIGGER[b.trigger] || b.trigger) + (b.by ? ' by ' + b.by : '') + ' · ' + ago(b.queued) + ' · ' + leftTxt(b.approval && b.approval.expires))),
    h('div', { class: 'row-actions' }, approveActs(b, null, done))));
  return dashCard('Waiting for approval', 'shield', list.length ? list.length + ' waiting' : 'none', list.length ? 'warn' : 'mute', rows,
    ['check', 'Nothing to approve', 'Deploys of projects that require approval wait here.'], h('a', { href: '#/logs/builds?status=awaiting' }, 'All waiting deploys →'));
}
// the one-off deploy that does the opposite of the project's cache setting
const cacheFlip = (p) => p.noCache ? { cache: 'on', label: 'Deploy with cache' } : { cache: 'off', label: 'Deploy without cache' };
function cacheSelect(noCache, value) {
  const cur = value || (noCache ? 'off' : 'on');
  return h('select', { class: 'inp' }, [['on', 'With cache (faster)'], ['off', 'Without cache (from scratch)']]
    .map(([v, l]) => h('option', { value: v, selected: v === cur }, l + ((v === 'off') === !!noCache ? ' · project default' : ''))));
}
function paramRows(p, preset, inputs) {
  return (p.params || []).map((d) => {
    let el;
    const val = preset && preset[d.name] !== undefined && preset[d.name] !== '****' ? preset[d.name] : d.default;
    if (d.choices) {
      el = h('select', { class: 'inp' }, d.choices.split(',').map((c) => c.trim()).map((c) => h('option', { value: c, selected: c === val }, c)));
    } else {
      el = h('input', { class: 'inp mono', type: d.secret ? 'password' : 'text', value: val || '', autocomplete: 'off' });
    }
    inputs[d.name] = el;
    return h('label', { class: 'f' }, h('span', { class: 'flex' }, h('span', { class: 'mono' }, d.name), d.secret ? h('span', { class: 'badge mute' }, icon('lock'), 'secret') : null),
      el, d.help ? h('span', { class: 'hint' }, d.help) : null);
  });
}
function paramsDialog(p, preset, cache) {
  const inputs = {};
  const rows = paramRows(p, preset, inputs);
  const cacheEl = cacheSelect(p.noCache, cache);
  rows.push(h('label', { class: 'f' }, h('span', {}, 'Build cache'), cacheEl, h('span', { class: 'hint' }, 'Only for this deploy. Without cache runs docker compose build --no-cache first.')));
  modal({
    title: 'Deploy ' + p.name + ' with parameters', sub: 'Values are exported as environment variables for compose interpolation and hooks.',
    body: rows,
    actions: [{ label: 'Cancel', run: () => true }, { label: 'Deploy', kind: 'go', icon: 'rocket', run: async () => {
      const params = {}; for (const k in inputs) params[k] = inputs[k].value;
      const c = (cacheEl.value === 'off') === !!p.noCache ? '' : cacheEl.value;
      const b = await trigger(p.id, 'deploy', params, null, c); go('#/builds/' + b.id);
    } }],
  });
}
// canBranch: a project admin may deploy another branch of a git project once
const canBranch = (p) => !!p && ((p.source && p.source.kind === 'git') || p.kind === 'git') && !p.disabled && canP(p.id, 'admin');
// branchDialog deploys another branch once. The project's saved branch is
// not changed: pushes, schedules and the next Deploy use it again.
async function branchDialog(p0, preset) {
  let p, info;
  try { p = await api('GET', '/api/projects/' + p0.id); } catch (e) { return fail(e); }
  try { info = await api('GET', '/api/projects/' + p0.id + '/branches'); } catch (e) { info = { branches: [], error: e.message }; }
  const saved = info.saved || p.source.branch || 'main';
  const all = (info.branches || []).filter((b) => b !== saved);
  const inp = h('input', { class: 'inp mono', type: 'text', autocomplete: 'off', spellcheck: 'false', placeholder: all.length ? 'Pick or type a branch' : 'feature/login', value: (preset && preset.branch) || '' });
  const pick = h('div', { class: 'br-pick' });
  const drawPick = () => {
    const q = inp.value.trim().toLowerCase();
    const shown = all.filter((b) => !q || b.toLowerCase().includes(q)).slice(0, 30);
    clear(pick).append(...shown.map((b) => h('button', { type: 'button', class: 'br-opt' + (b === inp.value.trim() ? ' on' : ''), onclick: () => { inp.value = b; drawPick(); } }, icon('branch'), h('span', { class: 'mono ellip' }, b),
      b === info.live ? h('span', { class: 'badge warn' }, 'running now') : null)));
    if (!shown.length && all.length) pick.append(h('div', { class: 'faint', style: { fontSize: '12px', padding: '6px 2px' } }, 'No branch matches. You can still deploy a branch by its exact name.'));
  };
  inp.addEventListener('input', drawPick);
  drawPick();
  const inputs = {};
  const rows = [h('label', { class: 'f' }, h('span', {}, 'Branch'), inp,
    info.error ? h('span', { class: 'hint' }, 'Could not list the branches (' + info.error + '). Type the branch name.') : null), all.length ? pick : null];
  rows.push(...paramRows(p, preset && preset.params, inputs));
  const cacheEl = cacheSelect(p.noCache, preset && preset.cache);
  rows.push(h('label', { class: 'f' }, h('span', {}, 'Build cache'), cacheEl, h('span', { class: 'hint' }, 'Only for this deploy.')));
  rows.push(h('div', { class: 'callout info' }, icon('info'), h('div', {}, 'Deploys the latest commit of that branch once. The saved branch stays ', h('b', { class: 'mono' }, saved),
    ': pushes, schedules and the next normal Deploy go back to it. To keep the new branch, change it in Configure.',
    p.requireApproval ? ' This project requires approval, so the deploy waits for an admin.' : '')));
  modal({
    title: 'Deploy another branch of ' + p.name, sub: 'Try a branch once without changing the project\'s settings.',
    body: rows,
    actions: [{ label: 'Cancel', run: () => true }, { label: 'Deploy branch', kind: 'go', icon: 'branch', run: async () => {
      const br = inp.value.trim();
      if (!br) throw new Error('Pick or type a branch');
      if (br === saved) throw new Error(br + ' is the saved branch: use Deploy');
      const params = {}; for (const k in inputs) params[k] = inputs[k].value;
      const c = (cacheEl.value === 'off') === !!p.noCache ? '' : cacheEl.value;
      const b = await trigger(p.id, 'deploy', Object.keys(params).length ? params : null, null, c, br); go('#/builds/' + b.id);
    } }],
  });
}
function actionMenu(anchor, p) {
  const items = [{ header: p.name }];
  if (canP(p.id, 'operator') && !p.disabled) {
    const flip = cacheFlip(p);
    items.push({ label: 'Deploy', icon: 'rocket', run: () => deployFlow(p) }, { label: flip.label + (p.hasParams ? '…' : ''), icon: 'layers', run: () => deployFlow(p, 'deploy', flip.cache) });
    if (p.hasParams) items.push({ label: 'Deploy with parameters…', icon: 'sliders', run: () => deployFlow(p) });
    if (canBranch(p)) items.push({ label: 'Deploy another branch…', icon: 'branch', run: () => branchDialog(p) });
    items.push({ label: 'Restart', icon: 'refresh', run: () => deployFlow(p, 'restart') }, { label: 'Pull images', icon: 'download', run: () => deployFlow(p, 'pull') },
      { label: 'Stop', icon: 'pause', run: () => deployFlow(p, 'stop') }, { label: 'Down', icon: 'stop', danger: true, run: () => deployFlow(p, 'down') }, '-');
  }
  items.push({ label: 'Open project', icon: 'folder', run: () => go('#/projects/' + p.id) });
  if (canP(p.id, 'admin')) items.push({ label: 'Configure', icon: 'edit', run: () => go('#/projects/' + p.id + '/edit') });
  items.push(...moveItems(p));
  menu(anchor, items);
}

// =====================================================================
//  shared widgets
// =====================================================================
// stChip is the card's status mark: a small tinted square with an icon,
// used in place of coloured edge lines
const ST_CHIP = { ok: ['check', 'Last run passed'], bad: ['x', 'Last run failed'], run: ['loader', 'Running now'], off: ['pause', 'Turned off'], none: ['minus', 'No result yet'] };
function stChip(state, title) {
  const [ic, t] = ST_CHIP[state] || ST_CHIP.none;
  return h('span', { class: 'st-chip s-' + state, title: title || t, role: 'img', 'aria-label': title || t }, icon(ic === 'minus' ? 'clock' : ic, state === 'run' ? 'spin' : null));
}
function healthPill(hist) {
  const last = (hist || []).slice(-5);
  if (!last.length) return h('span', { class: 'health none', title: 'No finished builds yet' }, '–');
  const ok = last.filter((s) => s === 'success').length;
  const c = ok === last.length ? 'ok' : ok >= Math.ceil(last.length / 2) ? 'warn' : 'bad';
  return h('span', { class: 'health ' + c, title: ok + ' of the last ' + last.length + ' builds passed' }, ok + '/' + last.length);
}
function histBars(hist, running) {
  const arr = (hist || []).slice(-12);
  const cells = [];
  for (let i = arr.length; i < (running ? 11 : 12); i++) cells.push(h('i'));
  arr.slice(running ? -11 : -12).forEach((s) => cells.push(h('i', { class: s, title: s })));
  if (running) cells.push(h('i', { class: 'running' }));
  return h('span', { class: 'hist' }, cells);
}
function emptyState(ic, title, text, action) {
  return h('div', { class: 'empty' }, mascot(DH_MOOD[ic] || 'happy', ic), h('b', {}, title), h('div', {}, text), action ? h('div', { class: 'mt12' }, action) : null);
}

function projectsEmpty() {
  return h('div', { class: 'card' }, emptyState('box', 'No projects yet', 'A project is one Docker Compose stack on one server, from a path or a git repository.',
    can('admin') ? h('div', { class: 'flex', style: { justifyContent: 'center' } }, h('a', { class: 'btn primary', href: '#/welcome/project' }, icon('play'), 'Guided setup'),
      h('a', { class: 'btn', href: '#/projects/new' }, icon('plus'), 'New project'), h('a', { class: 'btn ghost', href: '#/guide' }, icon('book'), 'Read the guide'))
      : h('a', { class: 'btn', href: '#/guide' }, icon('book'), 'Read the guide')));
}

// How project cards are ordered, kept in this browser and shared by the
// dashboard and the Projects page.
const PROJ_SORTS = [['name', 'Name (A–Z)'], ['recent', 'Recently deployed'], ['failing', 'Failing first'], ['server', 'Server']];
function projSort() {
  let v = 'name';
  try { v = localStorage.getItem('dockup-proj-sort') || 'name'; } catch (e) { /* storage blocked */ }
  return PROJ_SORTS.some((x) => x[0] === v) ? v : 'name';
}
const byName = (a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: 'base', numeric: true });
const lastAt = (p) => p.running ? Date.now() : p.last && !isZero(p.last.finished) ? new Date(p.last.finished).getTime() : 0;
const failRank = (p) => p.disabled ? 4 : p.running ? 1 : !p.last ? 2 : p.last.status === 'failed' ? 0 : p.last.status === 'success' ? 3 : 2;
function sortProjects(list, key) {
  const cmp = {
    name: byName,
    recent: (a, b) => lastAt(b) - lastAt(a) || byName(a, b),
    failing: (a, b) => failRank(a) - failRank(b) || byName(a, b),
    server: (a, b) => (a.server || '￿').localeCompare(b.server || '￿') || byName(a, b),
  }[key] || byName;
  return list.sort(cmp);
}
// sortSelect is the small "order by" choice beside a filter box
function sortSelect(onChange, style) {
  const cur = projSort();
  const sel = h('select', { class: 'inp sm', 'aria-label': 'Sort projects', title: 'Sort projects', style: Object.assign({ width: 'auto' }, style || {}),
    onchange: () => { try { localStorage.setItem('dockup-proj-sort', sel.value); } catch (e) { /* not kept */ } onChange(); } },
  PROJ_SORTS.map(([v, l]) => h('option', { value: v, selected: v === cur }, 'Sort: ' + l)));
  return sel;
}

function projectCards(projects, opts) {
  opts = opts || {};
  const filter = (opts.filter || '').toLowerCase();
  if (!projects.length) return projectsEmpty();
  // one continuous grid, so a folder with a single stack never leaves a
  // half-empty row; folders become filter chips instead of row breaks
  const folders = [...new Set(projects.map((p) => p.folder || ''))].sort((a, b) => (a === '') - (b === '') || a.localeCompare(b));
  const folder = opts.folder && folders.includes(opts.folder.v) ? opts.folder.v : null;
  const list = projects.filter((p) => (folder === null || (p.folder || '') === folder) &&
    (!filter || (p.name + ' ' + (p.folder || '') + ' ' + (p.server || '') + ' ' + (p.source || '')).toLowerCase().includes(filter)));
  sortProjects(list, projSort());
  const out = h('div', { class: 'pc-wrap' }, folderChips(projects, folders, folder, opts));
  out.append(list.length ? h('div', { class: 'pc-grid' }, list.map(projectCard))
    : h('div', { class: 'card' }, h('div', { class: 'empty' }, 'No projects match “' + opts.filter + '”')));
  return out;
}

// folderChips filters the cards by folder; nothing when no project has one
function folderChips(projects, folders, folder, opts) {
  if (folders.length < 2 && folders[0] === '') return null;
  const chip = (v, label, n) => h('button', { type: 'button', class: 'pc-chip' + (folder === v ? ' on' : ''),
    onclick: () => { if (opts.folder) opts.folder.v = v; if (opts.redraw) opts.redraw(); } }, v !== null ? icon('folder') : null, label, h('span', {}, n));
  return h('div', { class: 'pc-chips' }, chip(null, 'All', projects.length),
    folders.map((f) => chip(f, f || 'Ungrouped', projects.filter((p) => (p.folder || '') === f).length)));
}

// =====================================================================
//  projects page sections (Jira-like groups)
// =====================================================================
// A project sits in the section it was moved to. One never moved by hand
// sits in the section whose auto rule fits its last deploy. Collapsed
// sections are remembered per browser.
const AUTO_RULES = [['recent', 'Deployed in the last 30 days'], ['months', 'Deployed in the last year'], ['years', 'Not deployed for over a year']];
const autoLabel = (r) => (AUTO_RULES.find((x) => x[0] === r) || [])[1] || '';
let secBusy = false; // a rename or drag is under way: live refresh waits
let secRedraw = null; // set by the Projects page
function secCollapsed() { try { return JSON.parse(localStorage.getItem('dockup-sec-closed') || '{}') || {}; } catch (e) { return {}; } }
function setSecCollapsed(id, v) {
  const c = secCollapsed(); if (v) c[id] = 1; else delete c[id];
  try { localStorage.setItem('dockup-sec-closed', JSON.stringify(c)); } catch (e) { /* storage blocked */ }
}
async function secReload() { await refreshSummary(); if (secRedraw) secRedraw(); }
async function moveProject(p, to) {
  const was = [p.section, p.pinned];
  if (to) { p.section = to; p.pinned = true; }
  if (secRedraw) secRedraw();
  try {
    await api('PUT', '/api/projects/' + p.id + '/section', { section: to });
    const sc = (summary.sections || []).find((x) => x.id === to);
    toast(to ? p.name + ' moved to ' + (sc ? sc.name : 'the section') : p.name + ' is placed by its last deploy again');
  } catch (e) { [p.section, p.pinned] = was; fail(e); }
  await secReload();
}
// moveItems are the "Move to section" entries of a project's menu
function moveItems(p) {
  const secs = (summary && summary.sections) || [];
  if (!secRedraw || !canP(p.id, 'operator') || secs.length < 2 && !p.pinned) return [];
  const out = ['-', { header: 'Move to section' }];
  for (const sc of secs) if (sc.id !== p.section) out.push({ label: sc.name, icon: 'right', run: () => moveProject(p, sc.id) });
  if (p.pinned) out.push({ label: 'Place by last deploy', icon: 'clock', run: () => moveProject(p, '') });
  return out;
}
async function saveSection(id, body) {
  try { await api('PUT', '/api/sections/' + id, body); return true; } catch (e) { fail(e); return false; } finally { await secReload(); }
}
function renameSection(titleEl, sc) {
  // a live refresh may have redrawn the page since the menu opened
  if (!titleEl.isConnected) titleEl = document.querySelector('.sec-name[data-sec="' + CSS.escape(sc.id) + '"]');
  if (!titleEl) return;
  secBusy = true;
  let done = false;
  const inp = h('input', { class: 'inp sm sec-rename', value: sc.name, maxlength: 40, 'aria-label': 'Section name' });
  const finish = async (save) => {
    if (done) return; done = true;
    const v = inp.value.trim();
    secBusy = false;
    if (save && v && v !== sc.name) { sc.name = v; await saveSection(sc.id, { name: v }); } else if (secRedraw) secRedraw();
  };
  inp.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); finish(true); } else if (e.key === 'Escape') finish(false); });
  inp.addEventListener('blur', () => finish(true));
  inp.addEventListener('click', (e) => e.stopPropagation());
  titleEl.replaceWith(inp);
  inp.focus(); inp.select();
}
function addSection() {
  const name = h('input', { class: 'inp', maxlength: 40, placeholder: 'e.g. Client sites' });
  modal({ title: 'Add section', sub: 'Sections group the Projects page. Drag cards into it, or use Move to section in a card\'s menu.',
    body: h('label', { class: 'f' }, h('span', {}, 'Name'), name),
    actions: [{ label: 'Cancel', run: () => true }, { label: 'Add section', kind: 'primary', icon: 'plus', run: async () => {
      await api('POST', '/api/sections', { name: name.value }); await secReload(); return true;
    } }] });
}
function deleteSection(sc, secs, count) {
  const others = secs.filter((x) => x.id !== sc.id);
  const to = h('select', { class: 'inp' }, others.map((x) => h('option', { value: x.id }, x.name)));
  modal({ title: 'Delete ' + sc.name + '?', sub: 'Projects are never deleted. ' + (count ? 'Its ' + count + ' project' + (count > 1 ? 's move' : ' moves') + ' to the section you pick.' : 'It holds no projects right now.'),
    body: h('label', { class: 'f' }, h('span', {}, 'Move its projects to'), to,
      sc.auto ? h('span', { class: 'hint' }, 'That section also takes over “' + autoLabel(sc.auto).toLowerCase() + '” unless it already places projects by another rule.') : null),
    actions: [{ label: 'Cancel', run: () => true }, { label: 'Delete section', kind: 'danger solid', icon: 'trash', run: async () => {
      await api('DELETE', '/api/sections/' + sc.id + '?to=' + encodeURIComponent(to.value)); await secReload(); return true;
    } }] });
}
function sectionMenu(anchor, sc, i, secs, count, titleEl) {
  const items = [{ header: sc.name }, { label: 'Rename', icon: 'edit', run: () => renameSection(titleEl, sc) }];
  const order = (j) => { const ids = secs.map((x) => x.id); [ids[i], ids[j]] = [ids[j], ids[i]];
    api('PUT', '/api/sections/order', { ids }).catch(fail).then(secReload); };
  if (i > 0) items.push({ label: 'Move up', icon: 'arrowup', run: () => order(i - 1) });
  if (i < secs.length - 1) items.push({ label: 'Move down', icon: 'arrowdown', run: () => order(i + 1) });
  items.push('-', { header: 'Collect unmoved projects' });
  // an empty icon keeps the unticked rules lined up with the ticked one
  for (const [r, label] of AUTO_RULES) items.push({ label, icon: sc.auto === r ? 'check' : 'blank', run: () => saveSection(sc.id, { auto: sc.auto === r ? '' : r }) });
  if (secs.length > 1) items.push('-', { label: 'Delete section…', icon: 'trash', danger: true, run: () => deleteSection(sc, secs, count) });
  menu(anchor, items);
}

// How the Projects page is laid out, kept per user in this browser: rows
// (sections stacked, cards in a grid) or a board (one column per section),
// card width, card size, and whether empty sections show.
const VIEW_DEF = { layout: 'rows', width: 'm', density: 'comfy', empty: 'show' };
const CARD_W = { s: 260, m: 300, l: 360 };
const viewKey = () => 'dockup-proj-view:' + (boot.user ? boot.user.id : '');
function projView() {
  let v = {};
  try { v = JSON.parse(localStorage.getItem(viewKey()) || '{}') || {}; } catch (e) { /* storage blocked */ }
  const out = Object.assign({}, VIEW_DEF);
  for (const k in VIEW_DEF) if (typeof v[k] === 'string') out[k] = v[k];
  return out;
}
function setProjView(patch) {
  const v = Object.assign(projView(), patch);
  try { localStorage.setItem(viewKey(), JSON.stringify(v)); } catch (e) { /* storage blocked */ }
  if (secRedraw) secRedraw();
  return v;
}
// seg draws a small segmented choice that saves to the layout at once
function viewSeg(key, choices, onChange) {
  const cur = projView()[key];
  const el = h('div', { class: 'seg', role: 'group' });
  for (const [v, label, ic] of choices) {
    el.append(h('button', { type: 'button', class: cur === v ? 'on' : '', 'aria-pressed': String(cur === v),
      onclick: () => { setProjView({ [key]: v }); el.querySelectorAll('button').forEach((b, i) => { const on = choices[i][0] === v; b.classList.toggle('on', on); b.setAttribute('aria-pressed', String(on)); }); if (onChange) onChange(v); } },
    ic ? icon(ic) : null, label));
  }
  return el;
}
const LAYOUTS = [['rows', 'Rows', 'list'], ['board', 'Board', 'columns']];
function customizeView(onChange) {
  const row = (label, hint, seg) => h('div', { class: 'vw-row' }, h('div', {}, h('b', {}, label), h('span', {}, hint)), seg);
  modal({ title: 'Customize Projects & Sync', sub: 'Saved for you in this browser and used on both tabs. Changes show behind this window as you pick.',
    body: h('div', { class: 'vw-list' },
      row('Layout', 'Rows stack the sections; Board puts each section in its own column.', viewSeg('layout', LAYOUTS, onChange)),
      row('Card width', 'Column width on the board, smallest card width in rows.', viewSeg('width', [['s', 'Narrow'], ['m', 'Medium'], ['l', 'Wide']])),
      row('Card size', 'Compact hides the source path and build history bars.', viewSeg('density', [['comfy', 'Comfortable'], ['compact', 'Compact']])),
      row('Empty sections', 'Hidden sections cannot take dropped cards until you show them.', viewSeg('empty', [['show', 'Show'], ['hide', 'Hide']]))),
    actions: [{ label: 'Reset', run: () => { setProjView(Object.assign({}, VIEW_DEF)); if (onChange) onChange(); return true; } },
      { label: 'Done', kind: 'primary', run: () => true }] });
}

function projectSections(projects, sections, opts) {
  opts = opts || {};
  const view = opts.view || VIEW_DEF;
  const board = view.layout === 'board';
  if (!sections || !sections.length || !projects.length) return projectCards(projects, opts);
  const filter = (opts.filter || '').toLowerCase();
  const folders = [...new Set(projects.map((p) => p.folder || ''))].sort((a, b) => (a === '') - (b === '') || a.localeCompare(b));
  const folder = opts.folder && folders.includes(opts.folder.v) ? opts.folder.v : null;
  const narrowed = folder !== null || !!filter;
  const by = {};
  sections.forEach((sc) => { by[sc.id] = []; });
  const shown = projects.filter((p) => (folder === null || (p.folder || '') === folder) &&
    (!filter || (p.name + ' ' + (p.folder || '') + ' ' + (p.server || '') + ' ' + (p.source || '')).toLowerCase().includes(filter)));
  shown.forEach((p) => (by[p.section] || by[sections[0].id]).push(p));
  const edit = can('operator');
  const closed = secCollapsed();
  const out = h('div', { class: 'pc-wrap sec-wrap' + (board ? ' board' : '') + (view.density === 'compact' ? ' dense' : ''),
    style: { '--card-w': (CARD_W[view.width] || CARD_W.m) + 'px' } }, folderChips(projects, folders, folder, opts));
  const holder = board ? h('div', { class: 'sec-board' }) : out;
  if (narrowed && !shown.length) out.append(h('div', { class: 'card' }, h('div', { class: 'empty' }, opts.filter ? 'No projects match “' + opts.filter + '”' : 'No projects in this folder')));
  let dragId = null;
  sections.forEach((sc, i) => {
    const list = sortProjects(by[sc.id], projSort());
    if ((narrowed || view.empty === 'hide') && !list.length) return;
    const isClosed = !narrowed && !!closed[sc.id];
    const count = projects.filter((p) => p.section === sc.id).length;
    const title = h('h2', { class: 'sec-name', dataset: { sec: sc.id }, title: edit ? 'Double-click to rename' : null,
      ondblclick: edit ? (e) => { e.stopPropagation(); renameSection(e.currentTarget, sc); } : null }, sc.name);
    const toggle = () => { setSecCollapsed(sc.id, !isClosed); if (secRedraw) secRedraw(); };
    const head = h('div', { class: 'sec-h' },
      h('button', { type: 'button', class: 'sec-tog', 'aria-expanded': String(!isClosed), 'aria-label': (isClosed ? 'Expand ' : 'Collapse ') + sc.name, onclick: toggle }, icon(isClosed ? 'right' : 'down')),
      title, h('span', { class: 'sec-n' }, narrowed ? list.length + ' of ' + count : count),
      sc.auto ? h('span', { class: 'sec-auto', title: 'Projects never moved by hand land here when their last deploy fits' }, icon('clock'), autoLabel(sc.auto)) : null,
      h('span', { class: 'grow' }),
      edit ? h('button', { type: 'button', class: 'icon-btn sec-more', 'aria-label': 'Section options', title: 'Section options',
        onclick: (e) => { e.stopPropagation(); sectionMenu(e.currentTarget, sc, i, sections, count, title); } }, icon('more')) : null);
    const body = isClosed ? null : list.length ? h('div', { class: board ? 'sec-cards' : 'pc-grid' }, list.map((p) => {
      const card = projectCard(p);
      if (edit) {
        card.draggable = true;
        card.addEventListener('dragstart', (e) => { dragId = p.id; secBusy = true; card.classList.add('dragging');
          e.dataTransfer.effectAllowed = 'move'; e.dataTransfer.setData('text/plain', p.name); });
        card.addEventListener('dragend', () => { dragId = null; secBusy = false; card.classList.remove('dragging');
          out.querySelectorAll('.sec.drop').forEach((x) => x.classList.remove('drop')); });
      }
      return card;
    })) : h('div', { class: 'sec-empty' }, edit ? 'No projects here yet. Drag a card here, or use Move to section in a card\'s menu.' : 'No projects here yet.');
    const el = h('section', { class: 'sec' + (isClosed ? ' closed' : '') }, head, body);
    if (edit) {
      el.addEventListener('dragover', (e) => { if (!dragId) return; e.preventDefault(); e.dataTransfer.dropEffect = 'move'; el.classList.add('drop'); });
      el.addEventListener('dragleave', (e) => { if (!el.contains(e.relatedTarget)) el.classList.remove('drop'); });
      el.addEventListener('drop', (e) => {
        if (!dragId) return;
        e.preventDefault(); el.classList.remove('drop');
        const p = projects.find((x) => x.id === dragId);
        dragId = null; secBusy = false;
        if (p && (p.section !== sc.id || !p.pinned)) moveProject(p, sc.id);
      });
    }
    holder.append(el);
  });
  if (edit && !narrowed && sections.length < 20) holder.append(h('button', { type: 'button', class: 'sec-add', onclick: addSection }, icon('plus'), 'Add section'));
  if (board) out.append(holder);
  return out;
}

// srcShort trims a source for the card: owner/repo for GitHub, host/path
// for other git hosts, the plain path for a folder; the full text is the tooltip
function srcShort(p) {
  let t = String(p.source || '').trim();
  if (p.kind !== 'git') return t;
  t = t.replace(/^[a-z+]+:\/\//i, '').replace(/^[^@/]+@/, '').replace(/^([^/:]+):(?!\d+\/)/, '$1/').replace(/\.git$/i, '').replace(/\/+$/, '');
  return t.replace(/^(www\.)?github\.com\//i, '');
}

function projectCard(p) {
  const run = p.running, last = p.last;
  const state = p.disabled ? 'off' : run ? 'run' : !last ? 'none' : last.status === 'success' ? 'ok' : last.status === 'failed' ? 'bad' : 'none';
  const d = run ? buildDur(run) : last ? buildDur(last) : null;
  const wait = run && run.status === 'awaiting';
  const status = run ? h('a', { class: 'runc', href: '#/builds/' + run.id }, wait ? icon('clock') : icon('loader', 'spin'), ' #' + run.number + ' ' + (wait ? 'awaiting approval' : run.status) + (d !== null && run.status === 'running' ? ' · ' + dur(d) : ''))
    : last ? h('a', { class: stc(last.status), href: '#/builds/' + last.id }, '#' + last.number + ' ' + (last.status === 'success' ? 'passed' : last.status) + (last.action && last.action !== 'deploy' ? ' · ' + last.action : ''))
      : h('span', { class: 'faint' }, 'Never deployed');
  let act;
  if (run) act = h('a', { class: 'btn sm primary', href: '#/builds/' + run.id }, icon(wait ? 'shield' : 'terminal'), wait ? 'Review' : 'Live log');
  else if (canP(p.id, 'operator') && !p.disabled) {
    act = h('div', { class: 'split' }, h('button', { class: 'btn sm' + (state === 'bad' ? '' : ''), type: 'button', onclick: () => deployFlow(p) }, icon(last && last.status === 'failed' ? 'refresh' : 'rocket'), last && last.status === 'failed' ? 'Re-run' : 'Deploy'),
      h('button', { class: 'btn sm', type: 'button', 'aria-label': 'More actions', onclick: (e) => { e.stopPropagation(); actionMenu(e.currentTarget, p); } }, icon('down')));
  } else act = h('button', { class: 'btn sm ghost', type: 'button', 'aria-label': 'More actions', onclick: (e) => { e.stopPropagation(); actionMenu(e.currentTarget, p); } }, icon('more'));
  const mood = { run: 'busy', ok: 'happy', bad: 'worried', off: 'sleepy' }[state] || 'calm';
  const dotc = { ok: 'ok', bad: 'bad' }[state] || '';
  return h('div', { class: 'pc pc-' + state },
    h('div', { class: 'pc-top' }, projIcon(p, 'pc-logo', () => mascot(mood, null, 'pc-dh')),
      h('div', { class: 'pc-id' },
        h('a', { class: 'pc-name', href: '#/projects/' + p.id, title: p.name }, p.name),
        h('div', { class: 'pc-src', title: p.source + (p.liveBranch ? '. Running a one-off deploy of branch ' + p.liveBranch : '') }, icon(p.kind === 'git' ? 'git' : 'folder'), h('span', {}, srcShort(p)),
          p.liveBranch ? h('span', { class: 'badge warn br-tag' }, icon('branch'), p.liveBranch) : null)),
      p.disabled ? h('span', { class: 'badge mute' }, 'disabled') : healthPill(p.history),
      stChip(state, p.disabled ? 'Disabled' : run ? (wait ? 'Waiting for approval' : 'Deploying now') : last ? 'Last build ' + (last.status === 'success' ? 'passed' : last.status) : 'Never deployed')),
    h('div', { class: 'pc-meta' },
      h('span', { class: 'pc-srv', title: 'Server: ' + (p.server || '?') }, icon('server'), h('span', {}, p.server || '?')),
      p.down && p.down.length ? h('a', { class: 'badge bad', href: '#/projects/' + p.id, title: 'Down: ' + p.down.join(', ') }, h('span', { class: 'dot sm bad' }), p.down.length === 1 ? p.down[0] + ' down' : p.down.length + ' services down') : null),
    p.folder ? h('span', { class: 'pc-fold' }, p.folder) : null,
    h('div', { class: 'pc-hist', title: 'Last 12 builds, oldest first' }, histBars(p.history, !!run)),
    h('div', { class: 'pc-foot' },
      h('div', { class: 'pc-status' }, h('div', { class: 'pc-st' }, dotc ? h('span', { class: 'dot ' + dotc }) : null, status),
        h('span', { class: 'faint' }, run ? (TRIGGER[run.trigger] || run.trigger) : last ? ago(last.finished) + (d !== null ? ' · ' + dur(d) : '') : (p.trigger || ''))),
      act),
    run && run.status === 'running' ? h('div', { class: 'progress pc-prog' }, h('i')) : null);
}

function recentRow(b) {
  const d = buildDur(b);
  const sub = b.status === 'failed' && b.reason ? b.reason : (b.commit ? short(b.commit) + ' · ' : '') + (TRIGGER[b.trigger] || b.trigger) + (b.by ? ' by ' + b.by : '') + ' · ' + b.server;
  return h('a', { class: 'row-item', href: '#/builds/' + b.id, title: sub },
    h('span', { class: 'dot ' + ({ success: 'ok', failed: 'bad', running: 'run pulse', queued: 'warn', awaiting: 'warn' }[b.status] || '') }),
    h('div', { class: 'ri-main' }, h('div', { class: 'ri-t' }, h('b', {}, (b.project || '?')), h('span', { class: 'm faint' }, '#' + b.number),
      b.action !== 'deploy' ? h('span', { class: 'badge mute' }, b.action) : null, prTag(b)),
      h('div', { class: 'ri-s' + (b.status === 'failed' ? ' badc' : '') }, sub)),
    h('div', { class: 'ri-r' }, h('b', { class: stc(b.status) }, b.status === 'success' ? 'passed' : b.status), h('span', {}, (d !== null ? dur(d) + ' · ' : '') + ago(b.queued))));
}
// =====================================================================
//  pages: dashboard & projects
// =====================================================================
// =====================================================================
//  dashboard: infographics only
// =====================================================================
// Charts are plain boxes drawn with CSS. Every mark carries data-tip (lines
// split by \n, the first is the heading); one floating tip follows the
// pointer over any of them. Colors are status colors with their labels in
// a legend, so no reading depends on color alone.
function chartTips(root) {
  const tip = h('div', { class: 'cv-tip', role: 'tooltip' });
  document.body.append(tip);
  onCleanup(() => tip.remove());
  let cur = null, curTip = '';
  const show = (el, x, y) => {
    if (el !== cur || el.dataset.tip !== curTip) {
      cur = el; curTip = el.dataset.tip;
      const [head, ...rest] = el.dataset.tip.split('\n');
      clear(tip).append(h('b', {}, head), rest.map((l) => h('span', {}, l)));
    }
    tip.classList.add('on');
    const r = tip.getBoundingClientRect();
    let left = x + 14, top = y + 14;
    if (left + r.width > innerWidth - 8) left = x - r.width - 14;
    if (top + r.height > innerHeight - 8) top = y - r.height - 14;
    tip.style.left = Math.max(8, left) + 'px'; tip.style.top = Math.max(8, top) + 'px';
  };
  const hide = () => { cur = null; tip.classList.remove('on'); };
  root.addEventListener('pointermove', (e) => {
    const el = e.target.closest && e.target.closest('[data-tip]');
    if (el && root.contains(el)) show(el, e.clientX, e.clientY); else hide();
  });
  root.addEventListener('pointerleave', hide);
  root.addEventListener('focusin', (e) => { const el = e.target.closest('[data-tip]'); if (el) { const r = el.getBoundingClientRect(); show(el, r.left + r.width / 2, r.bottom); } });
  root.addEventListener('focusout', hide);
}
const cvLegend = (items) => h('div', { class: 'cv-legend' }, items.map(([cls, label, n]) =>
  h('span', { class: 'cv-key' }, h('i', { class: 'cv-sw ' + cls }), label, n !== undefined ? h('b', {}, n) : null)));
function chartCard(o) {
  return h('div', { class: 'card cv-card' + (o.cls ? ' ' + o.cls : '') },
    h('div', { class: 'cv-h' }, h('div', {}, h('h2', {}, icon(o.ic), o.title), o.sub ? h('div', { class: 'cv-sub' }, o.sub) : null)),
    o.head ? h('div', { class: 'cv-hero' }, o.head) : null,
    h('div', { class: 'cv-b' }, o.body),
    o.foot ? h('div', { class: 'cv-f' }, o.foot) : null);
}
const cvEmpty = (ic, title, text) => h('div', { class: 'cv-empty' }, mascot(DH_MOOD[ic] || 'sleepy', ic, 'sm'), h('b', {}, title), h('span', {}, text));
// a round number just above n for the top of an axis
const niceMax = (n) => { if (n <= 4) return Math.max(1, n); const p = Math.pow(10, Math.floor(Math.log10(n))); const m = n / p; return (m <= 2 ? 2 : m <= 5 ? 5 : 10) * p; };
// colChart: one column per day, stacked by series, with a light axis
function colChart(cols, series, fmt) {
  fmt = fmt || ((v) => v);
  const tot = (c) => series.reduce((a, [k]) => a + (c.v[k] || 0), 0);
  const top = niceMax(Math.max(0, ...cols.map(tot)));
  const every2 = cols.length > 10;
  return h('div', { class: 'cv-cols' },
    h('div', { class: 'cv-axis' }, [top, top / 2, 0].map((v) => h('span', {}, fmt(v)))),
    h('div', { class: 'cv-plot' },
      h('div', { class: 'cv-grid' }, h('i'), h('i'), h('i')),
      h('div', { class: 'cv-bars' }, cols.map((c, i) => {
        const t = tot(c);
        return h('div', { class: 'cv-col', tabindex: '0', 'aria-label': c.full + ': ' + (c.tip || []).join(', '),
          dataset: { tip: [c.full].concat(c.tip || series.map(([k, l]) => l + ': ' + fmt(c.v[k] || 0))).join('\n') } },
          h('div', { class: 'cv-stack', style: { height: (t ? Math.max(3, t / top * 100) : 0) + '%' } },
            series.map(([k, , cls]) => c.v[k] ? h('i', { class: cls, style: { flexGrow: c.v[k] } }) : null)),
          h('span', { class: 'cv-x' + (every2 && (cols.length - 1 - i) % 2 ? ' sr' : '') }, c.label));
      }))));
}
// donut: share of a whole, with the total in the middle; the legend beside
// it carries every count so the ring is never the only way to read it
function donut(parts, total, label) {
  const sum = parts.reduce((a, p) => a + p[2], 0);
  let at = 0;
  const stops = [], spans = [];
  const gap = parts.filter((p) => p[2]).length > 1 ? 0.6 : 0; // degrees of surface between slices
  for (const [cls, name, n] of parts) {
    if (!n) continue;
    const a = n / sum * 360;
    stops.push('var(--panel) ' + at + 'deg ' + (at + gap) + 'deg', 'var(--cv-' + cls + ') ' + (at + gap) + 'deg ' + (at + a) + 'deg');
    spans.push([at, at + a, name, n]);
    at += a;
  }
  const ring = h('div', { class: 'cv-donut', role: 'img', 'aria-label': parts.map((p) => p[1] + ' ' + p[2]).join(', '),
    style: { background: sum ? 'conic-gradient(' + stops.join(', ') + ')' : 'var(--line-soft)' } },
    h('div', { class: 'cv-hole' }, h('b', {}, total), h('span', {}, label)));
  // the slice under the pointer becomes the tip
  ring.addEventListener('pointermove', (e) => {
    const r = ring.getBoundingClientRect(), x = e.clientX - r.left - r.width / 2, y = e.clientY - r.top - r.height / 2;
    const d = Math.hypot(x, y);
    const deg = (Math.atan2(x, -y) * 180 / Math.PI + 360) % 360;
    const s = d > r.width * 0.32 && d < r.width / 2 ? spans.find(([a, b]) => deg >= a && deg < b) : null;
    if (s) ring.dataset.tip = s[2] + '\n' + s[3] + ' of ' + sum + ' (' + Math.round(s[3] / sum * 100) + '%)'; else delete ring.dataset.tip;
  });
  const shown = parts.filter((p) => p[2]), zero = parts.filter((p) => !p[2]);
  return h('div', { class: 'cv-pie' }, ring,
    h('div', { class: 'cv-plist' }, (shown.length ? shown : parts.slice(0, 1)).map(([cls, name, n, href]) => h(href ? 'a' : 'div', { class: 'cv-prow', href: href || null },
      h('i', { class: 'cv-sw ' + cls }), h('span', { class: 'ellip' }, name), h('b', {}, n),
      h('span', { class: 'cv-pct' }, sum ? Math.round(n / sum * 100) + '%' : ''))),
      shown.length && zero.length ? h('div', { class: 'cv-pzero', title: zero.map((p) => p[1]).join(', ') + ': 0' }, 'None ' + zero.map((p) => p[1].toLowerCase()).join(', ')) : null));
}
// hbars: one row per item, stacked by series, scaled to the largest row
function hbars(rows, series, opts) {
  opts = opts || {};
  const tot = (r) => series.reduce((a, [k]) => a + (r.v[k] || 0), 0);
  const top = Math.max(1, ...rows.map(tot));
  return h('div', { class: 'cv-hbars' }, rows.map((r) => {
    const t = tot(r);
    return h('div', { class: 'cv-hrow', tabindex: '0', dataset: { tip: [r.label].concat(r.tip || series.map(([k, l]) => l + ': ' + (r.v[k] || 0))).join('\n') } },
      h(r.href ? 'a' : 'span', { class: 'cv-hl', href: r.href || null }, r.lead || null, h('span', { class: 'ellip' }, r.label), r.note ? h('span', { class: 'cv-hnote' + (r.noteCls ? ' ' + r.noteCls : '') }, r.note) : null),
      h('span', { class: 'cv-track' }, h('span', { class: 'cv-fill', style: { width: (t / top * 100) + '%' } },
        series.map(([k, , cls]) => r.v[k] ? h('i', { class: cls, style: { flexGrow: r.v[k] } }) : null))),
      h('span', { class: 'cv-hv' }, opts.fmt ? opts.fmt(t, r) : t));
  }));
}
// meter: one thin bar split by parts, for a small headline card
function meter(parts) {
  const sum = parts.reduce((a, p) => a + p[2], 0);
  return h('div', { class: 'cv-meter' }, sum ? parts.map(([cls, name, n]) => n ? h('i', { class: cls, style: { flexGrow: n }, dataset: { tip: name + '\n' + n + ' of ' + sum } }) : null) : h('i', { class: 'none', style: { flexGrow: 1 } }));
}
const dayKeyOf = (t) => { const d = new Date(t); return d.getFullYear() * 10000 + (d.getMonth() + 1) * 100 + d.getDate(); };
function lastDays(n) {
  const out = [];
  for (let i = n - 1; i >= 0; i--) {
    const d = new Date(); d.setHours(12, 0, 0, 0); d.setDate(d.getDate() - i);
    out.push({ key: dayKeyOf(d), label: i === 0 ? 'Today' : d.toLocaleDateString(undefined, { day: 'numeric', month: 'short' }).replace(/\s+/, ' '),
      full: d.toLocaleDateString(undefined, { weekday: 'long', day: 'numeric', month: 'long' }), v: {} });
  }
  return out;
}
const median = (a) => { if (!a.length) return null; const s = a.slice().sort((x, y) => x - y), m = s.length >> 1; return s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2; };
const pctile = (a, p) => { if (!a.length) return null; const s = a.slice().sort((x, y) => x - y); return s[Math.min(s.length - 1, Math.floor(p * s.length))]; };
// project state, one word each, in the order the health chart lists them
function projState(p) {
  if (p.disabled) return 'off';
  if (p.running) return 'run';
  if (p.down && p.down.length) return 'down';
  if (!p.last) return 'never';
  return p.last.status === 'failed' ? 'bad' : p.last.status === 'success' ? 'ok' : 'never';
}
function syncStateOf(x) {
  if (x.disabled) return 'off';
  if (x.running) return 'run';
  if (!x.last) return 'never';
  if (x.srcLast && Object.values(x.srcLast).some((r) => r && r.status === 'failed')) return 'bad';
  return x.last.status === 'success' ? 'ok' : x.last.status === 'failed' ? 'bad' : 'never';
}

// lineChart: one line over days on a single axis, the area under it tinted
// with the same colour; points carry the tip. Days with no value leave a gap.
function lineChart(cols, tone, fmt, top) {
  fmt = fmt || ((v) => v);
  const vals = cols.map((c) => c.v);
  top = top || niceMax(Math.max(0, ...vals.filter((v) => v !== null)));
  const n = cols.length, X = (i) => n > 1 ? i / (n - 1) * 100 : 50, Y = (v) => 100 - (v / top) * 100;
  // split into runs of days that have a value
  const runs = []; let cur = [];
  cols.forEach((c, i) => { if (c.v === null) { if (cur.length) runs.push(cur); cur = []; } else cur.push([X(i), Y(c.v)]); });
  if (cur.length) runs.push(cur);
  const line = runs.map((r) => 'M' + r.map((p) => p[0].toFixed(2) + ' ' + p[1].toFixed(2)).join(' L')).join(' ');
  const area = runs.filter((r) => r.length > 1).map((r) => 'M' + r[0][0].toFixed(2) + ' 100 L' + r.map((p) => p[0].toFixed(2) + ' ' + p[1].toFixed(2)).join(' L') + ' L' + r[r.length - 1][0].toFixed(2) + ' 100 Z').join(' ');
  const svg = h('span', { class: 'cv-svg' });
  svg.innerHTML = '<svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><path class="cv-area" d="' + area + '"/><path class="cv-ln" d="' + line + '" vector-effect="non-scaling-stroke"/></svg>';
  const every2 = n > 10;
  return h('div', { class: 'cv-cols cv-linechart tone-' + tone },
    h('div', { class: 'cv-axis' }, [top, top / 2, 0].map((v) => h('span', {}, fmt(v)))),
    h('div', { class: 'cv-plot' },
      h('div', { class: 'cv-grid' }, h('i'), h('i'), h('i')),
      h('div', { class: 'cv-lwrap' }, svg,
        cols.map((c, i) => c.v === null ? null : h('i', { class: 'cv-pt', tabindex: '0', style: { left: X(i) + '%', top: Y(c.v) + '%' },
          dataset: { tip: [c.full].concat(c.tip || [fmt(c.v)]).join('\n') } }))),
      h('div', { class: 'cv-xs' }, cols.map((c, i) => h('span', { class: every2 && (n - 1 - i) % 2 ? 'sr' : '', style: { left: X(i) + '%' } }, c.label)))));
}

// ---------- more chart types: area, waffle, gauge, run strip, heatmap, spark ----------
let cvSeq = 0;
const cvF = (p) => p[0].toFixed(2) + ' ' + p[1].toFixed(2);
// smooth curve through points; control points are kept between their two
// neighbours in height so a curve never dips past its data
function cvSmooth(pts) {
  let d = '';
  for (let i = 0; i < pts.length - 1; i++) {
    const p0 = pts[i - 1] || pts[i], p1 = pts[i], p2 = pts[i + 1], p3 = pts[i + 2] || p2;
    const lo = Math.min(p1[1], p2[1]), hi = Math.max(p1[1], p2[1]);
    const c1 = [p1[0] + (p2[0] - p0[0]) / 6, Math.min(hi, Math.max(lo, p1[1] + (p2[1] - p0[1]) / 6))];
    const c2 = [p2[0] - (p3[0] - p1[0]) / 6, Math.min(hi, Math.max(lo, p2[1] - (p3[1] - p1[1]) / 6))];
    d += ' C' + cvF(c1) + ' ' + cvF(c2) + ' ' + cvF(p2);
  }
  return d;
}
const cvGrad = (id, cls, a, b) => '<linearGradient id="' + id + '" x1="0" y1="0" x2="0" y2="1"><stop offset="0" style="stop-color:var(--cv-' + cls + ');stop-opacity:' + a + '"/><stop offset="1" style="stop-color:var(--cv-' + cls + ');stop-opacity:' + b + '"/></linearGradient>';
// areaChart: stacked smooth areas with a gradient fill, one column of
// hover per day with a guide line and the day's numbers
function areaChart(cols, series, fmt) {
  fmt = fmt || ((v) => v);
  const n = cols.length, X = (i) => n > 1 ? i / (n - 1) * 100 : 50;
  const tot = (c) => series.reduce((a, [k]) => a + (c.v[k] || 0), 0);
  const top = niceMax(Math.max(0, ...cols.map(tot)));
  const Y = (v) => 100 - v / top * 100;
  const used = series.filter(([k]) => cols.some((c) => c.v[k]));
  let below = cols.map(() => 0), defs = '', paths = '';
  for (const [k, , cls] of used) {
    const id = 'cvg' + (++cvSeq);
    defs += cvGrad(id, cls, 0.55, 0.06);
    const upper = cols.map((c, i) => below[i] + (c.v[k] || 0));
    const topPts = upper.map((v, i) => [X(i), Y(v)]);
    const botPts = below.map((v, i) => [X(i), Y(v)]).reverse();
    paths += '<path fill="url(#' + id + ')" d="M' + cvF(topPts[0]) + cvSmooth(topPts) + ' L' + cvF(botPts[0]) + cvSmooth(botPts) + ' Z"/>' +
      '<path class="cv-aln" style="stroke:var(--cv-' + cls + ')" vector-effect="non-scaling-stroke" d="M' + cvF(topPts[0]) + cvSmooth(topPts) + '"/>';
    below = upper;
  }
  const svg = h('span', { class: 'cv-svg' });
  svg.innerHTML = '<svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><defs>' + defs + '</defs>' + paths + '</svg>';
  const every2 = n > 10, w = 100 / Math.max(1, n - 1);
  return h('div', { class: 'cv-cols cv-area-chart' },
    h('div', { class: 'cv-axis' }, [top, top / 2, 0].map((v) => h('span', {}, fmt(v)))),
    h('div', { class: 'cv-plot' },
      h('div', { class: 'cv-grid' }, h('i'), h('i'), h('i')),
      h('div', { class: 'cv-lwrap' }, svg,
        cols.map((c, i) => h('i', { class: 'cv-hit', tabindex: '0', style: { left: Math.max(0, X(i) - w / 2) + '%', width: (i === 0 || i === n - 1 ? w / 2 : w) + '%' },
          dataset: { tip: [c.full].concat(c.tip || series.map(([k, l]) => l + ': ' + fmt(c.v[k] || 0))).join('\n') } },
          h('b', { style: { left: (i === 0 ? 0 : i === n - 1 ? 100 : 50) + '%' } })))),
      h('div', { class: 'cv-xs' }, cols.map((c, i) => h('span', { class: every2 && (n - 1 - i) % 2 ? 'sr' : '', style: { left: X(i) + '%' } }, c.label)))));
}
// waffle: one square per item, coloured by its state, fitted to the panel
function waffle(items) {
  const n = Math.max(1, items.length);
  const c = Math.max(3, Math.ceil(Math.sqrt(n * 1.8))), r = Math.ceil(n / c);
  return h('div', { class: 'cv-wafwrap' },
    h('div', { class: 'cv-waffle', style: { '--c': c, '--r': r } }, items.map((it) =>
      h(it.href ? 'a' : 'span', { class: 'cv-waf ' + it.cls, href: it.href || null, tabindex: it.href ? null : '0', 'aria-label': it.name + ': ' + it.state,
        dataset: { tip: it.name + '\n' + it.state + (it.note ? '\n' + it.note : '') } }, it.logo || null))));
}
// gauge: a half ring filled to a share, the share in the middle
function gauge(pct, tone, label) {
  const p = pct === null ? 0 : Math.max(0, Math.min(100, pct));
  const svg = h('span', { class: 'cv-gsvg' });
  svg.innerHTML = '<svg viewBox="0 0 120 66" aria-hidden="true"><path class="cv-gbg" d="M10 60 A50 50 0 0 1 110 60" pathLength="100"/>' +
    (p ? '<path class="cv-gval" style="stroke:var(--cv-' + (tone || 'info') + ')" d="M10 60 A50 50 0 0 1 110 60" pathLength="100" stroke-dasharray="' + p + ' 100"/>' : '') + '</svg>';
  return h('div', { class: 'cv-gauge', role: 'img', 'aria-label': (pct === null ? 'No data' : Math.round(p) + '%') + ' ' + label, dataset: { tip: label + '\n' + (pct === null ? 'No data yet' : Math.round(p) + '%') } },
    svg, h('div', { class: 'cv-gtxt' }, h('b', {}, pct === null ? '–' : Math.round(p) + '%'), h('span', {}, label)));
}
// runStrip: the latest runs, oldest first, one block per run
function runStrip(runs) {
  return h('div', { class: 'cv-strip' }, runs.map((r) => h(r.href ? 'a' : 'i', { class: r.cls, href: r.href || null, tabindex: r.href ? null : '0', dataset: { tip: r.tip.join('\n') } })));
}
// heat: a calendar of weeks (columns) by weekday (rows), one blue step per
// amount, so busy days stand out
function heat(days, max, tipOf) {
  const lvl = (v) => !v ? 0 : v >= max * 0.75 ? 4 : v >= max * 0.5 ? 3 : v >= max * 0.25 ? 2 : 1;
  const weeks = Math.ceil(days.length / 7);
  return h('div', { class: 'cv-heatwrap' },
    h('div', { class: 'cv-heat', style: { '--c': weeks, '--r': 7 } }, days.map((d) => d === null ? h('i', { class: 'h-x' }) :
      h('i', { class: 'h-' + lvl(d.n), tabindex: '0', dataset: { tip: tipOf(d) } }))),
    h('div', { class: 'cv-heatkey' }, h('span', {}, 'Less'), [0, 1, 2, 3, 4].map((l) => h('i', { class: 'h-' + l })), h('span', {}, 'More')));
}
// spark: a small line with a soft area under it, for a tile
function spark(vals) {
  const pts = vals.map((v, i) => [v === null ? null : v, i]).filter((p) => p[0] !== null);
  if (pts.length < 2) return null;
  const top = Math.max(1, ...pts.map((p) => p[0])), n = vals.length;
  const P = pts.map(([v, i]) => [n > 1 ? i / (n - 1) * 100 : 50, 92 - v / top * 84]);
  const s = h('span', { class: 'dt-spk' });
  s.innerHTML = '<svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><path class="a" d="M' + cvF([P[0][0], 100]) + ' L' + cvF(P[0]) + cvSmooth(P) + ' L' + cvF([P[P.length - 1][0], 100]) + ' Z"/>' +
    '<path class="l" vector-effect="non-scaling-stroke" d="M' + cvF(P[0]) + cvSmooth(P) + '"/></svg>';
  return s;
}

// ---------------------------------------------------------------------
// The Dashboard is a grid of widgets each person arranges for themselves:
// up to four chart panels and any number of KPI tiles, dragged into order,
// resized by the corner, added from a library and removed, kept in this
// browser per account. A fresh dashboard shows the four panels most people
// need and four headline tiles.
// ---------------------------------------------------------------------
const DASH_COLS = 12, DASH_MAX_PANELS = 4;
const dashKey = () => 'dockup-dash:' + (boot.user ? boot.user.id : '');
const dashSyncsOn = () => !(boot.user && boot.user.limited);
function dashDefault() {
  const s = dashSyncsOn();
  return { v: 1, items: [
    { id: 'k-rate', w: 3, h: 1 }, { id: 'k-today', w: 3, h: 1 }, { id: 'k-servers', w: 3, h: 1 }, { id: s ? 'k-syncs' : 'k-down', w: 3, h: 1 },
    { id: 'p-builds', w: 8, h: 3 }, { id: 'p-health', w: 4, h: 3 },
    { id: s ? 'p-sync' : 'p-time', w: 6, h: 3 }, { id: 'p-servers', w: 6, h: 3 }] };
}
function dashLayout() {
  let v = null;
  try { v = JSON.parse(localStorage.getItem(dashKey()) || 'null'); } catch (e) { /* storage blocked */ }
  if (!v || !Array.isArray(v.items)) return dashDefault();
  const seen = new Set();
  const items = v.items.filter((it) => DASH_W[it.id] && DASH_W[it.id].on() && !seen.has(it.id) && seen.add(it.id)).map((it) => {
    const w = DASH_W[it.id];
    return { id: it.id, w: clampSize(it.w, w.ws, w.w), h: clampSize(it.h, w.hs, w.h) };
  });
  return { v: 1, items };
}
const clampSize = (v, list, def) => list.includes(v) ? v : def;
function saveDash(l) { try { localStorage.setItem(dashKey(), JSON.stringify(l)); } catch (e) { /* not kept */ } }

// widget tones drive the card colour: ok green, warn amber, bad red, info blue
const rateOf = (ok, bad) => ok + bad ? ok / (ok + bad) * 100 : null;
const pctTxt = (r) => r === null ? '–' : (r >= 99.95 || r === 0 ? r.toFixed(0) : r.toFixed(1)) + '%';
const deltaTxt = (now, was, lowerBetter) => {
  if (was === null || now === null || !was) return null;
  const d = (now - was) / was * 100;
  if (Math.abs(d) < 1) return { t: 'same as the week before', c: '' };
  const good = lowerBetter ? d < 0 : d > 0;
  return { t: (d > 0 ? '▲ ' : '▼ ') + Math.abs(Math.round(d)) + '% vs the week before', c: good ? 'up' : 'down' };
};

// Each widget: title, kind (kpi or panel), sizes it can take (columns and
// rows), when it is offered, and a draw function that returns the inside
// and its tone from the data of this refresh.
const DASH_W = {
  'k-projects': { kind: 'kpi', title: 'Active projects', about: 'Projects that are turned on, and how many servers they use.', ic: 'folder', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const a = D.d.projects.filter((p) => !p.disabled).length;
      return { tone: 'info', el: dtile({ tone: 'info', ic: 'folder', label: 'Active projects', value: a, sub: a !== D.d.projects.length ? 'of ' + D.d.projects.length : '', dh: a ? 'happy' : 'calm',
        foot: D.d.projects.length ? 'On ' + new Set(D.d.projects.map((p) => p.serverId)).size + ' of ' + countOf(D.st.servers, 'server') : 'No projects yet' }) }; } },
  'k-servers': { kind: 'kpi', title: 'Servers online', about: 'Agents connected to the hub right now.', ic: 'server', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const off = D.offline; const t = !D.st.servers ? null : off.length ? 'bad' : 'ok';
      return { tone: t, el: dtile({ tone: t, ic: 'server', label: 'Servers online', value: D.st.online + ' / ' + D.st.servers, dh: !D.st.servers ? 'calm' : off.length ? 'worried' : 'happy',
        foot: off.length ? off.slice(0, 2).map((x) => x.name).join(', ') + (off.length > 2 ? ' +' + (off.length - 2) : '') + ' offline' : 'All agents connected' }) }; } },
  'k-today': { kind: 'kpi', title: 'Deployments today', about: 'Builds started today, and what is running or queued now.', ic: 'rocket', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const st = D.st; const t = st.running ? 'info' : null;
      return { tone: t, el: dtile({ tone: t, ic: 'rocket', label: 'Deployments today', value: st.today, spark: spark(D.days.map((c) => (c.v.ok || 0) + (c.v.bad || 0) + (c.v.run || 0) + (c.v.other || 0))), dh: st.running ? 'busy' : st.queued ? 'calm' : st.today ? 'happy' : 'sleepy',
        chip: st.running ? st.running + ' running' : st.queued ? st.queued + ' queued' : null, foot: st.running || st.queued ? null : 'Nothing running right now' }) }; } },
  'k-rate': { kind: 'kpi', title: 'Pass rate · 7 days', about: 'Share of finished builds that passed in the last 7 days, one bar per day.', ic: 'activity', w: 3, h: 1, ws: [3, 4, 6], hs: [1], on: () => true,
    draw: (D) => { const w = D.d.week; const r = rateOf(w.reduce((a, x) => a + x.success, 0), w.reduce((a, x) => a + x.failed, 0)); const t = rateTone(r, 90, 70);
      const maxDay = Math.max(1, ...w.map((x) => x.success + x.failed));
      return { tone: t, el: dtile({ tone: t, ic: 'activity', label: 'Pass rate · 7 days', value: pctTxt(r), dh: { ok: 'cheer', warn: 'calm', bad: 'worried' }[t] || 'sleepy',
        body: h('div', { class: 'spark' }, w.map((x, i) => { const n = x.success + x.failed; const dd = new Date(); dd.setDate(dd.getDate() - (6 - i));
          return h('i', { class: n === 0 ? 'none' : x.failed ? 'bad' : '', style: { height: (n ? Math.max(18, n / maxDay * 100) : 8) + '%' },
            dataset: { tip: dd.toLocaleDateString(undefined, { weekday: 'long' }) + '\n' + x.success + ' passed\n' + x.failed + ' failed' } }); })) }) }; } },
  'k-syncs': { kind: 'kpi', title: 'Syncs in step', about: 'Syncs whose last run worked, split by state.', ic: 'refresh', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: dashSyncsOn,
    draw: (D) => { const c = D.syncCount; const n = D.syncs.length; const t = c.bad ? 'bad' : c.run ? 'info' : n ? 'ok' : null;
      return { tone: t, el: dtile({ tone: t, ic: 'refresh', label: 'Syncs in step', value: n ? c.ok + ' / ' + n : '–', dh: c.bad ? 'worried' : c.run ? 'busy' : n ? 'happy' : 'sleepy',
        body: n ? meter([['ok', 'In step', c.ok], ['run', 'Running', c.run], ['bad', 'Last run failed', c.bad], ['idle', 'No result yet', c.never], ['off', 'Turned off', c.off]]) : null,
        foot: n ? (c.bad ? c.bad + ' failed on the last run' : 'Nothing failing') : 'No syncs yet' }) }; } },
  'k-down': { kind: 'kpi', title: 'Down right now', about: 'Servers and services that are offline past their grace period.', ic: 'alerts', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const n = D.downNow; const t = n ? 'bad' : 'ok';
      return { tone: t, el: dtile({ tone: t, ic: 'alerts', label: 'Down right now', value: n, dh: n ? 'worried' : 'happy', foot: n ? 'Servers or services · see Offline & skipped' : 'Everything is up' }) }; } },
  'k-approvals': { kind: 'kpi', title: 'Waiting for approval', about: 'Production deploys that wait for an admin.', ic: 'shield', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const n = (D.d.approvals || []).length; const t = n ? 'warn' : null;
      return { tone: t, el: dtile({ tone: t, ic: 'shield', label: 'Waiting for approval', value: n, dh: n ? 'calm' : 'sleepy', foot: n ? 'Review under Activity & Logs' : 'Nothing waits' }) }; } },
  'k-queue': { kind: 'kpi', title: 'In the queue', about: 'Builds running or waiting for a build slot right now.', ic: 'terminal', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const st = D.st; const n = st.running + st.queued; const t = n ? 'info' : null;
      return { tone: t, el: dtile({ tone: t, ic: 'terminal', label: 'In the queue', value: n, dh: n ? 'busy' : 'sleepy', foot: st.running + ' running · ' + st.queued + ' queued' }) }; } },
  'k-builds14': { kind: 'kpi', title: 'Builds · 14 days', about: 'Builds in the last 14 days, and the last 7 days against the 7 before.', ic: 'history', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const dl = deltaTxt(D.wk.now.n, D.wk.was.n);
      return { tone: 'info', el: dtile({ tone: 'info', ic: 'history', label: 'Builds · 14 days', value: D.recent.length, spark: spark(D.days.map((c) => (c.v.ok || 0) + (c.v.bad || 0) + (c.v.run || 0) + (c.v.other || 0))), dh: D.recent.length ? 'happy' : 'sleepy', foot: dl ? dl.t : 'Deploys, restarts and rollbacks' }) }; } },
  'k-failed14': { kind: 'kpi', title: 'Failed builds · 14 days', about: 'Builds that failed in the last 14 days, and their share.', ic: 'failed', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const bad = D.recent.filter((b) => b.status === 'failed').length; const fin = D.recent.filter((b) => b.status === 'failed' || b.status === 'success').length;
      const t = !fin ? null : bad / fin > 0.2 ? 'bad' : bad ? 'warn' : 'ok';
      return { tone: t, el: dtile({ tone: t, ic: 'failed', label: 'Failed builds · 14 days', value: bad, spark: spark(D.days.map((c) => c.v.bad || 0)), sub: fin ? Math.round(bad / fin * 100) + '% of finished' : '', dh: bad ? 'worried' : 'happy', foot: bad ? 'See Build logs → Failed' : 'None failed' }) }; } },
  'k-medtime': { kind: 'kpi', title: 'Median deploy time', about: 'Median length of a good deploy in the last 7 days, against the 7 before.', ic: 'clock', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const m = D.wk.now.med, dl = deltaTxt(m, D.wk.was.med, true); const t = dl && dl.c === 'down' && (m / D.wk.was.med) > 1.5 ? 'warn' : null;
      return { tone: t, el: dtile({ tone: t, ic: 'clock', label: 'Median deploy time', value: m === null ? '–' : dur(m), spark: spark(D.tDays.map((c) => c.v)), dh: m === null ? 'sleepy' : 'calm', foot: dl ? dl.t : 'Good deploys, last 7 days' }) }; } },
  'k-recover': { kind: 'kpi', title: 'Time to recover', about: 'Median time from a failed deploy to the next good deploy of the same project, in 14 days.', ic: 'rollback', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const m = median(D.recover); const t = m === null ? null : m > 36e5 ? 'warn' : 'ok';
      return { tone: t, el: dtile({ tone: t, ic: 'rollback', label: 'Time to recover', value: m === null ? '–' : dur(m), dh: m === null ? 'sleepy' : t === 'warn' ? 'calm' : 'cheer', foot: D.recover.length ? countOf(D.recover.length, 'fix') + ' in 14 days' : 'No failure was fixed in 14 days' }) }; } },
  'k-syncruns': { kind: 'kpi', title: 'Sync runs · 14 days', about: 'Sync runs in the last 14 days and how many worked.', ic: 'refresh', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: dashSyncsOn,
    draw: (D) => { const r = D.sRuns; const t = !r.n ? null : r.bad ? 'warn' : 'ok';
      return { tone: t, el: dtile({ tone: t, ic: 'refresh', label: 'Sync runs · 14 days', value: r.n, spark: spark(D.sDays.map((c) => (c.v.ok || 0) + (c.v.bad || 0) + (c.v.run || 0) + (c.v.other || 0))), dh: r.bad ? 'calm' : r.n ? 'happy' : 'sleepy', foot: r.n ? r.ok + ' worked · ' + r.bad + ' failed' : 'No runs yet' }) }; } },
  'k-skipped': { kind: 'kpi', title: 'Skipped pushes', about: 'Recent pushes that trigger rules did not deploy.', ic: 'skipped', w: 3, h: 1, ws: [2, 3, 4], hs: [1], on: () => true,
    draw: (D) => { const n = (D.d.skipped || []).length;
      return { tone: null, el: dtile({ ic: 'skipped', label: 'Skipped pushes', value: n, dh: 'sleepy', foot: n ? 'Latest ' + ago(D.d.skipped[0].time) : 'None recently' }) }; } },
  'k-busiest': { kind: 'kpi', title: 'Busiest project', about: 'The project with the most builds in 14 days.', ic: 'layers', w: 3, h: 1, ws: [3, 4, 6], hs: [1], on: () => true,
    draw: (D) => { const b = D.busy[0]; const bad = b ? b.v.bad || 0 : 0;
      return { tone: b ? (bad ? 'warn' : 'info') : null, el: dtile({ tone: b ? (bad ? 'warn' : 'info') : null, ic: 'layers', label: 'Busiest project', value: b ? b.name : '–', dh: b ? 'busy' : 'sleepy',
        foot: b ? countOf((b.v.ok || 0) + bad + (b.v.other || 0), 'build') + (bad ? ' · ' + bad + ' failed' : '') : 'Nothing built in 14 days' }) }; } },

  'p-builds': { kind: 'panel', title: 'Builds per day', about: 'Passed, failed and other builds per day for 14 days, as a stacked area.', ic: 'rocket', w: 8, h: 3, ws: [4, 6, 8, 12], hs: [2, 3, 4], on: () => true,
    draw: (D) => { const bad = D.recent.filter((b) => b.status === 'failed').length, fin = D.recent.filter((b) => b.status === 'failed' || b.status === 'success').length;
      const lastDeploy = D.recent.find((b) => b.status === 'success' || b.status === 'failed');
      const tone = !fin ? null : lastDeploy && lastDeploy.status === 'failed' ? 'bad' : bad / fin > 0.2 ? 'warn' : 'ok';
      const cut = D.buildsFull && D.builds.length && dayKeyOf(D.builds[D.builds.length - 1].queued) > D.days[0].key;
      return { tone, mood: tone === 'bad' ? 'worried' : D.st.running ? 'busy' : tone === 'ok' ? 'happy' : 'calm', el: chartCard({ ic: 'rocket', title: 'Builds per day',
        sub: 'Last 14 days' + (cut ? ', from the latest 500 builds' : '') + '. Deploys, restarts and rollbacks.',
        head: h('div', { class: 'cv-big' }, h('b', {}, D.recent.length), h('span', {}, fin ? 'builds · ' + Math.round((fin - bad) / fin * 100) + '% passed' : 'builds in 14 days')),
        body: D.recent.length ? [cvLegend(D.dTotals), areaChart(D.days, D.dSeries)] : cvEmpty('rocket', 'No builds in 14 days', 'Deploys from you, webhooks and schedules show up here.'),
        foot: h('a', { href: '#/logs/builds' }, 'Build logs →') }) }; } },
  'p-health': { kind: 'panel', title: 'Project health', about: 'One square per project, coloured by where it stands after its last deploy.', ic: 'folder', w: 4, h: 3, ws: [4, 6, 8], hs: [2, 3, 4], on: () => true,
    draw: (D) => { const c = D.projCount, n = D.d.projects.length;
      const tone = !n ? null : c.bad || c.down ? 'bad' : c.run ? 'info' : c.never ? 'warn' : 'ok';
      const S = { bad: ['bad', 'Last deploy failed'], down: ['warn', 'Services down'], run: ['run', 'Deploying now'], never: ['idle', 'Never deployed'], off: ['off', 'Turned off'], ok: ['ok', 'Passing'] };
      const order = Object.keys(S);
      const items = D.d.projects.map((p) => ({ p, st: projState(p) })).sort((a, b) => order.indexOf(a.st) - order.indexOf(b.st) || a.p.name.localeCompare(b.p.name))
        .map(({ p, st }) => ({ cls: S[st][0], state: S[st][1], name: p.name, href: '#/projects/' + p.id, note: p.last && !isZero(p.last.finished) ? 'Last deploy ' + ago(p.last.finished) : null }));
      return { tone, mood: { bad: 'worried', info: 'busy', warn: 'calm', ok: 'happy' }[tone] || 'sleepy', el: chartCard({ ic: 'folder', title: 'Project health', sub: 'One square per project. Point at one for its name.',
        head: n ? h('div', { class: 'cv-big' }, h('b', {}, Math.round(c.ok / n * 100) + '%'), h('span', {}, 'passing · ' + (c.bad + c.down ? (c.bad + c.down) + ' need a look' : 'nothing failing'))) : null,
        body: n ? [waffle(items), cvLegend(order.filter((k) => c[k]).map((k) => [S[k][0], S[k][1], c[k]]))]
          : cvEmpty('folder', 'No projects yet', can('admin') ? 'Create one in Projects & Sync.' : 'Ask an admin to add one.'),
        foot: h('a', { href: '#/projects' }, 'Projects & Sync →') }) }; } },
  'p-sync': { kind: 'panel', title: 'Sync health', about: 'A gauge of syncs in step and a strip of the latest runs.', ic: 'refresh', w: 6, h: 3, ws: [4, 6, 8, 12], hs: [2, 3, 4], on: dashSyncsOn,
    draw: (D) => { const c = D.syncCount, n = D.syncs.length; const tone = !n ? null : c.bad ? 'bad' : c.run ? 'info' : 'ok';
      const kinds = D.syncs.filter((x) => x.kind === 'git').length;
      const rows = [['ok', 'In step', c.ok, '#/sync'], ['run', 'Running', c.run, '#/logs/syncs'], ['bad', 'Last run failed', c.bad, '#/logs/syncs'], ['idle', 'No result yet', c.never, '#/sync'], ['off', 'Turned off', c.off, '#/sync']].filter((r) => r[2]);
      return { tone, mood: { bad: 'worried', info: 'busy', ok: 'happy' }[tone] || 'sleepy', el: chartCard({ ic: 'refresh', title: 'Sync health',
        sub: n ? countOf(kinds, 'repo to repo sync') + ', ' + (n - kinds) + ' to storage.' : 'Repo to repo and repo to storage.',
        head: n ? h('div', { class: 'cv-big' }, h('b', {}, D.sRuns.n), h('span', {}, 'runs in 14 days' + (D.sRuns.bad ? ' · ' + D.sRuns.bad + ' failed' : ''))) : null,
        body: n ? [h('div', { class: 'cv-syncrow' }, gauge(c.ok / n * 100, c.bad ? 'bad' : c.run ? 'run' : 'ok', 'in step'),
            h('div', { class: 'cv-plist' }, rows.map(([cls, name, k, href]) => h('a', { class: 'cv-prow', href }, h('i', { class: 'cv-sw ' + cls }), h('span', { class: 'ellip' }, name), h('b', {}, k), h('span', { class: 'cv-pct' }, Math.round(k / n * 100) + '%'))))),
          h('div', { class: 'cv-stripbox' }, h('div', { class: 'cv-strip-h' }, h('span', {}, D.sList.length ? 'Latest ' + countOf(D.sList.length, 'run') + ', oldest first' : 'No runs in 14 days'),
            D.sList.length ? cvLegend([['ok', 'Worked'], ['bad', 'Failed'], ['run', 'Running'], ['off', 'Cancelled']].filter(([k]) => D.sList.some((r) => r.cls === k))) : null),
          D.sList.length ? runStrip(D.sList) : null)]
          : cvEmpty('refresh', 'No syncs yet', can('admin') ? 'Add one under Projects & Sync.' : 'Ask an admin to set one up.'),
        foot: h('a', { href: '#/sync' }, 'Sync →') }) }; } },
  'p-servers': { kind: 'panel', title: 'Projects per server', about: 'Each server, whether its agent is online, and the state of its projects.', ic: 'server', w: 6, h: 3, ws: [4, 6, 8, 12], hs: [2, 3, 4], on: () => true,
    draw: (D) => { const tone = !D.d.servers.length ? null : D.offline.length ? 'bad' : D.srows.some((r) => r.v.bad) ? 'warn' : 'ok';
      const svSeries = [['ok', 'Passing', 'ok'], ['run', 'Deploying', 'run'], ['bad', 'Failing or down', 'bad'], ['idle', 'Other', 'idle']];
      return { tone, mood: { bad: 'worried', warn: 'calm', ok: 'happy' }[tone] || 'sleepy', el: chartCard({ ic: 'server', title: 'Projects per server', sub: 'Each bar is one server, split by the state of its projects.',
        head: D.d.servers.length ? h('div', { class: 'cv-big' }, h('b', {}, (D.d.servers.length - D.offline.length) + ' / ' + D.d.servers.length), h('span', {}, D.offline.length ? 'online · ' + D.offline.map((x) => x.name).join(', ') + ' offline' : 'servers online')) : null,
        body: D.srows.length ? [cvLegend(svSeries.map(([, l, c]) => [c, l])), hbars(D.srows, svSeries, { fmt: (t) => countOf(t, 'project') })] : cvEmpty('server', 'No servers yet', 'Add one under Servers.'),
        foot: h('a', { href: '#/servers' }, 'Servers →') }) }; } },
  'p-time': { kind: 'panel', title: 'Deploy time', about: 'Median length of a good deploy per day, as columns, for 14 days.', ic: 'clock', w: 6, h: 3, ws: [4, 6, 8, 12], hs: [2, 3, 4], on: () => true,
    draw: (D) => { const dl = deltaTxt(D.wk.now.med, D.wk.was.med, true); const tone = !D.allMs.length ? null : dl && dl.c === 'down' ? 'warn' : 'ok';
      const cols = D.tDays.map((c) => Object.assign({}, c, { v: { t: c.v || 0 } }));
      return { tone, mood: tone === 'warn' ? 'calm' : tone ? 'happy' : 'sleepy', el: chartCard({ ic: 'clock', title: 'Deploy time', sub: 'Median length of a good deploy, per day.' + (dl ? ' ' + dl.t.replace(/^[▲▼] /, '') + '.' : ''),
        head: D.allMs.length ? h('div', { class: 'cv-big' }, h('b', {}, dur(median(D.allMs))), h('span', {}, 'median · 90% under ' + dur(pctile(D.allMs, 0.9)))) : null,
        body: D.allMs.length ? colChart(cols, [['t', 'Median', tone === 'warn' ? 'warn' : 'info']], (v) => v ? dur(v) : '0') : cvEmpty('clock', 'No good deploys yet', 'Timings appear after the first deploy that passes.') }) }; } },
  'p-rate': { kind: 'panel', title: 'Pass rate trend', about: 'Share of finished builds that passed, per day, as a line, for 14 days.', ic: 'activity', w: 6, h: 3, ws: [4, 6, 8, 12], hs: [2, 3, 4], on: () => true,
    draw: (D) => { const r = rateOf(D.recent.filter((b) => b.status === 'success').length, D.recent.filter((b) => b.status === 'failed').length); const tone = rateTone(r, 90, 70);
      const cols = D.days.map((c) => { const rr = rateOf(c.v.ok || 0, c.v.bad || 0); return Object.assign({}, c, { v: rr, tip: rr === null ? ['No finished builds'] : [pctTxt(rr) + ' passed', (c.v.ok || 0) + ' passed · ' + (c.v.bad || 0) + ' failed'] }); });
      return { tone, mood: { ok: 'cheer', warn: 'calm', bad: 'worried' }[tone] || 'sleepy', el: chartCard({ ic: 'activity', title: 'Pass rate trend', sub: 'Share of finished builds that passed, per day, last 14 days.',
        head: r !== null ? h('div', { class: 'cv-big' }, h('b', {}, pctTxt(r)), h('span', {}, 'over 14 days')) : null,
        body: r !== null ? lineChart(cols, tone || 'info', (v) => Math.round(v) + '%', 100) : cvEmpty('activity', 'No finished builds yet', 'The line starts with the first build that finishes.') }) }; } },
  'p-triggers': { kind: 'panel', title: 'What starts builds', about: 'Builds in 14 days by trigger, as a donut: manual, webhook, schedule, chain…', ic: 'webhook', w: 4, h: 3, ws: [4, 6, 8], hs: [2, 3, 4], on: () => true,
    draw: (D) => ({ tone: D.trows.length ? 'info' : null, mood: 'calm', el: chartCard({ ic: 'webhook', title: 'What starts builds', sub: 'Last 14 days, by trigger.',
      body: D.trows.length ? donut(D.trows.map((r, i) => ['c' + (i + 1), r.label, r.v.n]), D.recent.length, 'builds') : cvEmpty('webhook', 'Nothing yet', 'Manual deploys, webhooks, schedules and chains are counted here.') }) }) },
  'p-cal': { kind: 'panel', title: 'Build calendar', about: 'Builds per day for the last 10 weeks, darker on busier days.', ic: 'calendar', w: 6, h: 3, ws: [4, 6, 8, 12], hs: [2, 3, 4], on: () => true,
    draw: (D) => { const days = D.cal.days.filter(Boolean); const total = days.reduce((a, d) => a + d.n, 0); const busiest = days.reduce((a, d) => (d.n > (a ? a.n : 0) ? d : a), null);
      return { tone: total ? 'info' : null, mood: total ? 'happy' : 'sleepy', el: chartCard({ ic: 'calendar', title: 'Build calendar', sub: 'Last 10 weeks, one square per day' + (D.cal.cut ? ', from the latest 500 builds' : '') + '.',
        head: total ? h('div', { class: 'cv-big' }, h('b', {}, total), h('span', {}, 'builds · busiest ' + busiest.date.toLocaleDateString(undefined, { day: 'numeric', month: 'short' }) + ' with ' + busiest.n)) : null,
        body: total ? heat(D.cal.days, busiest.n, (d) => d.date.toLocaleDateString(undefined, { weekday: 'long', day: 'numeric', month: 'short' }) + '\n' + countOf(d.n, 'build') + (d.n ? '\n' + d.ok + ' passed · ' + d.bad + ' failed' : ''))
          : cvEmpty('calendar', 'No builds in 10 weeks', 'Each day fills in as builds run.') }) }; } },
  'p-busy': { kind: 'panel', title: 'Busiest projects', about: 'The six projects with the most builds in 14 days, split by result.', ic: 'layers', w: 4, h: 3, ws: [4, 6, 8], hs: [2, 3, 4], on: () => true,
    draw: (D) => { const pSeries = [['ok', 'Passed', 'ok'], ['bad', 'Failed', 'bad'], ['other', 'Other', 'off']]; const tone = !D.busy.length ? null : D.busy.some((x) => x.v.bad) ? 'warn' : 'ok';
      return { tone, mood: tone === 'warn' ? 'calm' : tone ? 'happy' : 'sleepy', el: chartCard({ ic: 'layers', title: 'Busiest projects', sub: 'Builds in the last 14 days.',
        body: D.busy.length ? [cvLegend(pSeries.map(([, l, c]) => [c, l])), hbars(D.busy.map((x) => ({ label: x.name, href: '#/projects/' + x.id, v: x.v, lead: logoOf(x.id) ? projIcon(logoOf(x.id), 'xs') : null })), pSeries)]
          : cvEmpty('layers', 'Nothing yet', 'Projects appear here once they build.') }) }; } },
};

// everything the widgets read, worked out once per refresh
function dashData(d, builds, buildsFull, syncs, runs) {
  const D = { d, st: d.stats, builds, buildsFull, syncs };
  D.offline = d.servers.filter((x) => !x.online);
  D.downNow = (d.outages || []).filter((o) => isZero(o.until)).length;
  D.projCount = { ok: 0, run: 0, bad: 0, down: 0, never: 0, off: 0 };
  for (const p of d.projects) D.projCount[projState(p)]++;
  D.syncCount = { ok: 0, run: 0, bad: 0, never: 0, off: 0 };
  for (const x of syncs) D.syncCount[syncStateOf(x)]++;
  D.days = lastDays(14);
  const byDay = new Map(D.days.map((x) => [x.key, x]));
  D.recent = builds.filter((b) => dayKeyOf(b.queued) >= D.days[0].key);
  for (const b of D.recent) {
    const c = byDay.get(dayKeyOf(b.queued)); if (!c) continue;
    const k = b.status === 'success' ? 'ok' : b.status === 'failed' ? 'bad' : isLive(b) ? 'run' : 'other';
    c.v[k] = (c.v[k] || 0) + 1;
  }
  for (const c of D.days) c.tip = [(c.v.ok || 0) + ' passed', (c.v.bad || 0) + ' failed'].concat(c.v.run ? [c.v.run + ' running or waiting'] : [], c.v.other ? [c.v.other + ' cancelled'] : []);
  D.dSeries = [['ok', 'Passed', 'ok'], ['bad', 'Failed', 'bad'], ['run', 'Running or waiting', 'run'], ['other', 'Cancelled', 'off']];
  D.dTotals = D.dSeries.map(([k, l, cls]) => [cls, l, D.days.reduce((a, c) => a + (c.v[k] || 0), 0)]).filter((x, i) => i < 2 || x[2]);
  // good deploy times, per day and per week
  const tBy = new Map(D.days.map((x) => [x.key, []]));
  D.allMs = [];
  const weekCut = D.days[7].key;
  const wNow = [], wWas = [];
  for (const b of D.recent) {
    if (b.status !== 'success' || b.action !== 'deploy') continue;
    const ms = buildDur(b); if (ms === null) continue;
    const t = tBy.get(dayKeyOf(b.queued)); if (t) { t.push(ms); D.allMs.push(ms); (dayKeyOf(b.queued) >= weekCut ? wNow : wWas).push(ms); }
  }
  D.tDays = D.days.map((c) => { const ms = tBy.get(c.key); return { key: c.key, label: c.label, full: c.full, v: ms.length ? median(ms) : null,
    tip: ms.length ? ['Median ' + dur(median(ms)), countOf(ms.length, 'good deploy'), 'Longest ' + dur(Math.max(...ms))] : ['No good deploys'] }; });
  D.wk = { now: { n: D.recent.filter((b) => dayKeyOf(b.queued) >= weekCut).length, med: median(wNow) }, was: { n: D.recent.filter((b) => dayKeyOf(b.queued) < weekCut).length, med: median(wWas) } };
  // time from a failed deploy to the next good one of the same project
  D.recover = [];
  const byProj = new Map();
  for (const b of D.recent.slice().reverse()) if (b.action === 'deploy' || b.action === 'rollback') { if (!byProj.has(b.projectId)) byProj.set(b.projectId, []); byProj.get(b.projectId).push(b); }
  for (const list of byProj.values()) {
    let failAt = null;
    for (const b of list) {
      if (b.status === 'failed' && failAt === null) failAt = new Date(isZero(b.finished) ? b.queued : b.finished).getTime();
      else if (b.status === 'success' && failAt !== null) { D.recover.push(new Date(isZero(b.finished) ? b.queued : b.finished).getTime() - failAt); failAt = null; }
    }
  }
  // triggers and busiest projects
  const trig = new Map();
  for (const b of D.recent) { const k = TRIGGER[b.trigger] || b.trigger || 'other'; trig.set(k, (trig.get(k) || 0) + 1); }
  D.trows = [...trig.entries()].sort((a, b) => b[1] - a[1]).slice(0, 6).map(([k, n]) => ({ label: k.charAt(0).toUpperCase() + k.slice(1), v: { n },
    tip: [countOf(n, 'build') + ' · ' + Math.round(n / D.recent.length * 100) + '%'] }));
  const per = new Map();
  for (const b of D.recent) {
    if (!per.has(b.projectId)) per.set(b.projectId, { id: b.projectId, name: b.project || '?', v: {} });
    const k = b.status === 'success' ? 'ok' : b.status === 'failed' ? 'bad' : 'other';
    const x = per.get(b.projectId); x.v[k] = (x.v[k] || 0) + 1;
  }
  const tot = (x) => (x.v.ok || 0) + (x.v.bad || 0) + (x.v.other || 0);
  D.busy = [...per.values()].sort((a, b) => tot(b) - tot(a)).slice(0, 6);
  // servers
  D.srows = d.servers.slice().sort((a, b) => a.name.localeCompare(b.name)).map((s) => {
    const ps = d.projects.filter((p) => p.serverId === s.id);
    const v = { run: ps.filter((p) => p.running).length, ok: 0, bad: 0, idle: 0 };
    for (const p of ps) if (!p.running) { const k = projState(p); if (k === 'ok') v.ok++; else if (k === 'bad' || k === 'down') v.bad++; else v.idle++; }
    return { label: s.name, href: '#/servers', v, note: s.online ? null : 'Offline', noteCls: 'bad',
      tip: [s.online ? 'Online' : 'Offline', countOf(ps.length, 'project'), v.run + ' deploying · ' + v.ok + ' passing · ' + v.bad + ' failing or down'] };
  });
  // sync runs per day
  D.sDays = lastDays(14);
  const sBy = new Map(D.sDays.map((x) => [x.key, x]));
  D.sRuns = { n: 0, ok: 0, bad: 0 };
  for (const x of syncs) for (const r of runs[x.id] || []) {
    const c = sBy.get(dayKeyOf(r.queued)); if (!c) continue;
    const k = r.status === 'success' ? 'ok' : r.status === 'failed' ? 'bad' : r.status === 'running' || r.status === 'queued' ? 'run' : 'other';
    c.v[k] = (c.v[k] || 0) + 1; D.sRuns.n++; if (k === 'ok') D.sRuns.ok++; if (k === 'bad') D.sRuns.bad++;
  }
  // the latest sync runs across every sync, oldest first, for the strip
  const RUN_ST = { success: ['ok', 'Worked'], failed: ['bad', 'Failed'], running: ['run', 'Running'], queued: ['run', 'Queued'], cancelled: ['off', 'Cancelled'] };
  D.sList = syncs.flatMap((x) => (runs[x.id] || []).map((r) => ({ x, r }))).sort((a, b) => new Date(a.r.queued) - new Date(b.r.queued)).slice(-40)
    .map(({ x, r }) => { const st = RUN_ST[r.status] || ['off', r.status]; return { cls: st[0], href: '#/sync/' + x.id, tip: [x.name + ' · run #' + r.number, st[1] + ' · ' + ago(r.queued), r.trigger ? 'Started by ' + r.trigger : ''].filter(Boolean) }; });
  // a 10-week calendar of builds, weeks as columns and Monday on top
  { const today = new Date(); today.setHours(0, 0, 0, 0);
    const start = new Date(today); start.setDate(start.getDate() - 69);
    const cal = new Map(); const days = [];
    for (let i = 0; i < (start.getDay() + 6) % 7; i++) days.push(null);
    for (let d = new Date(start); d <= today; d.setDate(d.getDate() + 1)) { const x = { date: new Date(d), n: 0, ok: 0, bad: 0 }; cal.set(dayKeyOf(d), x); days.push(x); }
    for (const b of builds) { const x = cal.get(dayKeyOf(b.queued)); if (!x) continue; x.n++; if (b.status === 'success') x.ok++; else if (b.status === 'failed') x.bad++; }
    D.cal = { days, cut: buildsFull && builds.length && new Date(builds[builds.length - 1].queued) > start }; }
  for (const c of D.sDays) c.tip = [(c.v.ok || 0) + ' worked', (c.v.bad || 0) + ' failed'].concat(c.v.run ? [c.v.run + ' running'] : [], c.v.other ? [c.v.other + ' cancelled'] : []);
  return D;
}

async function pageDashboard() {
  const main = shell('dashboard');
  main.classList.add('gap-page');
  const syncsOn = dashSyncsOn();
  let layout = dashLayout(), editing = false;
  const gsSlot = h('div'), alertSlot = h('div', { class: 'cv-alerts' }), grid = h('div', { class: 'dg' });
  const editBtn = h('button', { class: 'btn', type: 'button', onclick: () => setEditing(!editing) }, icon('sliders'), 'Customize');
  const addBtn = h('button', { class: 'btn hidden', type: 'button', onclick: () => libraryDialog() }, icon('plus'), 'Add widgets');
  const resetBtn = h('button', { class: 'btn ghost hidden', type: 'button', onclick: async () => {
    if (!(await confirmDialog('Go back to the default dashboard?', 'Your widgets, their order and their sizes go back to the four default panels and four tiles.', { ok: 'Reset' }))) return;
    layout = dashDefault(); saveDash(layout); build(); } }, icon('refresh'), 'Reset');
  const hint = h('div', { class: 'dg-hint hidden' }, icon('info'), h('span', {}, 'Drag a widget by its handle to move it, drag its corner to resize it, or use its menu. Up to ' + DASH_MAX_PANELS + ' chart panels; add as many KPI tiles as you like. Saved for you in this browser.'));
  main.append(pageHeader([{ label: 'overview' }], 'Dashboard', { sub: 'How your deploys, projects, syncs and servers are doing. Point at any bar for its numbers; Customize to pick and arrange what shows here.',
    actions: [resetBtn, addBtn, editBtn] }), gsSlot, alertSlot, hint, grid);
  chartTips(main);
  let builds = [], syncs = [], buildsFull = false, D = null, sig = '';
  const runs = {}, runSig = {};
  const frames = new Map();

  function setEditing(on) {
    editing = on;
    grid.classList.toggle('editing', on);
    editBtn.classList.toggle('primary', on);
    clear(editBtn).append(icon(on ? 'check' : 'sliders'), on ? 'Done' : 'Customize');
    addBtn.classList.toggle('hidden', !on); resetBtn.classList.toggle('hidden', !on); hint.classList.toggle('hidden', !on);
    frames.forEach((f) => { f.draggable = false; });
  }
  const panels = () => layout.items.filter((it) => DASH_W[it.id].kind === 'panel').length;
  const persist = () => { layout.items = [...grid.children].map((el) => layout.items.find((it) => it.id === el.dataset.id)).filter(Boolean); saveDash(layout); };
  const sizeOf = (el, it) => { el.style.gridColumn = 'span ' + it.w; el.style.gridRow = 'span ' + it.h; el.dataset.w = it.w; el.dataset.h = it.h; };

  // one frame per widget: it keeps its place while the inside redraws
  function frame(it) {
    const w = DASH_W[it.id];
    const inner = h('div', { class: 'dg-in' });
    const el = h('div', { class: 'dg-w dg-' + w.kind, dataset: { id: it.id } });
    const grip = h('button', { type: 'button', class: 'dg-grip', title: 'Drag to move', 'aria-label': 'Move ' + w.title,
      onpointerdown: () => { el.draggable = true; }, onpointerup: () => { el.draggable = false; },
      onkeydown: (e) => { // arrow keys move the widget one place
        if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight' && e.key !== 'ArrowUp' && e.key !== 'ArrowDown') return;
        e.preventDefault();
        const back = e.key === 'ArrowLeft' || e.key === 'ArrowUp';
        const sib = back ? el.previousElementSibling : el.nextElementSibling;
        if (sib) { if (back) sib.before(el); else sib.after(el); persist(); grip.focus(); }
      } }, icon('menu'));
    const menuBtn = h('button', { type: 'button', class: 'dg-more', 'aria-label': 'Widget options', title: 'Size and remove', onclick: (e) => {
      e.stopPropagation();
      const label = (n) => w.kind === 'kpi' ? ({ 2: 'Small', 3: 'Medium', 4: 'Large', 6: 'Wide' }[n] || n + ' columns') : ({ 4: 'One third', 6: 'Half', 8: 'Two thirds', 12: 'Full width' }[n] || n + ' columns');
      const items = [{ header: w.title }].concat(w.ws.map((n) => ({ label: (it.w === n ? '✓ ' : '') + 'Width: ' + label(n), icon: 'columns', run: () => { it.w = n; sizeOf(el, it); persist(); } })));
      if (w.hs.length > 1) items.push(...w.hs.map((n) => ({ label: (it.h === n ? '✓ ' : '') + 'Height: ' + ({ 2: 'Short', 3: 'Medium', 4: 'Tall' }[n] || n), icon: 'arrowdown', run: () => { it.h = n; sizeOf(el, it); persist(); } })));
      items.push('-', { label: 'Remove from the dashboard', icon: 'trash', danger: true, run: () => { layout.items = layout.items.filter((x) => x !== it); frames.delete(it.id); el.remove(); saveDash(layout); } });
      menu(e.currentTarget, items);
    } }, icon('more'));
    const corner = h('span', { class: 'dg-size', title: 'Drag to resize', 'aria-hidden': 'true' });
    // resize by the corner: snaps to the sizes this widget takes
    corner.addEventListener('pointerdown', (e) => {
      e.preventDefault(); e.stopPropagation();
      corner.setPointerCapture(e.pointerId);
      const gap = parseFloat(getComputedStyle(grid).rowGap) || 16;
      const g = grid.getBoundingClientRect(), col = (g.width + gap) / DASH_COLS, row = 132 + gap;
      const x0 = e.clientX, y0 = e.clientY, w0 = it.w, h0 = it.h;
      el.classList.add('resizing');
      const near = (list, v) => list.reduce((a, b) => (Math.abs(b - v) < Math.abs(a - v) ? b : a));
      const move = (ev) => {
        const nw = near(w.ws, w0 + (ev.clientX - x0) / col), nh = near(w.hs, h0 + (ev.clientY - y0) / row);
        if (nw !== it.w || nh !== it.h) { it.w = nw; it.h = nh; sizeOf(el, it); }
      };
      const up = () => { corner.removeEventListener('pointermove', move); corner.removeEventListener('pointerup', up); el.classList.remove('resizing'); persist(); };
      corner.addEventListener('pointermove', move); corner.addEventListener('pointerup', up);
    });
    el.append(h('div', { class: 'dg-bar' }, grip, h('span', { class: 'dg-name ellip' }, w.title), menuBtn), inner, corner);
    el.addEventListener('dragstart', (e) => { el.classList.add('dragging'); e.dataTransfer.effectAllowed = 'move'; e.dataTransfer.setData('text/plain', it.id); });
    el.addEventListener('dragend', () => { el.classList.remove('dragging'); el.draggable = false; persist(); });
    el.addEventListener('dragover', (e) => {
      const from = grid.querySelector('.dg-w.dragging');
      if (!from || from === el) return;
      e.preventDefault();
      const r = el.getBoundingClientRect();
      const after = e.clientX > r.left + r.width / 2 || e.clientY > r.top + r.height * 0.75;
      if (after) { if (el.nextElementSibling !== from) el.after(from); } else if (el.previousElementSibling !== from) el.before(from);
    });
    el._inner = inner;
    sizeOf(el, it);
    return el;
  }
  function paint(el, id) {
    const w = DASH_W[id];
    let out;
    try { out = w.draw(D); } catch (e) { console.error(e); out = { tone: null, el: h('div', { class: 'card' }, cvEmpty('alert', 'Could not draw ' + w.title, 'It will try again on the next refresh.')) }; }
    el.classList.remove('tone-ok', 'tone-warn', 'tone-bad', 'tone-info');
    if (out.tone) el.classList.add('tone-' + out.tone);
    // panels show Dockhand in the corner with a face that fits their state
    if (w.kind === 'panel' && out.mood) {
      const hd = out.el.querySelector('.cv-h');
      if (hd) { let right = hd.querySelector('.cv-head'); if (!right) { right = h('div', { class: 'cv-head' }); hd.append(right); } right.append(mascot(out.mood, null, 'cv-dh')); }
    }
    clear(el._inner).append(out.el);
  }
  function build() {
    frames.clear();
    clear(grid).append(layout.items.map((it) => { const f = frame(it); frames.set(it.id, f); return f; }));
    if (!layout.items.length) grid.append(h('div', { class: 'card dg-empty' }, cvEmpty('grid', 'Your dashboard is empty', 'Press Customize, then Add widgets to pick panels and KPI tiles.')));
    if (D) frames.forEach((f, id) => paint(f, id));
  }

  // the library: every widget with a short description, grouped by kind
  function libraryDialog() {
    const body = h('div', { class: 'dg-lib' });
    const drawLib = () => {
      const have = new Set(layout.items.map((x) => x.id)), full = panels() >= DASH_MAX_PANELS;
      const card = (id) => {
        const w = DASH_W[id], on = have.has(id), blocked = !on && w.kind === 'panel' && full;
        return h('button', { type: 'button', class: 'dg-opt' + (on ? ' on' : ''), disabled: blocked, 'aria-pressed': String(on),
          title: blocked ? 'Remove a chart panel first: up to ' + DASH_MAX_PANELS + ' fit' : null,
          onclick: () => {
            if (on) { layout.items = layout.items.filter((x) => x.id !== id); }
            else layout.items.push({ id, w: w.w, h: w.h });
            saveDash(layout); build(); drawLib();
          } },
        h('span', { class: 'dg-opt-ic' }, icon(w.ic)), h('span', { class: 'dg-opt-t' }, h('b', {}, w.title), h('span', {}, w.about)),
        h('span', { class: 'dg-opt-on' }, icon(on ? 'check' : 'plus')));
      };
      const ids = Object.keys(DASH_W).filter((id) => DASH_W[id].on());
      clear(body).append(
        h('div', { class: 'dg-lib-h' }, h('b', {}, 'Chart panels'), h('span', {}, panels() + ' of ' + DASH_MAX_PANELS + ' on the dashboard')),
        h('div', { class: 'dg-lib-g' }, ids.filter((id) => DASH_W[id].kind === 'panel').map(card)),
        h('div', { class: 'dg-lib-h' }, h('b', {}, 'KPI tiles'), h('span', {}, 'as many as you like')),
        h('div', { class: 'dg-lib-g' }, ids.filter((id) => DASH_W[id].kind === 'kpi').map(card)));
    };
    drawLib();
    modal({ title: 'Add widgets', sub: 'Pick what the Dashboard shows. New widgets go to the end; drag them where you want them.', body, wide: true,
      actions: [{ label: 'Done', kind: 'primary', run: () => true }] });
  }

  const loadBuilds = async () => {
    try { const b = await api('GET', '/api/builds?limit=500'); builds = (b || []).filter((x) => x.action !== 'poll'); buildsFull = (b || []).length >= 500; } catch (e) { /* keep the last */ }
  };
  const loadSyncs = async () => {
    if (!syncsOn) return;
    try {
      syncs = (await api('GET', '/api/syncs')) || [];
      // a sync's runs are read again only when its latest run changed
      await Promise.all(syncs.slice(0, 40).map(async (x) => {
        const k = JSON.stringify(x.last || null) + (x.running ? 'r' : '');
        if (runSig[x.id] === k && runs[x.id]) return;
        try { runs[x.id] = (await api('GET', '/api/syncs/' + x.id)).runs || []; runSig[x.id] = k; } catch (e) { /* removed meanwhile */ }
      }));
    } catch (e) { /* keep the last */ }
  };
  const draw = () => {
    const d = summary;
    // redraw only when something changed, so a tip under the pointer stays put
    const ns = JSON.stringify([d.stats, d.week, d.projects.map((p) => [p.id, projState(p), p.serverId, p.running && p.running.status]), d.servers.map((s) => [s.id, s.online]),
      (d.approvals || []).length, (d.skipped || []).length, (d.outages || []).map((o) => o.since + o.until), builds.length && builds[0].id + builds[0].status, builds.length,
      syncs.map((x) => [x.id, syncStateOf(x)]), Object.values(runSig)]);
    if (ns === sig) return;
    sig = ns;
    D = dashData(d, builds, buildsFull, syncs, runs);
    // things that need someone, as plain sentences with a link
    const appr = (d.approvals || []).length, failing = D.projCount.bad, syncBad = D.syncCount.bad;
    const alerts = [
      appr ? ['shield', 'warn', (appr === 1 ? '1 deploy is' : appr + ' deploys are') + ' waiting for approval', '#/logs', 'Review'] : null,
      D.downNow ? ['alerts', 'bad', (D.downNow === 1 ? '1 server or service is' : D.downNow + ' servers or services are') + ' down right now', '#/logs/events', 'See what is down'] : null,
      D.offline.length ? ['server', 'bad', (D.offline.length === 1 ? D.offline[0].name + ' is' : D.offline.length + ' servers are') + ' offline', '#/servers', 'Servers'] : null,
      failing ? ['failed', 'bad', (failing === 1 ? '1 project' : failing + ' projects') + ' failed on the last deploy', '#/logs/builds?status=failed', 'Failed builds'] : null,
      syncBad ? ['refresh', 'bad', (syncBad === 1 ? '1 sync' : syncBad + ' syncs') + ' failed on the last run', '#/sync', 'Open Sync'] : null,
    ].filter(Boolean);
    clear(alertSlot).append(alerts.map(([ic, tone, text, href, goTxt]) => h('a', { class: 'cv-alert ' + tone, href }, h('span', { class: 'cv-al-ic' }, icon(ic)), h('span', { class: 'cv-al-t' }, text), h('span', { class: 'cv-al-go' }, goTxt, icon('right')))));
    alertSlot.classList.toggle('hidden', !alerts.length);
    frames.forEach((f, id) => paint(f, id));
  };

  // draw at once from what this browser saw last; fresh data redraws it
  if (!summary) summary = cached('/api/dashboard');
  const cb = cached('/api/builds?limit=500');
  if (cb) { builds = cb.filter((x) => x.action !== 'poll'); buildsFull = cb.length >= 500; }
  if (syncsOn) { syncs = cached('/api/syncs') || []; for (const x of syncs) { const c = cached('/api/syncs/' + x.id); if (c) runs[x.id] = c.runs || []; } }
  let built = false;
  if (summary && summary.projects.length) { build(); built = true; draw(); settleShell(); }
  await refreshSummary();
  if (!summary) { main.append(emptyState('alert', 'Could not load the dashboard', 'Check that the hub is running.')); return; }
  const drawGs = async () => {
    if (!can('admin')) return;
    const ob = await getOnboarding();
    clear(gsSlot);
    if (!ob || ob.dismissed) return;
    // first visit of a brand-new hub goes straight to the guide
    let seen = false;
    try { seen = sessionStorage.getItem('dockup-guide-seen') === '1'; sessionStorage.setItem('dockup-guide-seen', '1'); } catch (e) { seen = true; }
    if (!seen && summary.projects.length === 0) return go('#/welcome');
    if (ob.steps.every((s) => s.done)) return;
    gsSlot.append(gettingStarted(ob, drawGs));
  };
  await drawGs();
  if (location.hash.startsWith('#/welcome')) return;
  refreshNav();
  if (!built) build();
  draw();
  await Promise.all([loadBuilds(), loadSyncs()]);
  draw();
  every(5000, async () => { await refreshSummary(); if (summary) { draw(); refreshNav(); } });
  every(15000, async () => { await Promise.all([loadBuilds(), loadSyncs()]); if (summary) draw(); });
}

// live data changed: update the header and side panel in place
function refreshNav() {
  if (shellEls && shellEls.frame && shellEls.frame.isConnected) syncChrome();
}
// The Activity cards share one shape: a header with a count, a list of rows
// and a footer link, so they line up whatever they hold. An empty list gets a
// centred empty state of the same height.
function dashCard(title, ic, count, countTone, rows, empty, foot) {
  return h('div', { class: 'card dash-card' },
    h('div', { class: 'dash-h' }, h('h2', {}, icon(ic), title), count !== null ? h('span', { class: 'badge ' + countTone }, count) : null),
    rows.length ? h('div', { class: 'dash-list' }, rows) : h('div', { class: 'dash-empty' }, mascot(DH_MOOD[empty[0]] || 'happy', empty[0], 'sm'), h('b', {}, empty[1]), h('span', {}, empty[2])),
    foot ? h('div', { class: 'dash-f' }, foot) : null);
}
function queueCard(d) {
  const q = [];
  for (const p of d.projects) if (p.running) q.push(Object.assign({ project: p.name, server: p.server }, p.running));
  q.sort((a, b) => (a.status === 'running' ? 0 : 1) - (b.status === 'running' ? 0 : 1));
  const rows = q.map((b) => h('div', { class: 'row-item' },
    h('span', { class: 'dot ' + (b.status === 'running' ? 'run pulse' : 'warn') }),
    h('a', { class: 'ri-main', href: '#/builds/' + b.id }, h('div', { class: 'ri-t' }, h('b', {}, b.project), h('span', { class: 'm faint' }, '#' + b.number)),
      h('div', { class: 'ri-s' }, b.status === 'awaiting' ? 'Waiting for approval · ' + ago(b.queued) : b.status === 'queued' ? waitTxt(b) + ' · ' + ago(b.queued) : 'On ' + b.server + ' · ' + dur(buildDur(b) || 0) + ' · ' + (TRIGGER[b.trigger] || b.trigger))),
    canP(b.projectId, 'operator') ? h('button', { class: 'btn xs danger', type: 'button', onclick: async () => { try { await api('POST', '/api/builds/' + b.id + '/cancel'); toast('Cancel requested'); } catch (e) { fail(e); } } }, 'Cancel') : null));
  return dashCard('Build queue', 'terminal', q.length ? q.length + ' active' : 'idle', q.length ? 'run' : 'mute', rows,
    ['check', 'Nothing running', 'Deploys from you, webhooks and schedules show up here live.'], h('a', { href: '#/logs/builds' }, 'Build logs →'));
}
function recentCard(d, limit) {
  const recent = d.recent.slice(0, limit || 6);
  const bad = recent.filter((b) => b.status === 'failed').length;
  return dashCard('Recent deployments', 'history', recent.length ? (bad ? bad + ' failed' : 'all passed') : null, bad ? 'bad' : 'ok',
    recent.map(recentRow), ['rocket', 'No builds yet', 'Your first deploy will appear here.'], h('a', { href: '#/logs/builds' }, 'All builds →'));
}

// skippedCard lists pushes that trigger rules (tags, changed paths) turned away.
function skippedCard(d) {
  const list = d.skipped || [];
  const via = { webhook: 'webhook', github: 'GitHub', poll: 'git poll' };
  const rows = list.map((x) => h('div', { class: 'row-item' },
    h('span', { class: 'dot mute' }),
    h('a', { class: 'ri-main', href: '#/projects/' + x.projectId + '/config' }, h('div', { class: 'ri-t' }, h('b', {}, x.project), h('span', { class: 'm faint' }, refName(x.ref)), x.commit ? h('span', { class: 'm faint' }, short(x.commit)) : null),
      h('div', { class: 'ri-s', title: x.reason }, x.reason + ' · ' + (via[x.via] || x.via) + ' · ' + ago(x.time)))));
  return dashCard('Skipped pushes', 'skipped', list.length ? list.length + ' recent' : null, 'mute', rows,
    ['check', 'No skipped pushes', 'Pushes that a project\'s tag or path rules do not deploy show up here, with the reason.'], null);
}

// outagesCard lists servers and services that went offline past their grace
// period: open ones first, then the latest that came back.
function outagesCard(d) {
  const list = d.outages || [];
  const open = list.filter((o) => isZero(o.until)).length;
  const rows = list.map((o) => {
    const down = isZero(o.until);
    const what = o.kind === 'server' ? o.server : (o.project || '?') + ' / ' + o.service;
    const href = o.kind === 'server' ? '#/servers' : '#/projects/' + o.projectId;
    const lasted = dur(new Date(down ? Date.now() : o.until).getTime() - new Date(o.since).getTime());
    const sub = down ? o.reason + ' · down for ' + lasted + (o.sent ? '' : ' · no alert sent')
      : (o.ended ? o.ended + ' · was down ' + lasted : 'Back after ' + lasted) + ' · ' + ago(o.until);
    return h('div', { class: 'row-item' }, h('span', { class: 'dot ' + (down ? 'bad pulse' : 'ok') }),
      h('a', { class: 'ri-main', href }, h('div', { class: 'ri-t' }, h('b', {}, what), h('span', { class: 'badge ' + (down ? 'bad' : 'mute') }, o.kind === 'server' ? (down ? 'offline' : 'server') : (down ? 'down' : 'service'))),
        h('div', { class: 'ri-s' + (down ? ' badc' : ''), title: o.reason }, sub)));
  });
  return dashCard('Offline', 'alerts', list.length ? (open ? open + ' down now' : 'all back') : null, open ? 'bad' : 'ok', rows,
    ['check', 'Nothing went offline', 'Servers that stop reporting and services that stop show up here, with the alerts sent.'], h('a', { href: '#/servers' }, 'Servers →'));
}

// Drafts: new projects started but not created yet, shown only to the
// person who started them. They never deploy and are not counted anywhere.
async function draftsStrip() {
  if (!can('admin')) return null;
  let list = [];
  try { list = await api('GET', '/api/drafts'); } catch (e) { return null; }
  if (!list.length) return null;
  const count = h('span', { class: 'badge mute' }, list.length);
  const box = h('section', { class: 'drafts' }, h('div', { class: 'section-h' }, h('h2', {}, icon('edit'), 'Drafts', count),
    h('span', { class: 'faint', style: { fontSize: '12px' } }, 'Only you can see these. They deploy only once created.')));
  const grid = h('div', { class: 'draft-list' });
  const drop = (card) => { card.remove(); const n = grid.children.length; count.textContent = n; if (!n) box.remove(); };
  for (const d of list) {
    const href = '#/projects/new?draft=' + encodeURIComponent(d.id);
    const card = h('div', { class: 'draft-card' },
      h('a', { class: 'dc-main', href }, h('div', { class: 'dc-t' }, h('b', { class: 'ellip' }, d.name || 'Untitled project'), h('span', { class: 'badge draft' }, 'Draft')),
        h('div', { class: 'dc-s ellip' }, d.summary || 'No source chosen yet'), h('div', { class: 'dc-f' }, 'Edited ' + ago(d.updatedAt))),
      h('div', { class: 'dc-acts' }, h('a', { class: 'btn xs primary', href }, icon('edit'), 'Continue'),
        h('button', { type: 'button', class: 'btn xs ghost danger', onclick: async () => {
          if (!(await confirmDialog('Discard this draft?', (d.name ? '“' + d.name + '”' : 'This untitled project') + ' and everything filled in so far will be deleted. This cannot be undone.', { danger: true, ok: 'Discard draft' }))) return;
          try { await api('DELETE', '/api/drafts/' + encodeURIComponent(d.id)); drop(card); toast('Draft discarded'); } catch (e) { fail(e); }
        } }, icon('trash'), 'Discard')));
    grid.append(card);
  }
  box.append(grid);
  return box;
}

// Projects & Sync: one page with two parts, Projects (the compose stacks)
// and Sync (branches kept in step or zipped to storage). #/projects and
// #/sync open the part they name; both share the header and the tab strip.
function psHead(on) {
  const admin = can('admin');
  const newSync = h('a', { class: 'btn' + (on === 'sync' ? ' primary' : ''), href: '#/sync/new', title: 'Keep a branch in step with another repository, or zip it to storage' }, icon(on === 'sync' ? 'plus' : 'refresh'), 'New sync');
  const newProj = h('a', { class: 'btn' + (on === 'projects' ? ' primary' : ''), href: '#/projects/new' }, icon(on === 'projects' ? 'plus' : 'folder'), 'New compose project');
  return pageHeader([{ label: 'projects & sync' }, { label: on === 'sync' ? 'sync' : 'projects' }], 'Projects & Sync', {
    sub: on === 'sync' ? 'Keep a branch the same as a branch of another repository, or send it as a zip to S3 or Google Drive.'
      : 'Each project is one Docker Compose stack on one server, grouped into sections by how often it ships.',
    actions: admin ? (on === 'sync' ? [newProj, newSync] : [h('a', { class: 'btn', href: '#/projects/new?template=1', title: 'Create a project from a filled-in template or from .dockup/dockup.yml' }, icon('file'), 'From a file'), newSync, newProj]) : null });
}
function psTabs(on) {
  const pn = h('span', { class: 'count' }, summary ? summary.stats.projects : '…'), sn = h('span', { class: 'count' }, '…');
  const syncsOn = !(boot.user && boot.user.limited);
  const el = h('div', { class: 'tabs ps-tabs' },
    h('a', { href: '#/projects', class: on === 'projects' ? 'on' : '' }, icon('folder'), 'Projects', pn),
    syncsOn ? h('a', { href: '#/sync', class: on === 'sync' ? 'on' : '' }, icon('refresh'), 'Sync', sn) : null);
  el.setCounts = (p, n) => { if (p !== null && p !== undefined) pn.textContent = p; if (n !== null && n !== undefined) sn.textContent = n; };
  if (syncsOn && on !== 'sync') api('GET', '/api/syncs').then((l) => el.setCounts(null, (l || []).length)).catch(() => el.setCounts(null, '–'));
  return el;
}

async function pageProjects() {
  const main = shell('projects');
  main.classList.add('gap-page');
  let filter = '';
  const folder = { v: null };
  const slot = h('div', {}, skeleton('cards')), draftsSlot = h('div');
  const filterInp = h('input', { class: 'inp flt', style: { width: '340px', height: '34px' }, placeholder: 'Filter by name, folder, server, repo…', oninput: () => { filter = filterInp.value; draw(); } });
  const layoutSlot = h('span', { class: 'vw-seg' });
  const tabs = psTabs('projects');
  main.append(psHead('projects'), tabs,
  h('div', { class: 'filters' }, filterInp, sortSelect(() => draw(), { height: '34px', fontSize: '13px' }), h('span', { class: 'grow' }), layoutSlot,
    h('button', { type: 'button', class: 'btn sm', onclick: () => customizeView(drawLayout) }, icon('sliders'), 'Customize')), draftsSlot, slot);
  draftsStrip().then((n) => { if (n && draftsSlot.isConnected) draftsSlot.append(n); });
  const draw = () => {
    if (!summary) return;
    tabs.setCounts(summary.stats.projects);
    if (!secBusy) clear(slot).append(projectSections(summary.projects, summary.sections, { filter, folder, redraw: draw, view: projView() }));
  };
  // the Rows / Board switch beside Customize, redrawn when the dialog changes it
  function drawLayout() { clear(layoutSlot).append(viewSeg('layout', LAYOUTS)); }
  drawLayout();
  secBusy = false; secRedraw = draw;
  onCleanup(() => { secRedraw = null; secBusy = false; });
  if (summary) { draw(); settleShell(); } // the last summary at once; the new one redraws
  await refreshSummary(); refreshNav(); draw();
  every(5000, async () => { await refreshSummary(); draw(); });
}

// =====================================================================
//  project page
// =====================================================================
const STAGE_ORDER = ['poll', 'checkout', 'prepare', 'pre-deploy', 'pull', 'build', 'up', 'restart', 'stop', 'down', 'scale', 'health', 'post-deploy'];
const STAGE_LABEL = { checkout: 'Checkout', prepare: 'Prepare', 'pre-deploy': 'Pre hook', pull: 'Pull', build: 'Build', up: 'Compose up', restart: 'Restart', stop: 'Stop', down: 'Down', scale: 'Load balancer', health: 'Health check', 'post-deploy': 'Post hook', poll: 'Poll' };
// changesInfo describes what a git deploy changed since the previous good
// deploy: a short chip for the stage view and a sentence for the build page.
function changesInfo(c) {
  if (!c) return null;
  const since = c.sinceBuild ? '#' + c.sinceBuild : short(c.since);
  const n = (k, w) => k + ' ' + w + (k === 1 ? '' : 's');
  switch (c.kind) {
    case 'first': return { tone: 'mute', chip: 'first deploy', text: 'First deploy: nothing to compare with' };
    case 'same': return { tone: 'mute', chip: 'no new commits', text: 'No new commits since ' + since };
    case 'ahead': return { tone: 'ok', chip: '+' + n(c.count, 'commit'), text: n(c.count, 'new commit') + ' since ' + since };
    case 'back': return { tone: 'warn', chip: n(c.back, 'commit') + ' back', text: 'Went back ' + n(c.back, 'commit') + ' from ' + since };
    case 'diverged': return { tone: 'warn', chip: '+' + c.count + ' / −' + c.back, text: 'History rewritten since ' + since + ': ' + n(c.count, 'new commit') + ', ' + c.back + ' dropped' };
    default: return c.since ? { tone: 'mute', chip: 'count unknown', text: 'The last deploy\'s commit ' + short(c.since) + ' is no longer in the repository, so the count is unknown' } : null;
  }
}
const changesTitle = (c, ci) => [ci.text].concat((c.commits || []).map((x) => short(x.sha) + '  ' + x.subject)).join('\n');
// commitUrl links a commit on GitHub, GitLab or Bitbucket
function commitUrl(repo, sha) {
  const m = /^(?:https:\/\/(?:[^@/]+@)?|ssh:\/\/git@|git@)(github\.com|gitlab\.com|bitbucket\.org)[:/]([\w.-]+\/[\w.-]+?)(?:\.git)?\/?$/.exec((repo || '').trim());
  if (!m || !sha) return '';
  return 'https://' + m[1] + '/' + m[2] + (m[1] === 'gitlab.com' ? '/-/commit/' : m[1] === 'bitbucket.org' ? '/commits/' : '/commit/') + sha;
}
const stageDur = (s) => isZero(s.end) ? Date.now() - new Date(s.start).getTime() : new Date(s.end).getTime() - new Date(s.start).getTime();

async function pageProject(id, tab) {
  const main = shell('projects');
  let p, builds, allBuilds;
  try { [p, allBuilds] = await Promise.all([api('GET', '/api/projects/' + id), api('GET', '/api/builds?project=' + id + '&limit=200')]); }
  catch (e) { main.append(emptyState('alert', 'Project not found', e.message)); return; }
  // pull request previews have their own tab; the rest is about the project's own stack
  builds = allBuilds.filter((b) => !b.preview);
  await refreshSummary(); refreshNav();
  const sv = summary && summary.servers.find((s) => s.id === p.serverId);
  const active = builds.find((b) => b.status === 'running' || b.status === 'queued');
  const waiting = builds.filter((b) => b.status === 'awaiting').reverse();
  const finished = builds.filter((b) => b.status === 'success' || b.status === 'failed');
  const lastOk = finished.find((b) => b.status === 'success'), lastBad = finished.find((b) => b.status === 'failed');
  const src = p.source.kind === 'git' ? p.source.repo + ' @ ' + p.source.branch : p.source.path;
  const op = canP(p.id, 'operator') && !p.disabled;
  const actions = [];
  if (active) actions.push(h('a', { class: 'btn primary', href: '#/builds/' + active.id }, icon('terminal'), 'Live log #' + active.number));
  if (op) {
    const flip = cacheFlip(p);
    actions.push(h('div', { class: 'split go' }, h('button', { class: 'btn go', type: 'button', onclick: () => deployFlow(p) }, icon('rocket'), 'Deploy'),
      h('button', { class: 'btn go', type: 'button', 'aria-label': 'More deploy options', title: 'More deploy options', onclick: (e) => {
        e.stopPropagation();
        menu(e.currentTarget, [{ header: 'Build cache' },
          { label: 'Deploy ' + (p.noCache ? 'without' : 'with') + ' cache (project default)', icon: 'rocket', run: () => deployFlow(p) },
          { label: flip.label + ' this once' + (p.params && p.params.length ? '…' : ''), icon: 'layers', run: () => deployFlow(p, 'deploy', flip.cache) }]
          .concat(canBranch(p) ? ['-', { header: 'Branch' }, { label: 'Deploy another branch once…', icon: 'branch', run: () => branchDialog(p) }] : []));
      } }, icon('down'))));
    if (canBranch(p)) actions.push(h('button', { class: 'btn', type: 'button', title: 'Deploy another branch once, without changing the saved branch', onclick: () => branchDialog(p) }, icon('branch'), 'Deploy branch'));
    if (p.params && p.params.length) actions.push(h('button', { class: 'btn', type: 'button', onclick: () => paramsDialog(p) }, icon('sliders'), 'With parameters'));
    actions.push(h('button', { class: 'btn', type: 'button', onclick: () => deployFlow(p, 'restart') }, icon('refresh'), 'Restart'),
      h('button', { class: 'btn', type: 'button', onclick: () => deployFlow(p, 'pull') }, icon('download'), 'Pull'),
      h('button', { class: 'btn', type: 'button', onclick: () => deployFlow(p, 'stop') }, icon('pause'), 'Stop'),
      h('button', { class: 'btn danger', type: 'button', onclick: () => deployFlow(p, 'down') }, icon('stop'), 'Down'));
  }
  if (canP(p.id, 'admin')) actions.push(h('a', { class: 'btn', href: '#/projects/' + p.id + '/edit' }, icon('edit'), 'Configure'));
  main.append(pageHeader([{ label: 'projects', href: '#/projects' }, p.folder ? { label: p.folder } : null, { label: p.name }].filter(Boolean), [projIcon(p, 'ph-logo'), p.name], {
    badge: [sv ? h('span', { class: 'tag' }, sv.name) : null, p.disabled ? h('span', { class: 'badge mute' }, 'disabled') : h('span', { class: 'badge ok' }, 'enabled'),
      p.requireApproval ? h('span', { class: 'badge warn', title: 'Deploys and rollbacks wait for an admin of this project to approve them' }, icon('shield'), 'approval required') : null],
    meta: h('div', {}, h('div', { class: 'meta' },
      h('span', {}, icon(p.source.kind === 'git' ? 'git' : 'folder'), h('b', {}, src)),
      p.cron ? h('span', {}, icon('clock'), p.cron, p.pollScm ? ' (poll git)' : '') : null,
      p.lastCommit ? h('span', {}, 'deployed ', h('b', {}, short(p.lastCommit)), p.liveBranch ? [' from ', h('b', { class: 'mono' }, p.liveBranch)] : null) : null),
    p.desc ? h('div', { class: 'desc' }, p.desc) : null),
    actions: actions }));
  if (p.liveBranch && p.source.kind === 'git') main.append(h('div', { class: 'callout warn' }, icon('branch'), h('div', { class: 'grow' },
    h('b', {}, 'Test deploy running from branch ', h('span', { class: 'mono' }, p.liveBranch), '. '),
    (p.liveBuild ? 'Build #' + p.liveBuild + ' deployed it once. ' : '') + 'The saved branch is still ', h('b', { class: 'mono' }, p.source.branch || 'main'),
    ': the next push, schedule or Deploy goes back to it. To keep ', h('span', { class: 'mono' }, p.liveBranch), ', change the branch in Configure.'),
    op ? h('div', { class: 'row-actions' }, h('button', { class: 'btn xs', type: 'button', onclick: () => deployFlow(p) }, icon('rocket'), 'Deploy ' + (p.source.branch || 'main') + ' now')) : null));
  if (p.disabled) main.append(h('div', { class: 'callout' }, icon('alert'), h('div', {}, 'This project is disabled: webhooks and schedules are ignored. Admins can still deploy manually after enabling it in Configure.')));
  if (sv && sv.outage) main.append(h('div', { class: 'callout bad' }, icon('server'), h('div', { class: 'grow' },
    h('b', {}, sv.name + ' is offline'), ' since ' + ago(sv.outage.since) + '. ' + sv.outage.reason + '. Deploys to it wait until it is back.')));
  if ((p.outages || []).length) main.append(h('div', { class: 'callout bad' }, icon('alert'), h('div', { class: 'grow' },
    h('b', {}, p.outages.length === 1 ? 'Service ' + p.outages[0].service + ' is down' : p.outages.length + ' services are down'), '. ',
    p.outages.map((o) => (p.outages.length > 1 ? o.service + ': ' : '') + o.reason + ' (since ' + ago(o.since) + ')').join(' · '),
    '. Dockup tells the alert channels that send on Server or service down, and again when it is back.')));
  if (p.watchNote && canP(p.id, 'admin')) main.append(h('div', { class: 'callout warn' }, icon('download'), h('div', {}, p.watchNote)));
  if (p.repoConfig && p.repoConfig.enabled && p.repoFile && p.repoFile.err) main.append(h('div', { class: 'callout warn' }, icon('file'), h('div', { class: 'grow' },
    h('b', {}, (p.repoFile.name || 'dockup.yml') + ' has a mistake. '), p.repoFile.err + '. Deploys fail until it is fixed in the repository' +
    (p.repoFile.triggers ? '; pushes still follow the trigger rules of the last good file.' : '.'))));
  waiting.forEach((b) => main.append(h('div', { class: 'callout warn approval-call' }, icon('shield'),
    h('div', { class: 'grow' }, h('b', {}, 'Build #' + b.number + ' is waiting for approval. '), askWhat(Object.assign({ project: p.name }, b)) + '. Requested by ' + (b.by || TRIGGER[b.trigger] || b.trigger) + ' ' + ago(b.queued) + ' · ' + leftTxt(b.approval && b.approval.expires) + '.'),
    h('div', { class: 'row-actions' }, h('a', { class: 'btn xs', href: '#/builds/' + b.id }, icon('terminal'), 'Details'), approveActs(Object.assign({ project: p.name }, b), p, () => route())))));
  const tabs = [['overview', 'Overview', 'grid'], ['stages', 'Stage view', 'columns'], ['history', 'Build control', 'history', builds.filter((b) => b.action !== 'poll').length],
    ['config', 'Configuration', 'box'], ['balancer', 'Load balancer', 'loadbalancer']];
  if (dfOn(p)) tabs.splice(4, 0, ['compose', 'Compose', 'compose']);
  if (p.source.kind === 'git') tabs.push(['previews', 'Previews', 'branch']);
  if (canP(p.id, 'admin')) tabs.push(['webhook', 'Webhook & API', 'webhook']);
  tab = tab || 'overview';
  const tabsEl = h('div', { class: 'tabs' }, tabs.map(([k, l, ic, n]) => h('a', { href: '#/projects/' + p.id + (k === 'overview' ? '' : '/' + k), class: tab === k ? 'on' : '' }, icon(ic), l, n !== undefined ? h('span', { class: 'count' }, n) : null)));
  main.append(tabsEl);
  // on a narrow screen the strip scrolls; bring the open tab into view
  requestAnimationFrame(() => { const on = tabsEl.querySelector('.on'); if (on && tabsEl.scrollWidth > tabsEl.clientWidth) tabsEl.scrollLeft = Math.max(0, on.offsetLeft - tabsEl.offsetLeft - 24); });
  const real = builds.filter((b) => b.action !== 'poll');
  if (tab === 'overview') main.append(projectOverview(p, real, lastOk, lastBad, finished));
  else if (tab === 'stages') main.append(stageView(real, { limit: 30 }));
  else if (tab === 'history') main.append(buildControl(p, real));
  else if (tab === 'config') main.append(projectConfig(p));
  else if (tab === 'webhook') main.append(webhookPanel(p));
  else if (tab === 'balancer') main.append(balancerPanel(p));
  else if (tab === 'compose') main.append(composePanel(p));
  else if (tab === 'previews') main.append(previewsPanel(p, allBuilds.filter((b) => b.preview)));
  every(5000, async () => {
    try {
      const nb = await api('GET', '/api/builds?project=' + id + '&limit=200');
      const sig = (arr) => arr.map((b) => b.id + b.status + (b.stages || []).length).join();
      if (sig(nb) !== sig(allBuilds)) route();
    } catch (e) { /* ignore */ }
  });
}

function projectOverview(p, builds, lastOk, lastBad, finished) {
  const recent = finished.slice(0, 12);
  const pass = recent.length ? Math.round(recent.filter((b) => b.status === 'success').length / recent.length * 100) : null;
  const durs = finished.filter((b) => b.status === 'success').slice(0, 20).map(buildDur).filter((x) => x !== null);
  const avg = durs.length ? durs.reduce((a, b) => a + b, 0) / durs.length : null;
  const buildLink = (b) => h('a', { href: '#/builds/' + b.id, title: 'Open build #' + b.number }, '#' + b.number);
  // a failure only colours the card while it is the latest outcome
  const brokenNow = lastBad && (!lastOk || new Date(lastBad.finished) > new Date(lastOk.finished));
  const health = pass === null ? null : pass;
  // adopted from a running stack and not deployed through Dockup yet
  const adopted = !isZero(p.adopted) && !builds.some((b) => b.action === 'deploy' || b.action === 'rollback')
    ? h('div', { class: 'callout info' }, icon('stacks'), h('div', {}, h('b', {}, 'Adopted ' + ago(p.adopted) + ' from the running stack ' + (p.stack || '') + '. '),
      'Its containers kept running as they were. The first deploy you start here runs the same compose project through Dockup, so check the settings (env file, profiles) before it.')) : null;
  return h('div', { class: 'stack' }, adopted,
    h('div', { class: 'grid g4' },
      kpi({ tone: lastOk ? 'ok' : 'info', ic: 'check', label: 'Last successful build', chip: lastOk && lastOk.commit ? short(lastOk.commit) : null,
        value: lastOk ? buildLink(lastOk) : '–',
        foot: lastOk ? 'Completed in ' + dur(buildDur(lastOk)) + ' · ' + ago(lastOk.finished) : 'No successful deploy yet' }),
      kpi({ tone: brokenNow ? 'bad' : 'ok', ic: 'alert', label: brokenNow ? 'Failing now' : 'Last failed build', chip: lastBad && lastBad.commit ? short(lastBad.commit) : null,
        value: lastBad ? buildLink(lastBad) : '–',
        foot: lastBad ? (brokenNow ? (lastBad.reason ? lastBad.reason.slice(0, 70) : 'failed') : 'Fixed since · ' + ago(lastBad.finished)) : 'Never failed' }),
      kpi({ tone: rateTone(health, 90, 60) || 'info', ic: 'activity', label: 'Stack health', value: health === null ? '–' : health + '%',
        foot: recent.length ? recent.filter((b) => b.status === 'success').length + ' of the last ' + recent.length + ' builds passed' : 'No builds yet' }),
      kpi({ ic: 'clock', label: 'Average duration', value: avg === null ? '–' : dur(avg),
        foot: durs.length > 1 && avg ? (Math.abs(durs[0] - avg) < 1000 ? 'Last run on par' : durs[0] < avg ? 'Last run ' + dur(avg - durs[0]) + ' faster' : 'Last run ' + dur(durs[0] - avg) + ' slower') : 'Successful builds only' })),
    stageView(builds, { limit: 8 }));
}

// buildControl: every build of the project, with what an operator can do
// about each one (open its console, re-run, roll back to it).
function buildControl(p, builds) {
  const done = builds.filter((b) => b.status === 'success' || b.status === 'failed');
  const ok = done.filter((b) => b.status === 'success').length;
  const live = builds.filter(isLive).length;
  return h('div', { class: 'card' },
    h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('history'), 'Build control'),
      h('div', { class: 'sub' }, builds.length ? builds.length + ' builds · ' + ok + ' passed · ' + (done.length - ok) + ' failed' + (live ? ' · ' + live + ' active' : '') : 'No builds yet')),
      h('a', { class: 'btn sm', href: '#/projects/' + p.id + '/stages' }, icon('columns'), 'Stage view')),
    h('div', { class: 'bc-body' }, historyTable(builds, p)));
}

// refName shows refs/heads/main as main and refs/tags/v1 as tag v1.
const refName = (r) => (r || '').startsWith('refs/tags/') ? 'tag ' + r.slice(10) : (r || '').replace(/^refs\/heads\//, '') || 'push';

// projectConfig: the project's settings, read-only, grouped the way the
// editor groups them. Non-admins get the redacted view the API sends.
function projectConfig(p) {
  const row = (k, v, mono) => [h('dt', {}, k), h('dd', { class: mono ? 'mono' : '' }, v === '' || v === null || v === undefined ? '–' : v)];
  const card = (ic, title, rows, sec) => h('div', { class: 'card cfg-card' },
    h('div', { class: 'cfg-card-h' }, h('h2', {}, icon(ic), title), canP(p.id, 'admin') ? h('a', { class: 'btn xs ghost', href: '#/projects/' + p.id + '/edit' + (sec ? '?sec=' + sec : '') }, icon('edit'), 'Edit') : null),
    h('dl', { class: 'cfg-dl' }, rows));
  const s = p.source || {};
  const params = p.params || [];
  const files = p.files || [];
  // deploy chain: the projects this one deploys after, and the ones after it
  const chainRows = (p) => {
    const all = summary ? summary.projects : [];
    const link = (x) => h('a', { href: '#/projects/' + x.id }, x.name);
    const join = (xs) => xs.flatMap((x, i) => i ? [', ', link(x)] : [link(x)]);
    const before = (p.after || []).map((id) => all.find((x) => x.id === id)).filter(Boolean);
    const after = all.filter((x) => (x.after || []).includes(p.id));
    const hid = p.afterHidden ? (before.length ? ' and ' : '') + p.afterHidden + ' hidden project' + (p.afterHidden > 1 ? 's' : '') : '';
    return [before.length || hid ? row('Deploys after', h('span', {}, join(before), hid)) : row('Deploys after', 'no other project'),
      after.length ? row('Then deploys', h('span', {}, join(after))) : null];
  };
  const et = effTrig(p);
  const rf = p.repoFile, rc = p.repoConfig || {};
  const skips = p.skips || [];
  return h('div', { class: 'stack' },
    h('div', { class: 'grid g3 cfg-grid' },
      card('git', 'Source', [row('Type', s.kind === 'git' ? 'Git repository' : 'Path on the server'),
        s.kind === 'git' ? [row('Repository', s.repo, true), row('Branch', s.branch, true), row('Access', s.installation ? 'GitHub App' : s.credentialId ? 'Stored credential' : 'Public / none'),
          row('Checkout folder', s.checkoutDir || 'default', true)] : row('Path', s.path, true),
        dfOn(p) ? [row('Deploys with', 'Dockerfile only'), row('Dockerfile', dfPath(p.dockerfile), true),
          row('Ports', p.dockerfile.port ? (p.dockerfile.publish || p.dockerfile.port) + ' → ' + p.dockerfile.port : 'none published', true),
          row('Compose file', h('a', { href: '#/projects/' + p.id + '/compose' }, p.dockerfile.compose ? 'edited by hand' : 'written by Dockup'))]
          : [row('Compose file', s.composeFile || 'auto-detected', true),
            (s.moreCompose || []).length ? row('Also layered', s.moreCompose.join(', '), true) : null,
            s.projectDir ? row('Project folder', s.projectDir, true) : null],
        row('Compose project', p.stack || '–', true),
        isZero(p.adopted) ? null : row('Adopted', 'from the running stack, ' + ago(p.adopted))], 'source'),
      card('server', 'Runtime', [row('Server', (summary && (summary.servers.find((x) => x.id === p.serverId) || {}).name) || p.serverId, true),
        row('Env file', p.envFile || 'none', true), row('Inline env', p.hasEnv ? 'encrypted' : 'none'),
        row('Required files', files.length ? files.map((x) => './' + x.dest).join(', ') : 'none', true),
        row('Profiles', p.profiles || 'none', true), row('Build options', [p.pull ? 'pull images' : null, p.noCache ? 'no cache' : null].filter(Boolean).join(' · ') || 'default')], 'env'),
      card('shield', 'Checks & hooks', [row('Health check', p.healthUrl || 'off', true), row('Health timeout', p.healthUrl ? (p.healthSecs || 60) + 's' : '–'),
        row('Auto rollback', p.noAutoRollback ? 'off' : p.healthUrl && (p.source || {}).kind === 'git' ? 'on' : 'on, needs a health check and a git source'), row('Deploy timeout', (p.timeoutMins || 30) + ' min'),
        row('Pre-deploy', p.preCmd ? (p.preCmd === '(hidden)' ? 'set' : p.preCmd) : 'none', true), row('Post-deploy', p.postCmd ? (p.postCmd === '(hidden)' ? 'set' : p.postCmd) : 'none', true)], 'steps'),
      card('clock', 'Triggers', [row('Push / webhook', s.kind === 'git' ? 'on ' + trigDesc(et.t, s.branch || 'main') + (et.file ? ' (dockup.yml)' : '') : 'manual or API'),
        s.kind === 'git' ? row('Changed paths', pathDesc(et.t) + (et.file && et.t && (et.t.paths || et.t.ignore) ? ' (dockup.yml)' : '')) : null,
        row('Schedule', p.cron ? p.cron + (p.pollScm ? ' (only if the branch changed)' : '') : 'none', !!p.cron),
        chainRows(p),
        row('State', p.disabled ? 'disabled: webhooks and schedules are ignored' : 'enabled'),
        row('Approval', p.requireApproval ? 'required · expires after ' + (p.approvalHours || 24) + 'h' + (p.selfApprove ? ' · self-approval allowed' : ' · by another admin') : 'not required')], 'triggers'),
      card('alert', 'Notifications & retention', [row('Alert channels', (p.alerts || []).length ? p.alerts.map((a) => (ALERT_KINDS[a.kind] || {}).t + (a.enabled ? '' : ' (paused)')).join(', ') : 'none'),
        row('Webhooks', (p.notifyUrls || []).length ? p.notifyUrls.length + ' webhook' + (p.notifyUrls.length > 1 ? 's' : '') + ' · ' + p.notifyOn : (canP(p.id, 'admin') ? 'off' : 'hidden')),
        row('Keep', (p.keep || 50) + ' builds')], 'alerts'),
      card('sliders', 'Build parameters', params.length ? params.map((d) => row(d.name, d.choices ? 'one of ' + d.choices : d.secret ? '•••• (secret)' : 'default ' + (d.default || '""'), true))
        : [h('dd', { class: 'faint', style: { gridColumn: '1 / -1', textAlign: 'left' } }, 'No parameters. Builds run with the project env only.')], 'env'),
      card('file', '.dockup/dockup.yml', [row('Read from the source', rc.enabled ? 'yes' + (rc.hooks ? ', hooks allowed' : ', hooks not allowed') : 'no: only the settings here apply'),
        canP(p.id, 'admin') ? row('Template', h('a', { href: '/api/projects/' + p.id + '/template?download=1', download: '' }, icon('download'), 'Download this project as a file')) : null,
        rc.enabled ? row('Last read', rf ? (rf.name || 'no file in the source') + ' · build #' + rf.build + (rf.commit ? ' · ' + short(rf.commit) : '') + ' · ' + ago(rf.read) : 'not yet: the next deploy reads it') : null,
        rc.enabled && rf && rf.err ? row('Mistake', h('span', { class: 'badc' }, rf.err)) : null,
        rc.enabled && rf && (rf.applied || []).length ? row('It sets', rf.applied.join(', ')) : null,
        rc.enabled && rf && (rf.ignored || []).length ? row('Ignored', rf.ignored.join('; ')) : null,
        rc.enabled && rf && rf.text ? h('details', { style: { gridColumn: '1 / -1' } }, h('summary', { class: 'hint', style: { cursor: 'pointer' } }, 'Show the file'),
          h('pre', { class: 'mono', style: { whiteSpace: 'pre-wrap', fontSize: '12px', margin: '6px 0 0' } }, rf.text)) : null], 'source'),
      card('skipped', 'Skipped pushes', skips.length ? skips.slice(0, 6).map((x) => row(ago(x.time), refName(x.ref) + ': ' + x.reason))
        : [h('dd', { class: 'faint', style: { gridColumn: '1 / -1', textAlign: 'left' } }, 'None. Pushes the trigger rules turn away are listed here with the reason.')], 'triggers')));
}

// stageView is the Jenkins-style pipeline grid: one row per build (newest
// first), one column per stage, with the average time of each stage on top.
// Cells are tinted by outcome; a successful stage gets a deeper green the
// longer it took compared with its average, so slow steps stand out.
function stageView(builds, o) {
  o = o || {};
  let mode = o.mode || 'deploys';
  const card = h('div', { class: 'card sv-card' });
  const isDeploy = (b) => b.action === 'deploy' || b.action === 'rollback';
  const hasOther = builds.some((b) => b.stages && b.stages.length && !isDeploy(b));
  const hm = (t) => new Date(t).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });
  const md = (t) => new Date(t).toLocaleDateString(undefined, { month: 'short', day: '2-digit' });
  const draw = () => {
    const pool = builds.filter((b) => b.stages && b.stages.length && (mode === 'all' || isDeploy(b)));
    const rows = pool.slice(0, o.limit || 25);
    const names = STAGE_ORDER.filter((n) => rows.some((b) => b.stages.some((x) => x.name === n)));
    // averages from successful stages only: a failed stage stops early
    const avg = {};
    for (const n of names) {
      const ds = pool.slice(0, 30).flatMap((b) => b.stages.filter((x) => x.name === n && x.status === 'success')).map(stageDur).filter((d) => d >= 0);
      avg[n] = ds.length ? ds.reduce((a, b) => a + b, 0) / ds.length : null;
    }
    const full = pool.filter((b) => b.status === 'success').slice(0, 30).map(buildDur).filter((d) => d !== null);
    const fullAvg = full.length ? full.reduce((a, b) => a + b, 0) / full.length : null;
    const maxAvg = Math.max(1, ...names.map((n) => avg[n] || 0));
    const seg = hasOther ? h('div', { class: 'seg' }, [['deploys', 'Deploys'], ['all', 'All actions']].map(([k, l]) =>
      h('button', { type: 'button', class: mode === k ? 'on' : '', onclick: () => { mode = k; draw(); } }, l))) : null;
    const headH = h('div', { class: 'card-h' },
      h('div', {}, h('h2', {}, icon('columns'), 'Stage view'),
        h('div', { class: 'sub' }, rows.length ? 'Last ' + rows.length + ' ' + (mode === 'all' ? 'builds' : 'deploys') + (fullAvg !== null ? ' · average full run ' + dur(fullAvg) : '') : 'Nothing to show yet')),
      h('div', { class: 'flex', style: { gap: '14px' } },
        h('div', { class: 'legend' }, h('span', {}, h('i', { style: { background: 'var(--c-ok)' } }), 'Passed'), h('span', {}, h('i', { style: { background: 'var(--c-bad)' } }), 'Failed'),
          h('span', {}, h('i', { style: { background: 'var(--c-info)' } }), 'Running'), h('span', {}, h('i', { class: 'sv-none-i' }), 'Not reached')), seg));
    if (!rows.length) {
      clear(card).append(headH, h('div', { class: 'card-b' }, emptyState('columns', mode === 'all' ? 'No stage data yet' : 'No deploys yet',
        mode === 'all' ? 'Stages appear for builds run by Dockup 0.2 or later.' : 'Deploy this project to see its pipeline here.')));
      return;
    }
    const grid = h('div', { class: 'sv-grid', style: { '--n': names.length } });
    grid.append(h('div', { class: 'sv-corner' }, h('span', {}, 'Average stage times'), fullAvg !== null ? h('b', {}, 'Full run ~' + dur(fullAvg)) : null));
    for (const n of names) {
      grid.append(h('div', { class: 'sv-head' }, h('div', { class: 'sv-name' }, STAGE_LABEL[n] || n),
        h('div', { class: 'sv-avg' }, avg[n] === null ? '–' : dur(avg[n])),
        h('i', { class: 'sv-avg-bar', style: { width: avg[n] ? Math.max(6, avg[n] / maxAvg * 100) + '%' : '0' } })));
    }
    rows.forEach((b, i) => {
      const prev = rows[i + 1];
      const bad = b.status === 'failed';
      const tone = { success: 'ok', failed: 'bad', running: 'run', queued: 'run' }[b.status] || 'mute';
      grid.append(h('a', { class: 'sv-build' + (bad ? ' row-bad' : ''), href: '#/builds/' + b.id, title: b.status + (b.reason ? ': ' + b.reason : '') },
        h('span', { class: 'sv-num ' + tone }, '#' + b.number),
        h('span', { class: 'sv-when' }, h('b', {}, md(b.queued)), hm(b.queued)),
        (() => {
          const ci = changesInfo(b.changes);
          if (ci) return h('span', { class: 'sv-chg', title: changesTitle(b.changes, ci) }, b.action === 'rollback' ? h('b', {}, 'rollback') : null,
            short(b.commit), h('span', { class: 'sv-cc ' + ci.tone }, ci.chip), b.branch ? h('span', { class: 'sv-br', title: 'One-off deploy of branch ' + b.branch }, b.branch) : null);
          return h('span', { class: 'sv-chg' }, !isDeploy(b) ? h('b', {}, b.action) : null, b.branch ? h('span', { class: 'sv-br', title: 'One-off deploy of branch ' + b.branch }, b.branch) : null,
            b.commit ? (prev && prev.commit === b.commit ? 'No changes' : short(b.commit)) : (b.by || TRIGGER[b.trigger] || b.trigger));
        })()));
      for (const n of names) {
        const st = b.stages.find((x) => x.name === n);
        if (!st) { grid.append(h('div', { class: 'sv-cell none' + (bad ? ' row-bad' : '') })); continue; }
        const d = stageDur(st);
        const cls = st.status === 'success' ? 'ok' : st.status === 'failed' ? 'failed' : st.status === 'running' ? 'running' : st.status === 'cancelled' ? 'cancelled' : 'none';
        // 1x the average or less: light; 2x or more: deepest
        const r = avg[n] ? Math.min(1, Math.max(0, (d / avg[n] - 1))) : 0;
        grid.append(h('a', { class: 'sv-cell ' + cls + (bad ? ' row-bad' : ''), href: '#/builds/' + b.id, style: { '--k': (14 + r * 22).toFixed(0) + '%' },
          title: (STAGE_LABEL[n] || n) + ' · ' + st.status + ' · ' + dur(d) + (avg[n] ? ' (avg ' + dur(avg[n]) + ')' : '') },
          h('span', { class: 'sv-d' }, st.status === 'running' ? [icon('loader', 'spin'), ' ', dur(d)] : dur(d)),
          cls === 'failed' ? h('span', { class: 'sv-tag' }, 'failed') : cls === 'cancelled' ? h('span', { class: 'sv-tag' }, 'cancelled') : r >= 0.5 && cls === 'ok' ? h('span', { class: 'sv-tag' }, 'slow') : null));
      }
    });
    clear(card).append(headH, h('div', { class: 'sv-scroll' }, grid));
  };
  draw();
  return card;
}

function historyTable(builds, p) {
  if (!builds.length) return h('div', { class: 'tbl-wrap' }, emptyState('history', 'No builds yet', 'Deploy this project to start its history.'));
  const isGit = p && p.source && p.source.kind === 'git';
  const live = p && p.lastCommit ? builds.find((b) => b.status === 'success' && b.commit === p.lastCommit && (b.action === 'deploy' || b.action === 'rollback')) : null;
  return h('div', { class: 'tbl-wrap' }, h('table', {},
    h('thead', {}, h('tr', {}, h('th', {}, 'Build'), h('th', {}, 'Status'), h('th', {}, 'Action'), h('th', {}, 'Commit'), h('th', {}, 'Triggered by'), h('th', {}, 'Server'), h('th', {}, 'Duration'), h('th', {}, 'Started'), h('th', { class: 'num' }, ''))),
    h('tbody', {}, builds.map((b) => {
      const acts = [h('a', { class: 'btn xs', href: '#/builds/' + b.id }, icon('terminal'), 'Console')];
      if (isGit && canP(p.id, 'operator') && b.status === 'success' && b.commit && !p.disabled && b.commit !== p.lastCommit) {
        acts.push(h('button', { class: 'btn xs', type: 'button', title: 'Redeploy commit ' + short(b.commit), onclick: async () => {
          if (!(await confirmDialog('Roll back ' + p.name + '?', 'Deploys commit ' + short(b.commit) + ' (build #' + b.number + (b.branch ? ', branch ' + b.branch : '') + ') again. The saved branch is not changed; the next normal deploy returns to its head.', { ok: 'Roll back' }))) return;
          try { const nb = await trigger(p.id, 'rollback', null, b.commit); go('#/builds/' + nb.id); } catch (e) { fail(e); }
        } }, icon('rollback'), 'Rollback here'));
      }
      return h('tr', {},
        h('td', {}, h('a', { class: 'm ' + stc(b.status), href: '#/builds/' + b.id, style: { fontWeight: 600 } }, '#' + b.number)),
        h('td', {}, badge(b.status)), h('td', { class: 'm' }, b.action),
        h('td', { class: 'm' }, b.commit ? short(b.commit) : h('span', { class: 'faint' }, '–'), live && b.id === live.id ? h('span', { class: 'badge ok', style: { marginLeft: '6px' }, title: 'Currently deployed commit' }, 'live') : null,
          b.branch ? h('span', { style: { marginLeft: '6px' } }, branchTag(b)) : null, b.tag ? h('span', { style: { marginLeft: '6px' } }, tagTag(b)) : null),
        h('td', { class: 'nowrap' }, h('span', { class: 'm' }, TRIGGER[b.trigger] || b.trigger), b.by ? h('span', { class: 'faint' }, ' · ' + b.by) : null),
        h('td', {}, h('span', { class: 'tag' }, b.server || '?')),
        h('td', { class: 'm nowrap' }, buildDur(b) === null ? '–' : dur(buildDur(b))),
        h('td', { class: 'm mute nowrap', title: fmtDate(b.queued) }, ago(b.queued)),
        h('td', { class: 'num' }, h('div', { class: 'row-actions', style: { justifyContent: 'flex-end' } }, acts)));
    }))));
}

function webhookPanel(p) {
  const tokUrl = p.webhookUrl + '?token=' + p.webhook;
  const curl = `curl -X POST -H "Authorization: Bearer dk_YOUR_TOKEN" -H "Content-Type: application/json" \\\n  -d '{"action":"deploy"}' ${location.origin}/api/projects/${p.id}/builds`;
  return h('div', { class: 'grid g2', style: { alignItems: 'start' } },
    h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('webhook'), 'Git webhook'), h('div', { class: 'sub' }, 'Deploys on ' + trigDesc(effTrig(p).t, p.source.branch || 'main') + (effTrig(p).t && ((effTrig(p).t.paths || []).length || (effTrig(p).t.ignore || []).length) ? ', within the path rules' : '') + '.'))),
      h('div', { class: 'card-b stack' },
        h('label', { class: 'f' }, 'Payload URL', h('div', { class: 'code-box' }, h('code', {}, p.webhookUrl), copyBtn(p.webhookUrl, 'Webhook URL'))),
        h('label', { class: 'f' }, 'Secret', h('div', { class: 'code-box' }, h('code', {}, '•'.repeat(16)), copyBtn(p.webhook, 'Webhook secret'))),
        h('div', { class: 'hint' }, h('b', {}, 'GitHub / Gitea: '), 'content type application/json, secret = the value above (HMAC-SHA256 is verified). ',
          h('b', {}, 'GitLab: '), 'put the secret in “Secret token”.'),
        h('details', {}, h('summary', { class: 'hint', style: { cursor: 'pointer' } }, 'Other tools (secret in the URL, less secure)'),
          h('div', { class: 'code-box mt8' }, h('code', {}, p.webhookUrl + '?token=••••'), copyBtn(tokUrl, 'URL'))),
        h('div', {}, h('button', { class: 'btn sm danger', type: 'button', onclick: async () => {
          if (!(await confirmDialog('Regenerate webhook secret?', 'Existing webhooks stop working until you update them with the new secret.', { danger: true, ok: 'Regenerate' }))) return;
          try { const full = await api('GET', '/api/projects/' + p.id); await api('PUT', '/api/projects/' + p.id, Object.assign(projectInput(full), { regenWebhook: true })); toast('New webhook secret generated'); route(); } catch (e) { fail(e); }
        } }, icon('refresh'), 'Regenerate secret')))),
    h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('terminal'), 'API trigger'), h('div', { class: 'sub' }, 'Use a personal API token from Account → API tokens.'))),
      h('div', { class: 'card-b stack' }, h('pre', { class: 'code' }, curl), h('div', {}, copyBtn(curl, 'Command')),
        h('div', { class: 'hint' }, 'Actions: deploy, restart, pull, stop, down, rollback (with "commit"). Parameters: "params": {"NAME": "value"}.'))));
}

// =====================================================================
//  builds list & build console
// =====================================================================
// Builds & Logs: every build, grouped by day, project, server or status.
// Each group is a collapsible card with its own pass/fail summary; the
// column a group is keyed on is left out of its table.
const BUILD_GROUPS = [['day', 'Day', 'clock'], ['project', 'Project', 'folder'], ['server', 'Server', 'server'], ['status', 'Status', 'activity'], ['none', 'None', 'list']];
const STATUS_ORDER = ['running', 'awaiting', 'queued', 'failed', 'success', 'cancelled'];
let buildsGroup = (() => { try { return localStorage.getItem('dockup-builds-group') || 'day'; } catch (e) { return 'day'; } })();
const buildsClosed = new Set(), buildsOpenAll = new Set();
async function logsBuilds(main) {
  let status = new URLSearchParams(location.hash.split('?')[1] || '').get('status') || '', project = '', q = '';
  const slot = h('div', { class: 'bg-wrap' }, skeleton('rows'));
  const pSel = h('select', { class: 'inp', onchange: () => { project = pSel.value; load(); } }, h('option', { value: '' }, 'All projects'));
  const search = h('input', { class: 'inp flt', style: { width: '260px' }, placeholder: 'Search project, commit, person…', oninput: () => { q = search.value.trim().toLowerCase(); draw(); } });
  const chips = h('div', { class: 'pc-chips' });
  const groupSeg = h('div', { class: 'seg bg-seg' });
  const setStatus = (v) => {
    status = v; draw();
    // keep the address (and the sidebar's Running / Failed item) in step
    history.replaceState(null, '', '#/logs/builds' + (status ? '?status=' + status : '')); lastHash = location.hash; refreshNav();
  };
  main.append(h('div', { class: 'bg-bar' }, h('div', { class: 'filters' }, search, pSel), h('div', { class: 'flex', style: { gap: '8px' } }, h('span', { class: 'faint', style: { fontSize: '12px' } }, 'Group by'), groupSeg)),
    chips, slot);
  if (summary) refreshSummary(); else await refreshSummary();
  refreshNav();
  (summary ? summary.projects : []).slice().sort((a, b) => a.name.localeCompare(b.name)).forEach((p) => pSel.append(h('option', { value: p.id }, p.name)));
  let builds = [];
  const dayKey = (t) => { const d = new Date(t); return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0'); };
  const dayLabel = (k) => {
    const today = dayKey(Date.now()), yest = dayKey(Date.now() - 864e5);
    if (k === today) return 'Today';
    if (k === yest) return 'Yesterday';
    const [y, m, d] = k.split('-').map(Number);
    return new Date(y, m - 1, d).toLocaleDateString(undefined, { weekday: 'long', month: 'short', day: 'numeric', year: y === new Date().getFullYear() ? undefined : 'numeric' });
  };
  const keyOf = (b) => buildsGroup === 'day' ? dayKey(b.queued) : buildsGroup === 'project' ? (b.project || '?') : buildsGroup === 'server' ? (b.server || '?') : buildsGroup === 'status' ? b.status : 'all';
  const labelOf = (k) => buildsGroup === 'day' ? dayLabel(k) : buildsGroup === 'status' ? ({ success: 'Passed', failed: 'Failed', running: 'Running', queued: 'Queued', awaiting: 'Awaiting approval', cancelled: 'Cancelled' }[k] || k) : k;
  const table = (list) => {
    const showP = buildsGroup !== 'project', showS = buildsGroup !== 'server', showSt = buildsGroup !== 'status';
    return h('table', { class: 'bl-table' },
      h('thead', {}, h('tr', {}, h('th', {}, ''), showP ? h('th', {}, 'Project') : null, h('th', {}, 'Build'), h('th', {}, 'Action'), showSt ? h('th', {}, 'Status') : null,
        h('th', {}, 'Trigger'), showS ? h('th', {}, 'Server') : null, h('th', {}, 'Commit'), h('th', {}, 'Duration'), h('th', {}, buildsGroup === 'day' ? 'Time' : 'Queued'))),
      // the bl-* classes let a phone lay each row out as a two-line card
      h('tbody', {}, list.map((b) => h('tr', { class: 'bg-row', onclick: (e) => { if (e.target.tagName !== 'A') go('#/builds/' + b.id); } },
        h('td', { class: 'c bl-dot' }, dot(b.status)), showP ? h('td', { class: 'bl-proj' }, h('a', { class: 'cell-title with-logo', href: '#/projects/' + b.projectId }, logoOf(b.projectId) ? projIcon(logoOf(b.projectId), 'xs') : null, b.project || '?')) : null,
        h('td', { class: 'bl-no' }, h('a', { class: 'm ' + stc(b.status), href: '#/builds/' + b.id, style: { fontWeight: 600 } }, '#' + b.number)),
        h('td', { class: 'm bl-act' }, b.action, b.preview ? [' ', prTag(b)] : null), showSt ? h('td', { class: 'bl-st' }, badge(b.status)) : null,
        h('td', { class: 'bl-trig' }, h('span', { class: 'm' }, TRIGGER[b.trigger] || b.trigger), b.by ? h('span', { class: 'faint' }, ' · ' + b.by) : null),
        showS ? h('td', { class: 'bl-srv' }, h('span', { class: 'tag' }, b.server || '?')) : null, h('td', { class: 'm bl-commit' }, short(b.commit) || h('span', { class: 'faint' }, '–')),
        h('td', { class: 'm bl-dur' }, buildDur(b) === null ? '–' : dur(buildDur(b))),
        h('td', { class: 'm mute bl-time', title: fmtDate(b.queued) }, buildsGroup === 'day' ? new Date(b.queued).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' }) : ago(b.queued))))));
  };
  const draw = () => {
    const matchQ = (b) => !q || [b.project, b.commit, b.by, b.server, b.action, '#' + b.number].some((v) => (v || '').toLowerCase().includes(q));
    const base = builds.filter(matchQ);
    const count = (st) => base.filter((b) => !st || b.status === st).length;
    clear(chips).append([['', 'All'], ['running', 'Running'], ['awaiting', 'Awaiting approval'], ['failed', 'Failed'], ['success', 'Passed'], ['cancelled', 'Cancelled']].filter(([v]) => v !== 'awaiting' || status === v || count(v)).map(([v, l]) =>
      h('button', { type: 'button', class: 'pc-chip' + (status === v ? ' on' : ''), onclick: () => setStatus(v) },
        v ? h('span', { class: 'dot sm ' + ({ running: 'run', failed: 'bad', success: 'ok', awaiting: 'warn' }[v] || '') }) : null, l, h('span', {}, count(v)))));
    clear(groupSeg).append(BUILD_GROUPS.map(([k, l, ic]) => h('button', { type: 'button', class: buildsGroup === k ? 'on' : '',
      onclick: () => { buildsGroup = k; try { localStorage.setItem('dockup-builds-group', k); } catch (e) { /* not kept */ } draw(); } }, icon(ic), l)));
    const list = base.filter((b) => !status || b.status === status);
    if (!list.length) { clear(slot).append(h('div', { class: 'card' }, emptyState('terminal', 'No builds', status || project || q ? 'Nothing matches the filters.' : 'Deploy a project to see builds here.'))); return; }
    if (buildsGroup === 'none') { clear(slot).append(h('div', { class: 'tbl-wrap' }, table(list))); return; }
    const groups = new Map();
    for (const b of list) { const k = keyOf(b); if (!groups.has(k)) groups.set(k, []); groups.get(k).push(b); }
    let keys = [...groups.keys()];
    if (buildsGroup === 'day') keys.sort().reverse();
    else if (buildsGroup === 'status') keys.sort((a, b) => STATUS_ORDER.indexOf(a) - STATUS_ORDER.indexOf(b));
    else keys.sort((a, b) => new Date(groups.get(b)[0].queued) - new Date(groups.get(a)[0].queued)); // most recent activity first
    clear(slot).append(keys.map((k) => {
      const g = groups.get(k), id = buildsGroup + ':' + k;
      const ok = g.filter((b) => b.status === 'success').length, bad = g.filter((b) => b.status === 'failed').length, live = g.filter(isLive).length;
      const done = ok + bad;
      const total = g.reduce((a, b) => a + (buildDur(b) || 0), 0);
      const closed = buildsClosed.has(id);
      const card = h('div', { class: 'card bg-card' + (closed ? ' closed' : '') + (g[0].status === 'failed' && buildsGroup !== 'status' ? ' has-bad' : '') });
      const head = h('button', { type: 'button', class: 'bg-head', 'aria-expanded': closed ? 'false' : 'true', onclick: () => {
        const now = !card.classList.contains('closed');
        card.classList.toggle('closed', now); head.setAttribute('aria-expanded', now ? 'false' : 'true');
        if (now) buildsClosed.add(id); else buildsClosed.delete(id);
      } },
        icon('down', 'bg-chev'),
        h('span', { class: 'bg-title' }, buildsGroup === 'status' ? h('span', { class: 'dot ' + ({ running: 'run pulse', failed: 'bad', success: 'ok', queued: 'warn', awaiting: 'warn' }[k] || '') }) : buildsGroup === 'day' ? null : icon(buildsGroup === 'project' ? 'folder' : 'server'),
          h('b', {}, labelOf(k)), h('span', { class: 'bg-n' }, g.length + (g.length === 1 ? ' build' : ' builds'))),
        h('span', { class: 'bg-stats' },
          live ? h('span', { class: 'badge run' }, live + ' active') : null,
          ok ? h('span', { class: 'badge ok' }, ok + ' passed') : null, bad ? h('span', { class: 'badge bad' }, bad + ' failed') : null,
          done ? h('span', { class: 'bg-bar-m', title: Math.round(ok / done * 100) + '% passed' }, h('i', { style: { width: (ok / done * 100) + '%' } })) : null,
          total ? h('span', { class: 'm faint' }, dur(total)) : null));
      // long groups show their latest 8 until you ask for the rest
      const all = buildsOpenAll.has(id), cut = !all && g.length > 8;
      card.append(head, h('div', { class: 'bg-body' }, h('div', { class: 'bg-in' }, table(cut ? g.slice(0, 8) : g),
        g.length > 8 ? h('button', { type: 'button', class: 'bg-more', onclick: () => { if (all) buildsOpenAll.delete(id); else buildsOpenAll.add(id); draw(); } },
          all ? 'Show the latest 8' : 'Show all ' + g.length + ' builds', icon(all ? 'down' : 'right')) : null)));
      return card;
    }));
  };
  const load = async () => { try { builds = await api('GET', '/api/builds?limit=300' + (project ? '&project=' + project : '')); draw(); } catch (e) { fail(e); } };
  const seen = cached('/api/builds?limit=300'); // draw the last list at once, then refresh
  if (seen) { builds = seen; draw(); settleShell(); }
  await load();
  every(4000, load);
}

// =====================================================================
//  activity & logs
// =====================================================================
// One page with a section per kind of record: what is live now, every
// build with its console, sync runs, offline and skipped events, and (for
// admins) the audit trail. Each section has its own address under #/logs.
const LOG_TABS = [['live', 'Live now', 'activity'], ['builds', 'Build logs', 'terminal'], ['syncs', 'Sync runs', 'refresh'], ['events', 'Offline & skipped', 'alerts'], ['audit', 'Audit trail', 'list']];
const logTabOn = ([k]) => (k !== 'syncs' || !(boot.user && boot.user.limited)) && (k !== 'audit' || can('admin'));
const LOG_ABOUT = {
  live: 'What is running now, what waits for approval, what is down and what just shipped. Updates live.',
  builds: 'Every deployment, restart and rollback with its console output.',
  syncs: 'Every sync run, newest first, with its result and its log.',
  events: 'Servers and services that went offline, and pushes that trigger rules did not deploy.',
  audit: 'Who did what, when and from where. Keeps the latest 5,000 events.',
};
async function pageLogs(tab) {
  let t = LOG_TABS.find((x) => x[0] === (tab || 'live'));
  if (!t || !logTabOn(t)) t = LOG_TABS[0];
  const main = shell('logs');
  main.classList.add('gap-page');
  const acts = h('div', { class: 'flex', style: { gap: '8px' } });
  const n = {};
  const tabsEl = h('div', { class: 'tabs lg-tabs' }, LOG_TABS.filter(logTabOn).map(([k, l, ic]) => {
    n[k] = h('span', { class: 'count hidden' });
    return h('a', { href: '#/logs' + (k === 'live' ? '' : '/' + k), class: t[0] === k ? 'on' : '' }, icon(ic), l, n[k]);
  }));
  const body = h('div', { class: 'lg-body' });
  main.append(pageHeader([{ label: 'activity & logs' }, { label: t[1].toLowerCase() }], 'Activity & Logs', { sub: LOG_ABOUT[t[0]], actions: [acts] }), tabsEl, body);
  // the tabs count what needs a look: live work, running syncs, things down now
  const counts = (syncsRunning) => {
    if (!summary) return;
    const st = summary.stats, down = (summary.outages || []).filter((o) => isZero(o.until)).length;
    const set = (k, v, tone) => { if (!n[k]) return; n[k].textContent = v; n[k].className = 'count' + (v ? (tone ? ' ' + tone : '') : ' hidden'); };
    set('live', st.running + st.queued + st.awaiting + down, st.awaiting || down ? 'warn' : 'run');
    set('events', down, 'bad');
    if (syncsRunning !== undefined) set('syncs', syncsRunning, 'run');
  };
  const ctx = { acts, counts };
  await ({ live: logsLive, builds: logsBuilds, syncs: logsSyncs, events: logsEvents, audit: logsAudit })[t[0]](body, ctx);
  counts();
  every(5000, () => counts());
}

// a running or queued sync run, for Live now
function syncQueueCard(list) {
  const live = list.filter((x) => x.running && x.last);
  const rows = live.map((x) => h('div', { class: 'row-item' },
    h('span', { class: 'dot ' + (x.last.status === 'running' ? 'run pulse' : 'warn') }),
    h('a', { class: 'ri-main', href: '#/sync/' + x.id }, h('div', { class: 'ri-t' }, h('b', {}, x.name), h('span', { class: 'm faint' }, '#' + x.last.number)),
      h('div', { class: 'ri-s' }, (x.last.status === 'running' ? 'Running' : 'Waiting') + ' · ' + (SYNC_TRIG[x.last.trigger] || x.last.trigger) + ' · ' + ago(x.last.queued))),
    h('button', { class: 'btn xs', type: 'button', onclick: () => syncLogModal(x, x.last) }, icon('terminal'), 'Live log')));
  return dashCard('Sync runs', 'refresh', live.length ? live.length + ' running' : 'idle', live.length ? 'run' : 'mute', rows,
    ['check', 'No sync running', 'Runs by hand, on push and on a schedule show up here live.'], h('a', { href: '#/logs/syncs' }, 'All sync runs →'));
}

async function logsLive(body, ctx) {
  const syncsOn = !(boot.user && boot.user.limited);
  const slot = h('div', { class: 'grid g2 dash-row' }, skeleton('cards', 2));
  body.append(slot);
  let syncs = [];
  const draw = () => {
    if (!summary) return;
    const d = summary, cards = [];
    if ((d.approvals || []).length) cards.push(approvalsCard(d, async () => { await refreshSummary(); refreshNav(); draw(); }));
    cards.push(queueCard(d));
    const open = (d.outages || []).filter((o) => isZero(o.until));
    if (open.length) cards.push(outagesCard(Object.assign({}, d, { outages: open })));
    if (syncsOn) cards.push(syncQueueCard(syncs));
    cards.push(recentCard(d, 8));
    clear(slot).append(cards);
    ctx.counts(syncs.filter((x) => x.running).length);
  };
  const load = async () => {
    await Promise.all([refreshSummary(), syncsOn ? api('GET', '/api/syncs').then((l) => { syncs = l || []; }).catch(() => {}) : null]);
    refreshNav(); draw();
  };
  if (summary) { syncs = cached('/api/syncs') || []; draw(); settleShell(); }
  await load();
  every(3000, load);
}

async function logsEvents(body) {
  const slot = h('div', { class: 'grid g2 dash-row' }, skeleton('cards', 2));
  body.append(slot);
  const draw = () => { if (summary) clear(slot).append(outagesCard(summary), skippedCard(summary)); };
  if (summary) { draw(); settleShell(); }
  await refreshSummary(); refreshNav(); draw();
  every(5000, async () => { await refreshSummary(); if (summary) { draw(); refreshNav(); } });
}

// Sync runs: every run of every sync, grouped by day or by sync, newest first
const SYNC_RUN_GROUPS = [['day', 'Day', 'clock'], ['sync', 'Sync', 'refresh'], ['none', 'None', 'list']];
let syncRunsGroup = (() => { try { const v = localStorage.getItem('dockup-syncruns-group'); return SYNC_RUN_GROUPS.some((g) => g[0] === v) ? v : 'day'; } catch (e) { return 'day'; } })();
const syncRunsClosed = new Set();
async function logsSyncs(body, ctx) {
  if (boot.user && boot.user.limited) { body.append(emptyState('lock', 'Not available', 'Sync belongs to the whole hub. Ask an admin for access.')); return; }
  let status = '', q = '', syncs = [];
  const runs = {}, runSig = {};
  const slot = h('div', { class: 'bg-wrap' }, skeleton('rows')), chips = h('div', { class: 'pc-chips' }), groupSeg = h('div', { class: 'seg bg-seg' });
  const search = h('input', { class: 'inp flt', style: { width: '260px' }, placeholder: 'Search sync, commit, person…', oninput: () => { q = search.value.trim().toLowerCase(); draw(); } });
  body.append(h('div', { class: 'bg-bar' }, h('div', { class: 'filters' }, search), h('div', { class: 'flex', style: { gap: '8px' } }, h('span', { class: 'faint', style: { fontSize: '12px' } }, 'Group by'), groupSeg)), chips, slot);
  const dayKey = (t) => { const d = new Date(t); return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0'); };
  const dayLabel = (k) => {
    if (k === dayKey(Date.now())) return 'Today';
    if (k === dayKey(Date.now() - 864e5)) return 'Yesterday';
    const [y, m, d] = k.split('-').map(Number);
    return new Date(y, m - 1, d).toLocaleDateString(undefined, { weekday: 'long', month: 'short', day: 'numeric', year: y === new Date().getFullYear() ? undefined : 'numeric' });
  };
  const table = (list) => h('table', { class: 'bl-table' },
    h('thead', {}, h('tr', {}, h('th', {}, ''), syncRunsGroup !== 'sync' ? h('th', {}, 'Sync') : null, h('th', {}, 'Run'), h('th', {}, 'Result'), h('th', {}, 'Trigger'), h('th', {}, 'Commit'), h('th', {}, 'Duration'), h('th', {}, syncRunsGroup === 'day' ? 'Time' : 'Queued'), h('th', { class: 'num' }, ''))),
    h('tbody', {}, list.map(({ x, r }) => h('tr', { class: 'bg-row', onclick: (e) => { if (!e.target.closest('a,button')) go('#/sync/' + x.id); } },
      h('td', { class: 'c bl-dot' }, dot(r.status)),
      syncRunsGroup !== 'sync' ? h('td', { class: 'bl-proj' }, h('a', { class: 'cell-title', href: '#/sync/' + x.id }, x.name), srcLabel(x, r) ? h('div', { class: 'faint ellip', style: { fontSize: '12px', maxWidth: '240px' } }, srcLabel(x, r)) : null) : null,
      h('td', { class: 'bl-no' }, h('span', { class: 'm ' + stc(r.status), style: { fontWeight: 600 } }, '#' + r.number),
        syncRunsGroup === 'sync' && srcLabel(x, r) ? h('div', { class: 'faint', style: { fontSize: '12px' } }, 'Source ' + (srcIndex(x, r.src) + 1 || '?')) : null),
      h('td', { class: 'bl-act' }, runResult(x, r)),
      h('td', { class: 'bl-trig' }, h('span', { class: 'm' }, SYNC_TRIG[r.trigger] || r.trigger), r.by ? h('span', { class: 'faint' }, ' · ' + r.by) : null),
      h('td', { class: 'm bl-commit' }, short(r.commit) || h('span', { class: 'faint' }, '–')),
      h('td', { class: 'm bl-dur' }, runDur(r) === null ? '–' : dur(runDur(r))),
      h('td', { class: 'm mute bl-time', title: fmtDate(r.queued) }, syncRunsGroup === 'day' ? new Date(r.queued).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' }) : ago(r.queued)),
      h('td', { class: 'num' }, h('button', { class: 'btn xs ghost', type: 'button', onclick: () => syncLogModal(x, r) }, icon('terminal'), 'Log'))))));
  const draw = () => {
    const all = [];
    for (const x of syncs) for (const r of runs[x.id] || []) all.push({ x, r });
    all.sort((a, b) => new Date(b.r.queued) - new Date(a.r.queued));
    const base = all.filter(({ x, r }) => !q || [x.name, '#' + r.number, r.commit, r.by, r.trigger, r.reason, r.result].some((v) => (v || '').toLowerCase().includes(q)));
    const live = (r) => r.status === 'running' || r.status === 'queued';
    const keep = (r) => !status || (status === 'running' ? live(r) : r.status === status);
    clear(chips).append([['', 'All'], ['running', 'Running'], ['failed', 'Failed'], ['success', 'Worked'], ['cancelled', 'Cancelled']].map(([v, l]) =>
      h('button', { type: 'button', class: 'pc-chip' + (status === v ? ' on' : ''), onclick: () => { status = v; draw(); } },
        v ? h('span', { class: 'dot sm ' + ({ running: 'run', failed: 'bad', success: 'ok' }[v] || '') }) : null, l,
        h('span', {}, base.filter(({ r }) => !v || (v === 'running' ? live(r) : r.status === v)).length))));
    clear(groupSeg).append(SYNC_RUN_GROUPS.map(([k, l, ic]) => h('button', { type: 'button', class: syncRunsGroup === k ? 'on' : '',
      onclick: () => { syncRunsGroup = k; try { localStorage.setItem('dockup-syncruns-group', k); } catch (e) { /* not kept */ } draw(); } }, icon(ic), l)));
    const list = base.filter(({ r }) => keep(r));
    if (!list.length) { clear(slot).append(h('div', { class: 'card' }, emptyState('refresh', 'No sync runs', status || q ? 'Nothing matches the filters.' : syncs.length ? 'Runs show up here once a sync runs.' : 'Add a sync under Projects & Sync to see its runs here.'))); return; }
    if (syncRunsGroup === 'none') { clear(slot).append(h('div', { class: 'tbl-wrap' }, table(list.slice(0, 300)))); return; }
    const groups = new Map();
    for (const it of list) { const k = syncRunsGroup === 'day' ? dayKey(it.r.queued) : it.x.id; if (!groups.has(k)) groups.set(k, []); groups.get(k).push(it); }
    const keys = [...groups.keys()];
    if (syncRunsGroup === 'day') keys.sort().reverse();
    clear(slot).append(keys.map((k) => {
      const g = groups.get(k), id = syncRunsGroup + ':' + k, closed = syncRunsClosed.has(id);
      const ok = g.filter((i) => i.r.status === 'success').length, bad = g.filter((i) => i.r.status === 'failed').length, run = g.filter((i) => live(i.r)).length;
      const card = h('div', { class: 'card bg-card' + (closed ? ' closed' : '') });
      const head = h('button', { type: 'button', class: 'bg-head', 'aria-expanded': closed ? 'false' : 'true', onclick: () => {
        const now = !card.classList.contains('closed');
        card.classList.toggle('closed', now); head.setAttribute('aria-expanded', now ? 'false' : 'true');
        if (now) syncRunsClosed.add(id); else syncRunsClosed.delete(id);
      } }, icon('down', 'bg-chev'),
        h('span', { class: 'bg-title' }, syncRunsGroup === 'sync' ? icon('refresh') : null, h('b', {}, syncRunsGroup === 'day' ? dayLabel(k) : g[0].x.name), h('span', { class: 'bg-n' }, countOf(g.length, 'run'))),
        h('span', { class: 'bg-stats' }, run ? h('span', { class: 'badge run' }, run + ' running') : null, ok ? h('span', { class: 'badge ok' }, ok + ' worked') : null, bad ? h('span', { class: 'badge bad' }, bad + ' failed') : null,
          ok + bad ? h('span', { class: 'bg-bar-m', title: Math.round(ok / (ok + bad) * 100) + '% worked' }, h('i', { style: { width: (ok / (ok + bad) * 100) + '%' } })) : null));
      card.append(head, h('div', { class: 'bg-body' }, h('div', { class: 'bg-in' }, table(g.slice(0, 50)))));
      return card;
    }));
  };
  let sig = '';
  const seenList = cached('/api/syncs');
  if (seenList) {
    syncs = seenList;
    for (const x of syncs) { const c = cached('/api/syncs/' + x.id); if (c) runs[x.id] = c.runs || []; }
    draw(); settleShell();
  }
  const load = async () => {
    try {
      syncs = (await api('GET', '/api/syncs')) || [];
      // a sync's runs are read again only when its latest run changed
      await Promise.all(syncs.map(async (x) => {
        const k = JSON.stringify(x.last || null) + (x.running ? 'r' : '');
        if (runSig[x.id] === k && runs[x.id]) return;
        try { runs[x.id] = (await api('GET', '/api/syncs/' + x.id)).runs || []; runSig[x.id] = k; } catch (e) { /* removed meanwhile */ }
      }));
      ctx.counts(syncs.filter((x) => x.running).length);
      const ns = JSON.stringify(syncs.map((x) => runSig[x.id]));
      if (ns !== sig || syncs.some((x) => x.running)) { sig = ns; draw(); }
    } catch (e) { fail(e); }
  };
  await load();
  every(4000, load);
}

function parseLine(raw) {
  const tab = raw.indexOf('\t');
  if (tab === 29 || (tab > 18 && tab < 40 && /^\d{4}-\d\d-\d\dT/.test(raw))) return { ts: raw.slice(0, tab), tx: raw.slice(tab + 1) };
  return { ts: '', tx: raw };
}
function lineClass(tx) {
  if (tx.startsWith('$ ')) return 'cmd';
  if (tx.startsWith('==> SUCCESS') || /^health OK/.test(tx)) return 'ok';
  if (tx.startsWith('==> FAILED') || /\b(error|fatal|failed|denied|panic)\b/i.test(tx)) return 'err';
  if (/\b(warn|warning|deprecated)\b/i.test(tx)) return 'warn';
  if (tx.startsWith('==> ') || tx.startsWith('Started by ')) return 'hdr';
  return '';
}
const fmtTs = (ts) => { if (!ts) return ''; const d = new Date(ts); return isNaN(d) ? '' : d.toLocaleTimeString(undefined, { hour12: false }) + '.' + String(d.getMilliseconds()).padStart(3, '0'); };

async function pageBuild(id) {
  const main = shell('logs');
  let b;
  try { b = await api('GET', '/api/builds/' + id); } catch (e) { main.append(emptyState('alert', 'Build not found', e.message)); return; }
  let project = null;
  try { project = await api('GET', '/api/projects/' + b.projectId); } catch (e) { /* project deleted */ }
  const head = h('div'), stagesEl = h('div'), reasonEl = h('div');
  const prefs = (() => { try { return JSON.parse(localStorage.getItem('dockup-console') || '{}'); } catch (e) { return {}; } })();
  let follow = prefs.follow !== false, showTs = !!prefs.ts, wrap = prefs.wrap !== false;
  const savePrefs = () => { try { localStorage.setItem('dockup-console', JSON.stringify({ follow, ts: showTs, wrap })); } catch (e) { /* ignore */ } };
  const con = h('div', { class: 'console' + (showTs ? ' show-ts' : '') + (wrap ? ' wrap-lines' : ''), role: 'log', 'aria-live': 'off' });
  const foot = h('div', { class: 'console-foot' });
  let lineNo = 0, root = con, group = null, buf = '';
  const groups = {};
  const filterInp = h('input', { class: 'inp', placeholder: 'Filter lines…', autocomplete: 'off' });
  const tgl = (label, on, fn) => { const bt = h('button', { type: 'button', class: 'tgl' + (on ? ' on' : '') }, label); bt.addEventListener('click', () => { const v = fn(); bt.classList.toggle('on', v); savePrefs(); }); return bt; };
  const followBtn = tgl('Follow tail', follow, () => { follow = !follow; if (follow) con.scrollTop = con.scrollHeight; return follow; });
  const bar = h('div', { class: 'console-bar' },
    h('div', { class: 'flex' }, icon('search'), filterInp,
      h('button', { type: 'button', class: 'tgl', onclick: () => { const e = con.querySelector('.ln.err'); if (e) { openParents(e); e.scrollIntoView({ block: 'center' }); follow = false; followBtn.classList.remove('on'); } else toast('No error lines', 'info'); } }, icon('arrowdown'), 'Jump to error')),
    h('div', { class: 'flex' }, followBtn,
      tgl('Timestamps', showTs, () => { showTs = !showTs; con.classList.toggle('show-ts', showTs); return showTs; }),
      tgl('Wrap', wrap, () => { wrap = !wrap; con.classList.toggle('wrap-lines', wrap); return wrap; }),
      h('button', { type: 'button', class: 'tgl', onclick: () => con.querySelectorAll('.grp').forEach((g) => g.classList.add('closed')) }, 'Collapse all'),
      h('button', { type: 'button', class: 'tgl', onclick: () => con.querySelectorAll('.grp').forEach((g) => g.classList.remove('closed')) }, 'Expand all')));
  const openParents = (el) => { let g = el.closest('.grp'); while (g) { g.classList.remove('closed'); g = g.parentElement.closest('.grp'); } };
  con.addEventListener('scroll', () => {
    const atEnd = con.scrollHeight - con.scrollTop - con.clientHeight < 30;
    if (!atEnd && follow && con.dataset.auto !== '1') { follow = false; followBtn.classList.remove('on'); }
    con.dataset.auto = '';
  });
  let fq = '';
  const matches = (el) => !fq || el.dataset.tx.toLowerCase().includes(fq);
  filterInp.addEventListener('input', () => {
    fq = filterInp.value.trim().toLowerCase();
    con.querySelectorAll('.ln').forEach((el) => { const m = matches(el); el.classList.toggle('hidden', !m); el.classList.toggle('hit', !!fq && m); if (fq && m) openParents(el); });
  });
  const addLine = (raw) => {
    const { ts, tx } = parseLine(raw);
    if (tx.startsWith('##[stage] ')) {
      const [name, st] = tx.slice(10).split(' ');
      if (st === 'running') {
        const hdrSt = h('span', { class: 'st' });
        const g = h('div', { class: 'grp' }, h('div', { class: 'grp-h', onclick: () => g.classList.toggle('closed') }, icon('down', 'chev'), (STAGE_LABEL[name] || name), hdrSt), h('div', { class: 'grp-b' }));
        g._st = hdrSt; g._start = ts; con.append(g); groups[name] = g; group = g; root = g.lastChild;
        clear(hdrSt).append(icon('loader', 'run'), 'running');
      } else if (groups[name]) {
        const g = groups[name];
        const d = g._start && ts ? new Date(ts) - new Date(g._start) : null;
        clear(g._st).append(icon(st === 'success' ? 'check' : 'x', st === 'success' ? 'ok' : 'bad'), st + (d !== null ? ' · ' + dur(d) : ''));
        if (st === 'success' && b.status !== 'running' && Object.keys(groups).length > 2) g.classList.add('closed');
        if (g === group) { group = null; root = con; }
      }
      return;
    }
    lineNo++;
    const el = h('div', { class: 'ln ' + lineClass(tx), dataset: { tx, n: String(lineNo) } }, h('span', { class: 'no' }, lineNo), h('span', { class: 'ts' }, fmtTs(ts)), h('span', { class: 'tx' }, tx || ' '));
    if (fq) { const m = matches(el); el.classList.toggle('hidden', !m); el.classList.toggle('hit', m); }
    root.append(el);
  };
  const ingest = (chunk) => {
    buf += chunk;
    const parts = buf.split('\n'); buf = parts.pop();
    parts.forEach(addLine);
    foot.firstChild && (foot.firstChild.textContent = lineNo + ' lines');
    if (follow) { con.dataset.auto = '1'; con.scrollTop = con.scrollHeight; }
  };
  let elapsedTimer = null;
  // On a failure that is still the latest outcome, the first thing to offer
  // is getting production back: a rollback to the last good commit.
  const rollbackSlot = h('span', { class: 'flex', style: { gap: '6px' } });
  let rollbackChecked = false;
  const offerRollback = async () => {
    if (rollbackChecked || b.preview || !project || project.disabled || !canP(project.id, 'operator') || !project.source || project.source.kind !== 'git' || !project.lastCommit || project.lastCommit === b.commit) return;
    rollbackChecked = true;
    try {
      const list = await api('GET', '/api/builds?project=' + encodeURIComponent(project.id) + '&limit=200');
      const done = list.filter((x) => x.status === 'success' && (x.action === 'deploy' || x.action === 'rollback'));
      if (done.some((x) => new Date(x.finished) > new Date(b.finished))) {
        const fix = done.find((x) => new Date(x.finished) > new Date(b.finished));
        clear(rollbackSlot).append(h('span', { class: 'badge ok' }, 'fixed by #' + fix.number));
        return;
      }
      const good = done.find((x) => x.commit === project.lastCommit);
      if (!good) return;
      clear(rollbackSlot).append(h('button', { class: 'btn sm primary', type: 'button', onclick: async () => {
        if (!(await confirmDialog('Roll back ' + project.name + '?', 'Redeploys commit ' + short(good.commit) + ' from build #' + good.number + ', the last version that deployed successfully.', { ok: 'Roll back' }))) return;
        try { const nb = await trigger(project.id, 'rollback', null, good.commit); go('#/builds/' + nb.id); } catch (e) { fail(e); }
      } }, icon('rollback'), 'Roll back to #' + good.number + ' (' + short(good.commit) + ')'));
    } catch (e) { /* the page still works without the suggestion */ }
  };
  // jumpToLine opens the log at line n (as numbered in the console) and marks it
  const jumpToLine = (n) => {
    const el = con.querySelector('.ln[data-n="' + Number(n) + '"]');
    if (!el) { toast('That line is not in the log', 'info'); return; }
    openParents(el);
    con.querySelectorAll('.ln.mark').forEach((x) => x.classList.remove('mark'));
    el.classList.add('mark');
    follow = false; followBtn.classList.remove('on');
    el.scrollIntoView({ block: 'center' });
  };
  const cfgEl = h('div');
  let cfgLoaded = false;
  const loadConfig = async () => {
    if (cfgLoaded || (b.action !== 'deploy' && b.action !== 'rollback') || isLive(b)) return;
    cfgLoaded = true;
    try { clear(cfgEl).append(configPanel(await api('GET', '/api/builds/' + id + '/config'), project)); } catch (e) { cfgLoaded = false; }
  };
  const drawHead = () => {
    const live = isLive(b);
    const acts = [];
    if (b.status === 'awaiting') acts.push(...approveActs(b, project, async () => { try { b = await api('GET', '/api/builds/' + id); drawHead(); } catch (e) { /* the stream updates it */ } }, 'sm'));
    if (live && canP(b.projectId, 'operator')) acts.push(h('button', { class: 'btn danger', type: 'button', onclick: async () => { try { await api('POST', '/api/builds/' + b.id + '/cancel'); toast('Cancel requested'); } catch (e) { fail(e); } } }, icon('stop'), 'Cancel'));
    acts.push(h('a', { class: 'btn', href: '/api/builds/' + b.id + '/log?download=1' }, icon('download'), 'Download log'));
    if (!live && canP(b.projectId, 'operator') && project && !project.disabled && b.preview && b.action === 'deploy') {
      acts.push(h('button', { class: 'btn', type: 'button', onclick: async () => {
        try { await api('POST', '/api/projects/' + b.projectId + '/previews/' + b.preview + '/deploy'); toast('Preview of PR #' + b.preview + ' queued'); go('#/projects/' + b.projectId + '/previews'); } catch (e) { fail(e); }
      } }, icon('refresh'), 'Redeploy preview'));
    } else if (!live && canP(b.projectId, 'operator') && project && !project.disabled && b.action !== 'poll' && !b.preview && !(b.branch && b.action === 'deploy' && !canBranch(project))) {
      acts.push(h('button', { class: 'btn', type: 'button', onclick: async () => {
        try {
          const action = b.action === 'rollback' ? 'rollback' : b.action;
          if (b.branch && action === 'deploy') return branchDialog(project, { branch: b.branch, params: b.params, cache: b.cache });
          if (project.params && project.params.length && action === 'deploy') return paramsDialog(project, b.params);
          const nb = await trigger(project.id, action, null, b.action === 'rollback' ? b.commit : '', b.cache); go('#/builds/' + nb.id);
        } catch (e) { fail(e); }
      } }, icon('refresh'), 'Re-run'));
    }
    const el = h('span', { class: 'm' }, buildDur(b) === null ? '–' : dur(buildDur(b)));
    clearInterval(elapsedTimer);
    if (b.status === 'running') { elapsedTimer = setInterval(() => { el.textContent = dur(buildDur(b)); }, 1000); onCleanup(() => clearInterval(elapsedTimer)); }
    clear(head).append(pageHeader([{ label: 'build logs', href: '#/logs/builds' }, { label: b.project || 'deleted project', href: project ? '#/projects/' + b.projectId : null }, { label: 'build #' + b.number }],
      '#' + b.number + ' ' + (b.action === 'deploy' ? '' : b.action), {
        badge: [badge(b.status), prTag(b), branchTag(b), tagTag(b)],
        meta: h('div', { class: 'meta' },
          b.preview ? h('span', {}, icon('branch'), h('a', { href: '#/projects/' + b.projectId + '/previews' }, h('b', {}, 'Preview of pull request #' + b.preview))) : null,
          h('span', {}, 'Trigger: ', h('b', {}, TRIGGER[b.trigger] || b.trigger)), b.by ? h('span', {}, 'By: ', h('b', {}, b.by)) : null,
          b.chain ? h('span', {}, icon('link'), 'After ', h('a', { href: '#/projects/' + b.chain.project }, h('b', {}, b.chain.name + ' #' + b.chain.build))) : null,
          h('span', {}, icon('server'), h('b', {}, b.server || '?')), b.commit ? h('span', { title: b.changes && b.changes.subject ? b.changes.subject : b.commit }, icon('git'), h('b', {}, short(b.commit)),
            b.changes && b.changes.subject ? h('span', { class: 'head-subj' }, ' ' + b.changes.subject) : null) : null,
          h('span', {}, icon('clock'), el), h('span', { title: fmtDate(b.queued) }, 'queued ', ago(b.queued)),
          b.params && Object.keys(b.params).length ? h('span', {}, icon('sliders'), Object.entries(b.params).map(([k, v]) => k + '=' + v).join(' ')) : null,
          b.cache ? h('span', { title: 'Chosen for this deploy' }, 'Cache: ', h('b', {}, b.cache === 'off' ? 'not used' : 'used')) : null,
          b.approval && b.approval.state === 'approved' ? h('span', { title: b.approval.at ? fmtDate(b.approval.at) : '' }, icon('shield'), 'Approved by ', h('b', {}, b.approval.by)) : null),
        actions: acts }));
    // on a phone, Approve / Reject and Cancel stay at the bottom of the screen
    const phAct = head.querySelector('.ph .actions');
    if (phAct) phAct.classList.toggle('ph-sticky', b.status === 'awaiting' || (live && canP(b.projectId, 'operator')));
    clear(reasonEl);
    if (b.status === 'failed' && b.reason) {
      const f = b.failure;
      const hint = fixHint(b.reason) || (f ? fixHint([f.cause].concat((f.lines || []).map((l) => l.s)).join('\n')) : null);
      reasonEl.append(h('div', { class: 'callout bad' }, mascot('worried', null, 'xs'), h('div', { class: 'grow', style: { minWidth: 0 } }, h('b', {}, 'Failed: '), b.reason,
        f ? failureBox(f, jumpToLine) : null,
        hint ? h('div', { style: { marginTop: '8px' } }, h('b', {}, 'How to fix: '), richBold(hint)) : null,
        h('div', { class: 'flex wrap', style: { gap: '6px', marginTop: '10px' } }, rollbackSlot,
          project && canP(project.id, 'admin') ? [h('a', { class: 'btn xs', href: '#/projects/' + b.projectId + '/edit?check=1' }, icon('shield'), 'Check configuration'),
            h('a', { class: 'btn xs', href: '#/projects/' + b.projectId + '/edit' }, icon('edit'), 'Configure')] : null))));
      offerRollback();
    }
    if (b.autoRollback) reasonEl.append(h('div', { class: 'callout ' + (b.autoRollback.build ? 'info' : 'warn') }, icon(b.autoRollback.build ? 'history' : 'info'), h('div', {},
      b.autoRollback.build ? [h('b', {}, 'Rolled back automatically. '), 'Dockup started ', h('a', { href: '#/builds/' + b.autoRollback.id }, 'build #' + b.autoRollback.build), ' to deploy ' + short(b.autoRollback.commit) + ', the last good deploy.']
        : [h('b', {}, 'Not rolled back. '), b.autoRollback.note])));
    if (b.rollbackOf) reasonEl.append(h('div', { class: 'callout info' }, icon('history'), h('div', {},
      h('b', {}, 'Automatic rollback. '), 'Started because ', b.rollbackOfId ? h('a', { href: '#/builds/' + b.rollbackOfId }, 'build #' + b.rollbackOf) : 'build #' + b.rollbackOf,
      ' failed. It skips approval and is never rolled back itself.')));
    if (b.status === 'queued') reasonEl.append(h('div', { class: 'callout info' }, icon('clock'), h('div', {}, b.wait
      ? [h('b', {}, waitTxt(b) + '. '), 'It starts when another build on that server finishes. An admin can change the server’s build slots on the Servers page.']
      : 'Waiting: another build of this project is running, or the server is offline (queued builds fail after 5 minutes offline).')));
    if (b.status === 'awaiting') reasonEl.append(h('div', { class: 'callout warn' }, icon('shield'), h('div', {},
      h('b', {}, 'Waiting for approval. '), (b.project || 'This project') + ' requires an admin of the project to approve every deploy and rollback. ' + askWhat(b) + ' once approved. The request expires ' + fmtDate(b.approval && b.approval.expires) + ' (' + leftTxt(b.approval && b.approval.expires) + ').',
      canApprove(b, project) ? null : h('div', { class: 'hint', style: { marginTop: '6px' } }, approvalWhy(b, project)))));
    if (b.status === 'cancelled' && b.approval && (b.approval.state === 'rejected' || b.approval.state === 'expired')) reasonEl.append(h('div', { class: 'callout' }, icon(b.approval.state === 'rejected' ? 'x' : 'clock'), h('div', {},
      b.approval.state === 'rejected' ? [h('b', {}, 'Rejected by ' + b.approval.by + '. '), b.approval.note ? b.approval.note : 'No reason given.'] : [h('b', {}, 'Approval expired. '), 'Nobody approved this ' + b.action + ' in time, so it did not run.'])));
    const st = b.stages || [];
    clear(stagesEl);
    if (st.length) {
      const doneN = st.filter((s) => s.status === 'success').length;
      stagesEl.append(h('div', { class: 'section-h' }, h('h2', {}, icon('columns'), 'Pipeline'), h('span', { class: 'faint m', style: { fontSize: '11px' } }, doneN + ' of ' + st.length + ' stages done')),
        h('div', { class: 'stages' }, st.map((s, i) => h('div', { class: 'stage ' + s.status, style: { cursor: 'pointer' }, onclick: () => { const g = groups[s.name]; if (g) { g.classList.remove('closed'); g.scrollIntoView({ block: 'start' }); } } },
          h('div', { class: 'n' }, h('span', { class: 'ellip' }, (i + 1) + '. ' + (STAGE_LABEL[s.name] || s.name)), icon(s.status === 'success' ? 'check' : s.status === 'running' ? 'loader' : 'x')),
          h('div', { class: 'd' }, s.status === 'running' ? 'running (' + dur(stageDur(s)) + ')' : dur(stageDur(s)))))));
    }
    const ci = changesInfo(b.changes);
    if (ci) {
      const repo = project && project.source ? project.source.repo : '';
      const list = b.changes.commits || [];
      const total = b.changes.kind === 'back' ? b.changes.back : b.changes.count;
      const row = (x) => { const u = commitUrl(repo, x.sha); return h('div', { class: 'chg-row' },
        u ? h('a', { class: 'sha', href: u, target: '_blank', rel: 'noopener noreferrer' }, short(x.sha)) : h('span', { class: 'sha' }, short(x.sha)),
        h('span', { class: 'subj', title: x.subject }, x.subject), h('span', { class: 'who' }, x.author)); };
      stagesEl.append(h('div', { class: 'chg-wrap' },
        h('div', { class: 'section-h' }, h('h2', {}, icon('git'), b.changes.kind === 'back' ? 'Commits rolled back' : 'Changes'),
          h('span', { class: 'chg-sum sv-cc ' + ci.tone }, ci.text)),
        list.length ? h('div', { class: 'chg-list' }, list.map(row),
          total > list.length ? h('div', { class: 'chg-more' }, '… and ' + (total - list.length) + ' more') : null) : null));
    }
  };
  drawHead();
  foot.append(h('span', {}, '0 lines'), h('span', {}, 'Agent: ' + (b.server || '?')), h('span', { class: 'conn' }, ''));
  main.append(head, reasonEl, stagesEl, cfgEl, h('div', { class: 'console-wrap' }, bar, con, foot));
  loadConfig();
  const lineParam = () => Number(new URLSearchParams(location.hash.split('?')[1] || '').get('line')) || 0;
  // stream (falls back to the static log for finished builds)
  const connEl = foot.querySelector('.conn');
  if (isLive(b)) {
    const es = new EventSource('/api/builds/' + id + '/stream');
    onCleanup(() => es.close());
    es.onopen = () => { connEl.textContent = '● live'; connEl.style.color = '#34D399'; };
    es.addEventListener('log', (e) => ingest(JSON.parse(e.data)));
    es.addEventListener('build', (e) => { const nb = JSON.parse(e.data); const changed = nb.status !== b.status || JSON.stringify(nb.stages) !== JSON.stringify(b.stages); b = nb; if (changed) drawHead(); });
    es.addEventListener('end', () => { es.close(); connEl.textContent = 'finished'; connEl.style.color = ''; if (buf) { addLine(buf); buf = ''; }
      api('GET', '/api/builds/' + id).then((nb) => { b = nb; drawHead(); loadConfig(); refreshSummary().then(refreshNav); }).catch(() => {}); });
    es.onerror = () => { connEl.textContent = 'reconnecting…'; connEl.style.color = '#FBBF24'; };
  } else {
    try {
      const txt = await fetch('/api/builds/' + id + '/log', { credentials: 'same-origin' }).then((r) => r.text());
      ingest(txt + (txt.endsWith('\n') ? '' : '\n'));
      connEl.textContent = 'archived';
      if (b.status === 'failed') { const e = con.querySelector('.ln.err:last-of-type') || [...con.querySelectorAll('.ln.err')].pop(); if (e) { openParents(e); } }
      if (follow) { con.scrollTop = con.scrollHeight; }
      if (lineParam()) jumpToLine(lineParam());
    } catch (e) { fail(e); }
  }
  if (!lineNo && b.status === 'queued') con.append(h('div', { class: 'ln' }, h('span', { class: 'no' }, ''), h('span', { class: 'tx', style: { color: '#808B9B' } }, 'Waiting for an executor…')));
}

// failureBox shows the likely cause of a failed build that the hub read
// from its log: where it failed, and the lines that show why.
function failureBox(f, jump) {
  const chip = (k, v) => h('span', { class: 'fail-chip' }, h('span', { class: 'k' }, k), h('b', { class: 'v' }, String(v)));
  const lines = (f.lines && f.lines.length) ? f.lines : (f.cause ? [{ n: f.line, s: f.cause, err: true }] : []);
  return h('div', { class: 'fail-sum' },
    h('div', { class: 'fail-h' }, h('b', {}, 'Likely cause'),
      f.line ? h('button', { type: 'button', class: 'btn xs', onclick: () => jump(f.line) }, icon('arrowdown'), 'Show in log, line ' + f.line) : null),
    (f.stage || f.step || f.command || f.exit) ? h('div', { class: 'fail-meta' },
      f.stage ? chip('Stage', STAGE_LABEL[f.stage] || f.stage) : null, f.step ? chip('Step', f.step) : null,
      f.command ? chip('Command', f.command) : null, f.exit ? chip('Exit code', f.exit) : null) : null,
    lines.length ? h('div', { class: 'fail-lines' }, lines.map((l) => l.n
      ? h('div', { class: 'fl' + (l.err ? ' err' : ''), title: 'Show this line in the log', onclick: () => jump(l.n) }, h('span', { class: 'no' }, l.n), h('span', { class: 'tx' }, l.s || ' '))
      : h('div', { class: 'fl gap' }, h('span', { class: 'no' }, ''), h('span', { class: 'tx' }, '…')))) : null);
}

// compareUrl links two commits on GitHub or GitLab.
function compareUrl(repo, from, to) {
  const c = commitUrl(repo, 'x');
  if (!from || !to || !/^https:\/\/(github|gitlab)\.com\//.test(c)) return '';
  return c.replace(/\/(-\/)?commit\/x$/, (m, g) => '/' + (g || '') + 'compare/') + from + '...' + to;
}

// configPanel shows what changed in the compose file and env between this
// deploy and the previous successful one.
function configPanel(d, project) {
  const wrap = h('div', { class: 'chg-wrap cfg-wrap' });
  const head = (sub, tone) => h('div', { class: 'section-h' }, h('h2', {}, icon('compose'), 'Compose & env'),
    sub ? h('span', { class: 'chg-sum sv-cc ' + (tone || '') }, sub) : null);
  if (!d.available) { wrap.append(head(), h('div', { class: 'hint' }, d.why)); return wrap; }
  const repo = project && project.source ? project.source.repo : '';
  const envRow = (k, badgeEl, val, from) => h('div', { class: 'cfg-env-row' }, h('span', { class: 'k mono' }, k), badgeEl, h('span', { class: 'v mono' }, val),
    h('span', { class: 'from faint' }, { file: 'server env file', inline: 'encrypted variables', param: 'parameter' }[from] || ''));
  const hidden = (masked) => h('span', { class: 'faint' }, masked ? 'secret, value not kept' : 'value shown to project admins');
  if (!d.base) {
    const vars = d.vars || [];
    wrap.append(head('nothing earlier to compare with'),
      h('div', { class: 'hint', style: { marginBottom: '8px' } }, 'This is the first deploy that recorded its compose file and env. The next deploy shows what changed since this one.'),
      h('details', { class: 'cfg-box' }, h('summary', {}, icon('file'), ' ', h('b', { class: 'mono' }, d.build.file), d.build.cut ? ' (first 128 KB)' : ''),
        h('pre', { class: 'cfg-text' }, d.text || '')),
      vars.length ? h('details', { class: 'cfg-box' }, h('summary', {}, icon('key'), ' ', h('b', {}, vars.length + ' env variable' + (vars.length === 1 ? '' : 's'))),
        h('div', { class: 'cfg-env' }, vars.map((v) => envRow(v.k, h('span'), v.masked || !d.values ? hidden(v.masked) : v.v, v.from)))) : null);
    return wrap;
  }
  const c = d.compose || { same: true, hunks: [] };
  const nothing = c.same && !d.env.length && !d.profiles && !d.fileMoved;
  const parts = [];
  if (!c.same) parts.push('compose +' + c.added + ' −' + c.removed);
  if (d.env.length) parts.push(d.env.length + ' env change' + (d.env.length === 1 ? '' : 's'));
  if (d.profiles) parts.push('profiles');
  wrap.append(head(nothing ? 'no changes since #' + d.base.number : parts.join(' · ') + ' since #' + d.base.number, nothing ? 'mute' : 'warn'));
  const cmp = compareUrl(repo, d.base.commit, d.build.commit);
  const meta = h('div', { class: 'cfg-meta' },
    h('span', {}, 'Compared with ', h('a', { href: '#/builds/' + d.base.id }, '#' + d.base.number), ', the last successful deploy (' + ago(d.base.finished) + ')'),
    (d.base.branch || '') !== (d.build.branch || '') ? h('span', {}, icon('branch'), ' ', d.build.branch ? 'This deploy ran branch ' : 'This deploy ran the saved branch',
      d.build.branch ? h('b', { class: 'mono' }, d.build.branch) : null, d.base.branch ? ['; #' + d.base.number + ' ran ', h('b', { class: 'mono' }, d.base.branch)] : '; #' + d.base.number + ' ran the saved branch') : null,
    d.base.commit && d.build.commit ? h('span', { class: 'mono' }, 'commits ',
      cmp && d.base.commit !== d.build.commit ? h('a', { href: cmp, target: '_blank', rel: 'noopener noreferrer' }, short(d.base.commit) + '…' + short(d.build.commit)) : short(d.base.commit) + '…' + short(d.build.commit),
      d.changes && d.changes.count ? ' (' + d.changes.count + ' commit' + (d.changes.count === 1 ? '' : 's') + ')' : d.base.commit === d.build.commit ? ' (same commit)' : '') : null);
  wrap.append(meta);
  if (nothing) { wrap.append(h('div', { class: 'hint' }, 'The compose file and env are the same as in #' + d.base.number + '.')); return wrap; }
  if (d.fileMoved) wrap.append(h('div', { class: 'hint' }, 'Compose file changed from ', h('code', {}, d.base.file), ' to ', h('code', {}, d.build.file), '.'));
  if (c.tooBig) wrap.append(h('div', { class: 'hint' }, 'The compose file changed too much to compare line by line (' + c.removed + ' lines before, ' + c.added + ' after).'));
  else if (!c.same) {
    const box = h('div', { class: 'cfg-diff' });
    c.hunks.forEach((hk) => {
      box.append(h('div', { class: 'dl hh' }, h('span', { class: 'o' }, ''), h('span', { class: 'n' }, ''), h('span', { class: 'tx' }, '@@ -' + hk.oldStart + ',' + hk.oldLines + ' +' + hk.newStart + ',' + hk.newLines + ' @@')));
      let o = hk.oldStart, n = hk.newStart;
      if (hk.oldLines === 0) o++;
      if (hk.newLines === 0) n++;
      hk.lines.forEach((l) => {
        const cls = l.t === '+' ? 'add' : l.t === '-' ? 'del' : '';
        box.append(h('div', { class: 'dl ' + cls }, h('span', { class: 'o' }, l.t === '+' ? '' : o), h('span', { class: 'n' }, l.t === '-' ? '' : n), h('span', { class: 'tx' }, (l.t === ' ' ? ' ' : l.t) + ' ' + l.s)));
        if (l.t !== '+') o++;
        if (l.t !== '-') n++;
      });
    });
    wrap.append(h('div', { class: 'cfg-box open' }, h('div', { class: 'cfg-cap' }, icon('file'), ' ', h('b', { class: 'mono' }, d.build.file),
      d.build.cut || d.base.cut ? h('span', { class: 'faint' }, ' (first 128 KB compared)') : null), box));
  }
  if (d.env.length) {
    const tone = { added: 'ok', removed: 'bad', changed: 'warn' };
    const val = (e) => {
      if (e.masked || !d.values) return hidden(e.masked);
      if (e.change === 'added') return h('span', { class: 'okc' }, e.new || '""');
      if (e.change === 'removed') return h('s', { class: 'badc' }, e.old || '""');
      return h('span', {}, h('s', { class: 'badc' }, e.old || '""'), ' → ', h('span', { class: 'okc' }, e.new || '""'));
    };
    wrap.append(h('div', { class: 'cfg-box open' }, h('div', { class: 'cfg-cap' }, icon('key'), ' ', h('b', {}, 'Env'), h('span', { class: 'faint' }, ' · ' + d.envSame + ' unchanged')),
      h('div', { class: 'cfg-env' }, d.env.map((e) => envRow(e.k, h('span', { class: 'badge ' + tone[e.change] }, e.change), val(e), e.from)))));
  }
  if (d.profiles) wrap.append(h('div', { class: 'hint' }, 'Compose profiles: ', h('code', {}, (d.profiles[0] || []).join(', ') || 'none'), ' → ', h('code', {}, (d.profiles[1] || []).join(', ') || 'none')));
  return wrap;
}

// =====================================================================
//  guidance: pre-deploy checks and fix hints
// =====================================================================
// rich renders text with `code` spans.
const rich = (t) => String(t || '').split('`').map((part, i) => (i % 2 ? h('code', {}, part) : part));
const CHECK_ST = { ok: ['check', 'okc', 'OK'], warn: ['alert', 'warnc', 'Warning'], fail: ['x', 'badc', 'Problem'], info: ['info', 'mute', 'Note'] };
function checkRow(c, apply) {
  const [ic, cls] = CHECK_ST[c.status] || CHECK_ST.info;
  return h('div', { class: 'flex', style: { alignItems: 'flex-start', gap: '10px', padding: '9px 0', borderBottom: '1px solid var(--line-soft)' } },
    h('span', { class: cls, style: { marginTop: '2px' } }, icon(ic)),
    h('div', { style: { flex: 1, minWidth: 0 } },
      h('b', {}, c.title),
      c.detail ? h('div', { class: 'hint m', style: { wordBreak: 'break-all' } }, c.detail) : null,
      c.fix ? h('div', { style: { marginTop: '4px', fontSize: '12px' } }, h('span', { class: 'mute' }, 'Fix: '), rich(c.fix)) : null,
      c.choices && c.choices.length && apply ? h('div', { class: 'flex wrap', style: { gap: '6px', marginTop: '6px' } },
        c.choices.map((v) => h('button', { type: 'button', class: 'btn xs', title: 'Use this value', onclick: () => apply(c.field, v) }, icon('check'), h('span', { class: 'm' }, v)))) : null));
}

// Known failure reasons and what to do about them.
const FIX_HINTS = [
  [/but it has a Dockerfile/i, 'Open Configure → Source & Compose and pick **Dockerfile only** under How it deploys. Dockup writes the compose file at each deploy; set the container port if the app serves traffic.'],
  [/Dockerfile not found|build context .* not found/i, 'Open Configure → Source & Compose and fix **Build context** or **Dockerfile** (the Dockerfile path is relative to the build context). Run the check to pick from the Dockerfiles found.'],
  [/no compose file found/i, 'Open Configure → Source & Compose and set **Compose file** to the path shown above (for example `app/docker-compose.yml`). Run the check to pick it from a list.'],
  [/compose file not found/i, 'The Compose file path does not exist in this branch. Run the check to choose one of the compose files in the repository.'],
  [/required file .*not found|read required file/i, 'Dockup cannot see a required file. Check the path in Configure → Required files. If Dockup runs in Docker, mount the host read-only: add `- /:/host:ro` to its volumes.'],
  [/was not placed by Dockup/i, 'A file already exists where a required file would go. Pick another destination in Configure → Required files, or remove that file from the folder.'],
  [/env file not found|read env file/i, 'Dockup cannot see the env file. If Dockup runs in Docker, mount the host read-only: add `- /:/host:ro` to its volumes and run `docker compose up -d`. Otherwise check the path.'],
  [/not mounted into the Dockup container/i, 'Compose folders must be mounted at the same path inside Dockup. Add the volume line shown above, or move the stack under `/opt/stacks`, or use a git source.'],
  [/env_file|\.env.*(not found|no such file)/i, 'The compose file loads an env file Dockup does not provide. Set **Server .env file** or add encrypted variables: for git projects they are written to `.env` beside the compose file.'],
  [/Authentication failed|could not read Username|Repository not found|access denied|403|Permission denied \(publickey\)/i, 'Dockup could not read the repository. Use the GitHub App or select a credential with read access (Configure → Source & Compose).'],
  [/GitHub App/i, 'Check that the GitHub App is installed on this repository: System Settings → GitHub App → Configure on GitHub.'],
  [/Remote branch .* not found|couldn't find remote ref|branch not found/i, 'The branch does not exist. Run the check to pick an existing branch.'],
  [/network .* (not found|declared as external)/i, 'The compose file uses an external network that does not exist on the server. Create it once: `docker network create <name>`.'],
  [/container name .* already in use|Conflict\. The container name/i, 'Another container already has this name (often a copy deployed another way). Remove the `container_name:` lines, or stop the other container first.'],
  [/port is already allocated|address already in use/i, 'A published port is taken by another container or service. Change the host port in the compose file, or stop what uses it.'],
  [/bind source path does not exist|mounts denied/i, 'A volume in the compose file points at a host path that does not exist. Create it on the server, or fix the path (relative paths are relative to the compose file).'],
  [/health check timed out/i, 'The app did not answer the health URL in time. If Dockup runs in Docker, `localhost` is Dockup itself: use the server IP or the published address.'],
  [/offline|agent (disconnected|not reachable|lost)/i, 'The server’s agent is not connected. Start it on that machine (`systemctl start dockup-agent` or `docker start dockup-agent`) and redeploy.'],
  [/cannot decrypt/i, 'The secret key changed since the secret was saved. Restore `secret.key` or the old `DOCKUP_SECRET_KEY`, or enter the secret again.'],
];
function fixHint(reason) {
  for (const [re, text] of FIX_HINTS) if (re.test(reason || '')) return text;
  return null;
}
const richBold = (t) => String(t).split('**').map((part, i) => (i % 2 ? h('b', {}, rich(part)) : rich(part)));

// =====================================================================
//  configure project
// =====================================================================
const ALERT_KINDS = {
  telegram: { t: 'Telegram', ic: 'telegram', d: 'Bot token and one or more chat IDs' },
  discord: { t: 'Discord', ic: 'chat', d: 'One or more channel webhooks' },
  slack: { t: 'Slack', ic: 'hash', d: 'Incoming webhooks or a bot token' },
  email: { t: 'Email', ic: 'mail', d: 'App password or your own SMTP host' },
};
const ALERT_EVENTS = [['success', 'Succeeded'], ['failed', 'Failed'], ['health', 'Health check failed'], ['recovered', 'Back to green'], ['cancelled', 'Cancelled'],
  ['down', 'Server or service down'], ['up', 'Back online']];
// grace periods of offline alerts, in seconds, when none is set
const WATCH_GRACE = { server: 120, service: 60 };
const MAIL_PROVIDERS = [
  ['gmail', 'Gmail', 'smtp.gmail.com : 587 · STARTTLS', 'Turn on 2-Step Verification, then create an app password at myaccount.google.com/apppasswords.'],
  ['outlook', 'Outlook.com / Hotmail', 'smtp-mail.outlook.com : 587 · STARTTLS', 'Create an app password in your Microsoft account security settings (needs two-step verification).'],
  ['office365', 'Microsoft 365 (work)', 'smtp.office365.com : 587 · STARTTLS', 'SMTP sign-in has to be allowed for the mailbox by your admin.'],
  ['yahoo', 'Yahoo Mail', 'smtp.mail.yahoo.com : 465 · TLS', 'Generate an app password in your Yahoo account security settings.'],
  ['zoho', 'Zoho Mail', 'smtp.zoho.com : 465 · TLS', 'Create an application-specific password in Zoho account security.'],
  ['icloud', 'iCloud Mail', 'smtp.mail.me.com : 587 · STARTTLS', 'Create an app-specific password at appleid.apple.com.'],
];
// What each section of the project editor controls, and when to use it.
const SEC_ABOUT = {
  prep: ['Whether a server with Docker and access to your repository are ready, before you fill anything in.',
    'Read it once at the start. If no server is ready you can still set the project up; the first deploy waits for one.'],
  general: ['The project name, an optional folder that groups it in the side panel, a description, and the server whose Docker runs the stack.',
    'Always. The compose project name comes from the first name, so renaming later does not touch running containers.'],
  source: ['Where the compose file comes from: a git repository cloned on each deploy, or a folder that already sits on the server.',
    'Git for deploy on push, history and rollback. A server path for a folder you manage by hand.'],
  env: ['Values and files the stack needs at deploy time: a .env on the server, encrypted variables, files copied beside the compose file, compose profiles and parameters asked for on each run.',
    'When the compose file uses ${VARS}, env_file, profiles or mounts that are not in the repository. Skip it if the stack runs as is.'],
  steps: ['Commands that run before and after a deploy, image pull and cache options, and the health check that decides whether a deploy succeeded.',
    'Hooks for migrations or cleanup. A health URL so a broken release counts as failed, can trigger an alert and can be rolled back.'],
  triggers: ['What starts a deploy besides the Deploy button: the project webhook, a cron schedule and git polling, and whether a deploy has to be approved before it runs.',
    'The webhook to deploy on every push, a schedule for nightly rebuilds, polling when the git host cannot reach this hub. Approvals for production stacks where a second person should agree to every release.'],
  alerts: ['How many builds and logs to keep, and where Dockup sends a message when a build finishes: Telegram, Discord, Slack, email or any JSON webhook.',
    'When others need to hear about deploys, or you want failures to reach you without watching the dashboard.'],
  check: ['A read-back of your setup and an automated check of the server, repository, branch, compose file, env file and required files. Nothing is deployed.',
    'Before the first deploy, and after you change the source, the env file or required files.'],
  danger: ['Pausing automation and deleting the project.',
    'Disable to ignore webhooks and schedules for a while. Delete only when the stack is gone; containers keep running.'],
};
const secAbout = (sid) => SEC_ABOUT[sid] ? h('div', { class: 'ed-about' }, h('span', { class: 'ed-about-ic' }, icon('info')),
  h('div', { class: 'ed-about-t' }, h('div', {}, h('b', {}, 'What it controls'), h('span', {}, SEC_ABOUT[sid][0])), h('div', {}, h('b', {}, 'When to use it'), h('span', {}, SEC_ABOUT[sid][1])))) : null;
function alertInputOf(a) {
  return { id: a.id || '', kind: a.kind, name: a.name || '', enabled: !!a.enabled, events: (a.events || []).slice(), credIds: (a.credIds || []).slice() };
}
function projectInput(p) {
  return { name: p.name || '', desc: p.desc || '', folder: p.folder || '', serverId: p.serverId,
    source: Object.assign({ kind: 'path', path: '', repo: '', branch: 'main', credentialId: '', composeFile: '', installation: 0, checkoutDir: '' }, p.source || {}),
    envFile: p.envFile || '', files: (p.files || []).map((x) => Object.assign({}, x)), params: (p.params || []).map((x) => Object.assign({}, x)), profiles: p.profiles || '', preCmd: p.preCmd || '', postCmd: p.postCmd || '',
    healthUrl: p.healthUrl || '', healthSecs: p.healthSecs || 0, cron: p.cron || '', pollScm: !!p.pollScm, notifyUrls: (p.notifyUrls || []).slice(),
    notifyOn: p.notifyOn || 'always', keep: p.keep || 0, noCache: !!p.noCache, pull: !!p.pull, disabled: !!p.disabled,
    requireApproval: !!p.requireApproval, selfApprove: !!p.selfApprove, approvalHours: p.approvalHours || 0,
    autoRollback: !p.noAutoRollback, timeoutMins: p.timeoutMins || 0,
    after: (p.after || []).slice(),
    alerts: (p.alerts || []).map(alertInputOf),
    registries: (p.registries || []).slice(), hookSecrets: (p.hookSecrets || []).map((x) => Object.assign({}, x)),
    scale: Object.assign({ enabled: false, service: '', port: 0, publish: 0, max: 3, cpuUp: 70, cpuDown: 20 }, p.scale || {}),
    dockerfile: Object.assign({ enabled: false, context: '', dockerfile: '', service: '', port: 0, publish: 0, restart: '', compose: '' }, p.dockerfile || {}),
    triggers: Object.assign({ on: '', tags: [], paths: [], ignore: [] }, p.triggers || {}),
    repoConfig: Object.assign({ enabled: false, hooks: false }, p.repoConfig || {}),
    watch: { off: !!(p.watch && p.watch.off), grace: (p.watch && p.watch.grace) || 0 } };
}
// generatedCompose is the compose file Dockup writes for a Dockerfile-only
// source. It mirrors DockerfileSpec.Compose in internal/runner/dockerfile.go:
// keep the two in step.
const dfOn = (p) => !!(p.dockerfile && p.dockerfile.enabled);
const dfPath = (d) => { const c = (d.context || '').trim().replace(/^\.\/?$/, ''); return (c ? c.replace(/\/$/, '') + '/' : '') + ((d.dockerfile || '').trim() || 'Dockerfile'); };
function generatedCompose(d, hasEnv) {
  const clean = (v, def) => { let x = String(v || '').trim().replace(/\\/g, '/'); while (x.startsWith('./') && x.length > 2) x = x.slice(2); return x || def; };
  const q = (v) => /^[A-Za-z0-9._\/-]+$/.test(v) ? v : JSON.stringify(v);
  const port = d.port || 0, pub = d.publish || port;
  const lines = ['# Written by Dockup for a repository with a Dockerfile and no compose file.',
    '# It is never added to your repository. Edit it in the project settings.',
    'services:', '  ' + q(clean(d.service, 'app')) + ':', '    build:',
    '      context: ' + q(clean(d.context, '.')), '      dockerfile: ' + q(clean(d.dockerfile, 'Dockerfile'))];
  if (port > 0) lines.push('    ports:', '      - "' + pub + ':' + port + '"');
  if (hasEnv) lines.push('    env_file:', '      - ${DOCKUP_ENV_FILE}');
  lines.push('    restart: ' + q(d.restart || 'unless-stopped'));
  return lines.join('\n') + '\n';
}
// composePanel is the Compose tab of a Dockerfile-only project: the compose
// file Dockup writes for it at each deploy (or the one edited by hand).
function composePanel(p) {
  const d = p.dockerfile, custom = !!d.compose;
  const text = p.composeText || '';
  return h('div', { class: 'card' },
    h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('compose'), 'Compose file'),
      h('div', { class: 'sub' }, custom ? 'Edited by hand in the settings. Dockup deploys it as it is.'
        : 'Dockup writes this file for ' + dfPath(d) + ' at each deploy, in its own work folder. It is never added to the ' + (p.source.kind === 'git' ? 'repository' : 'folder') + '.')),
      h('div', { class: 'flex', style: { gap: '6px' } }, text ? copyBtn(text, 'Compose file') : null,
        canP(p.id, 'admin') ? h('a', { class: 'btn sm', href: '#/projects/' + p.id + '/edit?sec=source' }, icon('edit'), custom ? 'Edit' : 'Change or edit') : null)),
    h('div', { class: 'card-b' }, text ? h('pre', { class: 'df-view m' }, text) : h('div', { class: 'hint' }, 'Only admins of this project can see a compose file edited by hand.'),
      h('div', { class: 'hint mt8' }, 'It runs as compose project ', h('code', {}, p.stack || ''), ', with the ' + (p.source.kind === 'git' ? 'repository root' : 'folder') + ' as the project folder, so the build context is relative to it.')));
}
// balancerPanel is the project's Load balancer tab: what the autoscaler on
// the server last saw, and (for admins) its settings.
function balancerPanel(p) {
  const c = Object.assign({ enabled: false, service: '', port: 0, publish: 0, max: 3, cpuUp: 70, cpuDown: 20 }, p.scale || {});
  const statusBody = h('div', { class: 'card-b' });
  const drawStatus = (q) => {
    const s = q.scaleStatus, on = q.scale && q.scale.enabled;
    clear(statusBody);
    if (!on) {
      statusBody.append(emptyState('loadbalancer', 'The load balancer is off', 'Turn it on to run one service as 1 to 3 copies behind a small load balancer on this project’s server.'));
      return;
    }
    const max = s ? s.max : (q.scale.max || 3), running = s ? s.running : 0;
    const copies = h('div', { class: 'lb-copies' });
    for (let i = 1; i <= max; i++) copies.append(h('div', { class: 'lb-copy' + (s && i <= running ? ' on' : '') }, icon('box'), h('b', {}, q.scale.service + ' #' + i), h('span', {}, s ? (i <= running ? 'serving' : 'stopped, ready') : 'waiting')));
    const dl = h('dl', { class: 'cfg-dl' },
      h('dt', {}, 'Copies running'), h('dd', {}, s ? running + ' of ' + max : '–'),
      h('dt', {}, 'Average CPU'), h('dd', {}, s ? Math.round(s.cpu) + '%' : '–'),
      h('dt', {}, 'Traffic'), h('dd', { class: 'mono' }, ':' + q.scale.publish + ' → ' + q.scale.service + ':' + q.scale.port),
      h('dt', {}, 'Last change'), h('dd', {}, s && s.event ? s.event + ' (' + ago(s.eventAt) + ')' : 'none yet'),
      h('dt', {}, 'Last reading'), h('dd', {}, s ? ago(s.seen) : 'starts on the next deploy'));
    statusBody.append(copies, dl);
  };
  drawStatus(p);
  every(10000, async () => { try { drawStatus(await api('GET', '/api/projects/' + p.id)); } catch (e) { /* ignore */ } });
  const status = h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('loadbalancer'), 'Load balancer'),
    h('div', { class: 'sub' }, 'Live from the server, every 10 seconds.')), h('span', { class: 'badge ' + (c.enabled ? 'ok' : 'mute') }, c.enabled ? 'on' : 'off')), statusBody);

  const rules = h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('autoscale'), 'How it scales'), h('div', { class: 'sub' }, 'Preview: one server, one service, up to 3 copies.'))),
    h('div', { class: 'card-b stack' }, h('ul', { class: 'lb-rules' },
      h('li', {}, 'Each deploy creates every copy and keeps one running. The rest wait, stopped and ready.'),
      h('li', {}, 'A copy starts when average CPU stays above ', h('b', {}, c.cpuUp + '%'), ' for 30 seconds.'),
      h('li', {}, 'A copy stops after 5 minutes below ', h('b', {}, c.cpuDown + '%'), ', newest first.'),
      h('li', {}, 'One change at a time, with at least a minute between changes.'),
      h('li', {}, 'Copies must be interchangeable: keep sessions and uploads in a database, Redis or a shared volume.'))));

  if (!canP(p.id, 'admin')) return h('div', { class: 'grid g2', style: { alignItems: 'start' } }, status, rules);

  const f = Object.assign({}, c);
  const num = (k, attrs) => { const el = h('input', Object.assign({ class: 'inp', type: 'number', value: f[k] || '' }, attrs)); el.addEventListener('input', () => { f[k] = parseInt(el.value, 10) || 0; }); return el; };
  const svc = h('input', { class: 'inp mono', value: f.service, placeholder: 'web', spellcheck: 'false' });
  svc.addEventListener('input', () => { f.service = svc.value; });
  const onBox = h('input', { type: 'checkbox', checked: f.enabled });
  const fields = h('div', { class: 'fgrid' },
    h('label', { class: 'f' }, 'Service to scale', svc, h('span', { class: 'hint' }, 'The compose service name. It must not set container_name or publish a host port: remove its ports: line (expose: is fine), the load balancer publishes the port instead.')),
    h('label', { class: 'f' }, 'Port inside the container', num('port', { min: '1', max: '65535', placeholder: '3000' })),
    h('label', { class: 'f' }, 'Load balancer port on the server', num('publish', { min: '1', max: '65535', placeholder: '8080' }), h('span', { class: 'hint' }, 'Point your domain or reverse proxy here.')),
    h('label', { class: 'f' }, 'Most copies', num('max', { min: '2', max: '3', placeholder: '3' })),
    h('label', { class: 'f' }, 'Add a copy above CPU %', num('cpuUp', { min: '1', max: '400', placeholder: '70' }), h('span', { class: 'hint' }, 'Average per copy, 100 = one full core.')),
    h('label', { class: 'f' }, 'Remove a copy below CPU %', num('cpuDown', { min: '1', max: '399', placeholder: '20' })));
  const showFields = () => { fields.style.display = f.enabled ? '' : 'none'; };
  onBox.addEventListener('change', () => { f.enabled = onBox.checked; showFields(); });
  showFields();
  const save = h('button', { class: 'btn primary', type: 'button', onclick: async () => {
    save.disabled = true;
    try {
      const full = await api('GET', '/api/projects/' + p.id);
      await api('PUT', '/api/projects/' + p.id, Object.assign(projectInput(full), { scale: f }));
      toast(f.enabled ? 'Saved. Deploy to start the load balancer.' : 'Saved. The next deploy removes the load balancer.');
      route();
    } catch (e) { fail(e); save.disabled = false; }
  } }, icon('check'), 'Save');
  const settings = h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('sliders'), 'Settings'), h('div', { class: 'sub' }, 'Changes apply on the next deploy.'))),
    h('div', { class: 'card-b stack' },
      h('label', { class: 'check' }, onBox, h('div', {}, h('b', {}, 'Run one service as 1 to 3 copies behind a load balancer'), h('span', { class: 'hint' }, 'Off by default. Works on the project’s own server only.'))),
      fields, h('div', {}, save)));
  return h('div', { class: 'grid g2', style: { alignItems: 'start' } }, h('div', { class: 'stack' }, status, rules), settings);
}
// previewsPanel is the project's Previews tab: one short-lived stack per
// open pull request, and (for admins) the settings.
const PREVIEW_ST = { waiting: ['warn', 'waiting for a slot'], deploying: ['run', 'deploying'], ready: ['ok', 'ready'], failed: ['bad', 'failed'], removing: ['mute', 'removing'] };
function previewsPanel(p, pbuilds) {
  const wrap = h('div', { class: 'stack' });
  const listBody = h('div', { class: 'card-b' });
  const ghSlot = h('div');
  const buildOf = (id) => pbuilds.find((b) => b.id === id);
  const drawList = (d) => {
    clear(listBody);
    clear(ghSlot);
    const gh = d.github || {};
    if (d.config.enabled && !gh.connected) ghSlot.append(h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, h('b', {}, 'The GitHub App is not connected. '), 'Previews start from its pull request events.')));
    else if (d.config.enabled && gh.connected && !gh.ready) ghSlot.append(h('div', { class: 'callout bad' }, icon('alert'), h('div', {},
      h('b', {}, 'GitHub does not send pull requests to Dockup yet. '), 'On the GitHub App’s settings page, under Permissions & events, add ' + (gh.missing || []).join(' and ') + ', save, then accept the new permission on each installation.',
      gh.settingsUrl ? h('div', { style: { marginTop: '6px' } }, h('a', { class: 'btn xs', href: gh.settingsUrl, target: '_blank', rel: 'noopener' }, icon('external'), 'Open the app on GitHub, then App settings')) : null)));
    if (!d.previews.length) {
      listBody.append(emptyState('branch', d.config.enabled ? 'No open pull requests' : 'Previews are off',
        d.config.enabled ? 'Open a pull request against ' + (p.source.branch || 'main') + ' and its preview starts here.' : (d.eligible ? 'Turn them on to give every pull request its own stack and link.' : d.reason)));
      return;
    }
    const op = canP(p.id, 'operator') && !p.disabled;
    listBody.append(h('div', { class: 'stack' }, d.previews.map((x) => {
      const [tone, label] = PREVIEW_ST[x.status] || ['mute', x.status || 'unknown'];
      const b = buildOf(x.build);
      const acts = [];
      if (x.url && x.status === 'ready') acts.push(h('a', { class: 'btn sm primary', href: x.url, target: '_blank', rel: 'noopener' }, icon('external'), 'Open preview'));
      if (b) acts.push(h('a', { class: 'btn sm', href: '#/builds/' + b.id }, icon('terminal'), 'Build #' + b.number));
      if (op && x.status !== 'removing') {
        acts.push(h('button', { class: 'btn sm', type: 'button', onclick: async () => {
          try { await api('POST', '/api/projects/' + p.id + '/previews/' + x.pr + '/deploy'); toast('Preview of PR #' + x.pr + ' queued'); route(); } catch (e) { fail(e); }
        } }, icon('refresh'), 'Redeploy'));
        acts.push(h('button', { class: 'btn sm danger', type: 'button', onclick: async () => {
          if (!(await confirmDialog('Remove the preview of PR #' + x.pr + '?', 'Stops and removes its containers, volumes, images and checkout. A new push to the pull request starts it again.', { ok: 'Remove' }))) return;
          try { await api('DELETE', '/api/projects/' + p.id + '/previews/' + x.pr); toast('Removing the preview of PR #' + x.pr); route(); } catch (e) { fail(e); }
        } }, icon('trash'), 'Remove'));
      }
      return h('div', { class: 'card', style: { padding: '12px 14px' } },
        h('div', { class: 'flex wrap', style: { gap: '8px', alignItems: 'center' } },
          h('b', {}, 'PR #' + x.pr), x.link ? h('a', { href: x.link, target: '_blank', rel: 'noopener' }, x.title || 'pull request') : h('span', {}, x.title || ''),
          h('span', { class: 'badge ' + tone }, x.status === 'deploying' ? icon('loader', 'spin') : null, label), x.fork ? h('span', { class: 'badge warn' }, 'fork') : null),
        h('div', { class: 'meta', style: { marginTop: '6px' } },
          h('span', {}, icon('branch'), h('b', { class: 'm' }, x.branch || '?')),
          x.author ? h('span', {}, icon('user'), x.author) : null,
          x.commit ? h('span', {}, icon('git'), h('b', { class: 'm' }, short(x.commit))) : null,
          x.port ? h('span', { class: 'm' }, ':' + x.port) : null,
          x.url ? h('span', { class: 'm' }, x.url) : null,
          h('span', { class: 'faint' }, 'pushed ' + ago(x.pushed))),
        acts.length ? h('div', { class: 'flex wrap', style: { gap: '6px', marginTop: '10px' } }, acts) : null);
    })));
  };
  const listCard = h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('branch'), 'Pull request previews'),
    h('div', { class: 'sub' }, 'One stack per open pull request against ' + (p.source.branch || 'main') + ', removed when it closes or merges.'))), listBody);
  wrap.append(ghSlot, listCard);
  const load = async () => { try { const d = await api('GET', '/api/projects/' + p.id + '/previews'); drawList(d); return d; } catch (e) { clear(listBody).append(emptyState('alert', 'Could not load previews', e.message)); return null; } };
  every(10000, load);
  const how = h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('info'), 'How previews run'))),
    h('div', { class: 'card-b' }, h('ul', { class: 'lb-rules' },
      h('li', {}, 'Each preview is its own compose project, ', h('code', {}, (p.stack || 'stack') + '-pr-<n>'), ', on this project’s server.'),
      h('li', {}, 'Only the chosen service is published, on a port from your range. Other host ports and container names are left out.'),
      h('li', {}, 'Volumes and networks get names of their own. The project’s env applies, then the preview env on top.'),
      h('li', {}, 'Pre and post commands, the health check and the load balancer are skipped.'),
      h('li', {}, h('code', {}, 'PREVIEW_PR'), ', ', h('code', {}, 'PREVIEW_URL'), ', ', h('code', {}, 'PREVIEW_PORT'), ' and ', h('code', {}, 'PREVIEW_BRANCH'), ' are set for the compose file.'))));
  if (!canP(p.id, 'admin')) {
    load();
    return h('div', { class: 'grid g2', style: { alignItems: 'start' } }, wrap, how);
  }
  const settingsBody = h('div', { class: 'card-b stack' }, h('div', { class: 'faint' }, 'Loading…'));
  const settings = h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('sliders'), 'Settings'), h('div', { class: 'sub' }, 'Applies to the next preview deploy.'))), settingsBody);
  load().then((d) => {
    if (!d) return;
    clear(settingsBody);
    const f = Object.assign({ enabled: false, service: '', port: 0, portFrom: 0, max: 3, url: '', forks: false, alerts: false, idleDays: 0 }, d.config);
    if (!d.eligible && !f.enabled) { settingsBody.append(h('div', { class: 'callout info' }, icon('info'), h('div', {}, d.reason))); return; }
    const num = (k, attrs) => { const el = h('input', Object.assign({ class: 'inp', type: 'number', value: f[k] || '' }, attrs)); el.addEventListener('input', () => { f[k] = parseInt(el.value, 10) || 0; }); return el; };
    const txt = (k, attrs) => { const el = h('input', Object.assign({ class: 'inp mono', value: f[k] || '', spellcheck: 'false' }, attrs)); el.addEventListener('input', () => { f[k] = el.value; }); return el; };
    const box = (k) => { const el = h('input', { type: 'checkbox', checked: !!f[k] }); el.addEventListener('change', () => { f[k] = el.checked; }); return el; };
    let env = null;
    const envTa = h('textarea', { class: 'inp mono', rows: '5', spellcheck: 'false', placeholder: d.config.hasEnv ? '(saved, encrypted: Show to edit)' : 'DATABASE_URL=postgres://preview-db/app\nAPP_URL=${PREVIEW_URL}' });
    envTa.addEventListener('input', () => { env = envTa.value; });
    const showEnv = d.config.hasEnv ? h('button', { class: 'btn xs', type: 'button', onclick: async () => {
      try { const r = await api('GET', '/api/projects/' + p.id + '/previews/env'); envTa.value = r.env; env = r.env; showEnv.remove(); } catch (e) { fail(e); }
    } }, icon('eye'), 'Show') : null;
    const onBox = h('input', { type: 'checkbox', checked: f.enabled });
    const fields = h('div', { class: 'stack' },
      h('div', { class: 'fgrid' },
        h('label', { class: 'f' }, 'Service to publish', txt('service', { placeholder: 'web' }), h('span', { class: 'hint' }, 'The compose service that serves the app.')),
        h('label', { class: 'f' }, 'Port inside the container', num('port', { min: '1', max: '65535', placeholder: '3000' })),
        h('label', { class: 'f' }, 'First host port', num('portFrom', { min: '1024', max: '65535', placeholder: '9100' }), h('span', { class: 'hint' }, 'Previews use this port and the ones after it, one each.')),
        h('label', { class: 'f' }, 'Previews at once', num('max', { min: '1', max: '10', placeholder: '3' }), h('span', { class: 'hint' }, 'Further pull requests wait for a free slot.')),
        h('label', { class: 'f' }, 'Remove after days without a push', num('idleDays', { min: '0', max: '365', placeholder: '0' }), h('span', { class: 'hint' }, '0 keeps a preview until its pull request closes.'))),
      h('label', { class: 'f' }, 'Preview link', txt('url', { placeholder: 'http://{host}:{port}' }),
        h('span', { class: 'hint' }, 'Use {pr}, {port}, {host}, {branch} and {project}. For example https://pr-{pr}.preview.example.com when your reverse proxy sends that name to port {port}.')),
      h('label', { class: 'f' }, h('span', {}, 'Preview env ', showEnv), envTa,
        h('span', { class: 'hint' }, 'KEY=value lines that replace the project’s values in previews. Point previews at their own database here: otherwise they use the project’s.')),
      h('label', { class: 'check' }, box('forks'), h('div', {}, h('b', {}, 'Also preview pull requests from forks'), h('span', { class: 'hint' }, 'Off by default. A fork’s code is built and run on your server with this project’s env, so only turn this on for people you trust.'))),
      h('label', { class: 'check' }, box('alerts'), h('div', {}, h('b', {}, 'Send this project’s alerts for previews'), h('span', { class: 'hint' }, 'The message names the pull request and has the preview link.'))));
    const showFields = () => { fields.style.display = f.enabled ? '' : 'none'; };
    onBox.addEventListener('change', () => { f.enabled = onBox.checked; showFields(); });
    showFields();
    const save = h('button', { class: 'btn primary', type: 'button', onclick: async () => {
      save.disabled = true;
      try {
        const body = Object.assign({}, f);
        delete body.hasEnv;
        if (env !== null) body.env = env;
        await api('PUT', '/api/projects/' + p.id + '/previews', body);
        toast(f.enabled ? 'Saved. The next pull request gets a preview.' : 'Saved. Running previews stay until you remove them or their pull requests close.');
        route();
      } catch (e) { fail(e); save.disabled = false; }
    } }, icon('check'), 'Save');
    settingsBody.append(h('label', { class: 'check' }, onBox, h('div', {}, h('b', {}, 'Deploy a preview of every pull request'), h('span', { class: 'hint' }, 'Off by default. Needs the GitHub App with pull request events.'))), fields, h('div', {}, save));
  });
  return h('div', { class: 'grid g2', style: { alignItems: 'start' } }, wrap, h('div', { class: 'stack' }, settings, how));
}
function parseEnv(text) {
  const out = [];
  for (const l of (text || '').split('\n')) {
    const t = l.trim(); if (!t) continue;
    if (t.startsWith('#')) { out.push({ k: '', v: t, comment: true }); continue; }
    const i = t.indexOf('=');
    out.push(i < 0 ? { k: t, v: '' } : { k: t.slice(0, i).trim(), v: t.slice(i + 1) });
  }
  return out;
}
const envText = (rows) => rows.filter((r) => r.comment ? r.v : r.k.trim()).map((r) => r.comment ? r.v : r.k.trim() + '=' + r.v).join('\n');

// What a new user should have ready before filling in a project.
// Pre-check: what has to exist before a project can be set up at all. Live
// status for the parts Dockup can see (servers, repository access).
function preCheckState(servers, creds, gh) {
  const ready = servers.filter((s) => s.online && s.docker);
  const access = gh && gh.connected ? 'GitHub App connected' : creds.length ? creds.length + ' credential' + (creds.length > 1 ? 's' : '') + ' saved' : null;
  return { ready, access, summary: (ready.length ? ready.length + ' Docker host' + (ready.length > 1 ? 's' : '') + ' ready' : 'no Docker host ready') + ' · ' + (access || 'public repos only') };
}
function preCheck(servers, creds, gh) {
  const { ready, access } = preCheckState(servers, creds, gh);
  const item = (ic, t, d, st, act) => h('div', { class: 'pc-item ' + (st ? st[0] : 'info') },
    h('div', { class: 'ic' }, icon(st && st[0] === 'ok' ? 'check' : st && st[0] === 'bad' ? 'x' : ic)),
    h('div', { class: 'grow' }, h('b', {}, t), h('span', {}, md(d)), st ? h('span', { class: 'bys-st ' + (st[0] === 'bad' ? 'warn' : st[0]) }, st[1]) : null),
    act || null);
  return h('div', { class: 'stack' },
    ready.length ? h('div', { class: 'callout info' }, icon('check'), h('div', {}, h('b', {}, 'Good to go. '), 'A server can run the stack; the rest you confirm yourself.'))
      : h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, h('b', {}, 'No server can run a stack yet. '), 'You can still fill everything in, but the first deploy will fail until a server with Docker is online.')),
    h('div', { class: 'pc-list' },
      item('server', 'A server with Docker', 'Docker with the compose plugin, here or on a server running the agent.',
        ready.length ? ['ok', ready.map((x) => x.name).join(', ')] : ['bad', 'none ready'],
        ready.length ? null : h('a', { class: 'btn sm', href: '#/servers?add=1' }, icon('plus'), 'Add server')),
      item('git', 'A compose file', '`compose.yaml` at the repository root, or note its path, e.g. `deploy/compose.prod.yml`. For a path project: the folder on the server.', null, guideLink('prepare')),
      item('key', 'Access to the repository', 'Public repositories need nothing. Private: the GitHub App, or a token / deploy key under Credentials.',
        access ? ['ok', access] : ['info', 'only public repositories so far'],
        access ? null : h('a', { class: 'btn sm ghost', href: '#/credentials' }, icon('key'), 'Credentials'))),
    h('div', { class: 'bys-foot' }, h('span', {}, h('b', {}, 'Git or path? '), 'Choose a git repository for history, webhooks and rollback; a path on the server for a folder you manage by hand.'),
      h('a', { class: 'btn sm ghost', href: '#/welcome/project' }, icon('play'), 'Guided setup')));
}

// A picked logo: an SVG is sent as drawn; any other picture is fitted into a
// 256 px square PNG with a clear background, which also drops its metadata.
async function prepLogo(file) {
  if (file.type === 'image/svg+xml' || /\.svg$/i.test(file.name)) {
    if (file.size > 512 * 1024) throw new Error('The SVG is larger than 512 KB');
    return new Blob([await file.text()], { type: 'image/svg+xml' });
  }
  if (!/^image\/(png|jpeg|gif|webp)$/.test(file.type)) throw new Error('Use a PNG, JPEG, GIF, WebP or SVG file');
  if (file.size > 10 * 1024 * 1024) throw new Error('The picture is larger than 10 MB');
  let bmp;
  try { bmp = await createImageBitmap(file); } catch (e) { throw new Error('This picture could not be read'); }
  const S = 256, k = Math.min(S / bmp.width, S / bmp.height);
  const w = Math.max(1, Math.round(bmp.width * k)), ht = Math.max(1, Math.round(bmp.height * k));
  const c = document.createElement('canvas'); c.width = c.height = S;
  const g = c.getContext('2d'); g.imageSmoothingQuality = 'high';
  g.drawImage(bmp, (S - w) / 2, (S - ht) / 2, w, ht);
  if (bmp.close) bmp.close();
  const blob = await new Promise((res) => c.toBlob(res, 'image/png'));
  if (!blob) throw new Error('This picture could not be converted');
  return blob;
}
const blobDataUrl = (blob) => new Promise((res, rej) => { const r = new FileReader(); r.onload = () => res(r.result); r.onerror = () => rej(new Error('Could not preview the logo')); r.readAsDataURL(blob); });

// Project templates: the whole project as one file (dockup.yml with a
// project: section). Download it blank or filled in, edit it on your own
// machine and upload it, or load .dockup/dockup.yml from the repository.
// Nothing is saved here: the file fills in the form, the changes are listed,
// and the project is saved with the usual Save. See docs/config-templates.md.
let pendingImport = null; // { key, form, env, changes, warnings, from } for the next pageEdit
function tplFields(fields) {
  return h('div', { class: 'tpl-sheet' }, fields.map((x) => {
    const blank = !x.group && x.value === '';
    return h('div', { class: 'tpl-row' + (x.group ? ' grp' : ''), style: { paddingLeft: (x.depth * 18 + 4) + 'px' } },
      h('span', { class: 'tpl-k mono' }, x.label + ':'),
      x.group ? null : blank ? h('span', { class: 'tpl-blank', 'aria-label': 'blank' }) : h('span', { class: 'tpl-v mono', title: x.value }, x.value),
      x.deploy && x.depth === 0 ? h('span', { class: 'badge mute tpl-git', title: 'A deploy reads this from .dockup/dockup.yml when the project allows it' }, icon('git'), 'git') : null,
      x.hint ? h('span', { class: 'tpl-h' }, x.hint.split('\n')[0]) : null);
  }));
}
function saveText(name, text) {
  const url = URL.createObjectURL(new Blob([text], { type: 'application/yaml' }));
  const a = h('a', { href: url, download: name, style: { display: 'none' } });
  document.body.append(a); a.click(); a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 5000);
}
// templateDialog: ctx = { project: saved project or null, form: () => current
// form, env: () => env text when loaded in the editor (else null), key }.
function templateDialog(ctx) {
  const isNew = !ctx.project;
  let blank = isNew, cur = null, busyNow = false;
  const body = h('div', { class: 'stack' });
  const dlg = modal({ title: 'Project template', wide: true,
    sub: 'The whole project as one file. Fill in the blanks on your own machine and upload it, or keep it in the repository as .dockup/dockup.yml and load it from there.',
    body, actions: [{ label: 'Close', run: () => true }] });
  const req = (extra) => Object.assign({ project: ctx.project ? ctx.project.id : '', form: ctx.form(), env: ctx.env() }, extra);
  const errBox = h('div');
  const showErr = (e) => { clear(errBox).append(h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, e.message || String(e)))); };
  const sheet = h('div', { class: 'tpl-wrap' }, h('div', { class: 'faint' }, 'Loading…'));
  const load = async () => {
    clear(sheet).append(h('div', { class: 'faint' }, 'Loading…'));
    try { cur = await api('POST', '/api/projects/template', req({ blank })); clear(sheet).append(tplFields(cur.fields)); }
    catch (e) { clear(sheet); showErr(e); }
  };
  const fileIn = h('input', { type: 'file', accept: '.yml,.yaml,text/yaml,application/yaml,text/plain', style: { display: 'none' } });
  const run = async (btn, extra, from) => {
    if (busyNow) return;
    busyNow = true; clear(errBox); busy(btn, true, 'Reading…');
    try { preview(await api('POST', '/api/projects/import', req(extra)), from); }
    catch (e) { showErr(e); }
    finally { busyNow = false; busy(btn, false); }
  };
  const upBtn = h('button', { type: 'button', class: 'btn', onclick: () => { fileIn.value = ''; fileIn.click(); } }, icon('arrowup'), 'Upload a filled file');
  fileIn.addEventListener('change', async () => {
    const file = fileIn.files && fileIn.files[0];
    if (!file) return;
    if (file.size > 64 * 1024) { showErr(new Error('The file is larger than 64 KB: is it the right one?')); return; }
    run(upBtn, { text: await file.text() }, file.name);
  });
  const f0 = ctx.form();
  const gitOk = f0.source.kind === 'git' && (f0.source.repo || '').trim();
  const gitBtn = h('button', { type: 'button', class: 'btn', disabled: !gitOk, title: gitOk ? '' : 'Choose a git repository under Source first',
    onclick: () => run(gitBtn, { git: true }, '.dockup/dockup.yml on ' + (f0.source.branch || 'main')) }, icon('git'), 'Load from git');
  const seg = h('div', { class: 'seg' }, [['Blank', true], [isNew ? 'What is filled in' : 'This project', false]].map(([label, v]) =>
    h('button', { type: 'button', class: 'seg-b' + (blank === v ? ' on' : ''), onclick: (e) => { blank = v; seg.querySelectorAll('.seg-b').forEach((b) => b.classList.remove('on')); e.currentTarget.classList.add('on'); load(); } }, label)));
  const dlBtn = h('button', { type: 'button', class: 'btn primary', onclick: () => { if (cur) saveText(cur.name, cur.text); } }, icon('download'), 'Download');
  const main = () => {
    clear(body).append(
      h('div', { class: 'flex wrap', style: { gap: '8px', alignItems: 'center' } }, seg, h('span', { class: 'grow' }),
        dlBtn, copyBtn(() => cur ? cur.text : '', 'Template')),
      h('div', { class: 'hint' }, 'A blank line changes nothing when you upload; "" sets an empty value. Env values are never in the file: an empty value keeps the one saved here. Servers and credentials are named, never written out.'),
      sheet,
      h('div', { class: 'tpl-in' }, h('div', { class: 'grow' }, h('b', {}, 'Fill in the form from a file'),
        h('span', { class: 'hint' }, 'You see every change before anything is saved. ', h('span', { class: 'mono' }, '.dockup/dockup.yml'), ' is read from ' + (gitOk ? (f0.source.branch || 'main') + ' of the repository under Source.' : 'the repository once Source has one.'))),
        h('div', { class: 'flex', style: { gap: '6px' } }, upBtn, gitBtn, fileIn)),
      errBox);
    load();
  };
  const preview = (r, from) => {
    const ch = r.changes || [], warn = r.warnings || [];
    clear(body).append(
      h('div', { class: 'callout info' }, icon('file'), h('div', {}, h('b', {}, from), r.commit ? ' at ' + r.commit.slice(0, 7) : '', ': ',
        ch.length ? ch.length + ' change' + (ch.length > 1 ? 's' : '') + ' to the form.' : 'it changes nothing in the form.')),
      warn.length ? h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, warn.map((w) => h('div', {}, w)))) : null,
      ch.length ? h('div', { class: 'tpl-diff' }, ch.map((c) => h('div', { class: 'tpl-drow' }, h('span', { class: 'mono tpl-k' }, c.key),
        c.key === 'project.env' ? h('span', {}, h('b', {}, c.from + ': '), h('span', { class: 'mono' }, c.to))
          : h('span', {}, h('span', { class: 'mono faint tpl-from' }, c.from === '' ? '(blank)' : c.from), ' → ', h('span', { class: 'mono' }, c.to === '' ? '(blank)' : c.to))))) : null,
      h('div', { class: 'flex', style: { gap: '8px', justifyContent: 'flex-end' } },
        h('button', { type: 'button', class: 'btn ghost', onclick: main }, icon('left'), 'Back'),
        ch.length ? h('button', { type: 'button', class: 'btn primary', onclick: () => {
          pendingImport = { key: ctx.key, form: r.form, env: r.env === undefined ? null : r.env, changes: ch, from };
          dlg.close(); ctx.apply();
        } }, icon('check'), 'Fill in the form') : null));
  };
  main();
}

async function pageEdit(id) {
  const main = shell('projects');
  if (id ? !canP(id, 'admin') : !can('admin')) { main.append(emptyState('lock', 'Admins only', id ? 'Only admins of this project can change it, because hooks and compose files run with full privileges.' : 'Only hub admins can add projects.')); return; }
  const isNew = !id;
  let p = null, servers = [], creds = [], gh = null;
  try {
    [servers, creds, gh] = await Promise.all([api('GET', '/api/servers'), api('GET', '/api/credentials'), api('GET', '/api/github').catch(() => null)]);
    if (!isNew) p = await api('GET', '/api/projects/' + id);
  } catch (e) { main.append(emptyState('alert', 'Could not load', e.message)); return; }
  // a new project can continue a saved draft (#/projects/new?draft=<id>)
  let draftId = null, draftData = null, draftTimer = null, draftStop = false, draftChain = Promise.resolve();
  const draftParam = isNew ? new URLSearchParams(location.hash.split('?')[1] || '').get('draft') : null;
  if (draftParam) {
    try { draftData = (await api('GET', '/api/drafts/' + encodeURIComponent(draftParam))).data; draftId = draftParam; }
    catch (e) { toast('That draft is no longer there, so this is a new project', 'warn'); history.replaceState(null, '', '#/projects/new'); lastHash = location.hash; }
  }
  await refreshSummary(); refreshNav();
  const folders = [...new Set((summary ? summary.projects : []).map((x) => x.folder).filter(Boolean))].sort();
  const base = draftData || p || { serverId: (servers.find((s) => s.local) || servers[0] || {}).id, source: { kind: 'git', branch: 'main' } };
  // a template file the person just uploaded or loaded from git fills the form
  const tplKey = id || 'new';
  const pend = pendingImport && pendingImport.key === tplKey ? pendingImport : null;
  pendingImport = null;
  const f = projectInput(pend ? Object.assign({}, pend.form, { noAutoRollback: pend.form.autoRollback === false }) : base);
  let envRows = pend && pend.env !== null ? parseEnv(pend.env) : draftData && draftData._env ? parseEnv(draftData._env) : null; // null = not loaded (keep stored value)
  let envRaw = false;
  const initial = JSON.stringify(projectInput(base));
  let dirty = false;
  let logoNew = null; // project icon change, applied on save: { blob, url } | 'remove' | null
  const isDirty = () => JSON.stringify(f) !== initial || envRows !== null || logoNew !== null;
  const bindings = [];
  let updNav = () => {};
  const markDirty = () => { dirty = isDirty(); savebar.classList.toggle('hidden', !dirty && !isNew); updNav(); queueDraft(); };
  // Drafts: a new project with real details in it is saved as a draft a
  // moment after each change. A blank form is never saved, and clearing the
  // form again removes its draft.
  function hasDetails() {
    const t = (v) => String(v || '').trim();
    return !!(t(f.name) || t(f.desc) || t(f.folder) || t(f.source.repo) || t(f.source.path) || t(f.source.composeFile) || t(f.source.checkoutDir) ||
      t(f.envFile) || t(f.profiles) || t(f.preCmd) || t(f.postCmd) || t(f.healthUrl) || t(f.cron) ||
      f.params.some((x) => t(x.name)) || f.files.some((x) => t(x.src)) || f.notifyUrls.some((x) => t(x)) || f.alerts.length ||
      (envRows && envRows.some((r) => !r.comment && t(r.k))));
  }
  function draftPayload() { return Object.assign({}, f, { _env: envRows !== null ? envText(envRows) : null }); }
  function setDraftNote(text) { try { draftNote.textContent = text; } catch (e) { /* not drawn yet */ } }
  async function writeDraft() {
    if (!isNew || draftStop) return;
    if (hasDetails()) {
      const r = await api('PUT', '/api/drafts/' + (draftId || 'new'), { data: draftPayload() });
      if (!draftId && !draftStop) { draftId = r.id; if (location.hash.startsWith('#/projects/new')) { history.replaceState(null, '', '#/projects/new?draft=' + draftId); lastHash = location.hash; } }
      setDraftNote('Draft saved ' + new Date().toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' }));
    } else if (draftId) {
      const id = draftId; draftId = null;
      await api('DELETE', '/api/drafts/' + id + '?quiet=1').catch(() => {});
      if (location.hash.startsWith('#/projects/new')) { history.replaceState(null, '', '#/projects/new'); lastHash = location.hash; }
      setDraftNote('');
    }
  }
  function flushDraft() {
    clearTimeout(draftTimer); draftTimer = null;
    draftChain = draftChain.then(writeDraft).catch((e) => { if (e && e.status !== 401) setDraftNote('Draft not saved: ' + e.message); });
    return draftChain;
  }
  function queueDraft() {
    if (!isNew || draftStop) return;
    clearTimeout(draftTimer);
    draftTimer = setTimeout(flushDraft, 1200);
  }
  // leaving a new project with details: keep it as a draft, discard it, or stay
  function askLeaveNew() {
    return new Promise((resolve) => {
      let done = false;
      const end = (v) => { done = true; resolve(v); return true; };
      modal({ title: 'Keep this project as a draft?', tone: 'info', focus: 'primary',
        body: h('div', { class: 'sub', style: { marginTop: 0 } }, 'It stays under Drafts on the Projects page, so you can finish it later. It will not deploy until you create it.'),
        onclose: () => { if (!done) resolve(false); },
        actions: [
          { label: 'Discard', kind: 'danger', run: async () => { draftStop = true; clearTimeout(draftTimer); await draftChain;
            if (draftId) await api('DELETE', '/api/drafts/' + draftId).catch(() => {}); draftId = null; return end(true); } },
          { label: 'Stay', run: () => end(false) },
          { label: 'Keep draft', kind: 'primary', run: async () => { await flushDraft(); draftStop = true; toast('Saved as a draft'); return end(true); } }] });
    });
  }
  const inp = (path, opts) => {
    const { tag, mono, after, ...attrs } = opts || {};
    const get = () => path.split('.').reduce((o, k) => o[k], f);
    const set = (v) => { const ks = path.split('.'); const last = ks.pop(); ks.reduce((o, k) => o[k], f)[last] = v; };
    const num = attrs.type === 'number';
    const el = h(tag === 'textarea' ? 'textarea' : 'input', Object.assign({ class: 'inp' + (mono ? ' mono' : ''), spellcheck: mono ? 'false' : null }, attrs));
    el.value = num && !get() ? '' : get();
    el.addEventListener('input', () => { set(num ? (parseInt(el.value, 10) || 0) : el.value); markDirty(); if (after) after(); });
    bindings.push(el);
    return el;
  };
  const chk = (path, title, text) => {
    const el = h('input', { type: 'checkbox', checked: path.split('.').reduce((o, k) => o[k], f) });
    el.addEventListener('change', () => { const ks = path.split('.'); const last = ks.pop(); ks.reduce((o, k) => o[k], f)[last] = el.checked; markDirty(); });
    return h('label', { class: 'check' }, el, h('div', {}, h('b', {}, title), text ? h('span', { class: 'hint' }, text) : null));
  };
  const cacheField = () => {
    const el = h('select', { class: 'inp', onchange: () => { f.noCache = el.value === 'off'; markDirty(); } },
      [['on', 'With cache (faster)'], ['off', 'Without cache (from scratch)']].map(([v, l]) => h('option', { value: v, selected: (v === 'off') === !!f.noCache }, l)));
    return el;
  };
  const SEC_GUIDE = { general: 'server', source: 'source', env: 'env', steps: 'lifecycle', triggers: 'automate', alerts: 'operate' };
  // each section is a definition; the expandable cards are built further down
  const section = (sid, title, sub, ...content) => ({ sid, title, sub, content });
  const req = (t) => h('span', {}, t, h('span', { class: 'req', title: 'Required' }, ' *'));

  const plural = (n, w) => n + ' ' + w + (n === 1 ? '' : 's');
  // --- general
  // target server: one selectable card per server
  const serverPick = h('div', { class: 'sv-pick', role: 'radiogroup', 'aria-label': 'Target server' });
  const drawServers = () => {
    clear(serverPick);
    servers.forEach((sv) => {
      const on = sv.id === f.serverId;
      const ready = sv.online && sv.docker;
      const tone = ready ? 'ok' : sv.online ? 'warn' : 'bad';
      serverPick.append(h('button', { type: 'button', role: 'radio', 'aria-checked': on ? 'true' : 'false', tabindex: on || (!f.serverId && sv === servers[0]) ? '0' : '-1', class: 'sv-opt' + (on ? ' on' : '') + (ready ? '' : ' dim'),
        onclick: () => { if (f.serverId === sv.id) return; f.serverId = sv.id; markDirty(); drawServers(); },
        onkeydown: (e) => {
          const i = servers.indexOf(sv), d = e.key === 'ArrowRight' || e.key === 'ArrowDown' ? 1 : e.key === 'ArrowLeft' || e.key === 'ArrowUp' ? -1 : 0;
          if (!d || !servers.length) return;
          e.preventDefault(); const n = servers[(i + d + servers.length) % servers.length];
          f.serverId = n.id; markDirty(); drawServers(); const b = serverPick.querySelectorAll('.sv-opt')[servers.indexOf(n)]; if (b) b.focus();
        } },
        h('span', { class: 'sv-opt-h' },
          h('span', { class: 'sv-opt-ic' }, icon(sv.local ? 'box' : 'server')),
          h('span', { class: 'sv-opt-t' }, h('b', {}, sv.name), h('span', {}, [sv.hostname, sv.os].filter(Boolean).join(' · ') || (sv.local ? 'this machine' : 'agent not connected yet'))),
          h('span', { class: 'sv-opt-check' }, icon('check'))),
        h('span', { class: 'sv-opt-meta' },
          h('span', { class: 'badge ' + tone }, h('span', { class: 'dot ' + tone }), sv.online ? (ready ? 'online' : 'no Docker') : 'offline'),
          h('span', { class: 'sv-chip' }, icon('box'), sv.docker ? 'Docker ' + sv.docker : 'Docker –'),
          h('span', { class: 'sv-chip' }, icon('activity'), sv.local ? 'built-in' : 'agent ' + (sv.version || '–')),
          h('span', { class: 'sv-chip' }, icon('grid'), plural(sv.projects || 0, 'project')))));
    });
    if (can('admin')) serverPick.append(h('a', { class: 'sv-opt sv-add', href: '#/servers?add=1' }, h('span', { class: 'sv-opt-h' }, h('span', { class: 'sv-opt-ic' }, icon('plus')),
      h('span', { class: 'sv-opt-t' }, h('b', {}, 'Add a server'), h('span', {}, 'Run the agent on another machine')))));
  };
  drawServers();
  const folderInp = inp('folder', { list: 'dockup-folders', placeholder: 'e.g. Core Services (optional)' });
  // project icon: a logo of your own, or Dockhand when there is none
  const logoSlot = h('div', { class: 'logo-pick' });
  const logoFile = h('input', { type: 'file', class: 'hidden', accept: 'image/png,image/jpeg,image/gif,image/webp,image/svg+xml,.svg', 'aria-label': 'Logo file',
    onchange: async (e) => {
      const file = e.target.files[0]; e.target.value = '';
      if (!file) return;
      try { const blob = await prepLogo(file); setLogo({ blob, url: await blobDataUrl(blob) }); } catch (err) { toast(err.message, 'bad'); }
    } });
  const setLogo = (v) => { logoNew = v; markDirty(); drawLogo(); };
  const drawLogo = () => {
    const cur = logoNew === 'remove' ? null : logoNew ? logoNew.url : projLogoUrl(p);
    const tile = cur ? h('span', { class: 'proj-logo lg' }, h('img', { src: cur, alt: 'Project logo' })) : mascot('happy', null, 'logo-dh');
    clear(logoSlot).append(tile, h('div', { class: 'logo-pick-b' },
      h('div', { class: 'flex wrap' },
        h('button', { type: 'button', class: 'btn sm', onclick: () => logoFile.click() }, icon('image'), cur ? 'Replace logo' : 'Upload logo'),
        cur ? h('button', { type: 'button', class: 'btn sm ghost', onclick: () => setLogo(p && p.logo ? 'remove' : null) }, icon('trash'), 'Remove') : null,
        logoNew ? h('button', { type: 'button', class: 'btn sm ghost', onclick: () => setLogo(null) }, 'Undo') : null),
      h('span', { class: 'hint' }, logoNew ? (logoNew === 'remove' ? 'Dockhand comes back when you save.' : 'Uploaded when you ' + (isNew ? 'create the project' : 'save') + '.')
        : 'PNG, JPEG, GIF, WebP or SVG. Pictures are fitted into a 256 px square. Without a logo, Dockhand is shown.')));
  };
  drawLogo();
  const general = section('general', 'General', 'Project identity and the server that runs it.',
    h('div', { class: 'fgrid' }, h('label', { class: 'f' }, req('Project name'), inp('name', { required: true, maxlength: '80', placeholder: 'payments-api' })),
      h('label', { class: 'f' }, 'Folder', folderInp, h('datalist', { id: 'dockup-folders' }, folders.map((x) => h('option', { value: x })))),
      h('div', { class: 'f full' }, h('span', {}, 'Project icon ', h('span', { class: 'hint' }, '(optional)')), logoSlot, logoFile),
      h('label', { class: 'f full' }, h('span', {}, 'Description ', h('span', { class: 'hint' }, '(optional)')), inp('desc', { tag: 'textarea', maxlength: '500', rows: '2', style: { minHeight: '52px', fontFamily: 'var(--font)' } })),
      h('div', { class: 'f full' }, h('span', {}, req('Target server')), serverPick, h('span', { class: 'hint' }, 'Builds run on this server. A server needs to be online with Docker for the deploy to start.'))));

  // --- source
  const srcBody = h('div', { class: 'stack' });
  const gitCreds = () => creds.filter((c) => isGitKind(c.kind));
  const credSel = () => h('select', { class: 'inp', onchange: (e) => { f.source.credentialId = e.target.value; markDirty(); } },
    h('option', { value: '' }, 'None (public repository)'), gitCreds().map((c) => h('option', { value: c.id, selected: c.id === f.source.credentialId }, c.name + ' (' + (c.kind === 'ssh-key' ? 'SSH key' : 'access token') + ')')));
  const drawSrc = () => {
    clear(srcBody);
    srcBody.append(h('div', { class: 'seg' },
      h('button', { type: 'button', class: f.source.kind === 'git' ? 'on' : '', onclick: () => { f.source.kind = 'git'; markDirty(); drawSrc(); } }, icon('git'), 'Git repository'),
      h('button', { type: 'button', class: f.source.kind === 'path' ? 'on' : '', onclick: () => { f.source.kind = 'path'; markDirty(); drawSrc(); } }, icon('folder'), 'Compose path on server')));
    if (f.source.kind === 'git' && gh && gh.connected) {
      const viaApp = !!f.source.installation || ghMode;
      srcBody.append(h('div', { class: 'seg' },
        h('button', { type: 'button', class: viaApp ? 'on' : '', onclick: () => { ghMode = true; if (!f.source.installation && gh.installations[0]) f.source.installation = gh.installations[0].id; markDirty(); drawSrc(); } }, icon('git'), 'GitHub App'),
        h('button', { type: 'button', class: viaApp ? '' : 'on', onclick: () => { ghMode = false; f.source.installation = 0; markDirty(); drawSrc(); } }, icon('key'), 'URL and credential')));
      if (viaApp) { srcBody.append(ghSource(), checkoutField(), modeBlock()); return; }
    }
    if (f.source.kind === 'git') {
      srcBody.append(h('div', { class: 'fgrid' },
        h('label', { class: 'f full' }, req('Repository URL'), inp('source.repo', { mono: true, placeholder: 'https://github.com/org/app.git  or  git@github.com:org/app.git' }),
          h('span', { class: 'hint' }, 'Do not put tokens in the URL: add a credential instead.')),
        h('label', { class: 'f' }, 'Branch', inp('source.branch', { mono: true, placeholder: 'main' })),
        f.dockerfile.enabled ? null : h('label', { class: 'f' }, h('span', {}, 'Compose file ', h('span', { class: 'hint' }, '(relative to repo root)')), inp('source.composeFile', { mono: true, placeholder: 'auto: compose.yaml, docker-compose.yml…' })),
        h('label', { class: 'f full' }, 'Git credential', credSel(), gitCreds().length ? null : h('span', { class: 'hint' }, 'No credentials yet. ', h('a', { href: '#/credentials' }, 'Add one'), ' for private repositories.'))),
        checkoutField(), modeBlock());
    } else {
      const dfOn = f.dockerfile.enabled, more = f.source.moreCompose || [];
      srcBody.append(h('label', { class: 'f' }, req(dfOn ? 'Folder on the server' : 'Compose directory or file on the server'), inp('source.path', { mono: true, placeholder: dfOn ? '/opt/apps/blog' : '/opt/stacks/blog' }),
        h('span', { class: 'hint' }, dfOn ? 'Absolute path of the folder that holds the Dockerfile on the target server.' : 'Absolute path on the target server. With Docker, Dockup mounts it at the same path for each deploy.')),
        !dfOn && (more.length || f.source.projectDir) ? h('div', { class: 'callout info' }, icon('layers'), h('div', {},
          more.length ? h('div', {}, 'Also layered on top, in this order: ', more.map((x, i) => [i ? ', ' : '', h('code', {}, x)])) : null,
          f.source.projectDir ? h('div', {}, 'Compose project folder: ', h('code', {}, f.source.projectDir)) : null,
          h('div', { class: 'hint' }, 'Kept from the running stack this project was adopted from.'))) : null,
        modeBlock());
    }
    if (isNew && can('admin')) srcBody.prepend(h('div', { class: 'callout info' }, icon('stacks'), h('div', { class: 'grow' },
      h('b', {}, 'Already running on a server? '), 'Adopt the stack instead: Dockup takes over its compose files and project name without redeploying it.'),
      h('button', { type: 'button', class: 'btn sm', onclick: () => { const sv = servers.find((x) => x.id === f.serverId); if (sv) stacksDialog(sv); else toast('Pick the target server under General first', 'warn'); } }, 'Find running stacks')));
  };
  // Compose file or Dockerfile only: for a Dockerfile, Dockup writes the
  // compose file at deploy time (never into the repository)
  const hasEnvNow = () => !!(f.envFile || (envRows ? envRows.some((r) => !r.comment && r.k) : p && p.hasEnv));
  const modeBlock = () => {
    const d = f.dockerfile, on = d.enabled;
    const box = h('div', { class: 'stack df-mode' });
    box.append(h('div', { class: 'f' }, h('span', {}, 'How it deploys'), h('div', { class: 'seg' },
      h('button', { type: 'button', class: on ? '' : 'on', onclick: () => { d.enabled = false; markDirty(); drawSrc(); } }, icon('compose'), 'Compose file'),
      h('button', { type: 'button', class: on ? 'on' : '', onclick: () => { d.enabled = true; markDirty(); drawSrc(); } }, icon('container'), 'Dockerfile only')),
      h('span', { class: 'hint' }, on ? 'No compose file needed: Dockup writes a small one for the Dockerfile at each deploy, in its own folder. Nothing is added to your repository.'
        : 'Pick Dockerfile only when the repository or folder has a Dockerfile and no compose file.')));
    if (!on) return box;
    const pre = h('textarea', { class: 'inp mono df-compose', rows: '12', spellcheck: 'false', 'aria-label': 'Compose file' });
    const note = h('div', { class: 'flex wrap', style: { gap: '8px', alignItems: 'center' } });
    const drawPre = () => {
      const custom = !!d.compose.trim();
      pre.value = custom ? d.compose : generatedCompose(d, hasEnvNow());
      pre.readOnly = !custom;
      pre.classList.toggle('ro', !custom);
      clear(note).append(h('span', { class: 'hint grow' }, custom ? 'You edited this file, so Dockup deploys it as it is and the fields above no longer change it.'
        : 'Written from the fields above at each deploy. Env variables reach the container through an env file Dockup keeps outside the build folder.'),
        custom ? h('button', { type: 'button', class: 'btn xs ghost', onclick: async () => {
          if (!(await confirmDialog('Use the written compose file again?', 'Your edits are dropped, and Dockup writes the file from the fields again.', { ok: 'Drop my edits' }))) return;
          d.compose = ''; markDirty(); drawPre(); } }, icon('refresh'), 'Use the written file')
          : h('button', { type: 'button', class: 'btn xs', onclick: () => { d.compose = pre.value; markDirty(); drawPre(); pre.focus(); } }, icon('edit'), 'Edit it by hand'));
    };
    pre.addEventListener('input', () => { if (!pre.readOnly) { d.compose = pre.value; markDirty(); } });
    const num = (path, ph) => inp(path, { type: 'number', min: '1', max: '65535', placeholder: ph, after: drawPre });
    const restart = h('select', { class: 'inp', onchange: (e) => { d.restart = e.target.value; markDirty(); drawPre(); } },
      [['', 'unless-stopped (default)'], ['always', 'always'], ['on-failure', 'on-failure'], ['no', 'no']].map(([v, l]) => h('option', { value: v, selected: (d.restart || '') === v }, l)));
    box.append(h('div', { class: 'fgrid' },
      h('label', { class: 'f' }, h('span', {}, 'Build context ', h('span', { class: 'hint' }, '(relative to the ' + (f.source.kind === 'git' ? 'repo root' : 'folder') + ')')), inp('dockerfile.context', { mono: true, placeholder: '.', after: drawPre })),
      h('label', { class: 'f' }, h('span', {}, 'Dockerfile ', h('span', { class: 'hint' }, '(relative to the build context)')), inp('dockerfile.dockerfile', { mono: true, placeholder: 'Dockerfile', after: drawPre })),
      h('label', { class: 'f' }, h('span', {}, 'Container port ', h('span', { class: 'hint' }, '(the port your app listens on)')), num('dockerfile.port', 'e.g. 3000')),
      h('label', { class: 'f' }, h('span', {}, 'Host port ', h('span', { class: 'hint' }, '(on the server)')), num('dockerfile.publish', 'same as the container port')),
      h('label', { class: 'f' }, 'Service name', inp('dockerfile.service', { mono: true, placeholder: 'app', after: drawPre })),
      h('label', { class: 'f' }, 'Restart policy', restart)),
      h('div', { class: 'f' }, h('span', {}, 'Compose file Dockup deploys with'), pre, note));
    drawPre();
    return box;
  };
  // where the repository is cloned on the server; empty keeps Dockup's own folder
  const checkoutField = () => h('label', { class: 'f' }, h('span', {}, 'Checkout folder ', h('span', { class: 'hint' }, '(optional)')),
    inp('source.checkoutDir', { mono: true, placeholder: 'default: <data dir>/checkouts/<project>' }),
    h('span', { class: 'hint' }, 'Absolute path on the target server where the repository is cloned. Leave empty for the default. It must be new or empty. With Docker, nothing to mount: Dockup runs the deploy in a short-lived helper container that mounts this folder at the same path.'));
  // GitHub App: pick an installation, then one of the repositories it can read
  let ghMode = !!(gh && gh.connected && gh.installations.length && isNew);
  if (ghMode && !f.source.installation) f.source.installation = gh.installations[0].id;
  const repoCache = {};
  const ghSource = () => {
    const box = h('div', { class: 'stack' });
    if (!gh.installations.length) {
      box.append(h('div', { class: 'callout info' }, icon('info'), h('div', {}, 'The GitHub App is not installed on any account yet. ',
        h('a', { href: gh.installUrl }, 'Install it'), ' on the repositories you deploy, then come back.')));
      return box;
    }
    const instSel = h('select', { class: 'inp', onchange: () => { f.source.installation = Number(instSel.value); f.source.repo = ''; markDirty(); drawSrc(); } },
      gh.installations.map((i) => h('option', { value: String(i.id), selected: i.id === f.source.installation }, i.account + (i.accountType === 'Organization' ? ' (organization)' : '') + (i.suspended ? ' · suspended' : ''))));
    const repoSel = h('select', { class: 'inp', disabled: true }, h('option', { value: '' }, 'Loading repositories…'));
    const branchInp = inp('source.branch', { mono: true, placeholder: 'main' });
    const inst = f.source.installation;
    const fill = (list) => {
      clear(repoSel).append(h('option', { value: '' }, list.length ? 'Choose a repository…' : 'No repositories: grant the app access on GitHub'),
        list.map((r) => h('option', { value: r.cloneUrl, selected: r.cloneUrl === f.source.repo }, r.fullName + (r.private ? ' 🔒' : ''))));
      repoSel.disabled = !list.length;
      repoSel.onchange = () => {
        const r = list.find((x) => x.cloneUrl === repoSel.value);
        f.source.repo = repoSel.value;
        if (r && (!f.source.branch || f.source.branch === 'main')) { f.source.branch = r.defaultBranch || 'main'; branchInp.value = f.source.branch; }
        markDirty();
      };
    };
    (repoCache[inst] = repoCache[inst] || api('GET', '/api/github/installations/' + inst + '/repos')).then(fill)
      .catch((e) => { delete repoCache[inst]; clear(repoSel).append(h('option', { value: '' }, 'Could not list repositories')); fail(e); });
    const cur = gh.installations.find((i) => i.id === inst);
    box.append(h('div', { class: 'fgrid' },
      h('label', { class: 'f' }, 'GitHub account', instSel, h('span', { class: 'hint' }, h('a', { href: gh.installUrl }, 'Install on another account'), cur ? [' · ', h('a', { href: cur.htmlUrl }, 'choose repositories')] : null)),
      h('label', { class: 'f' }, 'Repository', repoSel),
      h('label', { class: 'f' }, 'Branch', branchInp),
      f.dockerfile.enabled ? null : h('label', { class: 'f' }, h('span', {}, 'Compose file ', h('span', { class: 'hint' }, '(relative to repo root)')), inp('source.composeFile', { mono: true, placeholder: 'auto: compose.yaml, docker-compose.yml…' }))),
      h('div', { class: 'hint' }, 'No token to manage: every build gets a one-hour, read-only token for this repository only, and pushes to the branch deploy automatically.'));
    return box;
  };
  drawSrc();
  // dockup.yml: settings kept in the repository, like a Jenkinsfile
  const repoBox = h('div', { class: 'stack', style: { gap: '8px' } },
    h('div', { class: 'ed-subh' }, '.dockup/dockup.yml in the source'),
    h('div', { class: 'hint' }, 'Template (at the top of this page) gives you this file filled in from the form. Its project: part (name, server, env names, credentials) is only used to fill in the form; a deploy never reads it.'),
    chk('repoConfig.enabled', 'Read .dockup/dockup.yml from the source', 'Each deploy reads .dockup/dockup.yml (or dockup.yml at the top) from the repository or folder. The compose file, profiles, health check, build options, timeout, auto rollback and trigger rules it sets replace the ones set here; what it leaves out keeps these settings. It can never change the server, env, credentials, access or approvals. A mistake in the file fails the deploy and names the line.'),
    chk('repoConfig.hooks', 'Let dockup.yml set the pre and post deploy commands', 'Hooks run on the server with Docker access. Turn this on only if everyone who can push to the branch may run commands there.'),
    h('details', {}, h('summary', { class: 'hint', style: { cursor: 'pointer' } }, 'Example dockup.yml'),
      h('pre', { class: 'mono', style: { fontSize: '12px', margin: '6px 0 0', whiteSpace: 'pre' } }, 'version: 1\ncompose: deploy/compose.yaml\nprofiles: [web, worker]\ntriggers:\n  on: tags        # branch | tags | both\n  tags: [v*]\n  ignore: [docs/**, "*.md"]\nhealth:\n  url: http://web:3000/healthz\n  timeout: 90\nhooks:\n  pre: ./scripts/migrate.sh\nbuild:\n  pull: true\n  no_cache: false\ntimeout: 45      # minutes\nrollback: true  # after a failed health check')),
    p && p.repoFile && p.repoConfig && p.repoConfig.enabled ? h('div', { class: 'hint' }, 'Last read by build #' + p.repoFile.build + ': ' +
      (p.repoFile.err ? 'mistake: ' + p.repoFile.err : !p.repoFile.name ? 'the source has no dockup.yml.' : (p.repoFile.applied || []).length ? 'sets ' + p.repoFile.applied.join(', ') + '.' : 'sets nothing.')) : null);
  const source = section('source', 'Source & Compose', 'Where Dockup gets your compose file.', srcBody, repoBox);

  // --- environment
  const envSlot = h('div');
  const drawEnv = () => {
    clear(envSlot);
    if (envRows === null) {
      const has = p && p.hasEnv;
      envSlot.append(h('div', { class: 'flex wrap' }, h('span', { class: 'hint' }, has ? 'Inline variables are stored encrypted (AES-256-GCM). Viewing them is recorded in the audit log.' : 'No inline variables yet.'),
        h('button', { type: 'button', class: 'btn sm', onclick: async () => {
          try { envRows = has ? parseEnv((await api('GET', '/api/projects/' + p.id + '/env')).env) : []; if (!envRows.length) envRows.push({ k: '', v: '' }); markDirty(); drawEnv(); } catch (e) { fail(e); }
        } }, icon(has ? 'eye' : 'plus'), has ? 'Decrypt & edit variables' : 'Add variables')));
      return;
    }
    const tools = h('div', { class: 'flex between' }, h('span', { class: 'hint' }, 'Passed to compose as an extra --env-file. Values of sensitive-looking keys are masked in logs.'),
      h('div', { class: 'seg' }, h('button', { type: 'button', class: envRaw ? '' : 'on', onclick: () => { envRaw = false; drawEnv(); } }, 'Table'),
        h('button', { type: 'button', class: envRaw ? 'on' : '', onclick: () => { envRaw = true; drawEnv(); } }, 'Raw .env')));
    envSlot.append(tools);
    if (envRaw) {
      const ta = h('textarea', { class: 'inp', rows: '10', spellcheck: 'false', placeholder: 'KEY=value' });
      ta.value = envText(envRows);
      ta.addEventListener('input', () => { envRows = parseEnv(ta.value); markDirty(); });
      envSlot.append(h('div', { class: 'mt8' }, ta));
      return;
    }
    const list = h('div', { class: 'stack mt8', style: { gap: '6px' } });
    envRows.forEach((r, i) => {
      if (r.comment) return;
      const k = h('input', { class: 'inp mono sm', value: r.k, placeholder: 'KEY', oninput: (e) => { r.k = e.target.value; markDirty(); } });
      const v = h('input', { class: 'inp mono sm', type: 'password', value: r.v, placeholder: 'value', autocomplete: 'off', oninput: (e) => { r.v = e.target.value; markDirty(); } });
      const eye = h('button', { type: 'button', class: 'icon-btn', title: 'Show / hide', onclick: () => { v.type = v.type === 'password' ? 'text' : 'password'; clear(eye).append(icon(v.type === 'password' ? 'eye' : 'eyeoff')); } }, icon('eye'));
      list.append(h('div', { class: 'kv' }, k, h('span', { class: 'eq' }, '='), v, eye,
        h('button', { type: 'button', class: 'icon-btn', title: 'Remove', onclick: () => { envRows.splice(i, 1); markDirty(); drawEnv(); } }, icon('x'))));
    });
    envSlot.append(list, h('div', { class: 'mt8' }, h('button', { type: 'button', class: 'btn sm', onclick: () => { envRows.push({ k: '', v: '' }); markDirty(); drawEnv(); } }, icon('plus'), 'Add variable')));
  };
  drawEnv();
  const paramSlot = h('div');
  const drawParams = () => {
    clear(paramSlot);
    if (!f.params.length) { paramSlot.append(h('div', { class: 'hint' }, 'No parameters. Parameters are asked for on “Deploy with parameters” and exported as environment variables.')); }
    else {
      paramSlot.append(h('div', { class: 'tbl-wrap' }, h('table', {}, h('thead', {}, h('tr', {}, h('th', {}, 'Name'), h('th', {}, 'Default'), h('th', {}, 'Choices (comma separated)'), h('th', { class: 'c' }, 'Secret'), h('th', {}, ''))),
        h('tbody', {}, f.params.map((d, i) => h('tr', {},
          h('td', {}, h('input', { class: 'inp mono sm', value: d.name, placeholder: 'RUN_MIGRATIONS', oninput: (e) => { d.name = e.target.value.toUpperCase().replace(/[^A-Z0-9_]/g, '_'); e.target.value = d.name; markDirty(); } })),
          h('td', {}, h('input', { class: 'inp mono sm', type: d.secret ? 'password' : 'text', value: d.default || '', oninput: (e) => { d.default = e.target.value; markDirty(); } })),
          h('td', {}, h('input', { class: 'inp mono sm', value: d.choices || '', placeholder: 'free text', oninput: (e) => { d.choices = e.target.value; markDirty(); } })),
          h('td', { class: 'c' }, h('input', { type: 'checkbox', checked: !!d.secret, onchange: (e) => { d.secret = e.target.checked; markDirty(); drawParams(); } })),
          h('td', { class: 'num' }, h('button', { type: 'button', class: 'btn xs danger', onclick: () => { f.params.splice(i, 1); markDirty(); drawParams(); } }, 'Delete'))))))));
    }
    paramSlot.append(h('div', { class: 'mt8' }, h('button', { type: 'button', class: 'btn sm', onclick: () => { f.params.push({ name: '', default: '', choices: '', secret: false }); markDirty(); drawParams(); } }, icon('plus'), 'Add parameter')));
  };
  drawParams();
  // --- required files: server files copied beside the compose file
  const fileSlot = h('div');
  const fileDest = (x) => (x.dest || '').trim() || ((x.src || '').trim().split('/').pop() || '');
  const drawFiles = () => {
    clear(fileSlot);
    fileSlot.append(h('div', { class: 'hint' }, 'Files your stack needs that are not in the repository, such as a service-account .json, a TLS .pem or a license key. ',
      'Dockup copies each one from the server path to the path beside the compose file before every deploy, and keeps it there for the containers.'));
    const list = h('div', { class: 'stack mt8', style: { gap: '10px' } });
    f.files.forEach((x, i) => {
      const hintBox = h('div');
      const drawHint = () => {
        const d = fileDest(x);
        clear(hintBox);
        if (!d) return;
        // the file lands at ./<dest> beside the compose file: the compose
        // file refers to it by that relative path, no variable needed
        const rel = './' + d;
        const volLine = '- ' + rel + ':/path/in/container/' + d.split('/').pop() + ':ro';
        hintBox.append(h('div', { class: 'callout info', style: { margin: '6px 0 0' } }, icon('info'), h('div', { class: 'stack', style: { gap: '4px' } },
          h('div', {}, 'Placed at ', h('code', {}, rel), ' beside the compose file before every deploy.'),
          h('div', { class: 'flex wrap' }, h('span', { class: 'hint' }, 'Path for your .env:'), h('code', { class: 'mono' }, rel), copyBtn(rel, 'Path'),
            h('span', { class: 'hint' }, 'use it as the value of the variable your compose file or app reads')),
          h('div', { class: 'flex wrap' }, h('span', { class: 'hint' }, 'Mount in the compose file:'), h('code', { class: 'mono' }, volLine), copyBtn(volLine, 'Volume line'),
            h('span', { class: 'hint' }, 'the right side is wherever your app expects it')),
          h('div', { class: 'hint' }, 'Already mounting it, e.g. ', h('code', {}, '- ./conf/firebase.json:/code/conf/firebase.json:ro'), '? Make this destination match the left side (', h('code', {}, 'conf/firebase.json'),
            ') and change nothing else. Only if your code reads the file\'s location from an environment variable: set that variable, under whatever name your code uses, to the path inside the container.'))));
      };
      const src = h('input', { class: 'inp mono sm', value: x.src || '', placeholder: '/etc/dockup/app/service-account.json', oninput: (e) => { x.src = e.target.value; markDirty(); dst.placeholder = fileDest({ src: x.src }) || 'conf/firebase.json'; drawHint(); } });
      const dst = h('input', { class: 'inp mono sm', value: x.dest || '', placeholder: fileDest({ src: x.src }) || 'conf/firebase.json', oninput: (e) => { x.dest = e.target.value; markDirty(); drawHint(); } });
      drawHint();
      list.append(h('div', {}, h('div', { class: 'kv' }, src, h('span', { class: 'eq' }, '→'), dst, h('span'),
        h('button', { type: 'button', class: 'icon-btn', title: 'Remove', onclick: () => { f.files.splice(i, 1); markDirty(); drawFiles(); } }, icon('x'))), hintBox));
    });
    if (f.files.length) list.prepend(h('div', { class: 'kv hint' }, h('span', {}, 'Path on the server'), h('span'), h('span', {}, 'Path your compose file uses, relative to it (default: file name)'), h('span'), h('span')));
    fileSlot.append(list, h('div', { class: 'mt8' }, h('button', { type: 'button', class: 'btn sm', onclick: () => { f.files.push({ src: '', dest: '' }); markDirty(); drawFiles(); } }, icon('plus'), 'Add file')));
  };
  drawFiles();
  const env = section('env', 'Environment, Secrets & Files', 'Env files, encrypted variables, required files, compose profiles and deploy parameters.',
    h('div', { class: 'fgrid' }, h('label', { class: 'f' }, h('span', {}, 'Server .env file ', h('span', { class: 'hint' }, '(optional)')), inp('envFile', { mono: true, placeholder: '.env or /etc/stacks/app.env' }),
        h('span', { class: 'hint' }, 'Fills ${VARS} in the compose file. For git projects it is also written, with the encrypted variables, to .env beside the compose file during each run, for env_file: .env')),
      h('label', { class: 'f' }, h('span', {}, 'Compose profiles ', h('span', { class: 'hint' }, '(--profile, comma separated)')), inp('profiles', { mono: true, placeholder: 'web,worker' }))),
    h('div', {}, h('div', { class: 'f', style: { fontWeight: 500, marginBottom: '6px' } }, 'Encrypted inline variables'), envSlot),
    h('div', {}, h('div', { class: 'f', style: { fontWeight: 500, marginBottom: '6px' } }, 'Required files'), fileSlot),
    h('div', {}, h('div', { class: 'f', style: { fontWeight: 500, marginBottom: '6px' } }, 'Deploy parameters'), paramSlot));

  // --- steps
  const steps = section('steps', 'Build Steps & Lifecycle', 'Hooks, image handling and the health gate.',
    h('div', { class: 'callout' }, icon('shield'), h('div', {}, 'Hooks run as shell commands with the permissions of the hub/agent (root-equivalent via Docker). They never see Dockup’s own secrets.')),
    h('div', { class: 'fgrid' },
      h('label', { class: 'f' }, 'Pre-deploy command', inp('preCmd', { tag: 'textarea', mono: true, rows: '3', placeholder: './scripts/migrate.sh' })),
      h('label', { class: 'f' }, 'Post-deploy command', inp('postCmd', { tag: 'textarea', mono: true, rows: '3', placeholder: 'docker image prune -f' })),
      h('label', { class: 'f' }, 'Health check URL', inp('healthUrl', { mono: true, placeholder: 'http://web:3000/healthz' }), h('span', { class: 'hint' }, 'Polled after deploy/restart until it answers < 400. Use the service or container name with its container port (http://web:3000/health), or 127.0.0.1 with the port it publishes on the server. Dockup joins the stack network for the check when it runs in Docker.')),
      h('label', { class: 'f' }, 'Health timeout (seconds)', inp('healthSecs', { type: 'number', min: '0', max: '3600', placeholder: '60' }))),
    h('div', { class: 'grid g2' }, chk('autoRollback', 'Roll back when the health check fails', 'Deploys the last good commit again, without waiting for approval. Needs a health check URL and a git source. Previews are never rolled back.'),
      h('label', { class: 'f' }, 'Deploy timeout (minutes)', inp('timeoutMins', { type: 'number', min: '0', max: '1440', placeholder: '30' }),
        h('span', { class: 'hint' }, 'A build that runs longer is stopped and fails, so a hung pull, build or hook stops holding up the queue. Empty = 30.'))),
    h('div', { class: 'grid g2' }, chk('pull', 'Pull images before deploy', 'docker compose pull --ignore-buildable'),
      h('label', { class: 'f' }, 'Build cache', cacheField(), h('span', { class: 'hint' }, 'The default for every deploy. Without cache runs docker compose build --no-cache first, so images rebuild from scratch. You can pick the other one for a single deploy from the Deploy menu.'))),
    deployLogins(f, () => creds, () => servers, markDirty));

  // --- triggers
  const trigOn = h('select', { class: 'inp', onchange: () => { f.triggers.on = trigOn.value; markDirty(); } },
    [['', 'Pushes to the branch'], ['tags', 'Tags only'], ['both', 'Pushes to the branch and tags']].map(([v, l]) => h('option', { value: v, selected: (f.triggers.on || '') === v }, l)));
  // listInp edits one list of the trigger rules: a line each, or comma separated
  const listInp = (k, ph, lines) => {
    const el = h(lines ? 'textarea' : 'input', { class: 'inp mono', rows: lines ? '3' : null, placeholder: ph, spellcheck: 'false', autocomplete: 'off' });
    el.value = (f.triggers[k] || []).join(lines ? '\n' : ', ');
    el.addEventListener('input', () => { f.triggers[k] = el.value.split(lines ? /\n/ : /,/).map((x) => x.trim()).filter(Boolean); markDirty(); });
    return el;
  };
  const cronPrev = h('div', { class: 'hint' });
  let cronT = null;
  const previewCron = () => {
    clearTimeout(cronT);
    cronT = setTimeout(async () => {
      clear(cronPrev);
      if (!f.cron.trim()) { cronPrev.append('No schedule. Examples: ', h('code', {}, '0 3 * * *'), ' daily 03:00 · ', h('code', {}, '*/15 * * * *'), ' every 15 min · ', h('code', {}, '@hourly')); return; }
      try {
        const r = await api('GET', '/api/cron/preview?spec=' + encodeURIComponent(f.cron));
        cronPrev.append(h('span', { class: 'okc' }, '✓ '), 'Next runs (' + r.zone + '): ', r.next.map((t) => new Date(t).toLocaleString(undefined, { weekday: 'short', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })).join(' · '));
      } catch (e) { cronPrev.append(h('span', { class: 'badc' }, '✗ ' + e.message)); }
    }, 300);
  };
  previewCron();
  // deploy chains: this project deploys by itself after the chosen ones succeed
  const chainOthers = (summary ? summary.projects : []).filter((x) => !p || x.id !== p.id).sort((a, b) => a.name.localeCompare(b.name));
  const chainNames = (ids) => ids.map((id) => (chainOthers.find((x) => x.id === id) || {}).name).filter(Boolean);
  const chainThen = p ? chainOthers.filter((x) => (x.after || []).includes(p.id)) : [];
  const chainBox = h('div', { class: 'chain-list' }, chainOthers.length ? chainOthers.map((x) => {
    const loop = chainThen.some((y) => y.id === x.id);
    return h('label', { class: 'check', title: loop ? x.name + ' already deploys after this project' : '' },
      h('input', { type: 'checkbox', checked: f.after.includes(x.id), disabled: loop && !f.after.includes(x.id), onchange: (e) => {
        f.after = e.target.checked ? f.after.concat(x.id) : f.after.filter((y) => y !== x.id); markDirty();
      } }),
      h('div', {}, h('b', {}, x.name), h('span', { class: 'hint' }, loop ? 'Deploys after this project, so it cannot be picked' : (x.server || ''))));
  }) : h('div', { class: 'hint' }, 'There are no other projects to deploy after yet.'));
  const trig = section('triggers', 'Triggers & Scheduling', 'Webhooks, schedules, git polling, deploy chains and approvals.',
    p ? h('label', { class: 'f' }, 'Webhook endpoint', h('div', { class: 'code-box' }, h('code', {}, p.webhookUrl), copyBtn(p.webhookUrl, 'Webhook URL')),
      h('span', { class: 'hint' }, 'Secret and setup instructions are on the project’s ', h('a', { href: '#/projects/' + p.id + '/webhook' }, 'Webhook & API'), ' tab.'))
      : h('div', { class: 'hint' }, 'A webhook URL and secret are generated when the project is created.'),
    h('label', { class: 'f' }, 'Schedule (cron, 5 fields, server time)', inp('cron', { mono: true, placeholder: '0 3 * * *', after: previewCron }), cronPrev),
    chk('pollScm', 'Poll git: only build if the branch changed', 'With a schedule on a git project, checks the remote head first and deploys only when it moved.'),
    h('div', { class: 'ed-subh' }, 'Trigger rules for pushes'),
    p && effTrig(p).file ? h('div', { class: 'callout info' }, icon('file'), h('div', {}, 'dockup.yml in the repository sets trigger rules (read by build #' + p.repoFile.build + '). They replace the rules below until the file drops them: ',
      h('b', {}, trigDesc(p.repoFile.triggers, f.source.branch || 'main')), ', ' + pathDesc(p.repoFile.triggers) + '.')) : null,
    h('div', { class: 'fgrid' },
      h('label', { class: 'f' }, 'Deploy on', trigOn, h('span', { class: 'hint' }, 'Tags: GitHub and Gitea send them with pushes; in GitLab also tick Tag push events. With tags only, schedules and git polling do not deploy the branch.')),
      h('label', { class: 'f' }, h('span', {}, 'Tag patterns ', h('span', { class: 'hint' }, '(comma separated, empty = any tag)')), listInp('tags', 'v*, release-*', false))),
    h('div', { class: 'fgrid' },
      h('label', { class: 'f' }, h('span', {}, 'Only when these paths change ', h('span', { class: 'hint' }, '(one per line)')), listInp('paths', 'src/**\ncompose.yaml', true)),
      h('label', { class: 'f' }, h('span', {}, 'Never for these paths ', h('span', { class: 'hint' }, '(one per line)')), listInp('ignore', 'docs/**\n*.md', true))),
    h('div', { class: 'hint' }, 'Patterns work like .gitignore: *.md matches at any depth, docs/** everything under docs, a pattern with a slash starts at the repository root. A push whose changed files all fall outside the rules is skipped and listed under Skipped pushes with the reason. Pushes that change dockup.yml always deploy, and so do pushes too large to list every file. Tags, schedules, Deploy and the API ignore path rules.'),
    h('div', { class: 'ed-subh' }, 'Deploy chain'),
    h('div', { class: 'hint' }, 'Deploy this project by itself after any of these projects deploys successfully. Rollbacks, previews, one-off branch deploys and failed deploys do not start it. The chained deploy still waits for this project’s approval and build slots.'),
    chainBox,
    p && p.afterHidden ? h('div', { class: 'hint' }, 'Also deploys after ' + p.afterHidden + ' project' + (p.afterHidden > 1 ? 's' : '') + ' you cannot see. Saving keeps ' + (p.afterHidden > 1 ? 'them' : 'it') + '.') : null,
    chainThen.length ? h('div', { class: 'hint' }, 'After this project deploys, Dockup deploys: ' + chainThen.map((x) => x.name).join(', ') + '.') : null,
    h('div', { class: 'ed-subh' }, 'Production approvals'),
    chk('requireApproval', 'Require approval before every deploy', 'Deploys and rollbacks from pushes, schedules, the Deploy button and re-runs wait until an admin of this project approves them. Every alert channel and JSON webhook of the project is told when one is waiting. Restart, stop, down and pull still run at once.'),
    h('div', { class: 'grid g2' },
      chk('selfApprove', 'Let the person who started a deploy approve it', 'Off: another admin of the project has to approve it. Turn this on if you are the only admin, or nobody could approve your own deploys. Deploys from webhooks and schedules can be approved by any admin either way.'),
      h('label', { class: 'f' }, 'Requests expire after (hours)', inp('approvalHours', { type: 'number', min: '0', max: '720', placeholder: '24' }), h('span', { class: 'hint' }, 'An unanswered request is cancelled after this long. Empty means 24 hours; at most 720 (30 days).'))));

  // --- retention & alerts
  const notifyTa = h('textarea', { class: 'inp', rows: '3', placeholder: 'https://example.com/hooks/deploys', spellcheck: 'false' });
  notifyTa.value = f.notifyUrls.join('\n');
  notifyTa.addEventListener('input', () => { f.notifyUrls = notifyTa.value.split('\n').map((s) => s.trim()).filter(Boolean); markDirty(); });
  const notifySel = h('select', { class: 'inp', onchange: () => { f.notifyOn = notifySel.value; markDirty(); } },
    [['always', 'Every build'], ['failure', 'Failures only'], ['change', 'When the status changes']].map(([v, l]) => h('option', { value: v, selected: f.notifyOn === v }, l)));
  const alertSlot = h('div', { class: 'al-list' });
  const kindCreds = (k) => creds.filter((c) => c.kind === k);
  const newAlert = (kind) => {
    const ks = kindCreds(kind);
    return alertInputOf({ id: '', kind, name: '', enabled: true, events: ['failed', 'health', 'recovered', 'down', 'up'], credIds: ks.length === 1 ? [ks[0].id] : [] });
  };
  const fl = (label, input, hint, cls) => h('label', { class: 'f' + (cls ? ' ' + cls : '') }, label, input, hint ? h('span', { class: 'hint' }, hint) : null);
  const fd = (label, input, hint, cls) => h('div', { class: 'f' + (cls ? ' ' + cls : '') }, h('span', {}, label), input, hint ? h('span', { class: 'hint' }, hint) : null);
  // a new credential made from here is picked for the channel at once
  const addCred = (a) => credModal({ kind: a.kind, fixed: true, onSaved: async (id) => {
    try { creds = await api('GET', '/api/credentials'); } catch (e) { fail(e); }
    if (id && !a.credIds.includes(id)) a.credIds.push(id);
    markDirty(); drawAlerts();
  } });
  const alertCard = (a, i) => {
    const K = ALERT_KINDS[a.kind] || { t: a.kind, ic: 'alert' };
    const ks = kindCreds(a.kind);
    const picked = () => ks.filter((c) => a.credIds.includes(c.id)).map((c) => c.name);
    const sub = h('span', {}, picked().join(', ') || 'No credential picked');
    const status = h('div', { class: 'al-status' });
    const testBtn = h('button', { type: 'button', class: 'btn sm', onclick: async () => {
      testBtn.disabled = true;
      clear(status).append(h('span', { class: 'hint' }, icon('loader', 'spin'), ' Sending a test…'));
      try {
        await api('POST', '/api/projects/alerts/test', { projectId: p ? p.id : '', name: f.name, alert: a });
        clear(status).append(h('span', { class: 'okc' }, icon('check'), ' Test sent to ' + picked().join(', ') + '.'));
        toast('Test alert sent');
      } catch (e) { clear(status).append(h('span', { class: 'badc' }, icon('x'), ' ' + e.message)); }
      finally { testBtn.disabled = false; }
    } }, icon('send'), 'Send test');
    const card = h('div', { class: 'al-card' + (a.enabled ? '' : ' off') });
    const en = h('input', { type: 'checkbox', checked: a.enabled, onchange: (ev) => { a.enabled = ev.target.checked; card.classList.toggle('off', !a.enabled); markDirty(); } });
    const evs = h('div', { class: 'al-events' }, ALERT_EVENTS.map(([k, l]) => h('label', { class: 'al-ev' },
      h('input', { type: 'checkbox', checked: a.events.includes(k), onchange: (ev) => { a.events = ev.target.checked ? a.events.concat(k) : a.events.filter((x) => x !== k); markDirty(); } }), h('span', {}, l))));
    const name = h('input', { class: 'inp', value: a.name || '', maxlength: '60', placeholder: K.t + ' alert', oninput: (ev) => { a.name = ev.target.value; markDirty(); } });
    const pick = ks.length
      ? fd(req('Send with'), multiPick(ks.map((c) => ({ v: c.id, t: c.name, sub: credSummary(c) || CRED_KINDS[c.kind].t })), a.credIds,
        () => { sub.textContent = picked().join(', ') || 'No credential picked'; markDirty(); },
        { placeholder: 'Pick saved ' + K.t + ' credentials', add: can('admin') ? { label: 'Add a new ' + K.t + ' credential', run: () => addCred(a) } : null }),
      h('span', {}, 'Saved ', h('a', { href: '#/credentials' }, 'credentials'), '. Pick one or more; each one gets the alert.'), 'full')
      : !can('admin') ? h('div', { class: 'al-nocred full' }, icon('key'), h('span', { class: 'grow' }, 'None of your projects uses a ' + K.t + ' credential yet. Ask a hub admin to add one.'))
      : h('div', { class: 'al-nocred full' }, icon('key'), h('span', { class: 'grow' }, 'No ' + K.t + ' credential saved yet. Add one here or on the ', h('a', { href: '#/credentials' }, 'Credentials'), ' page.'),
        h('button', { type: 'button', class: 'btn sm', onclick: () => addCred(a) }, icon('plus'), 'Add ' + K.t + ' credential'));
    card.append(
      h('div', { class: 'al-head' }, h('span', { class: 'al-ic k-' + a.kind }, icon(K.ic)),
        h('div', { class: 'al-head-t' }, h('b', {}, a.name || K.t), sub),
        h('label', { class: 'al-on', title: 'Send alerts from this channel' }, en, h('span', {}, 'Active')),
        testBtn,
        h('button', { type: 'button', class: 'icon-btn', title: 'Remove channel', onclick: () => { f.alerts.splice(i, 1); markDirty(); drawAlerts(); } }, icon('trash'))),
      h('div', { class: 'al-body' }, h('div', { class: 'fgrid' }, pick),
        h('div', { class: 'fgrid' }, fl(h('span', {}, 'Label ', h('span', { class: 'hint' }, '(optional)')), name, 'Shown in this list and in errors.'),
          fd('Send on', evs, 'Health check failed needs a health URL under Build Steps.')),
        status));
    return card;
  };
  const drawAlerts = () => {
    clear(alertSlot);
    f.alerts.forEach((a, i) => alertSlot.append(alertCard(a, i)));
    if (!f.alerts.length) alertSlot.append(h('div', { class: 'al-empty' }, icon('alert'), h('span', {}, 'No alert channels yet. Builds still show on the dashboard; pick a service above to hear about them elsewhere.')));
  };
  drawAlerts();
  const addTiles = h('div', { class: 'al-add' }, Object.entries(ALERT_KINDS).map(([k, K]) => h('button', { type: 'button', class: 'al-tile', onclick: () => {
    f.alerts.push(newAlert(k)); markDirty(); drawAlerts();
    const last = alertSlot.lastElementChild; if (last) { last.classList.add('al-new'); last.scrollIntoView({ behavior: 'smooth', block: 'nearest' }); const i0 = last.querySelector('input'); if (i0) i0.focus({ preventScroll: true }); }
  } }, h('span', { class: 'al-ic k-' + k }, icon(K.ic)), h('span', { class: 'al-tile-t' }, h('b', {}, K.t), h('span', {}, K.d)), h('span', { class: 'al-plus' }, icon('plus')))));
  const generic = h('details', { class: 'al-card al-generic', open: f.notifyUrls.length ? true : null },
    h('summary', { class: 'al-head' }, h('span', { class: 'al-ic k-webhook' }, icon('webhook')),
      h('div', { class: 'al-head-t' }, h('b', {}, 'Generic JSON webhooks'), h('span', {}, f.notifyUrls.length ? plural(f.notifyUrls.length, 'webhook') : 'For any other service that takes a JSON POST')), icon('down')),
    h('div', { class: 'al-body' }, h('div', { class: 'fgrid' },
      fl(h('span', {}, 'Webhook URLs ', h('span', { class: 'hint' }, '(one per line)')), notifyTa, 'Gets text, content, project, build, status, action, commit, url and reason.', 'full'),
      fl('Notify on', notifySel))));
  // --- offline alerts: a service of the stack stops or comes back
  const watchOn = h('input', { type: 'checkbox', checked: !f.watch.off, onchange: (ev) => { f.watch.off = !ev.target.checked; watchGrace.disabled = f.watch.off; markDirty(); } });
  const watchGrace = h('input', { class: 'inp', type: 'number', min: '1', max: '1440', step: '1', placeholder: String(WATCH_GRACE.service / 60), disabled: f.watch.off,
    value: f.watch.grace ? String(Math.round(f.watch.grace / 60)) : '',
    oninput: (ev) => { const n = Number(ev.target.value); f.watch.grace = ev.target.value === '' || !(n > 0) ? 0 : Math.round(n) * 60; markDirty(); } });
  const watchTicked = () => f.alerts.some((a) => a.enabled && a.events.includes('down'));
  const watchBox = h('div', { class: 'stack' }, h('div', { class: 'ed-subh' }, 'Offline alerts'),
    h('label', { class: 'check' }, watchOn, h('div', {}, h('b', {}, 'Alert when a service of this stack stops'),
      h('span', { class: 'hint' }, 'A service counts as down when a container keeps restarting or is unhealthy, or when none of its containers runs: it exited with an error, never started, is paused or was removed outside Dockup. Containers that exit with code 0 finished their job and are fine. Nothing is checked while Dockup deploys or restarts the stack, and after Stop or Down until the next deploy.'))),
    h('div', { class: 'fgrid' }, fl('Grace period (minutes)', watchGrace, 'How long a service has to stay down before it counts, so a quick restart sends nothing. Empty means 1 minute.')),
    h('div', { class: 'hint' }, 'One message goes to the channels above that send on ', h('b', {}, 'Server or service down'), ' when it goes down, and one to those that send on ', h('b', {}, 'Back online'), ' when it is back. They also hear when this project’s server goes offline. Down services show on the project and on Activity.'),
    p && p.watchNote ? h('div', { class: 'callout warn' }, icon('download'), h('div', {}, p.watchNote)) : null);
  const alerts = section('alerts', 'Retention & Alerts', 'History size and where build alerts go.',
    h('div', { class: 'fgrid' }, fl('Builds to keep', inp('keep', { type: 'number', min: '0', max: '1000', placeholder: '50' }), 'Older builds and their logs are removed. Empty keeps 50.')),
    h('div', {}, h('div', { class: 'ed-subh' }, 'Alert channels'),
      h('div', { class: 'hint al-lead' }, 'Pick a service, then the saved credentials it sends with and the events, and press Send test. Keys live on the ', h('a', { href: '#/credentials' }, 'Credentials'), ' page, encrypted on the hub.'),
      addTiles),
    alertSlot,
    generic,
    watchBox);

  // --- danger
  const danger = p ? section('danger', 'Danger zone', 'Disable automation or delete the project.',
    chk('disabled', 'Disable this project', 'Webhooks and schedules are ignored while disabled.'),
    h('div', { class: 'flex between wrap' }, h('div', {}, h('b', {}, 'Delete project'), h('div', { class: 'hint' }, 'Removes the project and its build history. Running containers are not touched.')),
      h('button', { type: 'button', class: 'btn danger', onclick: async () => {
        if (!(await confirmDialog('Delete ' + p.name + '?', 'This deletes the project, its webhook and all build logs. Containers keep running; use “Down” first to remove them.', { danger: true, ok: 'Delete project', typeToConfirm: p.name }))) return;
        try { await api('DELETE', '/api/projects/' + p.id); toast('Project deleted'); dirty = false; leaveGuard = null; go('#/projects'); } catch (e) { fail(e); }
      } }, icon('trash'), 'Delete project'))) : null;

  const srvName = () => (servers.find((x) => x.id === f.serverId) || {}).name || 'no server';
  // what each section holds, in one line, for its folded card
  const SUMMARY = {
    general: () => (f.name.trim() || 'Not named yet') + ' · on ' + srvName() + (f.folder ? ' · in ' + f.folder : ''),
    source: () => f.source.kind === 'git'
      ? ((f.source.repo || '').trim() ? f.source.repo.replace(/^https:\/\/|\.git$/g, '') + ' @ ' + (f.source.branch || 'main') + (f.source.installation ? ' · GitHub App' : f.source.credentialId ? ' · credential' : '') : 'No repository yet')
      : ((f.source.path || '').trim() || 'No path yet'),
    env: () => [f.envFile ? 'server .env' : null, envRows ? plural(envRows.filter((r) => !r.comment && r.k).length, 'variable') : p && p.hasEnv ? 'encrypted variables' : null,
      f.files.length ? plural(f.files.length, 'file') : null, f.params.length ? plural(f.params.length, 'parameter') : null, f.profiles ? 'profiles ' + f.profiles : null].filter(Boolean).join(' · ') || 'Nothing set',
    steps: () => [f.healthUrl ? 'health check' : 'no health check', f.preCmd ? 'pre hook' : null, f.postCmd ? 'post hook' : null, f.pull ? 'pull images' : null, f.noCache ? 'no cache' : null,
      f.registries.length ? plural(f.registries.length, 'registry login') : null, f.hookSecrets.length ? plural(f.hookSecrets.length, 'hook secret') : null].filter(Boolean).join(' · '),
    triggers: () => (f.cron ? 'schedule ' + f.cron + (f.pollScm ? ' (if changed)' : '') : 'no schedule') + (f.source.kind === 'git' ? ' · deploys on ' + trigDesc(f.triggers, f.source.branch || 'main') + ((f.triggers.paths || []).length || (f.triggers.ignore || []).length ? ' · path rules' : '') : '') + (f.after.length ? ' · after ' + chainNames(f.after).join(', ') : '') + (f.requireApproval ? ' · approval required' : ''),
    alerts: () => 'keep ' + (f.keep || 50) + ' builds · ' + ([...new Set(f.alerts.map((a) => (ALERT_KINDS[a.kind] || {}).t))].concat(f.notifyUrls.length ? [plural(f.notifyUrls.length, 'webhook')] : []).join(', ') || 'no alerts') +
      (f.watch.off ? ' · offline alerts off' : watchTicked() ? ' · offline alerts' : ''),
    check: () => lastCheck || 'Not run yet',
    danger: () => f.disabled ? 'Disabled: webhooks and schedules are ignored' : 'Disable or delete the project',
  };
  const SEC_STATE = {
    general: () => f.name.trim() && f.serverId ? 'done' : 'req',
    source: () => (f.source.kind === 'git' ? (f.source.repo || '').trim() : (f.source.path || '').trim()) ? 'done' : 'req',
    env: () => f.envFile || f.files.length || f.params.length || f.profiles || envRows || (p && p.hasEnv) ? 'done' : 'opt',
    steps: () => f.healthUrl || f.preCmd || f.postCmd ? 'done' : 'opt',
    triggers: () => f.cron || f.requireApproval || f.after.length || f.triggers.on || (f.triggers.paths || []).length || (f.triggers.ignore || []).length ? 'done' : 'opt',
    alerts: () => f.notifyUrls.length || f.alerts.length ? 'done' : 'opt',
    check: () => checkState,
  };
  const STATE_TXT = { done: 'done', req: 'required', opt: 'optional', bad: 'problems', warn: 'warnings', none: 'not run' };

  // --- pre-deploy check
  let lastCheck = '', checkState = 'none';
  const checkBody = h('div');
  const checkBtn = h('button', { type: 'button', class: 'btn', onclick: () => runCheck() }, icon('shield'), 'Run the check');
  checkBody.append(h('div', { class: 'hint' }, 'Finds problems before you deploy: server, repository and branch, compose file, env file and required files. Nothing is deployed, and it works before saving.'));
  const applyChoice = (field, v) => {
    if (field === 'composeFile') f.source.composeFile = v;
    else if (field === 'branch') f.source.branch = v;
    else if (field === 'path') f.source.path = v;
    else if (field === 'dockerfileMode') {
      // a Dockerfile found in the source: build from its folder
      const i = v.lastIndexOf('/');
      Object.assign(f.dockerfile, { enabled: true, context: i < 0 ? '' : v.slice(0, i), dockerfile: i < 0 ? v : v.slice(i + 1) });
    }
    markDirty(); drawSrc(); toast('Applied: ' + v + (isNew ? '' : '. Save to keep it.')); runCheck();
  };
  const runCheck = async () => {
    open('check');
    checkBtn.disabled = true;
    clear(checkBody).append(h('div', { class: 'hint' }, icon('loader', 'spin'), ' Checking… (contacting the repository can take a few seconds)'));
    try {
      const r = await api('POST', '/api/projects/check', Object.assign({}, f, { params: f.params.filter((x) => x.name.trim()), files: f.files.filter((x) => (x.src || '').trim()) }));
      const bad = r.checks.filter((c) => c.status === 'fail').length, warn = r.checks.filter((c) => c.status === 'warn').length;
      checkState = bad ? 'bad' : warn ? 'warn' : 'done';
      lastCheck = bad ? plural(bad, 'problem') + ' to fix' : warn ? 'Ready, with ' + plural(warn, 'warning') : 'Ready to deploy';
      clear(checkBody).append(
        h('div', { class: 'callout ' + (bad ? 'bad' : warn ? '' : 'info') }, icon(bad ? 'x' : warn ? 'alert' : 'check'),
          h('div', {}, bad ? h('b', {}, bad + ' problem' + (bad > 1 ? 's' : '') + ' to fix before deploying.') : warn ? h('b', {}, 'Ready, with ' + warn + ' warning' + (warn > 1 ? 's' : '') + '.') : h('b', {}, 'Ready to deploy.'))),
        r.checks.map((c) => checkRow(c, applyChoice)));
    } catch (e) { checkState = 'bad'; lastCheck = 'Could not run the check'; clear(checkBody).append(h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, e.message))); }
    finally { checkBtn.disabled = false; updNav(); }
  };
  // post-check: what you set up, read back, plus the automated check
  const review = h('div', { class: 'pc-list' });
  const drawReview = () => {
    const vars = envRows ? envRows.filter((r) => !r.comment && r.k).length : 0;
    const row = (ok, ic, t, d, sid) => h('div', { class: 'pc-item ' + (ok ? 'ok' : 'warn') },
      h('div', { class: 'ic' }, icon(ok ? 'check' : ic)), h('div', { class: 'grow' }, h('b', {}, t), h('span', {}, d)),
      h('button', { type: 'button', class: 'btn sm ghost', onclick: () => open(sid) }, ok ? 'Review' : 'Set up', icon('right')));
    clear(review).append(
      row(vars || (p && p.hasEnv && envRows === null) || f.envFile, 'lock', 'Secret values',
        vars ? plural(vars, 'encrypted variable') + (f.envFile ? ' and ' + f.envFile : '') : p && p.hasEnv && envRows === null ? 'Encrypted variables saved' : f.envFile ? 'Read from ' + f.envFile + ' on the server' : 'None. Fine if the stack needs no passwords or keys.', 'env'),
      row(f.files.length, 'file', 'Required files', f.files.length ? plural(f.files.length, 'file') + ' copied in before each deploy' : 'None. Fine if the stack needs no keys, certificates or .json files.', 'env'),
      row(f.healthUrl, 'activity', 'Health check', f.healthUrl ? f.healthUrl + ' within ' + (f.healthSecs || 60) + 's' : 'Not set: a broken release still counts as a success and cannot trigger a rollback.', 'steps'));
  };
  const check = { sid: 'check', title: 'Post-check', sub: isNew ? 'Read back what you set up, test it, then create the project. Nothing is deployed.' : 'Read back the setup and test it. Nothing is deployed.',
    content: [h('div', { class: 'ed-subh' }, 'Your setup'), review, h('div', { class: 'ed-subh flex between' }, h('span', {}, 'Automated check'), checkBtn), checkBody] };

  // --- one section at a time: a rail of every section on the left, the
  // chosen one on the right. No long scroll; the rail is the overview.
  const prep = isNew ? { sid: 'prep', title: 'Pre-check', sub: 'What has to exist before you set the project up.', content: [preCheck(servers, creds, gh)] } : null;
  const defs = (isNew ? [prep, general, source, env, steps, trig, alerts, check] : [general, source, env, steps, trig, alerts, check, danger]).filter(Boolean);
  const required = ['general', 'source'];
  const cards = {};
  const guided = isNew;
  let active = null;
  const missing = (sid) => SEC_STATE[sid] && SEC_STATE[sid]() === 'req';
  const firstMissing = () => required.find(missing);
  const pane = h('div', { class: 'ed-pane' });
  const rail = h('nav', { class: 'ed-rail', 'aria-label': 'Sections' });
  const counts = h('div', { class: 'ed-count' });
  const shake = (sid) => { const el = cards[sid] && cards[sid].el; if (!el) return; el.classList.remove('shake'); void el.offsetWidth; el.classList.add('shake'); };
  function open(sid) {
    const c = cards[sid]; if (!c) return;
    if (active === sid) return;
    const back = active && cards[active] && cards[active].i > c.i;
    active = sid;
    clear(pane).append(c.el);
    c.el.classList.remove('in', 'in-back'); void c.el.offsetWidth; c.el.classList.add(back ? 'in-back' : 'in');
    // keep the place in the address so a reload comes back here
    try { history.replaceState(null, '', location.hash.split('?')[0] + '?sec=' + sid); } catch (e) { /* ignore */ }
    const top = pane.getBoundingClientRect().top;
    if (top < 70) window.scrollTo({ top: window.scrollY + top - 80, behavior: 'smooth' });
    updNav();
  }
  const next = (i) => {
    const d = defs[i];
    if (guided && missing(d.sid)) { toast(d.sid === 'general' ? 'Give the project a name and a server first' : 'Choose a repository or a path first', 'bad'); shake(d.sid); return; }
    const n = defs[i + 1];
    if (n) open(n.sid);
    if (n && n.sid === 'check' && guided) runCheck();
  };
  const numOf = (d, i, st) => st === 'done' ? icon('check') : d.sid === 'check' ? icon('shield') : d.sid === 'danger' ? icon('alert') : d.sid === 'prep' ? icon('info') : String(isNew ? i : i + 1);
  defs.forEach((d, i) => {
    const num = h('span', { class: 'ed-num' });
    const stateChip = h('span', { class: 'ed-state' });
    const prev = defs[i - 1], nx = defs[i + 1];
    const foot = h('div', { class: 'ed-foot' },
      prev ? h('button', { type: 'button', class: 'btn ghost', onclick: () => open(prev.sid) }, icon('left'), guided ? 'Back' : prev.title) : h('span'),
      guided && d.sid === 'check' ? h('div', { class: 'flex' }, h('span', { class: 'hint' }, 'Problems can be fixed later too.'), h('button', { type: 'button', class: 'btn primary', onclick: () => save() }, icon('check'), 'Create project'))
        : nx ? h('div', { class: 'flex' }, guided && !required.includes(d.sid) && d.sid !== 'prep' ? h('span', { class: 'hint' }, 'Optional: skip it if you do not need it.') : null,
          h('button', { type: 'button', class: 'btn ' + (guided ? 'primary' : ''), onclick: () => next(i) },
            guided ? (d.sid === 'prep' ? 'Start setup' : nx.sid === 'check' ? 'Continue to the post-check' : 'Continue') : nx.title, icon('right'))) : h('span'));
    const el = h('section', { id: 'sec-' + d.sid, class: 'card ed-card' + (d.sid === 'danger' ? ' ed-danger' : '') + (d.sid === 'prep' ? ' ed-prep' : '') },
      h('div', { class: 'ed-head' }, num, h('div', { class: 'ed-title' }, h('b', {}, d.title), d.sub ? h('span', { class: 'ed-sub' }, d.sub) : null),
        stateChip, SEC_GUIDE[d.sid] ? guideLink(SEC_GUIDE[d.sid]) : null),
      h('div', { class: 'ed-body' }, h('div', { class: 'stack' }, secAbout(d.sid), d.content), foot));
    cards[d.sid] = { el, num, stateChip, i };
  });
  updNav = () => {
    let done = 0, total = 0;
    drawReview();
    clear(rail);
    defs.forEach((d, i) => {
      const c = cards[d.sid]; if (!c) return;
      const st = d.sid === 'prep' ? (preCheckState(servers, creds, gh).ready.length ? 'done' : 'warn') : SEC_STATE[d.sid] ? SEC_STATE[d.sid]() : 'opt';
      if (d.sid !== 'danger' && d.sid !== 'check' && d.sid !== 'prep') { total++; if (st === 'done') done++; }
      c.el.dataset.state = st;
      clear(c.num).append(numOf(d, i, st));
      c.num.className = 'ed-num ' + st;
      const txt = d.sid === 'danger' ? (f.disabled ? 'disabled' : '') : d.sid === 'prep' ? (st === 'done' ? 'ready' : 'no docker host') : STATE_TXT[st] || '';
      c.stateChip.className = 'ed-state badge ' + ({ done: 'ok', req: 'bad', bad: 'bad', warn: 'warn' }[st] || 'mute') + (txt ? '' : ' hidden');
      c.stateChip.textContent = txt;
      if (d.sid === 'danger' || (d.sid === 'check' && !guided)) rail.append(h('div', { class: 'ed-rail-sep' }));
      rail.append(h('button', { type: 'button', class: 'ed-step ' + st + (active === d.sid ? ' on' : '') + (d.sid === 'danger' ? ' danger' : ''), 'aria-current': active === d.sid ? 'step' : null, onclick: () => open(d.sid) },
        h('span', { class: 'ed-num sm ' + st }, numOf(d, i, st)),
        h('span', { class: 'ed-step-t' }, h('b', {}, d.title), h('span', {}, d.sid === 'prep' ? preCheckState(servers, creds, gh).summary : SUMMARY[d.sid] ? SUMMARY[d.sid]() : ''))));
    });
    const miss = firstMissing();
    clear(counts).append(h('div', { class: 'ed-bar' }, h('i', { style: { width: Math.round(100 * done / Math.max(1, total)) + '%' } })),
      h('span', {}, done + ' of ' + total + ' set'), miss ? h('span', { class: 'bad-t' }, (cards[miss] ? defs[cards[miss].i].title : '') + ' needs input') : null);
  };

  const saveBtn = h('button', { type: 'button', class: 'btn primary', onclick: () => save() }, icon('check'), isNew ? 'Create project' : 'Save changes');
  const draftNote = h('span', { class: 'draft-note', 'aria-live': 'polite' }, draftId ? 'Continuing a draft' : '');
  const savebar = h('div', { class: 'savebar' + (isNew ? '' : ' hidden') }, h('div', { class: 's' }, h('span', { class: 'dot warn' }), isNew ? (draftId ? 'Draft project' : 'New project') : 'Unsaved changes', isNew ? draftNote : null),
    h('div', { class: 'flex' }, h('button', { type: 'button', class: 'btn ghost', onclick: async () => {
      if (isNew && hasDetails() && !(await askLeaveNew())) return;
      dirty = false; leaveGuard = null; go(p ? '#/projects/' + p.id : '#/projects'); } }, 'Cancel'),
      h('button', { type: 'button', class: 'btn', onclick: () => runCheck() }, icon('shield'), 'Check'), saveBtn));
  const save = async () => {
    const miss = firstMissing();
    if (miss) { toast(miss === 'general' ? 'Project name and server are required' : 'Choose a repository or a path', 'bad'); open(miss); setTimeout(() => shake(miss), 60); return; }
    const body = Object.assign({}, f, { params: f.params.filter((x) => x.name.trim()), files: f.files.filter((x) => (x.src || '').trim()) });
    if (envRows !== null) body.env = envText(envRows);
    saveBtn.disabled = true;
    try {
      const saved = await api(isNew ? 'POST' : 'PUT', isNew ? '/api/projects' : '/api/projects/' + p.id, body);
      if (logoNew) {
        try {
          if (logoNew === 'remove') await api('DELETE', '/api/projects/' + saved.id + '/logo');
          else await api('PUT', '/api/projects/' + saved.id + '/logo', logoNew.blob);
          logoNew = null;
        } catch (e) { toast('The project was saved, but the logo was not: ' + e.message, 'warn', { ms: 8000 }); }
      }
      if (isNew) { draftStop = true; clearTimeout(draftTimer); await draftChain.catch(() => {}); if (draftId) await api('DELETE', '/api/drafts/' + draftId + '?quiet=1').catch(() => {}); draftId = null; }
      dirty = false; leaveGuard = null; toast(isNew ? 'Project created' : 'Changes saved');
      go('#/projects/' + saved.id);
    } catch (e) { fail(e); } finally { saveBtn.disabled = false; }
  };
  const openTemplate = () => templateDialog({ project: p, key: tplKey, form: () => JSON.parse(JSON.stringify(f)),
    env: () => envRows !== null ? envText(envRows) : null,
    apply: () => { dirty = false; leaveGuard = null; route(); } });
  const hdr = pageHeader([{ label: 'projects', href: '#/projects' }, p ? { label: p.name, href: '#/projects/' + p.id } : null, { label: isNew ? 'new' : 'configure' }].filter(Boolean),
    isNew ? 'New compose project' : 'Configure ' + p.name, { sub: isNew ? 'Pre-check, then one step at a time, then a post-check before it is created.' : 'Pick a section on the left. Each one shows what it holds, so you can see the whole setup at a glance.',
      actions: [h('button', { type: 'button', class: 'btn', onclick: openTemplate, title: 'Download the settings as a file, or fill them in from a file or from .dockup/dockup.yml' }, icon('file'), 'Template'),
        p ? h('a', { class: 'btn ghost', href: '#/projects/' + p.id }, icon('left'), 'Back to project') : h('a', { class: 'btn ghost', href: '#/guide/source' }, icon('book'), 'Guide')] });
  const pendNote = pend ? h('div', { class: 'callout info tpl-note' }, icon('file'), h('div', { class: 'grow' }, h('b', {}, 'Filled in from ' + pend.from + '. '),
    pend.changes.length + ' change' + (pend.changes.length > 1 ? 's' : '') + ': ' + [...new Set(pend.changes.map((c) => c.key.replace(/^project\./, '').split('.')[0]))].join(', ') +
    '. Nothing is saved yet: check the sections, then ' + (isNew ? 'create the project.' : 'save.')),
  isNew ? null : h('button', { type: 'button', class: 'btn sm ghost', onclick: () => { dirty = false; leaveGuard = null; route(); } }, icon('rollback'), 'Undo')) : null;
  main.append(hdr, pendNote, h('div', { class: 'ed' }, h('aside', { class: 'ed-side' }, counts, rail), h('div', { class: 'ed-main' }, pane, savebar)));
  // where to start: a new project at its pre-check; "Edit" links and
  // "Check configuration" at their section
  const m = /[?&]sec=([a-z]+)/.exec(location.hash);
  if (/[?&]check=1/.test(location.hash)) runCheck();
  else if (m && cards[m[1]]) open(m[1]);
  else open(pend && isNew && cards.general ? 'general' : defs[0].sid);
  if (pend) markDirty();
  else if (/[?&]template=1/.test(location.hash)) { try { history.replaceState(null, '', location.hash.replace(/[?&]template=1/, '')); lastHash = location.hash; } catch (e) { /* ignore */ } openTemplate(); }
  const keySave = (e) => { if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') { e.preventDefault(); save(); } };
  document.addEventListener('keydown', keySave); onCleanup(() => document.removeEventListener('keydown', keySave));
  leaveGuard = () => (isNew ? (hasDetails() && !draftStop ? askLeaveNew : null) : (dirty ? 'You have unsaved changes. Leave anyway?' : null));
  // closing or reloading the tab: send the latest draft without waiting
  const sendDraftOnHide = () => {
    if (!isNew || draftStop || !draftTimer || !hasDetails()) return;
    clearTimeout(draftTimer); draftTimer = null;
    try { fetch('/api/drafts/' + (draftId || 'new'), { method: 'PUT', keepalive: true, credentials: 'same-origin',
      headers: { 'X-Dockup': '1', 'Content-Type': 'application/json' }, body: JSON.stringify({ data: draftPayload() }) }); } catch (e) { /* best effort */ }
  };
  window.addEventListener('pagehide', sendDraftOnHide);
  onCleanup(() => { leaveGuard = null; window.removeEventListener('pagehide', sendDraftOnHide); clearTimeout(draftTimer); });
}

// =====================================================================
//  servers
// =====================================================================
function installCommands(hub, tok) {
  return {
    docker: `docker run -d --name dockup-agent --restart unless-stopped \\\n  -v /var/run/docker.sock:/var/run/docker.sock \\\n  -v /var/lib/dockup-agent:/var/lib/dockup-agent \\\n  -v /opt/stacks:/opt/stacks \\\n  -v /:/host:ro \\\n  -e DOCKUP_HUB="${hub}" \\\n  -e DOCKUP_TOKEN="${tok}" \\\n  -e DOCKUP_DATA=/var/lib/dockup-agent \\\n  ramizmohammad/dockup:latest agent`,
    apt: `sudo apt install ./dockup_${boot.version}_amd64.deb   # or _arm64\nsudo tee /etc/dockup/agent.env >/dev/null <<'EOF'\nDOCKUP_HUB=${hub}\nDOCKUP_TOKEN=${tok}\nEOF\nsudo systemctl disable --now dockup      # this machine is only an agent\nsudo systemctl enable --now dockup-agent`,
    binary: `DOCKUP_HUB="${hub}" DOCKUP_TOKEN="${tok}" \\\n  DOCKUP_DATA=/var/lib/dockup-agent ./dockup agent`,
    compose: agentCompose(hub, tok),
  };
}
// a ready docker-compose.agent.yml for one server: the repo's agent file with
// this token filled in and the image pinned to the hub's version
function agentCompose(hub, tok) {
  const v = boot.version && boot.version !== 'dev' ? boot.version : 'latest';
  // YAML double-quoted string; $ doubled so compose does not interpolate it
  const q = (x) => '"' + String(x).replace(/\\/g, '\\\\').replace(/"/g, '\\"').replace(/\$/g, '$$$$') + '"';
  return [
    '# docker-compose.agent.yml for this server',
    '# Start:   docker compose -f docker-compose.agent.yml up -d',
    'services:',
    '  dockup-agent:',
    `    image: ramizmohammad/dockup:${v}      # same version as the hub`,
    '    container_name: dockup-agent',
    '    restart: unless-stopped',
    '    command: ["agent"]',
    '    environment:',
    `      DOCKUP_HUB: ${q(hub)}`,
    `      DOCKUP_TOKEN: ${q(tok)}`,
    '      DOCKUP_DATA: /var/lib/dockup-agent',
    '    volumes:',
    '      - /var/run/docker.sock:/var/run/docker.sock',
    '      - /var/lib/dockup-agent:/var/lib/dockup-agent   # same path inside and out',
    '      - /opt/stacks:/opt/stacks',
    '      # Read-only view of the host, so env files anywhere on the server are found',
    '      - /:/host:ro',
    '      # Checkout folders need no volume here: Dockup mounts each one into a',
    '      # short-lived helper container at the same path when it deploys.',
  ].join('\n');
}
function tokenPanel(res, waitFor) {
  const cmds = installCommands(res.hub, res.token);
  let tab = 'docker';
  const pre = h('pre', { class: 'code' });
  const tabsEl = h('div', { class: 'seg tk-tabs', role: 'tablist' });
  const note = h('div', { class: 'hint' });
  const drawTabs = () => {
    clear(tabsEl).append([['docker', 'Docker'], ['compose', 'Compose'], ['apt', 'apt / Debian'], ['binary', 'Binary']].map(([k, l]) =>
      h('button', { type: 'button', role: 'tab', 'aria-selected': String(tab === k), class: tab === k ? 'on' : '', onclick: () => { tab = k; drawTabs(); } }, l)));
    pre.textContent = cmds[tab];
    clear(note).append(...(tab === 'compose' ? ['Save it as ', h('code', {}, 'docker-compose.agent.yml'), ' and run ', h('code', {}, 'docker compose -f docker-compose.agent.yml up -d'), '.'] : []));
    note.classList.toggle('hidden', tab !== 'compose');
  };
  drawTabs();
  const status = h('div', { class: 'callout info' }, icon('loader', 'spin'), h('div', {}, 'Waiting for the agent to connect…'));
  if (waitFor) {
    const iv = setInterval(async () => {
      try {
        const list = await api('GET', '/api/servers');
        const s = list.find((x) => x.id === res.id);
        if (s && s.online) { clearInterval(iv); clear(status).append(icon('check'), h('div', {}, h('b', {}, s.name + ' connected. '), (s.hostname || '') + (s.docker ? ' · Docker ' + s.docker : ''))); status.className = 'callout info'; status.style.borderColor = 'var(--ok)'; }
      } catch (e) { clearInterval(iv); }
    }, 2500);
    onCleanup(() => clearInterval(iv));
    status._stop = () => clearInterval(iv);
  }
  // agents refuse a plain-http hub (except loopback / Tailscale): say so before the install fails
  let plain = null;
  try { const u = new URL(res.hub); if (u.protocol === 'http:' && !/^(localhost|127\.|\[::1\]|100\.(6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.)/.test(u.host)) plain = u; } catch (e) { /* not a URL */ }
  const panel = h('div', { class: 'stack' },
    plain ? h('div', { class: 'callout' }, icon('alert'), h('div', {}, h('b', {}, 'This hub is reached over plain http://. '),
      'The agent will refuse to connect, because its token and every job\'s secrets would cross the network unencrypted. Put the hub behind HTTPS and set DOCKUP_URL, or add ',
      h('code', {}, '-e DOCKUP_ALLOW_INSECURE=1'), ' to the agent on a closed network.')) : null,
    h('div', { class: 'secret-once' }, h('div', { class: 'flex between' }, h('b', {}, 'Agent token'), h('span', { class: 'hint' }, 'shown once, store it safely')),
      h('div', { class: 'code-box' }, h('code', {}, res.token), copyBtn(res.token, 'Token'))),
    h('div', { class: 'tk-head' }, h('b', {}, 'Install on the remote host'), tabsEl), pre, note, h('div', {}, copyBtn(() => cmds[tab], () => (tab === 'compose' ? 'Compose file' : 'Install command'))),
    h('div', { class: 'hint tk-wrap' }, 'The agent dials out to ', h('code', {}, res.hub), ' (no inbound ports). Use https in production.'), waitFor ? status : null);
  panel._status = status;
  return panel;
}
function addServerFlow() {
  const name = h('input', { class: 'inp', placeholder: 'prod-eu-1', maxlength: '60' });
  let created = null;
  const m = modal({
    title: 'Add deployment server', sub: 'Install the Dockup agent on a Linux host with Docker to deploy stacks there.', wide: true,
    body: h('label', { class: 'f' }, 'Server name', name),
    actions: [{ label: 'Cancel', run: () => true }, { label: 'Create & get token', kind: 'primary', run: async () => {
      if (!name.value.trim()) throw new Error('Give the server a name');
      created = await api('POST', '/api/servers', { name: name.value.trim() });
      const body = m.el.querySelector('.modal-b');
      clear(body).append(tokenPanel(created, true));
      clear(m.foot).append(h('button', { type: 'button', class: 'btn primary', onclick: () => { m.close(); route(); } }, 'Done'));
      return false;
    } }],
    onclose: () => { if (created) route(); },
  });
}
// A server that moved to another machine: where from, its saved files, and
// a button to deploy its projects again.
function movedRow(s, load) {
  if (!s.movedFrom && !(s.unpack && s.unpack.state !== 'done')) return null;
  const u = s.unpack;
  const files = !u ? null : u.state === 'sent' ? 'Writing the saved server files here…'
    : u.state === 'failed' ? 'Saved files were not written: ' + (u.error || 'unknown error')
    : 'Saved files: ' + (u.report.written || []).length + ' written, ' + (u.report.same || 0) + ' already here' + ((u.report.kept || []).length ? ', ' + u.report.kept.length + ' left as they were' : '') + ((u.report.failed || []).length ? ', ' + u.report.failed.length + ' failed' : '') + '.';
  return h('div', { class: 'srv-upd ' + (u && u.state === 'failed' ? 'bad' : 'run'), role: 'status' }, icon('rocket'),
    h('span', { class: 'srv-upd-t' }, s.movedFrom ? 'Moved from ' + s.movedFrom + ' ' + ago(s.movedAt) + '. ' : '', files || ''),
    can('operator') && s.projects ? h('button', { class: 'btn xs primary', type: 'button', onclick: () => redeployAll(s) }, icon('refresh'), 'Redeploy all') : null,
    can('admin') ? h('button', { class: 'btn xs ghost', type: 'button', title: 'Hide this note', onclick: async () => { try { await api('POST', '/api/servers/' + s.id + '/moved/dismiss'); load(); } catch (x) { fail(x); } } }, icon('x')) : null);
}
async function redeployAll(s) {
  if (!(await confirmDialog('Redeploy every project on ' + s.name + '?', s.projects + ' project' + (s.projects === 1 ? '' : 's') + ' deploy again from their current settings, one after another.', { ok: 'Redeploy all' }))) return;
  try { const r = await api('POST', '/api/servers/' + s.id + '/redeploy'); toast(r.queued + ' deploy' + (r.queued === 1 ? '' : 's') + ' queued' + ((r.failed || []).length ? ', ' + r.failed.length + ' could not start' : '')); } catch (x) { fail(x); }
}
async function saveServerFiles(s, load) {
  try {
    const r = await api('POST', '/api/servers/' + s.id + '/files');
    if (r.note) { toast(r.note); return; }
    const rep = r.report;
    toast('Saved ' + rep.count + ' file' + (rep.count === 1 ? '' : 's') + ' (' + fmtSize(rep.bytes || 0) + ') from ' + s.name +
      ((rep.missing || []).length ? '; not found: ' + rep.missing.join(', ') : '') + ((rep.skipped || []).length ? '; skipped: ' + rep.skipped.join('; ') : ''));
    if (load) load();
  } catch (x) { fail(x); }
}
function moveServerFlow(s, load) {
  const saved = h('div', { class: 'hint' }, isZero(s.files) ? 'No files saved yet.' : 'Saved ' + ago(s.files) + '.');
  const saveBtn = h('button', { class: 'btn sm', type: 'button', disabled: !s.online || !s.filePaths, onclick: async () => {
    busy(saveBtn, true, 'Saving…');
    try { await saveServerFiles(s); saved.textContent = 'Saved just now.'; } finally { busy(saveBtn, false); }
  } }, icon('file'), 'Save server files now');
  modal({ title: 'Move ' + s.name + ' to another machine', wide: true,
    body: [h('ol', { class: 'doc-list' },
      h('li', {}, h('b', {}, 'Save this server\'s files'), ' (env files, required files and path-mode folders its projects use), so Dockup can put them on the new machine. ',
        !s.filePaths ? 'Its projects use none.' : !s.online ? 'It is offline: the files from the last save or backup are used.' : null, h('div', { class: 'flex', style: { marginTop: '6px' } }, saveBtn, saved)),
      h('li', {}, h('b', {}, 'Start the agent on the new machine'), ' with the same DOCKUP_HUB and DOCKUP_TOKEN as the old one: copy the agent\'s compose file and its env. No token at hand? Use Rotate token on this server for a new one; the old machine is cut off at once.'),
      h('li', {}, h('b', {}, 'Dockup takes it from there'), ': when the new machine connects, it takes this server over, the old agent stops, and the saved files are written to the same paths (files already there are left alone).'),
      h('li', {}, h('b', {}, 'Redeploy all projects'), ' from the server card, so the stacks run on the new machine. Your apps\' own volumes and data are not moved.'))],
    actions: [{ label: 'Done', kind: 'primary', run: () => { if (load) load(); return true; } }] });
}

// stacksDialog lists the Compose stacks running on a server. One that Dockup
// does not run yet can be adopted: Dockup makes a project with the same
// compose files and compose project name, and nothing is redeployed.
async function stacksDialog(sv) {
  const body = h('div', { class: 'stk' }, h('div', { class: 'hint' }, icon('loader', 'spin'), ' Asking ' + sv.name + ' for its running stacks…'));
  modal({ title: 'Running stacks on ' + sv.name, sub: 'Bring a stack that already runs here into Dockup, without redeploying it.', wide: true, body, actions: [{ label: 'Close', run: () => true }] });
  let r;
  try { r = await api('GET', '/api/servers/' + sv.id + '/stacks'); }
  catch (e) { clear(body).append(h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, e.message))); return; }
  const folders = [...new Set((summary ? summary.projects : []).map((x) => x.folder).filter(Boolean))].sort();
  const n = (k, w) => k + ' ' + w + (k === 1 ? '' : 's');
  const facts = (st) => h('div', { class: 'stk-facts' },
    h('span', { class: 'sv-chip' }, icon('box'), st.running + ' of ' + n(st.containers, 'container') + ' running'),
    st.services.slice(0, 6).map((x) => h('span', { class: 'sv-chip m' }, x)),
    st.services.length > 6 ? h('span', { class: 'sv-chip' }, '+' + (st.services.length - 6)) : null);
  const files = (st) => h('div', { class: 'stk-files m' }, (st.configFiles || []).length ? st.configFiles.join('\n') : st.workingDir || '');
  const row = (st) => {
    const el = h('div', { class: 'stk-row' });
    const draw = (open) => {
      clear(el).append(h('div', { class: 'stk-h' }, h('b', { class: 'm' }, st.name), facts(st),
        st.missing ? null : h('button', { type: 'button', class: 'btn sm' + (open ? ' ghost' : ' primary'), onclick: () => draw(!open) }, open ? 'Cancel' : [icon('download'), 'Adopt'])), files(st));
      if (st.missing) { el.append(h('div', { class: 'hint warnc' }, icon('alert'), ' ', st.missing)); return; }
      if (!open) return;
      const name = h('input', { class: 'inp', value: st.name, maxlength: '80', 'aria-label': 'Project name' });
      const folder = h('input', { class: 'inp', list: 'stk-folders', placeholder: 'optional', 'aria-label': 'Folder' });
      const go = h('button', { type: 'button', class: 'btn primary', onclick: async () => {
        busy(go, true, 'Adopting');
        try {
          const p = await api('POST', '/api/servers/' + sv.id + '/stacks/adopt', { stack: st.name, name: name.value.trim(), folder: folder.value.trim() });
          toast('Adopted ' + st.name + ' as ' + p.name + '. Nothing was redeployed.');
          document.querySelectorAll('.overlay').forEach((o) => o.remove());
          location.hash = '#/projects/' + p.id;
        } catch (e) { busy(go, false); fail(e); }
      } }, icon('check'), 'Adopt as a project');
      el.append(h('div', { class: 'stk-form' },
        h('div', { class: 'fgrid' }, h('label', { class: 'f' }, 'Project name', name), h('label', { class: 'f' }, 'Folder', folder, h('datalist', { id: 'stk-folders' }, folders.map((x) => h('option', { value: x }))))),
        h('div', { class: 'hint' }, 'The project keeps the compose project name ', h('code', {}, st.name), ' and deploys from the compose files above. The containers keep running as they are; the next deploy you start runs this stack through Dockup.'),
        h('div', { class: 'flex', style: { justifyContent: 'flex-end' } }, go)));
      setTimeout(() => name.focus(), 0);
    };
    draw(false);
    return el;
  };
  const free = r.stacks.filter((st) => !st.projectId && !st.self);
  const ran = r.stacks.filter((st) => st.projectId);
  clear(body).append(
    free.length ? h('div', { class: 'stk-list' }, free.map(row))
      : emptyState('box', 'Nothing to adopt', r.stacks.length ? 'Every Compose stack on ' + sv.name + ' already runs through Dockup.' : 'No Compose stacks run on ' + sv.name + ' yet.'),
    ran.length ? h('details', { class: 'stk-ran' }, h('summary', {}, n(ran.length, 'stack') + ' already run by Dockup'),
      ran.map((st) => h('div', { class: 'stk-row dim' }, h('div', { class: 'stk-h' }, h('b', { class: 'm' }, st.name), facts(st),
        h('a', { class: 'btn sm ghost', href: '#/projects/' + st.projectId + (st.preview ? '/previews' : ''), onclick: () => document.querySelectorAll('.overlay').forEach((o) => o.remove()) },
          st.preview ? 'Preview of ' + st.projectName : st.projectName))))) : null);
}

async function pageServers() {
  const main = shell('servers');
  const slot = h('div', {}, skeleton('cards', 2));
  main.append(pageHeader([{ label: 'infrastructure' }, { label: 'servers' }], 'Deployment Servers (Agents)', { sub: 'Linux hosts that run the Dockup agent for Compose deployments. The hub itself is the local server.',
    actions: can('admin') ? [h('button', { class: 'btn primary', type: 'button', onclick: addServerFlow }, icon('plus'), 'Add server')] : null }), slot);
  // the hub updates agents that run an older version by itself, unless an admin turns it off
  const autoBox = h('input', { type: 'checkbox', disabled: !can('admin'), onchange: async (e) => {
    const on = e.target.checked;
    try { await api('PUT', '/api/settings/agents', { autoUpdate: on }); toast(on ? 'Agents update automatically' : 'Automatic agent updates are off'); load(); }
    catch (x) { e.target.checked = !on; fail(x); }
  } });
  const autoLbl = h('label', { class: 'srv-auto', title: 'When an agent runs an older version than the hub, the hub updates it once it has no builds running' }, autoBox, h('span', {}, 'Auto-update agents'));
  api('GET', '/api/settings/agents').then((r) => { autoBox.checked = !!r.autoUpdate; }).catch(() => autoLbl.remove());
  main.querySelector('.ph .actions') ? main.querySelector('.ph .actions').prepend(autoLbl) : main.querySelector('.ph').append(h('div', { class: 'actions' }, autoLbl));
  if (can('admin') && /[?&]add=1/.test(location.hash)) { history.replaceState(null, '', '#/servers'); setTimeout(addServerFlow, 0); }
  // build slots: how many builds may run on the server at once
  const setSlots = async (s) => {
    const v = await promptDialog('Build slots on ' + s.name, 'How many builds may run on this server at once. More wait in the queue, oldest first, and start when one finishes. Leave empty or 0 for no limit. Git polls never wait for a slot.',
      { label: 'Builds at once', value: s.slots ? String(s.slots) : '', placeholder: 'no limit', required: false, max: 3 });
    if (v === null) return;
    const n = v === '' ? 0 : Number(v);
    if (!Number.isInteger(n) || n < 0 || n > 64) { fail(new Error('Enter a whole number from 0 to 64')); return; }
    try { await api('PUT', '/api/servers/' + s.id + '/slots', { slots: n }); toast(n ? s.name + ' runs up to ' + n + ' build' + (n > 1 ? 's' : '') + ' at once' : s.name + ' has no build limit'); load(); } catch (x) { fail(x); }
  };
  // offline alerts: on/off, grace period and the credentials that get them
  const setWatch = async (s) => {
    let creds = [];
    try { creds = (await api('GET', '/api/credentials')).filter((c) => ALERT_KINDS[c.kind]); } catch (x) { fail(x); return; }
    const w = { off: !!(s.watch && s.watch.off), grace: (s.watch && s.watch.grace) || 0, credIds: ((s.watch && s.watch.credIds) || []).slice() };
    const def = WATCH_GRACE.server / 60;
    const grace = h('input', { class: 'inp', type: 'number', min: '1', max: '1440', step: '1', placeholder: String(def), value: w.grace ? String(Math.round(w.grace / 60)) : '', disabled: w.off });
    const on = h('input', { type: 'checkbox', checked: !w.off, onchange: (e) => { grace.disabled = !e.target.checked; } });
    const pick = creds.length ? multiPick(creds.map((c) => ({ v: c.id, t: c.name, sub: credSummary(c) || CRED_KINDS[c.kind].t })), w.credIds, () => {}, { placeholder: 'Only the project channels' })
      : h('div', { class: 'hint' }, 'No Telegram, Discord, Slack or email credential saved yet. Add one on the ', h('a', { href: '#/credentials' }, 'Credentials'), ' page.');
    modal({ title: 'Offline alerts for ' + s.name, wide: true,
      sub: s.local ? 'The hub runs this server itself, so it only counts as offline when Docker on it cannot be reached.' : 'Sent when the agent stops reporting to the hub (the machine is down, the agent stopped or the network broke) or Docker on it cannot be reached, and again when it is back.',
      body: [h('label', { class: 'check' }, on, h('div', {}, h('b', {}, 'Alert when this server goes offline'),
        h('span', { class: 'hint' }, 'Not while its agent updates itself. After a hub restart, agents get the grace period to reconnect.'))),
        h('label', { class: 'f' }, 'Grace period (minutes)', grace, h('span', { class: 'hint' }, 'How long it has to stay offline before it counts, so a short network drop sends nothing. Empty means ' + def + ' minutes.')),
        h('div', { class: 'f' }, h('span', {}, 'Also send to'), pick, h('span', { class: 'hint' }, 'Saved notification credentials that get this server’s alerts. The alert channels of its projects that send on Server or service down hear about it too; each credential gets one message.'))],
      actions: [{ label: 'Cancel', run: () => true }, { label: 'Save', kind: 'primary', run: async () => {
        const n = grace.value === '' ? 0 : Number(grace.value);
        if (!Number.isInteger(n) || n < 0 || n > 1440) throw new Error('Enter whole minutes from 1 to 1440, or leave it empty');
        await api('PUT', '/api/servers/' + s.id + '/watch', { off: !on.checked, grace: n * 60, credIds: w.credIds });
        toast(on.checked ? 'Offline alerts on for ' + s.name : 'Offline alerts off for ' + s.name); load(); return true;
      } }] });
  };
  const watchTxt = (s) => s.watch && s.watch.off ? 'off' : 'on · ' + Math.round(((s.watch && s.watch.grace) || WATCH_GRACE.server) / 60) + ' min';
  const actions = (s) => can('admin') ? h('button', { class: 'btn xs ghost srv-more', type: 'button', 'aria-label': 'Server actions', title: 'Server actions', onclick: (e) => {
    e.stopPropagation();
    if (s.local) { menu(e.currentTarget, [{ header: s.name }, { label: 'Build slots…', icon: 'builds', run: () => setSlots(s) }, { label: 'Offline alerts…', icon: 'alerts', run: () => setWatch(s) }]); return; }
    menu(e.currentTarget, [{ header: s.name },
      { label: 'Build slots…', icon: 'builds', run: () => setSlots(s) },
      { label: 'Offline alerts…', icon: 'alerts', run: () => setWatch(s) },
      s.canUpdate ? { label: 'Update agent to ' + boot.version, icon: 'download', run: () => updateAgent(s) } : null,
      { label: 'Move to another machine', icon: 'rocket', run: () => moveServerFlow(s, load) },
      s.filePaths ? { label: 'Save server files now', icon: 'file', run: () => saveServerFiles(s, load) } : null,
      s.projects ? { label: 'Redeploy all projects', icon: 'refresh', run: () => redeployAll(s) } : null,
      { label: 'Rotate token / reinstall', icon: 'refresh', run: async () => {
        if (!(await confirmDialog('Rotate token for ' + s.name + '?', 'The current agent is disconnected immediately and must be restarted with the new token.', { danger: true, ok: 'Rotate token' }))) return;
        try { const r = await api('POST', '/api/servers/' + s.id + '/rotate'); modal({ title: 'New token for ' + s.name, wide: true, body: tokenPanel(Object.assign({ id: s.id }, r), true), actions: [{ label: 'Done', kind: 'primary', run: () => { route(); return true; } }] }); } catch (x) { fail(x); }
      } },
      { label: 'Remove server', icon: 'trash', danger: true, run: async () => {
        if (!(await confirmDialog('Remove ' + s.name + '?', 'Its token stops working. Servers that still have projects cannot be removed.', { danger: true, ok: 'Remove' }))) return;
        try { await api('DELETE', '/api/servers/' + s.id); toast('Server removed'); route(); } catch (x) { fail(x); }
      } }]);
  } }, icon('more')) : null;
  const fact = (label, value, cls) => h('div', { class: 'srv-fact' }, h('span', {}, label), h('b', { class: cls || '' }, value));
  // Updating an agent from the hub: the agent pulls the hub's version and
  // restarts its own container on it.
  const ACTIVE = ['requested', 'pulling', 'restarting'];
  const updateAgent = async (s) => {
    if (!(await confirmDialog('Update ' + s.name + ' to ' + boot.version + '?',
      'The agent pulls the ' + boot.version + ' image and restarts its container with the same settings. Deploys to this server wait until it is back, usually within a minute. If the pull fails, the current agent keeps running.',
      { ok: 'Update agent' }))) return;
    try { await api('POST', '/api/servers/' + s.id + '/update'); toast('Updating ' + s.name + ' to ' + boot.version); load(); } catch (x) { fail(x); }
  };
  const updateRow = (s) => {
    if (s.local) return null;
    const u = s.update;
    if (u && ACTIVE.includes(u.state)) {
      return h('div', { class: 'srv-upd run', role: 'status' }, h('span', { class: 'dot sm run pulse' }),
        h('span', { class: 'srv-upd-t' }, (u.message || 'Updating') + (u.state === 'restarting' ? '…' : '')));
    }
    if (u && u.state === 'done' && !s.outdated) return h('div', { class: 'srv-upd ok', role: 'status' }, icon('check'), h('span', { class: 'srv-upd-t' }, u.message));
    if (!s.outdated) return null;
    const failed = u && u.state === 'failed' ? h('div', { class: 'srv-upd bad', role: 'status' }, icon('x'), h('span', { class: 'srv-upd-t' }, 'Update failed: ' + u.message)) : null;
    if (s.canUpdate) {
      return [failed, h('div', { class: 'srv-upd' }, h('span', { class: 'srv-upd-t' }, 'The hub runs ' + boot.version + (s.autoUpdate ? ' and updates this agent automatically once no builds are running.' : '.')),
        can('admin') ? h('button', { class: 'btn xs primary', type: 'button', onclick: () => updateAgent(s) }, icon('download'), failed ? 'Try again' : 'Update to ' + boot.version) : null)];
    }
    if (!s.online || !s.updateNote) return failed;
    return [failed, h('div', { class: 'srv-upd warn' }, h('span', { class: 'srv-upd-t' }, s.updateNote),
      s.updateCmd && can('admin') ? h('div', { class: 'code-box' }, h('code', {}, s.updateCmd), copyBtn(s.updateCmd, 'Command')) : null)];
  };
  const draw = (list) => {
    clear(slot);
    if (!list.length) { slot.append(emptyState('server', 'No servers yet', can('admin') ? 'Add a server to run deploys on another machine.' : 'An admin can add a server.')); return; }
    slot.append(h('div', { class: 'srv-grid' }, list.map((s) => {
      const tone = s.online ? 'ok' : 'bad';
      const outdated = s.local ? false : s.outdated;
      return h('article', { class: 'srv-card' + (s.online ? '' : ' off') },
        h('div', { class: 'srv-h' },
          mascot(!s.online ? 'worried' : s.running.length ? 'busy' : outdated ? 'calm' : 'happy', s.local ? 'box' : 'server', 'srv-dh'),
          h('div', { class: 'srv-t' }, h('div', { class: 'srv-name' }, h('b', {}, s.name), s.local ? h('span', { class: 'badge run' }, 'hub') : h('span', { class: 'badge srv-agent' }, 'agent')),
            h('span', { class: 'srv-host', title: 'Host' }, s.hostname || '–')),
          h('span', { class: 'badge ' + tone }, h('span', { class: 'dot sm ' + tone }), s.online ? 'online' : 'offline'),
          actions(s)),
        h('div', { class: 'srv-facts' },
          fact('OS', s.os || '–', 'srv-plain'),
          fact('Docker engine', s.docker ? vTag(s.docker) : (s.online ? 'not found' : '–'), s.docker ? '' : (s.online ? 'warnc' : '')),
          fact('Agent version', s.version ? (outdated ? h('span', { title: 'Hub runs ' + boot.version }, s.version + ' ⚠') : s.version) : '–', outdated ? 'warnc' : ''),
          fact('Projects', String(s.projects)),
          fact('Build slots', s.slots ? s.slots + ' at once' + (s.slotWait ? ' · ' + s.slotWait + ' waiting' : '') : 'no limit', s.slotWait ? 'warnc' : ''),
          fact('Last seen', s.local ? 'now' : isZero(s.lastSeen) ? 'never connected' : ago(s.lastSeen), s.online ? '' : 'badc'),
          fact('Offline alerts', watchTxt(s), s.watch && s.watch.off ? 'faint' : '')),
        s.outage ? h('div', { class: 'srv-upd bad', role: 'status' }, icon('alert'), h('span', { class: 'srv-upd-t' }, 'Offline since ' + ago(s.outage.since) + ': ' + s.outage.reason + '. ' +
          (s.outage.sent ? 'Alert sent.' : 'No alert sent: no channel picked for it.'))) : null,
        s.oldAgent && s.online ? h('div', { class: 'srv-upd warn', role: 'status' }, h('span', { class: 'srv-upd-t' }, 'This agent is too old to report its containers, so its projects get no service offline alerts. Update it to ' + boot.version + '.')) : null,
        updateRow(s), movedRow(s, load),
        h('div', { class: 'srv-act' }, h('span', { class: 'srv-act-l' }, 'Activity'),
          s.running.length ? h('span', { class: 'runc m' }, h('span', { class: 'dot sm run pulse' }), ' ', s.running.join(', ')) : h('span', { class: 'faint m' }, 'idle'),
          can('admin') && s.online ? h('button', { class: 'btn xs ghost srv-stacks', type: 'button', title: 'Compose stacks running on this server, to adopt', onclick: () => stacksDialog(s) }, icon('stacks'), 'Running stacks') : null));
    })));
  };
  const load = async () => { try { draw(await api('GET', '/api/servers')); } catch (e) { fail(e); } };
  await refreshSummary(); refreshNav();
  await load();
  every(5000, load);
}

// =====================================================================
//  admin: credentials, users, settings, audit
// =====================================================================
function adminOnly(main) { if (!can('admin')) { main.append(emptyState('lock', 'Admins only', 'Ask an admin for access.')); return true; } return false; }

// A rail of sections on the left, one open at a time on the right: the
// layout of the project editor, for pages made of distinct parts.
// items: [{ id, title, icon, num?, state() -> done|warn|bad|opt, summary(), body }]
// opts: base (address kept as base?sec=id) or url(id), onOpen(id), top, noFoot
function railPage(items, opts) {
  opts = opts || {};
  const pane = h('div', { class: 'ed-pane' }), rail = h('nav', { class: 'ed-rail', 'aria-label': 'Sections' });
  let active = null;
  const cards = {};
  items.forEach((it, i) => {
    const stateChip = h('span', { class: 'ed-state' }), num = h('span', { class: 'ed-num' });
    const nx = items[i + 1], pv = items[i - 1];
    cards[it.id] = { it, i, num, stateChip, el: h('section', { id: it.id, class: 'card ed-card' + (it.cls ? ' ' + it.cls : '') },
      h('div', { class: 'ed-head' }, num, h('div', { class: 'ed-title' }, h('b', {}, it.title), it.sub ? h('span', { class: 'ed-sub' }, it.sub) : null), stateChip, it.guide ? guideLink(it.guide) : null),
      h('div', { class: 'ed-body' }, h('div', { class: 'stack' }, it.body),
        opts.noFoot ? null : h('div', { class: 'ed-foot' }, pv ? h('button', { type: 'button', class: 'btn ghost', onclick: () => open(pv.id) }, icon('left'), pv.title) : h('span'),
          nx ? h('button', { type: 'button', class: 'btn', onclick: () => open(nx.id) }, nx.title, icon('right')) : h('span')))) };
  });
  const TXT = { done: 'done', warn: 'attention', bad: 'problem', opt: 'optional', off: 'off' };
  const lead = (it, st) => st === 'done' ? icon('check') : it.num ? String(it.num) : icon(it.icon);
  const refresh = () => {
    clear(rail);
    items.forEach((it) => {
      const c = cards[it.id], st = it.state ? it.state() : 'opt';
      clear(c.num).append(lead(it, st)); c.num.className = 'ed-num ' + st;
      const txt = it.stateText ? it.stateText() : TXT[st];
      c.stateChip.className = 'ed-state badge ' + ({ done: 'ok', bad: 'bad', warn: 'warn' }[st] || 'mute') + (txt ? '' : ' hidden');
      c.stateChip.textContent = txt || '';
      rail.append(h('button', { type: 'button', class: 'ed-step ' + st + (active === it.id ? ' on' : ''), 'aria-current': active === it.id ? 'step' : null, onclick: () => open(it.id) },
        h('span', { class: 'ed-num sm ' + st }, lead(it, st)),
        h('span', { class: 'ed-step-t' }, h('b', {}, it.title), h('span', {}, it.summary ? it.summary() : ''))));
    });
  };
  function open(id) {
    const c = cards[id] || cards[items[0].id];
    if (active === c.it.id) return;
    const back = active && cards[active].i > c.i;
    active = c.it.id;
    clear(pane).append(c.el);
    c.el.classList.remove('in', 'in-back'); void c.el.offsetWidth; c.el.classList.add(back ? 'in-back' : 'in');
    if (opts.base || opts.url) try { history.replaceState(null, '', opts.url ? opts.url(active) : opts.base + '?sec=' + active); } catch (e) { /* ignore */ }
    const top = pane.getBoundingClientRect().top;
    if (top < 70) window.scrollTo({ top: window.scrollY + top - 80, behavior: 'smooth' });
    refresh();
    if (opts.onOpen) opts.onOpen(active, c.i);
  }
  const el = h('div', { class: 'ed' + (opts.cls ? ' ' + opts.cls : '') }, h('aside', { class: 'ed-side' }, opts.top || null, rail), h('div', { class: 'ed-main' }, pane));
  return { el, open, refresh };
}

// deployLogins is the project form's part for registry logins and the
// saved secrets its hooks get. creds() and servers() read the form's lists.
function deployLogins(f, creds, servers, markDirty) {
  const box = h('div', { class: 'stack' });
  const addCred = (kind, done) => credModal({ kind, fixed: true, onSaved: async (id) => {
    try { const l = await api('GET', '/api/credentials'); creds().splice(0, creds().length, ...l); } catch (e) { fail(e); }
    done(id); markDirty(); draw();
  } });
  const draw = () => {
    clear(box);
    const regs = creds().filter((c) => c.kind === 'registry'), secs = creds().filter((c) => c.kind === 'secret-text');
    const srv = servers().find((x) => x.id === f.serverId);
    const wide = regs.filter((c) => c.registry && (c.registry.allServers || (c.registry.servers || []).includes(f.serverId)) && !f.registries.includes(c.id));
    const regPick = regs.length ? multiPick(regs.map((c) => ({ v: c.id, t: c.name, sub: (c.registry || {}).host || '' })), f.registries, () => markDirty(),
      { placeholder: 'None picked', add: can('admin') ? { label: 'Add a registry login', run: () => addCred('registry', (id) => { if (id && !f.registries.includes(id)) f.registries.push(id); }) } : null })
      : h('div', { class: 'al-nocred' }, icon('image'), h('span', { class: 'grow' }, can('admin') ? 'No registry login saved yet.' : 'None of your projects uses a registry login yet. Ask a hub admin.'),
        can('admin') ? h('button', { type: 'button', class: 'btn sm', onclick: () => addCred('registry', (id) => { if (id) f.registries.push(id); }) }, icon('plus'), 'Add registry login') : null);
    box.append(nfD('Registry logins', regPick, wide.length
      ? 'Deploys on ' + (srv ? srv.name : 'this server') + ' already log in with ' + wide.map((c) => c.name).join(', ') + '. Pick more for this project only; for the same registry, the project’s own login wins.'
      : 'Deploys pull and build with these logins, without a docker login on the server. Set up the login once under Credentials for every server instead, if many projects need it.'));
    const rows = h('div', { class: 'stack', style: { gap: '6px' } });
    f.hookSecrets.forEach((x, i) => {
      const name = h('input', { class: 'inp mono sm', value: x.name || '', placeholder: 'SENTRY_AUTH_TOKEN', spellcheck: 'false', autocomplete: 'off',
        oninput: (e) => { x.name = e.target.value.trim(); markDirty(); } });
      const sel = h('select', { class: 'inp sm', onchange: (e) => {
        if (e.target.value === 'new') { e.target.value = x.credentialId || ''; addCred('secret-text', (id) => { if (id) x.credentialId = id; }); return; }
        x.credentialId = e.target.value; markDirty();
      } }, h('option', { value: '' }, secs.length ? 'Pick a saved secret' : 'No saved secret yet'),
      secs.map((c) => h('option', { value: c.id, selected: c.id === x.credentialId }, c.name)), can('admin') ? h('option', { value: 'new' }, '+ Add a secret…') : null);
      rows.append(h('div', { class: 'kv' }, name, h('span', { class: 'eq' }, '='), sel, h('span'),
        h('button', { type: 'button', class: 'icon-btn', title: 'Remove', onclick: () => { f.hookSecrets.splice(i, 1); markDirty(); draw(); } }, icon('x'))));
    });
    rows.append(h('div', {}, h('button', { type: 'button', class: 'btn sm', onclick: () => { f.hookSecrets.push({ name: '', credentialId: '' }); markDirty(); draw(); } }, icon('plus'), 'Add hook secret')));
    box.append(nfD('Hook secrets', rows, 'The pre- and post-deploy commands get each one as an environment variable, like $SENTRY_AUTH_TOKEN. Compose and the containers do not. The value is masked in the log.'));
  };
  draw();
  return box;
}

// ---------- credentials: git access and alert channels ----------
// Notification credentials hold a Telegram bot, Discord or Slack webhooks, or
// an email account. Project alerts pick them from a dropdown.
const CRED_KINDS = {
  'git-token': { t: 'Access token', ic: 'key', d: 'A read-only token for HTTPS repositories (GitHub, GitLab, Gitea…).' },
  'ssh-key': { t: 'SSH key', ic: 'lock', d: 'A read-only deploy key for git@ repository URLs.' },
  telegram: { t: 'Telegram', ic: 'telegram', d: 'A bot token and the chats it posts to.' },
  discord: { t: 'Discord', ic: 'chat', d: 'One or more channel webhooks.' },
  slack: { t: 'Slack', ic: 'hash', d: 'Incoming webhooks or a bot token.' },
  email: { t: 'Email', ic: 'mail', d: 'An app password or your own SMTP host.' },
  s3: { t: 'S3 storage', ic: 'box', d: 'Amazon S3 or an S3-compatible service (R2, B2, MinIO…), for code archives from Sync.' },
  gdrive: { t: 'Google Drive', ic: 'google', d: 'A service account or an OAuth refresh token, for code archives from Sync.' },
  registry: { t: 'Registry login', ic: 'image', d: 'Docker Hub, GitHub, Amazon ECR or your own registry, so servers pull private images.' },
  'secret-text': { t: 'Secret text', ic: 'variables', d: 'One secret value, such as an API key, for pre- and post-deploy commands.' },
};
const isNotify = (k) => !!ALERT_KINDS[k];
const isStorage = (k) => k === 's3' || k === 'gdrive';
const isDeploySecret = (k) => k === 'registry' || k === 'secret-text';
const isGitKind = (k) => k === 'git-token' || k === 'ssh-key' || k === 'secret-text';
const credIc = (k, big) => isNotify(k) ? h('span', { class: 'al-ic k-' + k + (big ? ' big' : '') }, icon(CRED_KINDS[k].ic))
  : isStorage(k) || isDeploySecret(k) ? h('span', { class: 'cr-ic st' }, icon(CRED_KINDS[k].ic))
    : h('span', { class: 'cr-ic ' + (k === 'ssh-key' ? 'ssh' : 'tok') }, icon(k === 'ssh-key' ? 'lock' : 'key'));
// storageDraft is the form of an s3 or gdrive credential. Saved keys stay on
// the hub: keys null keeps them.
function storageDraft(kind, cur) {
  const st = (cur && cur.storage) || {};
  return { id: cur ? cur.id : '', kind, hint: cur ? cur.hint : '', endpoint: st.endpoint || '', region: st.region || '', mode: st.mode === 'oauth' ? 'oauth' : 'service',
    keys: cur ? null : { accessKey: '', secretKey: '', serviceJson: '', clientId: '', clientSecret: '', refreshToken: '' } };
}
const storagePayload = (name, d) => {
  let keys = d.keys;
  if (keys && d.kind === 'gdrive') keys = d.mode === 'oauth' ? { clientId: keys.clientId, clientSecret: keys.clientSecret, refreshToken: keys.refreshToken } : { serviceJson: keys.serviceJson };
  if (keys && d.kind === 's3') keys = { accessKey: keys.accessKey, secretKey: keys.secretKey };
  return { id: d.id, name, kind: d.kind, storage: { endpoint: d.endpoint, region: d.region, keys } };
};
function storageForm(d) {
  const box = h('div', { class: 'stack' });
  const txt = (obj, k, ph, mono) => h('input', { class: 'inp' + (mono === false ? '' : ' mono'), value: obj[k] || '', placeholder: ph, spellcheck: 'false', autocomplete: 'off', oninput: (e) => { obj[k] = e.target.value.trim(); } });
  const draw = () => {
    clear(box);
    if (d.kind === 's3') {
      box.append(h('div', { class: 'fgrid' },
        nfL('Endpoint', txt(d, 'endpoint', 'empty for Amazon S3'), 'R2: https://<account id>.r2.cloudflarestorage.com · B2: https://s3.<region>.backblazeb2.com · MinIO: your server’s https address.'),
        nfL('Region', txt(d, 'region', 'us-east-1'), 'The bucket’s region. Cloudflare R2: auto.'),
        nfD(nfReq('Keys'), nfKeys(d, (k) => h('div', { class: 'fgrid' },
          nfL('Access key ID', txt(k, 'accessKey', 'AKIA…')),
          nfL('Secret access key', nfSecret(k, 'secretKey', '••••••••')))),
        'Give the key only what it needs: put, delete and list on the bucket Sync uploads to.', 'full')));
      return;
    }
    const mode = h('div', { class: 'seg' },
      h('button', { type: 'button', class: d.mode === 'service' ? 'on' : '', onclick: () => { d.mode = 'service'; draw(); } }, icon('key'), 'Service account'),
      h('button', { type: 'button', class: d.mode === 'oauth' ? 'on' : '', onclick: () => { d.mode = 'oauth'; draw(); } }, icon('user'), 'OAuth refresh token'));
    box.append(nfD('Sign in with', mode, d.mode === 'service'
      ? 'A service account has no Drive space of its own: upload into a shared drive folder, and add the service account’s email to it as Content manager.'
      : 'Uploads into your own Drive. Make the refresh token with the drive scope, for example with Google’s OAuth Playground and your own OAuth client.'),
    nfD(nfReq('Keys'), nfKeys(d, (k) => d.mode === 'service'
      ? h('textarea', { class: 'inp mono', rows: '6', spellcheck: 'false', placeholder: '{ "type": "service_account", "client_email": "…", "private_key": "…" }', oninput: (e) => { k.serviceJson = e.target.value; } }, k.serviceJson || '')
      : h('div', { class: 'fgrid' },
        nfL('Client ID', txt(k, 'clientId', '1234-abc.apps.googleusercontent.com')),
        nfL('Client secret', nfSecret(k, 'clientSecret', 'GOCSPX-…')),
        nfL('Refresh token', nfSecret(k, 'refreshToken', '1//0g…'), null, 'full'))),
    d.mode === 'service' ? 'Paste the whole JSON key file from Google Cloud → IAM → Service accounts → Keys.' : ''));
  };
  draw();
  return box;
}
// registryDraft is the form of a registry credential. The password stays
// on the hub: an empty secret keeps it.
const REG_PROVIDERS = [['dockerhub', 'Docker Hub', 'box'], ['ghcr', 'GitHub', 'github'], ['ecr', 'Amazon ECR', 'server'], ['generic', 'Other registry', 'globe']];
function registryDraft(cur) {
  const r = (cur && cur.registry) || {};
  return { id: cur ? cur.id : '', saved: !!cur, provider: r.provider || 'dockerhub', host: r.host && r.provider !== 'dockerhub' && r.provider !== 'ghcr' ? r.host : '',
    username: r.username || '', region: r.region || '', allServers: !!r.allServers, servers: (r.servers || []).slice(), secret: '' };
}
const registryPayload = (name, d) => ({ id: d.id, name, kind: 'registry', secret: d.secret,
  registry: { provider: d.provider, host: d.host, username: d.username, region: d.region, allServers: d.allServers, servers: d.allServers ? [] : d.servers } });
function registryForm(d) {
  const box = h('div', { class: 'stack' });
  let servers = null;
  api('GET', '/api/servers').then((l) => { servers = l; draw(); }).catch(() => { servers = []; draw(); });
  const txt = (k, ph) => h('input', { class: 'inp mono', value: d[k] || '', placeholder: ph, spellcheck: 'false', autocomplete: 'off', oninput: (e) => { d[k] = e.target.value.trim(); } });
  const draw = () => {
    clear(box);
    const P = d.provider;
    const user = P === 'ecr' ? nfL(nfReq('Access key ID'), txt('username', 'AKIA…'), 'An IAM key with ecr:GetAuthorizationToken and pull rights. Dockup trades it for a 12-hour registry password before each deploy.')
      : nfL(nfReq(P === 'ghcr' ? 'GitHub user name' : 'User name'), txt('username', P === 'ghcr' ? 'your-github-login' : 'deploy-bot'));
    const pw = nfL(d.saved ? (P === 'ecr' ? 'New secret access key' : 'New password or token') : nfReq(P === 'ecr' ? 'Secret access key' : P === 'generic' ? 'Password or token' : 'Access token'),
      nfSecret(d, 'secret', d.saved ? 'Leave empty to keep the saved one' : P === 'ghcr' ? 'ghp_… with read:packages' : P === 'dockerhub' ? 'dckr_pat_… (read-only)' : '••••••••'),
      P === 'ghcr' ? 'A classic personal access token with read:packages.' : P === 'dockerhub' ? 'A Docker Hub personal access token with Read-only access.' : null);
    const where = servers === null ? h('span', { class: 'hint' }, icon('loader', 'spin'), ' Loading servers…')
      : h('div', { class: 'stack', style: { gap: '6px' } },
        h('label', { class: 'al-ev' }, h('input', { type: 'checkbox', checked: d.allServers, onchange: (e) => { d.allServers = e.target.checked; draw(); } }), h('span', {}, 'Every server')),
        d.allServers ? null : servers.map((sv) => h('label', { class: 'al-ev' }, h('input', { type: 'checkbox', checked: d.servers.includes(sv.id),
          onchange: (e) => { d.servers = e.target.checked ? d.servers.concat(sv.id) : d.servers.filter((x) => x !== sv.id); } }), h('span', {}, sv.name + (sv.local ? ' (hub)' : '')))));
    box.append(nfD('Registry', h('div', { class: 'seg' }, REG_PROVIDERS.map(([v, l, ic]) => h('button', { type: 'button', class: P === v ? 'on' : '', onclick: () => { d.provider = v; draw(); } }, icon(ic), l)))),
      h('div', { class: 'fgrid' },
        P === 'ecr' ? nfL(nfReq('Registry'), txt('host', '123456789012.dkr.ecr.eu-west-1.amazonaws.com'), 'The part of the image name before the first slash.', 'full')
          : P === 'generic' ? nfL(nfReq('Registry host'), txt('host', 'registry.example.com:5000'), 'The part of the image name before the first slash. Over https.', 'full') : null,
        user, pw,
        nfD('Log in on', where, 'Deploys on these servers pull with this login. A project can also pick it under Build Steps, for its own deploys only.', 'full')));
  };
  draw();
  return box;
}
// credSummary says where a notification credential sends.
function credSummary(c) {
  const n = c.notify || {}, many = (k, w) => k + ' ' + w + (k === 1 ? '' : 's');
  if (c.kind === 'telegram') return (n.chatIds || []).length ? many(n.chatIds.length, 'chat') + ': ' + n.chatIds.join(', ') : '';
  if (c.kind === 'slack') return (n.channels || []).length ? 'bot posts to ' + n.channels.join(', ') : 'incoming webhooks';
  if (c.kind === 'discord') return 'channel webhooks';
  if (c.kind === 'email') return n.email && (n.email.to || []).length ? 'to ' + n.email.to.join(', ') : '';
  return '';
}
const nfReq = (t) => h('span', {}, t, h('span', { class: 'req', title: 'Required' }, ' *'));
const nfL = (label, input, hint, cls) => h('label', { class: 'f' + (cls ? ' ' + cls : '') }, label, input, hint ? h('span', { class: 'hint' }, hint) : null);
const nfD = (label, input, hint, cls) => h('div', { class: 'f' + (cls ? ' ' + cls : '') }, h('span', {}, label), input, hint ? h('span', { class: 'hint' }, hint) : null);
const nfFreshKeys = (kind) => ({ botToken: '', webhooks: kind === 'discord' || kind === 'slack' ? [''] : [], password: '' });
// a list of inputs with add / remove (chat IDs, webhooks, recipients)
function nfMulti(arr, ph, o) {
  o = o || {};
  const box = h('div', { class: 'al-multi' });
  const draw = () => {
    clear(box);
    arr.forEach((v, i) => {
      const el = h('input', { class: 'inp' + (o.mono ? ' mono' : ''), type: o.secret ? 'password' : 'text', autocomplete: 'off', spellcheck: 'false', value: v, placeholder: ph,
        oninput: (e) => { arr[i] = e.target.value; } });
      box.append(h('div', { class: 'al-mrow' }, el, arr.length > 1 ? h('button', { type: 'button', class: 'icon-btn', title: 'Remove', onclick: () => { arr.splice(i, 1); draw(); } }, icon('x')) : null));
    });
    if (arr.length < (o.max || 10)) box.append(h('button', { type: 'button', class: 'btn xs ghost al-more', onclick: () => { arr.push(''); draw(); box.querySelectorAll('input')[arr.length - 1].focus(); } }, icon('plus'), arr.length ? (o.more || 'Add another') : (o.first || 'Add')));
  };
  draw();
  return box;
}
function nfSecret(obj, key, ph) {
  const el = h('input', { class: 'inp mono', type: 'password', autocomplete: 'new-password', spellcheck: 'false', value: obj[key] || '', placeholder: ph, oninput: (e) => { obj[key] = e.target.value; } });
  const eye = h('button', { type: 'button', class: 'icon-btn', title: 'Show / hide', onclick: () => { el.type = el.type === 'password' ? 'text' : 'password'; clear(eye).append(icon(el.type === 'password' ? 'eye' : 'eyeoff')); } }, icon('eye'));
  return h('div', { class: 'al-mrow' }, el, eye);
}
// saved keys stay on the hub: show that they are saved, or the fields for new ones
function nfKeys(d, build) {
  const box = h('div', { class: 'al-keys' });
  const draw = () => {
    clear(box);
    if (!d.keys) {
      box.append(h('div', { class: 'al-saved' }, icon('lock'), h('span', { class: 'grow' }, h('b', {}, 'Keys saved'), ' · ' + (d.hint || 'encrypted on the hub')),
        h('button', { type: 'button', class: 'btn xs', onclick: () => { d.keys = nfFreshKeys(d.kind); draw(); } }, icon('edit'), 'Replace')));
      return;
    }
    box.append(build(d.keys));
    if (d.id) box.append(h('div', {}, h('button', { type: 'button', class: 'btn xs ghost', onclick: () => { d.keys = null; draw(); } }, icon('left'), 'Keep the saved keys')));
  };
  draw();
  return box;
}
function notifyDraft(kind, cur) {
  const n = (cur && cur.notify) || {};
  const d = { id: cur ? cur.id : '', kind, hint: cur ? cur.hint : '', keys: cur ? null : nfFreshKeys(kind),
    chatIds: (n.chatIds || []).slice(), channels: (n.channels || []).slice(),
    email: n.email ? Object.assign({}, n.email, { to: (n.email.to || []).slice() }) : { mode: 'app', provider: 'gmail', host: '', port: 0, security: 'starttls', username: '', from: '', to: [] } };
  if (!d.chatIds.length) d.chatIds.push('');
  if (!d.channels.length) d.channels.push('');
  if (!d.email.to.length) d.email.to.push('');
  return d;
}
const notifyPayload = (name, d) => ({ id: d.id, name, kind: d.kind, keys: d.keys,
  notify: { chatIds: d.kind === 'telegram' ? d.chatIds : [], channels: d.kind === 'slack' ? d.channels : [], email: d.kind === 'email' ? d.email : null } });
// notifyForm is where a notification credential sends, and its keys.
function notifyForm(d) {
  const box = h('div', { class: 'stack' });
  const body = () => {
    if (d.kind === 'telegram') return h('div', { class: 'fgrid' },
      nfD(nfReq('Bot token'), nfKeys(d, (sec) => nfSecret(sec, 'botToken', '123456789:AAH…')), 'From @BotFather → /newbot. Add the bot to the group or channel first.', 'full'),
      nfD(nfReq('Chat IDs'), nfMulti(d.chatIds, '-1001234567890 or @channelname', { mono: true, max: 20, more: 'Add chat' }),
        'A user, group or channel ID. For a forum topic: chat_id:topic_id. Send the bot a message, then open getUpdates to read the ID.', 'full'));
    if (d.kind === 'discord') return h('div', { class: 'fgrid' },
      nfD(nfReq('Webhook URLs'), nfKeys(d, (sec) => nfMulti(sec.webhooks, 'https://discord.com/api/webhooks/…', { mono: true, secret: true, more: 'Add webhook' })),
        'Channel settings → Integrations → Webhooks → New Webhook → Copy Webhook URL. One per channel.', 'full'));
    if (d.kind === 'slack') return h('div', { class: 'fgrid' },
      nfD('Incoming webhooks and bot token', nfKeys(d, (sec) => h('div', { class: 'stack', style: { gap: '10px' } },
        nfD('Incoming webhook URLs', nfMulti(sec.webhooks, 'https://hooks.slack.com/services/…', { mono: true, secret: true, more: 'Add webhook', first: 'Add webhook' }), 'Each webhook posts to the channel it was made for.'),
        nfD(h('span', {}, 'Bot token ', h('span', { class: 'hint' }, '(optional)')), nfSecret(sec, 'botToken', 'xoxb-…'), 'With chat:write scope; posts to the channels below.'))),
        'Use webhooks, a bot token, or both.', 'full'),
      nfD(h('span', {}, 'Channels for the bot ', h('span', { class: 'hint' }, '(bot token only)')), nfMulti(d.channels, '#deploys or C0123456789', { mono: true, more: 'Add channel', first: 'Add channel' }),
        'Invite the bot to each channel first.', 'full'));
    const e = d.email;
    const mode = h('div', { class: 'seg' },
      h('button', { type: 'button', class: e.mode === 'app' ? 'on' : '', onclick: () => { e.mode = 'app'; draw(); } }, icon('key'), 'App password'),
      h('button', { type: 'button', class: e.mode === 'smtp' ? 'on' : '', onclick: () => { e.mode = 'smtp'; if (!e.port) e.port = 587; draw(); } }, icon('server'), 'SMTP host'));
    const txt = (k, ph, attrs) => h('input', Object.assign({ class: 'inp' + (attrs && attrs.mono === false ? '' : ' mono'), value: e[k] || '', placeholder: ph, spellcheck: 'false',
      oninput: (ev) => { e[k] = attrs && attrs.type === 'number' ? (parseInt(ev.target.value, 10) || 0) : ev.target.value.trim(); } }, attrs && attrs.type ? { type: attrs.type, min: '1', max: '65535' } : {}));
    const pw = (hint) => nfD(e.mode === 'app' ? nfReq('App password') : 'Password', nfKeys(d, (sec) => nfSecret(sec, 'password', e.mode === 'app' ? 'xxxx xxxx xxxx xxxx' : 'SMTP password')), hint);
    const to = nfD(nfReq('Send to'), nfMulti(e.to, 'team@example.com', { more: 'Add recipient', max: 20 }), 'One address per line.', 'full');
    if (e.mode === 'app') {
      const prov = MAIL_PROVIDERS.find((x) => x[0] === e.provider) || MAIL_PROVIDERS[0];
      const sel = h('select', { class: 'inp', onchange: () => { e.provider = sel.value; draw(); } }, MAIL_PROVIDERS.map((x) => h('option', { value: x[0], selected: x[0] === prov[0] }, x[1])));
      return h('div', { class: 'stack' }, mode, h('div', { class: 'fgrid' },
        nfL('Provider', sel, prov[2]),
        nfL(nfReq('Email address'), txt('username', 'you@gmail.com', { mono: false }), 'You sign in with it, and alerts come from it.'),
        pw(prov[3]),
        nfL(h('span', {}, 'From ', h('span', { class: 'hint' }, '(optional)')), txt('from', 'same as the email address', { mono: false }), 'Only if your provider lets you send as an alias.'),
        to));
    }
    const sec = h('select', { class: 'inp', onchange: () => { e.security = sec.value; e.port = { starttls: 587, tls: 465, none: 25 }[sec.value]; draw(); } },
      [['starttls', 'STARTTLS (usually 587)'], ['tls', 'TLS / SSL (usually 465)'], ['none', 'None (no sign-in)']].map(([v, l]) => h('option', { value: v, selected: e.security === v }, l)));
    return h('div', { class: 'stack' }, mode, h('div', { class: 'fgrid' },
      nfL(nfReq('SMTP host'), txt('host', 'smtp.example.com')),
      nfL('Port', txt('port', '587', { type: 'number' })),
      nfL('Security', sec),
      nfL(h('span', {}, 'Username ', h('span', { class: 'hint' }, '(empty: no sign-in)')), txt('username', 'alerts@example.com')),
      pw('Needed when a username is set.'),
      nfL(nfReq('From address'), txt('from', 'dockup@example.com', { mono: false })),
      to));
  };
  const draw = () => clear(box).append(body());
  draw();
  return box;
}
// credModal adds or edits a credential. o: { kind, cur, fixed, onSaved }
function credModal(o) {
  o = o || {};
  const cur = o.cur || null;
  let kind = cur ? cur.kind : (o.kind || 'git-token');
  const drafts = {};
  const draft = (k) => drafts[k] || (drafts[k] = isStorage(k) ? storageDraft(k, cur && cur.kind === k ? cur : null) : notifyDraft(k, cur && cur.kind === k ? cur : null));
  const name = h('input', { class: 'inp', value: cur ? cur.name : '', maxlength: '60', autocomplete: 'off' });
  const secret = h('textarea', { class: 'inp mono', rows: '5', spellcheck: 'false', autocomplete: 'off' });
  const seg = cur || o.fixed ? null : h('div', { class: 'seg cr-kinds' });
  const form = h('div', { class: 'stack' });
  const reg = registryDraft(cur && cur.kind === 'registry' ? cur : null);
  const payload = () => isNotify(kind) ? notifyPayload(name.value.trim(), draft(kind)) : isStorage(kind) ? storagePayload(name.value.trim(), draft(kind))
    : kind === 'registry' ? registryPayload(name.value.trim(), reg) : { name: name.value.trim(), kind, secret: secret.value };
  const checkRow = () => {
    const st = h('span', { class: 'al-status' });
    const b = h('button', { type: 'button', class: 'btn sm', onclick: async () => {
      b.disabled = true;
      clear(st).append(h('span', { class: 'hint' }, icon('loader', 'spin'), ' Signing in…'));
      try { await api('POST', '/api/credentials/registry-check', payload()); clear(st).append(h('span', { class: 'okc' }, icon('check'), ' The registry took the login.')); }
      catch (e) { clear(st).append(h('span', { class: 'badc' }, icon('x'), ' ' + e.message)); }
      finally { b.disabled = false; }
    } }, icon('shield'), 'Check login');
    return h('div', { class: 'cr-test' }, b, st, h('span', { class: 'hint' }, 'Signs in from the hub. Nothing is pulled.'));
  };
  const testRow = () => {
    const st = h('span', { class: 'al-status' });
    const b = h('button', { type: 'button', class: 'btn sm', onclick: async () => {
      b.disabled = true;
      clear(st).append(h('span', { class: 'hint' }, icon('loader', 'spin'), ' Sending a test…'));
      try { await api('POST', '/api/credentials/test', payload()); clear(st).append(h('span', { class: 'okc' }, icon('check'), ' Test sent. Check ' + CRED_KINDS[kind].t + '.')); }
      catch (e) { clear(st).append(h('span', { class: 'badc' }, icon('x'), ' ' + e.message)); }
      finally { b.disabled = false; }
    } }, icon('send'), 'Send test');
    return h('div', { class: 'cr-test' }, b, st);
  };
  const draw = () => {
    if (seg) clear(seg).append(Object.entries(CRED_KINDS).map(([k, K]) => h('button', { type: 'button', class: kind === k ? 'on' : '', onclick: () => { kind = k; draw(); } }, icon(K.ic), K.t)));
    name.placeholder = { 'git-token': 'github-deploy-token', 'ssh-key': 'github-deploy-key', telegram: 'Ops Telegram bot', discord: 'Team Discord', slack: 'Deploys on Slack', email: 'Team email', s3: 'Backups bucket', gdrive: 'Team Drive', registry: 'ghcr-pull', 'secret-text': 'sentry-auth-token' }[kind];
    clear(form);
    if (isNotify(kind)) { form.append(notifyForm(draft(kind)), testRow()); return; }
    if (isStorage(kind)) { form.append(storageForm(draft(kind)), h('div', { class: 'hint' }, 'Check it against a bucket or folder from the sync it is used in (Check connections).')); return; }
    if (kind === 'registry') { form.append(registryForm(reg), checkRow()); return; }
    secret.placeholder = cur ? 'Leave empty to keep the saved secret' : kind === 'ssh-key' ? '-----BEGIN OPENSSH PRIVATE KEY-----\n…' : kind === 'secret-text' ? 'the secret value' : 'ghp_… / glpat-…';
    form.append(nfL(cur ? 'New secret' : nfReq('Secret'), secret), h('div', { class: 'hint' }, kind === 'ssh-key'
      ? 'Use a read-only deploy key. Host keys are trusted on first use (accept-new).'
      : kind === 'secret-text' ? 'Pick it under a project’s Build Steps as a hook secret: the pre- and post-deploy commands get it as an environment variable, and it is masked in the log.'
      : 'Sent as HTTP basic auth to the repository host only. Use a read-only, fine-grained token (a sync target needs write access).'));
  };
  draw();
  const K0 = CRED_KINDS[kind];
  modal({ wide: true, title: cur ? 'Edit ' + cur.name : o.fixed ? 'Add ' + K0.t + ' credential' : 'Add credential',
    sub: 'Encrypted at rest with AES-256-GCM. Secrets are never shown again.',
    body: [nfL(nfReq('Name'), name, 'Shown in lists and in the project alert dropdown.'), seg ? nfD('Type', seg) : null, form],
    actions: [{ label: 'Cancel', run: () => true }, { label: cur ? 'Save changes' : 'Save credential', kind: 'primary', run: async () => {
      const p = payload();
      if (!p.name) throw new Error('Enter a name');
      let id = cur ? cur.id : '';
      if (cur) await api('PUT', '/api/credentials/' + cur.id, p);
      else id = (await api('POST', '/api/credentials', p)).id;
      toast(cur ? 'Credential updated' : 'Credential saved');
      if (o.onSaved) o.onSaved(id); else route();
    } }] });
}
// credUsesPop lists every project that uses a credential, beside its "+N more" chip.
const CR_CHIPS = 3;
let crPopEl = null;
function credUsesPop(anchor, c) {
  const again = crPopEl && crPopEl.dataset.cred === c.id;
  if (crPopEl) crPopEl.close();
  closeMenu();
  if (again) return;
  const all = (c.projects || []).slice().sort((a, b) => a.localeCompare(b));
  const list = h('div', { class: 'cr-pop-list' });
  const fill = (q) => {
    const rows = all.filter((n) => !q || n.toLowerCase().includes(q));
    clear(list).append(rows.length ? rows.map((n) => h('div', { class: 'cr-pop-row', title: n }, icon('folder'), h('span', {}, n))) : h('div', { class: 'cr-pop-empty' }, 'No match'));
  };
  const find = all.length > 8 ? h('input', { class: 'inp', type: 'search', placeholder: 'Find a project', autocomplete: 'off', oninput: (e) => fill(e.target.value.trim().toLowerCase()) }) : null;
  const pop = h('div', { class: 'menu cr-pop', role: 'dialog', 'aria-label': 'Projects using ' + c.name },
    h('div', { class: 'mh' }, 'Used by ' + all.length + ' projects'), find, list);
  pop.dataset.cred = c.id;
  fill('');
  document.body.append(pop);
  const r = anchor.getBoundingClientRect(), pw = pop.offsetWidth, ph = pop.offsetHeight;
  let left = r.left; if (left + pw > window.innerWidth - 8) left = window.innerWidth - pw - 8;
  let top = r.bottom + 6; if (top + ph > window.innerHeight - 8) top = r.top - ph - 6;
  pop.style.left = Math.max(8, left) + 'px'; pop.style.top = Math.max(8, top) + 'px';
  anchor.setAttribute('aria-expanded', 'true');
  const outside = (e) => { if (!pop.contains(e.target) && !anchor.contains(e.target)) close(); };
  const key = (e) => { if (e.key === 'Escape') { e.preventDefault(); close(); anchor.focus(); } };
  const scroll = (e) => { if (!pop.contains(e.target)) close(); };
  const close = () => {
    pop.remove(); anchor.setAttribute('aria-expanded', 'false');
    if (crPopEl === pop) crPopEl = null;
    document.removeEventListener('mousedown', outside, true); document.removeEventListener('keydown', key, true);
    window.removeEventListener('scroll', scroll, true); window.removeEventListener('resize', close); window.removeEventListener('hashchange', close);
  };
  pop.close = close;
  crPopEl = pop;
  document.addEventListener('mousedown', outside, true); document.addEventListener('keydown', key, true);
  window.addEventListener('scroll', scroll, true); window.addEventListener('resize', close); window.addEventListener('hashchange', close);
  if (find) find.focus();
}
let credFilter = 'all';
async function pageCredentials() {
  const main = shell('credentials'); if (adminOnly(main)) return;
  const list = await api('GET', '/api/credentials').catch((e) => { fail(e); return []; });
  const add = (kind) => credModal({ kind });
  const usesOf = (c) => (c.projects || []).concat(c.servers || []);
  const used = (c) => usesOf(c).length > 0;
  const idle = (c) => used(c) && !isZero(c.used) && Date.now() - new Date(c.used) > 90 * 864e5;
  const stN = list.filter((c) => isStorage(c.kind)).length, depN = list.filter((c) => isDeploySecret(c.kind)).length, gitN = list.filter((c) => !isNotify(c.kind) && !isStorage(c.kind) && !isDeploySecret(c.kind)).length, alertN = list.length - gitN - stN - depN, unused = list.filter((c) => !used(c)).length, stale = list.filter(idle).length;
  main.append(pageHeader([{ label: 'admin' }, { label: 'credentials' }], 'Credentials', { sub: 'Encrypted secrets for private repositories and for build alerts. Never shown again after saving.',
    actions: [h('button', { class: 'btn primary', type: 'button', onclick: () => add() }, icon('plus'), 'Add credential')] }));
  if (!list.length) {
    main.append(h('div', { class: 'cr-empty' }, Object.entries(CRED_KINDS).map(([k, K]) =>
      h('button', { type: 'button', class: 'cr-new big', onclick: () => add(k) }, credIc(k, true), h('b', {}, K.t), h('span', {}, K.d)))),
    h('div', { class: 'hint', style: { marginTop: '12px' } }, 'Public repositories need no credential, and with the GitHub App connected (System Settings) GitHub repositories need none either. Alert credentials are picked under a project’s Retention & Alerts.'));
    return;
  }
  main.append(h('div', { class: 'grid g4' },
    kpi({ ic: 'key', label: 'Credentials', value: list.length, sub: gitN + ' for git · ' + alertN + ' for alerts' + (stN ? ' · ' + stN + ' storage' : '') + (depN ? ' · ' + depN + ' for deploys' : '') }),
    kpi({ tone: list.length - unused ? 'ok' : 'info', ic: 'folder', label: 'In use', value: list.length - unused, sub: 'by projects' }),
    kpi({ tone: unused ? 'warn' : 'ok', ic: 'alert', label: 'Unused', value: unused, sub: unused ? 'safe to delete if not needed' : 'none' }),
    kpi({ tone: stale ? 'warn' : 'ok', ic: 'clock', label: 'Idle 90+ days', value: stale, sub: stale ? 'consider rotating' : 'all recently used' })));
  const chips = h('div', { class: 'pc-chips' }), grid = h('div', { class: 'cr-grid' });
  const F = [['all', 'All', null, list.length], ['git', 'Git access', 'git', gitN], ['alerts', 'Alert channels', 'send', alertN], ['storage', 'Storage', 'box', stN], ['deploy', 'Registries & secrets', 'image', depN], ['unused', 'Unused', 'alert', unused]];
  const test = async (c, btn) => {
    btn.disabled = true;
    try { await api('POST', '/api/credentials/test', { id: c.id, name: c.name, kind: c.kind, notify: c.notify, keys: null }); toast('Test sent to ' + c.name); }
    catch (e) { fail(e); } finally { btn.disabled = false; }
  };
  const card = (c) => {
    const K = CRED_KINDS[c.kind] || { t: c.kind }, nt = isNotify(c.kind), projs = usesOf(c);
    // two facts in the same place on every card, so the cards line up
    const hint = c.hint || '', cut = hint.lastIndexOf('SHA256:');
    const pre = cut > 0 ? hint.slice(0, cut).trim() : '', fpv = cut >= 0 ? hint.slice(cut) : hint;
    const stg = c.storage || {}, rg = c.registry || {};
    const facts = c.kind === 'registry' ? [['Registry', rg.host || '–', true], ['Signs in as', rg.provider === 'ecr' ? hint.replace(/^Amazon ECR · /, '') : rg.username || '–', true]]
      : c.kind === 'secret-text' ? [['Used as', 'Hook secret or token', false], ['Fingerprint', fpv || 'none', true]]
      : nt ? [['Sends to', credSummary(c) || 'Not set yet', false], ['Key', hint || 'Saved on the hub', true]]
      : c.kind === 's3' ? [['Endpoint', stg.endpoint ? stg.endpoint.replace(/^https?:\/\//, '') : 'Amazon S3' + (stg.region ? ' · ' + stg.region : ''), true], ['Access key', hint || 'Saved on the hub', true]]
      : c.kind === 'gdrive' ? [['Signs in with', stg.mode === 'oauth' ? 'OAuth refresh token' : 'Service account', false], ['Account', stg.account || hint || 'Saved on the hub', true]]
      : c.kind === 'ssh-key' ? [['Format', pre ? pre.toUpperCase() + ' private key' : 'Private key', false], ['Fingerprint', fpv || 'none', true]]
        : [['Prefix', pre || 'Custom token', true], ['Fingerprint', fpv || 'none', true]];
    const act = (ic, label, run, cls) => {
      const b = h('button', { type: 'button', class: 'icon-btn cr-act' + (cls ? ' ' + cls : ''), 'aria-label': label, onclick: () => run(b) }, icon(ic));
      return h('span', { class: 'cr-tip', 'data-tip': label }, b);
    };
    const last = isZero(c.used) ? (nt ? 'Nothing sent yet' : 'Never used') : (nt ? 'Sent ' : 'Used ') + ago(c.used);
    const by = !isZero(c.used) && c.usedBy ? c.usedBy : '';
    const shown = projs.slice(0, CR_CHIPS), more = projs.length - shown.length;
    return h('div', { class: 'card cr-card' + (used(c) ? '' : ' unused') },
      h('div', { class: 'cr-top' }, credIc(c.kind),
        h('div', { class: 'grow', style: { minWidth: 0 } }, h('b', { class: 'ellip', title: c.name }, c.name), h('span', { class: 'cr-kind' }, c.kind === 'git-token' ? 'Access token (HTTPS)' : c.kind === 'ssh-key' ? 'SSH private key' : isStorage(c.kind) ? K.t + ' for Sync' : isDeploySecret(c.kind) ? K.t + ' for deploys' : K.t + ' alerts')),
        used(c) ? (idle(c) ? h('span', { class: 'badge warn' }, 'idle') : h('span', { class: 'badge ok' }, 'in use')) : h('span', { class: 'badge mute' }, 'unused')),
      h('dl', { class: 'cr-fp' }, facts.map(([k, v, mono]) => h('div', { class: 'cr-fr' }, h('dt', {}, k), h('dd', { class: mono ? 'm' : '', title: v }, v)))),
      h('div', { class: 'cr-uses' },
        h('div', { class: 'cr-uh' }, icon('folder'), projs.length ? h('span', {}, 'Used by ', h('b', {}, String(projs.length))) : h('span', {}, 'Not used yet')),
        h('div', { class: 'cr-chips' }, projs.length ? [
          shown.map((n) => h('span', { class: 'cr-chip', title: n }, n)),
          more > 0 ? h('button', { type: 'button', class: 'cr-chip more', 'aria-haspopup': 'dialog', 'aria-expanded': 'false', title: 'See all ' + projs.length + ' projects', onclick: (e) => credUsesPop(e.currentTarget, c) }, '+' + more + ' more') : null,
        ] : h('span', { class: 'cr-none' }, nt ? 'Pick it under a project’s Retention & Alerts, or under a sync’s Alerts.' : isStorage(c.kind) ? 'Pick it as a destination of a sync.'
          : c.kind === 'registry' ? 'Pick the servers it logs in on, or pick it under a project’s Build Steps.' : c.kind === 'secret-text' ? 'Pick it under a project’s Build Steps, as a hook secret.' : 'Pick it under a project’s Source & Compose, or in a sync.'))),
      h('div', { class: 'cr-foot' },
        h('div', { class: 'cr-meta' },
          h('div', { class: 'cr-ml', title: isZero(c.used) ? '' : fmtDate(c.used) + (by ? ' · ' + by : '') }, icon(nt ? 'send' : 'history'), h('span', { class: 'cr-mt' }, last), by ? h('span', { class: 'cr-mby' }, by) : null),
          h('div', { class: 'cr-ml sub2', title: fmtDate(c.created) }, icon('calendar'), h('span', { class: 'cr-mt' }, 'Added ' + ago(c.created)))),
        h('div', { class: 'cr-acts' },
          nt ? act('send', 'Send a test', (b) => test(c, b)) : null,
          act('edit', 'Edit', () => credModal({ cur: c })),
          act('trash', 'Delete', async () => {
            if (!(await confirmDialog('Delete ' + c.name + '?', used(c) ? 'Used by ' + projs.join(', ') + '. Switch them to another credential first.' : 'Nothing uses it.', { danger: true, ok: 'Delete' }))) return;
            try { await api('DELETE', '/api/credentials/' + c.id); toast('Credential deleted'); route(); } catch (e) { fail(e); }
          }, 'danger'))));
  };
  const draw = () => {
    clear(chips).append(F.map(([k, l, ic, n]) => h('button', { type: 'button', class: 'pc-chip' + (credFilter === k ? ' on' : ''), onclick: () => { credFilter = k; draw(); } }, ic ? icon(ic) : null, l, h('span', {}, String(n)))));
    const rows = list.filter((c) => credFilter === 'all' || (credFilter === 'git' && !isNotify(c.kind) && !isStorage(c.kind) && !isDeploySecret(c.kind)) || (credFilter === 'deploy' && isDeploySecret(c.kind)) || (credFilter === 'alerts' && isNotify(c.kind)) || (credFilter === 'storage' && isStorage(c.kind)) || (credFilter === 'unused' && !used(c)));
    clear(grid).append(rows.map(card), credFilter !== 'unused'
      ? h('button', { type: 'button', class: 'cr-new', onclick: () => add(credFilter === 'alerts' ? 'telegram' : credFilter === 'storage' ? 's3' : credFilter === 'deploy' ? 'registry' : 'git-token') }, h('span', { class: 'cr-ic' }, icon('plus')), h('b', {}, 'Add credential'),
        h('span', {}, credFilter === 'alerts' ? 'Telegram, Discord, Slack or email' : credFilter === 'git' ? 'Token or SSH key' : credFilter === 'storage' ? 'S3 or Google Drive' : credFilter === 'deploy' ? 'A registry login or a secret for hooks' : 'Git access, an alert channel, storage or a registry')) : null);
    if (!rows.length) grid.append(h('div', { class: 'faint' }, 'Nothing here.'));
  };
  draw();
  main.append(h('div', { class: 'bg-bar', style: { marginTop: '18px' } }, chips), grid);
}

// ---------- sync: keep a branch in step with another repository, or archive it to storage ----------
// Two kinds: git (repo 1 branch b1 → repo 2 branch b2, one way) and archive
// (the branch as a zip or tar.gz, uploaded to S3 and Google Drive). Syncs
// run on the hub; admins set them up, operators run them.
const SYNC_RESULT = { same: 'already in sync', created: 'branch created', 'fast-forward': 'fast-forwarded', forced: 'force-pushed', committed: 'committed', archived: 'archived' };
const SYNC_TRIG = { manual: 'by hand', push: 'push', schedule: 'schedule', webhook: 'webhook' };
const repoShort = (u) => String(u || '').replace(/^https?:\/\/(www\.)?/, '').replace(/^ssh:\/\//, '').replace(/^git@/, '').replace(/\.git$/, '');
const destLabel = (d) => d.kind === 's3' ? 'S3 ' + d.bucket + (d.prefix ? '/' + d.prefix : '') : 'Drive folder ' + (d.folder || '').slice(0, 8) + ((d.folder || '').length > 8 ? '…' : '');
const syncTo = (x) => x.kind === 'git' ? repoShort(x.target.repo) + ' · ' + ((x.more || []).length ? ((x.more || []).length + 1) + ' branches' : x.target.branch) : (x.dests || []).map(destLabel).join(', ');
// a sync's sources: the first (source, with the target branch or folder it
// goes to) and the ones after it (more). id '' is the first.
const syncSources = (x) => [{ id: '', repo: x.source, into: x.kind === 'git' ? (x.target || {}).branch || '' : x.folder || '' }]
  .concat((x.more || []).map((m) => ({ id: m.id, repo: m.repo, into: x.kind === 'git' ? m.branch || '' : m.folder || '', lastCommit: m.lastCommit })));
const srcIndex = (x, sid) => syncSources(x).findIndex((y) => y.id === (sid || ''));
const intoTxt = (x, into) => x.kind === 'git' ? into : into ? into + '/' : 'the destination itself';
// "Source 2 · owner/repo · main" for a run of a sync with several sources
function srcLabel(x, r) {
  if (!(x.more || []).length) return null;
  const i = srcIndex(x, r.src);
  if (i < 0) return 'a removed source';
  const y = syncSources(x)[i];
  return 'Source ' + (i + 1) + ' · ' + (repoParts(y.repo.repo).path || y.repo.repo) + ' · ' + y.repo.branch;
}
const syncTriggers = (x) => [x.onPush ? 'on push' : null, x.cron ? 'schedule ' + x.cron : null, 'by hand'].filter(Boolean);
const runDur = (r) => isZero(r.started) ? null : (isZero(r.finished) ? Date.now() : new Date(r.finished).getTime()) - new Date(r.started).getTime();
function runResult(x, r) {
  if (r.status === 'failed' || r.status === 'cancelled') return h('span', { class: 'badc', title: r.reason || '' }, r.reason || r.status);
  if (r.status !== 'success') return h('span', { class: 'faint' }, r.status === 'running' ? 'running…' : 'waiting…');
  if (r.result === 'archived') {
    const ok = (r.sent || []).filter((s) => s.ok).length;
    return h('span', {}, (r.file || 'archive') + ' · ' + gbytes(r.size) + ' · ' + ok + '/' + (r.sent || []).length + ' uploaded');
  }
  if (r.result === 'committed') return h('span', { title: r.as ? 'By ' + r.as : '' }, (r.before ? 'committed ' : 'branch created with ') + short(r.made) + (r.as ? ' · as ' + r.as.replace(/ <.*$/, '') : ''));
  const n = r.ahead ? ' · ' + countOf(r.ahead, 'commit') : '';
  return h('span', { title: r.saved ? 'Replaced commits kept on the hub as ' + r.saved : '' }, (SYNC_RESULT[r.result] || r.result || 'done') + n + (r.dropped ? ' · ' + countOf(r.dropped, 'commit') + ' replaced' : ''));
}
// sync alerts: the run events that can send one
const SYNC_ALERT_EVENTS = [['started', 'When it starts'], ['success', 'Worked'], ['failed', 'Failed'], ['recovered', 'Works again'], ['cancelled', 'Cancelled']];
const SYNC_ALERT_DEF = ['failed', 'recovered'];
const gbytes = (n) => !n ? '0 B' : n >= 1 << 30 ? (n / (1 << 30)).toFixed(1) + ' GB' : n >= 1 << 20 ? (n / (1 << 20)).toFixed(1) + ' MB' : n >= 1 << 10 ? Math.round(n / 1024) + ' KB' : n + ' B';
async function runSync(x, after, src) {
  try {
    const r = await api('POST', '/api/syncs/' + x.id + '/run', src === undefined ? undefined : { src });
    toast(x.name + ': ' + (r.count > 1 ? r.count + ' runs started, one for each source' : 'run #' + r.number + ' started'));
    if (after) after();
  } catch (e) { fail(e); }
}
// a run's log, refreshed while it runs
function syncLogModal(x, r) {
  const pre = h('pre', { class: 'code', style: { maxHeight: '60vh', overflow: 'auto', whiteSpace: 'pre-wrap' } }, 'Loading…');
  let timer = null;
  const load = async () => {
    try {
      const res = await fetch('/api/syncs/' + x.id + '/runs/' + r.id + '/log', { credentials: 'same-origin' });
      const txt = res.ok ? await res.text() : 'The log could not be read.';
      const lines = txt.split('\n').filter(Boolean).map((l) => { const i = l.indexOf('\t'); return i > 0 ? fmtTs(l.slice(0, i)) + '  ' + l.slice(i + 1) : l; });
      const end = pre.scrollTop + pre.clientHeight >= pre.scrollHeight - 8;
      pre.textContent = lines.join('\n') || 'Nothing logged yet.';
      if (end) pre.scrollTop = pre.scrollHeight;
      const d = await api('GET', '/api/syncs/' + x.id);
      const now = (d.runs || []).find((y) => y.id === r.id);
      if (now && (now.status === 'running' || now.status === 'queued')) timer = setTimeout(load, 2000);
    } catch (e) { pre.textContent = e.message || String(e); }
  };
  modal({ wide: true, title: x.name + ' · run #' + r.number, sub: (srcLabel(x, r) ? srcLabel(x, r) + ' · ' : '') + (SYNC_TRIG[r.trigger] || r.trigger) + (r.by ? ' · ' + r.by : '') + ' · ' + fmtDate(r.queued), body: pre,
    onclose: () => clearTimeout(timer), actions: [{ label: 'Close', run: () => true }] });
  load();
}

// ---- sync flow: source and target as matched cards joined by a moving link ----
// The link shows direction and mode, moves while a run is going, and keeps the
// last result's colour when idle. Reduced motion: the link stays still.
const repoParts = (u) => { const s = repoShort(u); const i = s.indexOf('/'); return i > 0 ? { host: s.slice(0, i), path: s.slice(i + 1) } : { host: '', path: s }; };
const repoIcon = (u) => /github\.com/i.test(u || '') ? 'github' : 'git';
// run = moving now; wait = queued; ok / bad = the last result; idle = never ran or cancelled
function syncState(r) {
  if (!r) return 'idle';
  return { running: 'run', queued: 'wait', success: 'ok', failed: 'bad' }[r.status] || 'idle';
}
const syncMode = (x) => x.kind === 'git' ? (x.force && !x.commitAs ? 'force' : 'ff') : 'arc';
function syncLink(x, r, mini) {
  const st = syncState(r), mode = syncMode(x);
  const n = st === 'run' ? 3 : st === 'ok' && !mini ? 1 : 0;
  const pk = (i) => h('span', { class: 'sf-pk', style: { '--i': i } }, mode === 'arc' && !mini ? icon('box') : null);
  const mark = st === 'bad' ? icon('x') : st === 'wait' ? icon('clock') : null;
  const what = { run: 'syncing now', wait: 'waiting to run', ok: 'last run worked', bad: 'last run failed', idle: r ? 'last run cancelled' : 'not run yet' }[st];
  return h('div', { class: 'sf-link ' + st + ' ' + mode + (mini ? ' mini' : '') + (x.disabled ? ' off' : ''), role: 'img', 'aria-label': 'From source to target, ' + what },
    h('span', { class: 'sf-port a' }), h('span', { class: 'sf-line' }, Array.from({ length: n }, (_, i) => pk(i))),
    mark ? h('span', { class: 'sf-mark' }, mark) : null,
    h('span', { class: 'sf-head' }, icon('right'), mode === 'force' ? icon('right') : null), h('span', { class: 'sf-port b' }));
}
// the list page's From → to cell
function syncMini(x) {
  const r = x.last && x.running && x.last.status !== 'running' && x.last.status !== 'queued' ? { status: 'running' } : x.last;
  return h('div', { class: 'sf-row' },
    h('span', { class: 'sf-chip', title: syncSources(x).map((y) => y.repo.repo + ' · ' + y.repo.branch).join('\n') }, icon(repoIcon(x.source.repo)), h('span', { class: 'sf-ct' }, repoParts(x.source.repo).path), h('span', { class: 'sf-cb' }, x.source.branch),
      (x.more || []).length ? h('span', { class: 'sf-cb' }, '+' + x.more.length) : null),
    syncLink(x, r, true),
    x.kind === 'git'
      ? h('span', { class: 'sf-chip', title: x.target.repo }, icon(repoIcon(x.target.repo)), h('span', { class: 'sf-ct' }, repoParts(x.target.repo).path), h('span', { class: 'sf-cb' }, x.target.branch))
      : h('span', { class: 'sf-chip', title: syncTo(x) }, icon('box'), h('span', { class: 'sf-ct' }, syncTo(x) || 'no destination')));
}
// the detail page's flow: Source card, the link, Target card, all the same height
function syncFlow(x, r0, access, cred, row) {
  const st = syncState(r0), mode = syncMode(x), live = st === 'run' || st === 'wait';
  const repoId = (repo, branch) => { const p = repoParts(repo);
    return h('div', { class: 'sf-id' }, h('span', { class: 'sf-ic' }, icon(repoIcon(repo))),
      h('div', { class: 'sf-nm' }, h('b', { title: repo }, p.path || repo), h('span', {}, p.host || 'repository')),
      h('span', { class: 'sf-br m' }, icon('branch'), branch)); };
  const cap = (a) => live ? h('span', { class: 'sf-cap live' }, h('i'), a ? 'reading' : mode === 'arc' ? 'uploading' : 'writing') : h('span', { class: 'sf-cap' }, a ? 'from' : 'to');
  const end = (side, ic, title, id, rows) => h('div', { class: 'card sf-end ' + side }, h('div', { class: 'card-h' }, h('h2', {}, icon(ic), title), cap(side === 'a')),
    h('div', { class: 'card-b sf-body' }, id, h('dl', { class: 'cr-fp' }, rows)));
  const srcs = syncSources(x), many = srcs.length > 1;
  const src = many
    ? end('a', 'git', 'Sources', h('div', { class: 'sf-id' }, h('span', { class: 'sf-ic' }, icon('layers')),
      h('div', { class: 'sf-nm' }, h('b', {}, countOf(srcs.length, 'source')), h('span', {}, x.kind === 'git' ? 'each into its own target branch' : 'each into its own folder')),
      h('span', { class: 'sf-br m' }, icon(x.kind === 'git' ? 'branch' : 'folder'), String(srcs.length))),
    srcs.map((y, i) => row(String(i + 1), h('span', { class: 'm', title: y.repo.repo }, (repoParts(y.repo.repo).path || y.repo.repo) + ' · ' + y.repo.branch))))
    : end('a', 'git', 'Source', repoId(x.source.repo, x.source.branch), [row('Repository', h('span', { class: 'm' }, x.source.repo)), row('Access', access(x.source)),
      x.kind === 'archive' && x.folder ? row('Folder', h('span', { class: 'm' }, x.folder + '/')) : null,
      row('Last synced', x.lastCommit ? h('span', { class: 'm' }, short(x.lastCommit)) : 'not yet')]);
  let dst;
  if (x.kind === 'git') {
    dst = end('b', 'branch', 'Target', repoId(x.target.repo, many ? srcs.length + ' branches' : x.target.branch), [row('Repository', h('span', { class: 'm' }, x.target.repo)), row('Access', access(x.target)),
      row('Mode', x.force ? 'Mirror (force push)' : 'Fast-forward only')]);
  } else {
    const ds = x.dests || [];
    const done = r0 && r0.status !== 'running' && r0.status !== 'queued' ? r0.sent || [] : [];
    const sdot = (d) => { const s = done.find((y) => y.dest === d.id); return s ? h('span', { class: 'dot ' + (s.ok ? 'ok' : 'bad'), title: s.ok ? 'uploaded in run #' + r0.number : s.err || 'upload failed' }) : null; };
    const id = h('div', { class: 'sf-id' }, h('span', { class: 'sf-ic' }, icon('box')),
      h('div', { class: 'sf-nm' }, h('b', {}, countOf(ds.length, 'destination')), h('span', {}, x.keep ? 'keeps the newest ' + x.keep + ' at each' : 'keeps every copy')),
      h('span', { class: 'sf-br m' }, icon('file'), '.' + (x.format || 'zip')));
    dst = end('b', 'box', 'Destinations', id, ds.length ? ds.map((d) => row(d.kind === 's3' ? 'S3' : 'Drive', h('span', { class: 'sf-dest' }, sdot(d),
      h('span', { class: 'm' }, d.kind === 's3' ? d.bucket + (d.prefix ? '/' + d.prefix : '') : d.folder), h('span', { class: 'faint' }, ' · ' + cred(d.credentialId)))))
      : [row('Where', 'none set')]);
  }
  const modeTxt = x.kind === 'git' && x.commitAs ? 'as ' + x.commitAs.name : { force: 'Mirror · force push', ff: 'Fast-forward only', arc: (x.format || 'zip') + ' upload' }[mode];
  const modeIc = x.kind === 'git' && x.commitAs ? 'user' : { force: 'copy', ff: 'right', arc: 'send' }[mode];
  const stTxt = { run: 'Syncing now', wait: 'Waiting to start', ok: r0 && r0.result === 'same' ? 'Already in sync' : 'In sync', bad: 'Last run failed', idle: r0 ? 'Last run cancelled' : 'Not run yet' }[st];
  const stIc = { run: icon('loader', 'spin'), wait: icon('clock'), ok: icon('check'), bad: icon('x'), idle: icon('info') }[st];
  const commit = st === 'ok' && x.lastCommit ? x.lastCommit : live && r0.commit ? r0.commit : null;
  const sub = r0 ? '#' + r0.number + ' · ' + (live ? (SYNC_TRIG[r0.trigger] || r0.trigger) : ago(r0.finished && !isZero(r0.finished) ? r0.finished : r0.queued)) : can('operator') ? 'press Run now' : '';
  const mid = h('div', { class: 'sf-mid' },
    h('span', { class: 'sf-mode ' + mode, title: x.kind === 'git' ? (x.force ? 'The target branch is made the same as the source' : 'Commits only the target has stop the sync') : 'The branch is packed and uploaded' }, icon(modeIc), modeTxt),
    syncLink(x, r0),
    h('div', { class: 'sf-st ' + st, title: st === 'bad' && r0.reason ? r0.reason : '' }, stIc, h('b', {}, stTxt)),
    h('div', { class: 'sf-sub' }, commit ? h('span', { class: 'sf-commit m', title: commit }, icon('commit'), short(commit)) : null, h('span', { class: 'm' }, sub)));
  return h('div', { class: 'sf ' + st + ' ' + mode + (x.disabled ? ' off' : '') }, src, mid, dst);
}

// syncLive keeps a Sync page current without a reload, so a run started by a
// webhook, a push, the schedule or another user shows up by itself. It asks the
// hub every 3 s while a run is going and every 6 s otherwise, never while the
// tab is hidden, and once more as soon as the tab is shown again. It redraws in
// place, keeping the scroll position, and only when the answer changed; an
// open dialog holds the redraw until it closes. Returns a "check now" function.
function syncLive(body, first, load, busy, draw) {
  let cur = first, last = JSON.stringify(first), n = 0, inflight = false;
  const check = async (force) => {
    if (inflight || document.hidden || !body.isConnected) return;
    inflight = true;
    try {
      const d = await load();
      if (!d || !body.isConnected) return;
      cur = d;
      const sig = JSON.stringify(d);
      if (sig === last && !force) return;
      if (document.querySelector('.overlay')) return; // try again on the next tick
      last = sig;
      draw(d);
    } catch (e) { /* keep what is shown */ } finally { inflight = false; }
  };
  every(3000, () => { n++; if (busy(cur) || n % 2 === 0) check(); });
  const onShow = () => { if (!document.hidden) check(); };
  document.addEventListener('visibilitychange', onShow);
  onCleanup(() => document.removeEventListener('visibilitychange', onShow));
  return () => check(true);
}

// Sync tab: the same arrange system as Projects. Cards in collapsible
// sections (by kind or by status), a filter, a sort, Rows or Board and the
// shared Customize choices (card width, size, empty sections).
const SYNC_SORTS = [['name', 'Name (A–Z)'], ['recent', 'Recently run'], ['failing', 'Failing first']];
const SYNC_GROUPS = [['kind', 'Kind', 'layers'], ['status', 'Status', 'activity'], ['none', 'None', 'list']];
const syncPref = (k, list, def) => { let v = def; try { v = localStorage.getItem(k) || def; } catch (e) { /* storage blocked */ } return list.some((x) => x[0] === v) ? v : def; };
const setSyncPref = (k, v) => { try { localStorage.setItem(k, v); } catch (e) { /* not kept */ } };
const syncRunAt = (x) => x.running ? Date.now() : x.last ? new Date(isZero(x.last.finished) ? x.last.queued : x.last.finished).getTime() : 0;
const syncFailRank = (x) => ({ bad: 0, run: 1, never: 2, ok: 3, off: 4 })[syncStateOf(x)];
function sortSyncs(list, key) {
  const cmp = { name: byName, recent: (a, b) => syncRunAt(b) - syncRunAt(a) || byName(a, b), failing: (a, b) => syncFailRank(a) - syncFailRank(b) || byName(a, b) }[key] || byName;
  return list.sort(cmp);
}
const SYNC_SECS = {
  kind: [['git', 'Repo to repo', 'branch', (x) => x.kind === 'git'], ['archive', 'Repo to storage', 'box', (x) => x.kind !== 'git']],
  status: [['bad', 'Last run failed', 'failed', (x) => syncStateOf(x) === 'bad'], ['run', 'Running', 'running', (x) => syncStateOf(x) === 'run'],
    ['ok', 'In step', 'success', (x) => syncStateOf(x) === 'ok'], ['never', 'No result yet', 'clock', (x) => syncStateOf(x) === 'never'], ['off', 'Turned off', 'pause', (x) => syncStateOf(x) === 'off']],
  none: [['all', 'All syncs', 'refresh', () => true]],
};
function syncSecClosed() { try { return JSON.parse(localStorage.getItem('dockup-sync-sec-closed') || '{}') || {}; } catch (e) { return {}; } }
function syncCard(x, hist, refresh) {
  const r = x.last, st = syncStateOf(x);
  const state = { ok: 'ok', bad: 'bad', run: 'run', off: 'off' }[st] || 'none';
  const d = r ? runDur(r) : null;
  const src = repoParts(x.source.repo), nSrc = 1 + (x.more || []).length;
  const dstTxt = x.kind === 'git' ? repoParts(x.target.repo).path + ' · ' + (nSrc > 1 ? nSrc + ' branches' : x.target.branch)
    : (syncTo(x) || 'no destination') + (nSrc > 1 ? ' · ' + nSrc + ' folders' : '');
  const srcFails = nSrc > 1 && x.srcLast ? Object.values(x.srcLast).filter((y) => y && y.status === 'failed').length : 0;
  const status = x.running && r ? h('a', { class: 'runc', href: '#/sync/' + x.id }, icon(r.status === 'queued' ? 'clock' : 'loader', r.status === 'queued' ? null : 'spin'), ' #' + r.number + ' ' + (r.status === 'queued' ? 'waiting' : 'running') + (d !== null && r.status === 'running' ? ' · ' + dur(d) : ''))
    : r ? h('a', { class: stc(r.status), href: '#/sync/' + x.id, title: r.status === 'failed' ? r.reason || '' : '' }, '#' + r.number + ' ' + ({ success: r.result === 'same' ? 'already in step' : 'worked', failed: 'failed', cancelled: 'cancelled' }[r.status] || r.status))
      : h('span', { class: 'faint' }, 'Not run yet');
  const more = (e) => {
    e.stopPropagation();
    const items = [{ header: x.name }];
    if (can('operator') && !x.running) items.push({ label: 'Run now', icon: 'play', run: () => runSync(x, refresh) });
    if (x.running && r) items.push({ label: 'Live log', icon: 'terminal', run: () => syncLogModal(x, r) });
    items.push({ label: 'Open sync', icon: 'refresh', run: () => go('#/sync/' + x.id) }, { label: 'All runs', icon: 'history', run: () => go('#/logs/syncs') });
    if (can('admin')) items.push({ label: 'Edit', icon: 'edit', run: () => syncModal({ cur: x }) });
    menu(e.currentTarget, items);
  };
  let act;
  if (x.running && r) act = h('button', { class: 'btn sm primary', type: 'button', onclick: () => syncLogModal(x, r) }, icon('terminal'), 'Live log');
  else if (can('operator')) act = h('div', { class: 'split' }, h('button', { class: 'btn sm', type: 'button', onclick: () => runSync(x, refresh) }, icon(st === 'bad' ? 'refresh' : 'play'), st === 'bad' ? 'Run again' : 'Run now'),
    h('button', { class: 'btn sm', type: 'button', 'aria-label': 'More actions', onclick: more }, icon('down')));
  else act = h('button', { class: 'btn sm ghost', type: 'button', 'aria-label': 'More actions', onclick: more }, icon('more'));
  return h('div', { class: 'pc sc-card pc-' + state },
    h('div', { class: 'pc-top' }, h('span', { class: 'sc-logo ' + (x.kind === 'git' ? 'git' : 'arc'), 'aria-hidden': 'true' }, icon(x.kind === 'git' ? repoIcon(x.source.repo) : 'box')),
      h('div', { class: 'pc-id' },
        h('a', { class: 'pc-name', href: '#/sync/' + x.id, title: x.name }, x.name),
        h('div', { class: 'pc-src', title: syncSources(x).map((y) => y.repo.repo + ' · ' + y.repo.branch).join('\n') }, icon(nSrc > 1 ? 'layers' : 'branch'),
          h('span', {}, nSrc > 1 ? nSrc + ' sources · ' + (srcFails ? srcFails + ' failing' : (src.path || x.source.repo) + ' and more') : (src.path || x.source.repo) + ' · ' + x.source.branch))),
      x.disabled ? h('span', { class: 'badge mute' }, 'off') : healthPill(hist), stChip(state)),
    h('div', { class: 'sc-to', title: (x.kind === 'git' ? x.target.repo : syncTo(x)) || '' }, syncLink(x, x.running ? { status: 'running' } : r, true),
      h('span', { class: 'sc-to-t' }, icon(x.kind === 'git' ? repoIcon(x.target.repo) : 'box'), h('span', {}, dstTxt))),
    h('div', { class: 'pc-meta' },
      h('span', { class: 'pc-srv', title: x.kind === 'git' ? (x.commitAs ? 'Commits as ' + x.commitAs.name : x.force ? 'Mirror: force push' : 'Fast-forward only') : 'Zip upload' },
        icon(x.kind === 'git' ? (x.commitAs ? 'user' : x.force ? 'copy' : 'right') : 'send'),
        h('span', {}, x.kind === 'git' ? (x.commitAs ? 'commit as ' + x.commitAs.name : x.force ? 'mirror' : 'fast-forward') : '.' + (x.format || 'zip'))),
      h('span', { class: 'pc-srv', title: 'When it runs' }, icon('webhook'), h('span', {}, syncTriggers(x).join(' · ')))),
    h('div', { class: 'pc-hist', title: 'Last 12 runs, oldest first' }, histBars(hist, !!x.running)),
    h('div', { class: 'pc-foot' },
      h('div', { class: 'pc-status' }, h('div', { class: 'pc-st' }, state === 'ok' || state === 'bad' ? h('span', { class: 'dot ' + state }) : null, status),
        h('span', { class: 'faint' }, x.running && r ? (SYNC_TRIG[r.trigger] || r.trigger) : r ? ago(isZero(r.finished) ? r.queued : r.finished) + (d !== null ? ' · ' + dur(d) : '') : syncTriggers(x)[0])),
      act),
    x.running && r && r.status === 'running' ? h('div', { class: 'progress pc-prog' }, h('i')) : null);
}
function syncSections(list, runs, opts) {
  const view = projView(), board = view.layout === 'board', group = syncPref('dockup-sync-group', SYNC_GROUPS, 'kind');
  const filter = (opts.filter || '').toLowerCase();
  const shown = list.filter((x) => !filter || [x.name, x.kind === 'git' ? x.target.repo : syncTo(x)].concat(syncSources(x).map((y) => y.repo.repo + ' ' + y.repo.branch + ' ' + y.into)).join(' ').toLowerCase().includes(filter));
  const closed = syncSecClosed();
  const out = h('div', { class: 'pc-wrap sec-wrap' + (board ? ' board' : '') + (view.density === 'compact' ? ' dense' : ''), style: { '--card-w': (CARD_W[view.width] || CARD_W.m) + 'px' } });
  const holder = board ? h('div', { class: 'sec-board' }) : out;
  if (filter && !shown.length) out.append(h('div', { class: 'card' }, h('div', { class: 'empty' }, 'No syncs match “' + opts.filter + '”')));
  const hist = (x) => (runs[x.id] || []).filter((r) => r.status === 'success' || r.status === 'failed').slice(0, 12).map((r) => r.status).reverse();
  for (const [id, name, ic, fits] of SYNC_SECS[group]) {
    const items = sortSyncs(shown.filter(fits), syncPref('dockup-sync-sort', SYNC_SORTS, 'name'));
    const total = list.filter(fits).length;
    if ((filter || view.empty === 'hide' || group === 'status') && !items.length) continue;
    const key = group + ':' + id, isClosed = !filter && !!closed[key];
    const toggle = () => { const c = syncSecClosed(); c[key] = !isClosed; try { localStorage.setItem('dockup-sync-sec-closed', JSON.stringify(c)); } catch (e) { /* not kept */ } opts.redraw(); };
    const head = h('div', { class: 'sec-h' },
      h('button', { type: 'button', class: 'sec-tog', 'aria-expanded': String(!isClosed), 'aria-label': (isClosed ? 'Expand ' : 'Collapse ') + name, onclick: toggle }, icon(isClosed ? 'right' : 'down')),
      h('h2', { class: 'sec-name' }, icon(ic), name), h('span', { class: 'sec-n' }, filter ? items.length + ' of ' + total : total));
    const body = isClosed ? null : items.length ? h('div', { class: board ? 'sec-cards' : 'pc-grid' }, items.map((x) => syncCard(x, hist(x), opts.refresh)))
      : h('div', { class: 'sec-empty' }, group === 'kind' ? (id === 'git' ? 'No repo to repo syncs yet.' : 'No syncs to S3 or Google Drive yet.') : 'Nothing here.');
    holder.append(h('section', { class: 'sec' + (isClosed ? ' closed' : '') }, head, body));
  }
  if (board) out.append(holder);
  return out;
}
function syncsEmpty() {
  return h('div', {}, h('div', { class: 'cr-empty', style: { gridTemplateColumns: 'repeat(2, minmax(0, 1fr))' } },
    h('button', { type: 'button', class: 'cr-new big', disabled: !can('admin'), onclick: () => syncModal({ kind: 'git' }) }, h('span', { class: 'cr-ic tok' }, icon('branch')), h('b', {}, 'Repo to repo'),
      h('span', {}, 'Keep branch b1 of one repository in step with branch b2 of another, using your saved tokens or the GitHub App.')),
    h('button', { type: 'button', class: 'cr-new big', disabled: !can('admin'), onclick: () => syncModal({ kind: 'archive' }) }, h('span', { class: 'cr-ic st' }, icon('box')), h('b', {}, 'Repo to storage'),
      h('span', {}, 'Zip a branch and upload it to S3 (or R2, B2, MinIO…) and Google Drive, keeping the newest copies.'))),
  h('div', { class: 'hint', style: { marginTop: '12px' } }, can('admin') ? 'Runs happen on the hub: by hand, on every push to the source branch, or on a schedule.' : 'Ask an admin to set up a sync.'));
}

async function pageSyncs() {
  const main = shell('projects');
  main.classList.add('gap-page');
  if (boot.user && boot.user.limited) { main.append(psHead('projects'), emptyState('lock', 'Not available', 'Sync belongs to the whole hub. Ask an admin for access.')); return; }
  const tabs = psTabs('sync');
  let filter = '', list = [];
  const runs = {}, runSig = {};
  const slot = h('div', {}, skeleton('cards'));
  const filterInp = h('input', { class: 'inp flt', style: { width: '340px', height: '34px' }, placeholder: 'Filter by name, repository, branch, bucket…', oninput: () => { filter = filterInp.value; draw(); } });
  const sortSel = h('select', { class: 'inp sm', 'aria-label': 'Sort syncs', title: 'Sort syncs', style: { width: 'auto', height: '34px', fontSize: '13px' },
    onchange: () => { setSyncPref('dockup-sync-sort', sortSel.value); draw(); } },
  SYNC_SORTS.map(([v, l]) => h('option', { value: v, selected: v === syncPref('dockup-sync-sort', SYNC_SORTS, 'name') }, 'Sort: ' + l)));
  const groupSeg = h('div', { class: 'seg', role: 'group', title: 'Sections' });
  const drawGroup = () => { const g = syncPref('dockup-sync-group', SYNC_GROUPS, 'kind'); clear(groupSeg).append(SYNC_GROUPS.map(([v, l, ic]) => h('button', { type: 'button', class: g === v ? 'on' : '', 'aria-pressed': String(g === v),
    onclick: () => { setSyncPref('dockup-sync-group', v); drawGroup(); draw(); } }, icon(ic), l))); };
  const layoutSlot = h('span', { class: 'vw-seg' });
  const drawLayout = () => clear(layoutSlot).append(viewSeg('layout', LAYOUTS));
  const bar = h('div', { class: 'filters' }, filterInp, sortSel, h('span', { class: 'grow' }), h('span', { class: 'faint', style: { fontSize: '12px' } }, 'Sections'), groupSeg, layoutSlot,
    h('button', { type: 'button', class: 'btn sm', onclick: () => customizeView(drawLayout) }, icon('sliders'), 'Customize'));
  main.append(psHead('sync'), tabs, bar, slot);
  drawGroup(); drawLayout();
  let refresh = () => {};
  function draw() {
    tabs.setCounts(summary ? summary.stats.projects : null, list.length);
    bar.classList.toggle('hidden', !list.length);
    clear(slot).append(list.length ? syncSections(list, runs, { filter, redraw: draw, refresh }) : syncsEmpty());
  }
  // a sync's runs are read again only when its latest run changed
  const load = async () => {
    const l = (await api('GET', '/api/syncs')) || [];
    await Promise.all(l.map(async (x) => {
      const k = JSON.stringify(x.last || null) + (x.running ? 'r' : '');
      if (runSig[x.id] === k && runs[x.id]) return;
      try { runs[x.id] = (await api('GET', '/api/syncs/' + x.id)).runs || []; runSig[x.id] = k; } catch (e) { /* removed meanwhile */ }
    }));
    return { l, s: l.map((x) => runSig[x.id]) };
  };
  // draw the syncs this browser saw last at once, then refresh
  const seenList = cached('/api/syncs');
  if (seenList) {
    list = seenList;
    for (const x of list) { const c = cached('/api/syncs/' + x.id); if (c) runs[x.id] = c.runs || []; }
    draw(); settleShell();
  }
  const first = await load().catch((e) => { fail(e); return { l: [], s: [] }; });
  list = first.l;
  secRedraw = draw; onCleanup(() => { secRedraw = null; });
  refresh = syncLive(slot, first, load, (d) => d.l.some((x) => x.running), (d) => { list = d.l; draw(); });
  draw();
  refreshSummary().then(() => { refreshNav(); tabs.setCounts(summary ? summary.stats.projects : null, null); });
}

async function pageSync(id) {
  if (id === 'new' || location.hash.split('?')[0].split('/')[3] === 'edit') return pageSyncEdit(id === 'new' ? null : id);
  const main = shell('projects');
  main.classList.add('gap-page');
  if (boot.user && boot.user.limited) { main.append(emptyState('lock', 'Not available', 'Sync belongs to the whole hub.')); return; }
  const seen = cached('/api/syncs/' + id);
  const body = h('div', { class: 'sf-page' });
  if (seen) { main.append(body); drawSync(body, seen, () => {}); settleShell(); } // the last view at once
  const x = await api('GET', '/api/syncs/' + id);
  main.append(body);
  const busy = (d) => (d.runs || []).some((r) => r.status === 'running' || r.status === 'queued');
  const refresh = syncLive(body, x, () => api('GET', '/api/syncs/' + id), busy, (d) => drawSync(body, d, refresh));
  drawSync(body, x, refresh);
}
// syncMultiFlow: the flow of a sync with several sources. One row per source,
// each with its repository and branch on the left, its own moving link and
// last run in the middle, and the target branch (or folder) it lands in on
// the right with its own Run, log and webhook, so a failure points at the
// source it belongs to. Status shows as icon and text colour only.
function syncMultiFlow(x, runs, access, refresh) {
  const srcs = syncSources(x), git = x.kind === 'git';
  const busyR = (r) => r.status === 'running' || r.status === 'queued';
  const stWord = { run: 'syncing', wait: 'waiting', ok: 'worked', bad: 'failed', idle: 'cancelled' };
  const stIcon = (st) => ({ run: icon('loader', 'spin'), wait: icon('clock'), ok: icon('check'), bad: icon('x') }[st] || icon('info'));
  const hook = (sid) => x.webhookUrl + '&src=' + (sid || '1');
  const count = { ok: 0, bad: 0, run: 0, never: 0 };
  const rows = srcs.map((y, i) => {
    const mine = runs.filter((r) => (r.src || '') === y.id);
    const r = mine.find(busyR) || mine[0];
    const st = syncState(r);
    count[r ? ({ ok: 'ok', bad: 'bad', run: 'run', wait: 'run' }[st] || 'never') : 'never']++;
    const last = y.id === '' ? x.lastCommit : y.lastCommit;
    const rp = repoParts(y.repo.repo);
    const acts = [];
    if (r && busyR(r)) acts.push(h('button', { class: 'btn xs', type: 'button', onclick: () => syncLogModal(x, r) }, icon('terminal'), 'Live log'));
    else if (can('operator')) acts.push(h('button', { class: 'btn xs', type: 'button', title: 'Run source ' + (i + 1) + ' only', onclick: () => runSync(x, refresh, y.id) }, icon(st === 'bad' ? 'refresh' : 'play'), st === 'bad' ? 'Run again' : 'Run'));
    if (r && !busyR(r)) acts.push(h('button', { class: 'btn xs ghost', type: 'button', onclick: () => syncLogModal(x, r) }, icon('terminal'), 'Log'));
    if (x.webhookUrl && x.onPush) acts.push(h('button', { class: 'btn xs ghost', type: 'button', title: 'Copy the webhook address of source ' + (i + 1), 'aria-label': 'Copy the webhook address of source ' + (i + 1), onclick: () => copy(hook(y.id), 'Webhook URL for source ' + (i + 1)) }, icon('webhook')));
    const when = r ? (busyR(r) ? (SYNC_TRIG[r.trigger] || r.trigger) : ago(isZero(r.finished) ? r.queued : r.finished)) : '';
    return h('div', { class: 'sm-item ' + st + (x.disabled ? ' off' : '') },
      h('div', { class: 'sm-row' },
        h('div', { class: 'sm-src' }, h('span', { class: 'ss-n' }, String(i + 1)), h('span', { class: 'sf-ic' }, icon(repoIcon(y.repo.repo))),
          h('div', { class: 'sf-nm' }, h('b', { title: y.repo.repo }, rp.path || y.repo.repo),
            h('span', {}, icon('branch'), ' ', y.repo.branch, ' · ', access(y.repo)))),
        h('div', { class: 'sm-mid' }, syncLink(x, r),
          h('div', { class: 'sm-st ' + st, title: r && r.status === 'failed' ? r.reason || '' : '' }, stIcon(st),
            h('b', {}, r ? '#' + r.number + ' ' + stWord[st] : 'not run yet'), when ? h('span', {}, ' · ' + when) : null)),
        h('div', { class: 'sm-dst' },
          h('div', { class: 'sm-into' }, h('span', { class: 'sm-into-t m' }, icon(git ? 'branch' : 'folder'), intoTxt(x, y.into)),
            h('span', { class: 'faint m' }, last ? 'at ' + short(last) : 'nothing synced yet')),
          h('div', { class: 'ss-acts' }, acts))),
      r && r.status === 'failed' && r.reason ? h('div', { class: 'sm-why' }, icon('alert'), h('span', {}, r.reason)) : null);
  });
  const mode = git ? (x.commitAs ? 'Commit as ' + x.commitAs.name + ', each branch on its own' : x.force ? 'Mirror (force push), each source only into its own branch' : 'Fast-forward only')
    : '.' + (x.format || 'zip') + ' to ' + countOf((x.dests || []).length, 'destination') + (x.keep ? ', keeps ' + x.keep + ' per source' : '');
  const tp = git ? repoParts(x.target.repo) : null;
  const right = git
    ? h('div', { class: 'sm-hr' }, h('span', { class: 'sf-ic' }, icon(repoIcon(x.target.repo))),
      h('div', { class: 'sf-nm' }, h('b', { title: x.target.repo }, tp.path || x.target.repo), h('span', {}, (tp.host || 'repository') + ' · ' + access(x.target))))
    : h('div', { class: 'sm-hr' }, h('span', { class: 'sf-ic' }, icon('box')),
      h('div', { class: 'sf-nm' }, h('b', {}, countOf((x.dests || []).length, 'destination')), h('span', {}, (x.dests || []).map(destLabel).join(', ') || 'none set')));
  const sum = [count.ok ? count.ok + ' worked' : null, count.bad ? count.bad + ' failed' : null, count.run ? count.run + ' running' : null, count.never ? count.never + ' not run yet' : null].filter(Boolean).join(' · ');
  return h('div', { class: 'card sm' },
    h('div', { class: 'sm-head' },
      h('div', { class: 'sm-hl' }, h('h2', {}, icon('layers'), 'Sources'), h('span', { class: 'faint' }, countOf(srcs.length, 'source') + (sum ? ' · ' + sum : ''))),
      h('div', { class: 'sm-hm' }, icon(git ? (x.commitAs ? 'user' : x.force ? 'copy' : 'right') : 'send'), h('span', {}, mode)),
      h('div', { class: 'sm-hl end' }, h('h2', {}, icon(git ? 'branch' : 'box'), git ? 'Target' : 'Destinations'), right)),
    h('div', { class: 'sm-cols' }, h('span', {}, 'Source and branch'), h('span', {}, 'Last run'), h('span', {}, git ? 'Into target branch' : 'Into folder')),
    h('div', { class: 'sm-rows' }, rows));
}
// srcCell names one source of a sync in a table: its number and repository.
function srcCell(x, sid) {
  const i = srcIndex(x, sid);
  if (i < 0) return h('span', { class: 'faint' }, 'a removed source');
  const y = syncSources(x)[i];
  return h('span', { class: 'ss-cell' }, h('span', { class: 'ss-n' }, String(i + 1)), h('span', { class: 'm' }, (repoParts(y.repo.repo).path || y.repo.repo) + ' · ' + y.repo.branch));
}
// The sync page reads like a project page: headline numbers, then the flow
// and the runs in a wide column, and how it runs, Commit as and Alerts as
// short lists in a side column, so nothing stretches across the screen.
function drawSync(main, x, refresh) {
  main.replaceChildren();
  const runs = x.runs || [];
  const isLive = (r) => !!r && (r.status === 'running' || r.status === 'queued');
  // the run to show: the one going now (the oldest of them), else the newest
  const r0 = runs.filter(isLive).pop() || runs[0];
  const live = isLive(r0);
  const srcs = syncSources(x), many = srcs.length > 1;
  const actions = [];
  if (can('operator')) actions.push(live
    ? h('button', { class: 'btn', type: 'button', onclick: async () => { try { await api('POST', '/api/syncs/' + x.id + '/cancel'); toast('Cancelling'); refresh(); } catch (e) { fail(e); } } }, icon('stop'), many && runs.filter(isLive).length > 1 ? 'Cancel runs' : 'Cancel run')
    : h('button', { class: 'btn primary', type: 'button', title: many ? 'Runs every source, one run each' : null, onclick: () => runSync(x, refresh) }, icon('play'), many ? 'Run all' : 'Run now'));
  if (live) actions.unshift(h('button', { class: 'btn', type: 'button', onclick: () => syncLogModal(x, r0) }, icon('terminal'), 'Live log'));
  if (can('admin')) {
    actions.push(h('button', { class: 'btn', type: 'button', onclick: () => syncModal({ cur: x }) }, icon('edit'), 'Edit'));
    actions.push(h('button', { class: 'btn ghost danger', type: 'button', onclick: async () => {
      const what = x.kind === 'archive' ? ' Archives already uploaded stay where they are.' : ' Neither repository is changed.';
      if (!(await confirmDialog('Delete ' + x.name + '?', 'Its run history goes too.' + what, { danger: true, ok: 'Delete' }))) return;
      try { await api('DELETE', '/api/syncs/' + x.id); toast('Sync deleted'); go('#/sync'); } catch (e) { fail(e); }
    } }, icon('trash'), 'Delete'));
  }
  main.append(pageHeader([{ label: 'projects & sync', href: '#/projects' }, { label: 'sync', href: '#/sync' }, { label: x.name }], x.name, {
    sub: (x.kind === 'git' ? (x.commitAs ? 'Repo to repo, one commit per run as ' + x.commitAs.name + '.' : x.force ? 'Repo to repo, mirror: the target branch is made the same as the source.' : 'Repo to repo, fast-forward only: commits only the target has stop the sync.')
      : 'Repo to storage: each run zips the newest commit and uploads it' + (x.keep ? ', keeping the newest ' + x.keep + ' at each destination.' : ', keeping every copy.'))
      + (many ? ' ' + srcs.length + ' sources, each ' + (x.kind === 'git' ? 'into its own branch of one target.' : 'into its own folder at every destination.') + ' Each source runs on its own.' : '')
      + (x.disabled ? ' Turned off: it runs only by hand.' : ''),
    actions }));

  // ---- headline numbers ----
  const done = runs.filter((r) => r.status === 'success' || r.status === 'failed');
  const ok = done.filter((r) => r.status === 'success').length;
  const rate = done.length ? ok / done.length * 100 : null;
  const times = runs.filter((r) => r.status === 'success').map(runDur).filter((v) => v !== null);
  const med = median(times);
  const st = syncState(r0);
  const stTxt = { run: 'Syncing', wait: 'Waiting', ok: r0 && r0.result === 'same' ? 'In step' : 'In step', bad: 'Failed', idle: r0 ? 'Cancelled' : 'Not run' }[st];
  const trig = {};
  for (const r of runs) { const k = SYNC_TRIG[r.trigger] || r.trigger; trig[k] = (trig[k] || 0) + 1; }
  const last12 = done.slice(0, 12).reverse();
  main.append(h('div', { class: 'sd-kpis' },
    dtile({ tone: { ok: 'ok', bad: 'bad', run: 'info', wait: 'warn' }[st] || null, ic: { ok: 'check', bad: 'x', run: 'refresh', wait: 'clock' }[st] || 'info', label: 'Last run', value: stTxt,
      foot: r0 ? '#' + r0.number + ' · ' + (live ? (SYNC_TRIG[r0.trigger] || r0.trigger) : ago(isZero(r0.finished) ? r0.queued : r0.finished)) + (st === 'bad' && r0.reason ? ' · ' + r0.reason : '') : can('operator') ? 'Press Run now' : 'It has not run yet',
      title: st === 'bad' && r0.reason ? r0.reason : null }),
    dtile({ ic: 'history', label: 'Runs kept', value: runs.length, sub: runs.length >= 40 ? 'newest 40' : '',
      body: last12.length ? h('div', { class: 'spark' }, last12.map((r) => h('i', { class: r.status === 'failed' ? 'bad' : '', title: '#' + r.number + ' ' + r.status }))) : null,
      foot: Object.entries(trig).sort((a, b) => b[1] - a[1]).slice(0, 2).map(([k, n]) => n + ' ' + k).join(' · ') || 'None yet' }),
    dtile({ tone: rateTone(rate, 90, 70), ic: 'activity', label: 'Worked', value: rate === null ? '–' : Math.round(rate) + '%', foot: done.length ? ok + ' of ' + countOf(done.length, 'finished run') : 'No finished runs' }),
    dtile({ ic: 'clock', label: 'Typical run', value: med === null ? '–' : dur(med), foot: times.length ? 'Longest ' + dur(Math.max(...times)) : 'After the first run that works' })));

  // ---- the flow and the runs, the side lists ----
  const cred = (id) => id ? (x.creds && x.creds[id]) || 'a deleted credential' : '';
  const access = (r) => r.installation ? 'GitHub App' : r.credentialId ? 'credential ' + cred(r.credentialId) : 'public (no credential)';
  const row = (k, v) => h('div', { class: 'cr-fr' }, h('dt', {}, k), h('dd', {}, v));
  const colMain = h('div', { class: 'sd-main' }), colSide = h('div', { class: 'sd-side' });
  main.append(h('div', { class: 'sd-grid' }, colMain, colSide));
  colMain.append(many ? syncMultiFlow(x, runs, access, refresh) : h('div', { class: 'card sd-flow' }, syncFlow(x, r0, access, cred, row)));

  const item = (ic, k, v, on) => h('div', { class: 'sd-item' + (on ? '' : ' off') }, h('span', { class: 'sd-ic' }, icon(ic)),
    h('div', { class: 'sd-tx' }, h('span', { class: 'sd-k' }, k), h('div', { class: 'sd-v' }, v)));
  const side = (ic, title, note, body) => h('div', { class: 'card sd-card' }, h('div', { class: 'sd-h' }, h('h2', {}, icon(ic), title), note ? h('span', { class: 'sd-note' }, note) : null), h('div', { class: 'sd-b' }, body));
  const anyGH = srcs.some((y) => y.repo.installation || /github\.com/.test(y.repo.repo));
  const pushTxt = x.onPush ? (many ? (anyGH ? 'GitHub App push events, or the webhook; a push runs only the source it reached' : 'The webhook on each source repository; a push runs only the source it reached')
    : anyGH ? 'GitHub App push events, or the webhook' : 'The webhook on the source repository') : 'Off';
  colSide.append(side('webhook', 'When it runs', null, [
    item('webhook', many ? 'On push to any source' : 'On push to ' + x.source.branch, pushTxt, x.onPush),
    item('clock', 'Schedule', x.cron ? h('span', { class: 'm' }, x.cron) : 'None', !!x.cron),
    item('play', 'By hand', 'Run now, for operators and admins', true),
    x.webhookUrl && x.onPush ? h('div', { class: 'sd-hook-w' }, h('span', { class: 'sd-k' }, many ? 'Webhook for every source repository' : 'Webhook for the source repository'),
      h('div', { class: 'sd-hook' }, h('code', { title: 'The token is hidden; Copy copies the whole address' }, x.webhookUrl.replace(/token=.*/, 'token=••••')), copyBtn(x.webhookUrl, 'Webhook URL')),
      h('span', { class: 'hint' }, many ? 'Add it to each source repository. Dockup runs the source the push names by its repository and branch; each source in Sources also has its own address. Regenerate the token under Edit.'
        : 'GitHub, GitLab, Gitea: payload URL, push events. Regenerate the token under Edit.')) : null]));
  const ca = x.kind === 'git' && x.commitAs;
  if (ca) colSide.append(side('user', 'Commit as', 'one commit per run', [
    item('user', 'Author', h('span', { class: 'm' }, ca.name + ' <' + ca.email + '>'), true),
    item('commit', 'Committer', ca.committerName ? h('span', { class: 'm' }, ca.committerName + ' <' + ca.committerEmail + '>') : 'Same as the author', true),
    item('edit', 'Message', h('span', { class: 'm' }, ca.message || 'Sync {commit}: {subject}'), true),
    h('div', { class: 'hint' }, x.force ? 'Commits on top even when someone pushed to the target outside Dockup.' : 'If someone pushes to the target outside Dockup, the next run stops and changes nothing.',
      ' GitHub links the commit to an account only if the email is on it.')]));
  // alerts: when the sync sends one, where to, and the last one it sent
  const al = x.alerts, alEv = (al && al.events) || [], alIds = (al && al.credIds) || [];
  const alOn = !!(al && !al.off && alEv.length && alIds.length);
  const la = x.lastAlert;
  const alStatus = h('span', { class: 'al-status' });
  const alTest = can('admin') && alIds.length ? h('button', { class: 'btn xs', type: 'button', onclick: async (e) => {
    const b = e.currentTarget; b.disabled = true;
    clear(alStatus).append(h('span', { class: 'hint' }, icon('loader', 'spin'), ' Sending…'));
    try { await api('POST', '/api/syncs/alerts/test', { name: x.name, credIds: alIds }); clear(alStatus).append(h('span', { class: 'okc' }, icon('check'), ' Test sent')); toast('Test alert sent'); }
    catch (er) { clear(alStatus).append(h('span', { class: 'badc' }, icon('x'), ' ' + er.message)); } finally { b.disabled = false; }
  } }, icon('send'), 'Send test') : null;
  const lastTxt = la ? h('div', {}, h('div', { class: 'ellip', title: la.head }, la.head),
    h('div', { class: la.sent ? 'faint' : 'badc', title: la.err || fmtDate(la.time) }, ago(la.time) + ' · ' + (la.sent ? 'sent to ' + countOf(la.sent, 'credential') : 'not sent')),
    la.err && la.sent ? h('div', { class: 'badc', title: la.err }, 'some not sent: ' + la.err.slice(0, 80)) : null) : 'None yet';
  colSide.append(side('alerts', 'Alerts', alOn ? 'on' : al && al.off ? 'off' : 'not set up', [
    item('alerts', 'Sends when', alEv.length ? SYNC_ALERT_EVENTS.filter(([k]) => alEv.includes(k)).map(([, l]) => l).join(', ') : 'No events picked', alOn),
    item('send', 'Sends to', alIds.length ? alIds.map((id) => (x.creds && x.creds[id]) || 'a deleted credential').join(', ') : 'No credential picked', alOn),
    item('history', 'Last alert', lastTxt, !!la),
    !alOn && can('admin') ? h('div', { class: 'hint' }, al && al.off ? 'Alerts are turned off. ' : 'No alerts yet. ', 'Pick events and credentials under ', h('b', {}, 'Edit → Alerts'), '.') : null,
    alTest ? h('div', { class: 'cr-test' }, alTest, alStatus) : null]));
  colMain.append(h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('h2', {}, icon('history'), 'Runs'), h('span', { class: 'sub' }, 'the newest 40')),
    runs.length ? h('div', { class: 'tbl-wrap' }, h('table', {},
      h('thead', {}, h('tr', {}, h('th', {}, 'Run'), many ? h('th', {}, 'Source') : null, h('th', {}, 'Status'), h('th', {}, 'Trigger'), h('th', {}, 'Commit'), h('th', {}, 'Result'), h('th', {}, 'Duration'), h('th', {}, 'Started'), h('th', { class: 'num' }, ''))),
      h('tbody', {}, runs.map((r) => h('tr', {},
        h('td', { class: 'm ' + stc(r.status), style: { fontWeight: 600 } }, '#' + r.number),
        many ? h('td', { class: 'nowrap', title: srcLabel(x, r) || '' }, srcCell(x, r.src)) : null,
        h('td', {}, badge(r.status)),
        h('td', { class: 'nowrap' }, h('span', { class: 'm' }, SYNC_TRIG[r.trigger] || r.trigger), r.by ? h('span', { class: 'faint' }, ' · ' + r.by) : null),
        h('td', { class: 'm', title: r.subject || '' }, r.commit ? short(r.commit) : h('span', { class: 'faint' }, '–'), r.subject ? h('span', { class: 'faint ellip', style: { maxWidth: '220px', display: 'inline-block', verticalAlign: 'bottom', marginLeft: '6px' } }, r.subject) : null),
        h('td', { class: 'sd-res' }, runResult(x, r)),
        h('td', { class: 'm nowrap' }, runDur(r) === null ? '–' : dur(runDur(r))),
        h('td', { class: 'm mute nowrap', title: fmtDate(r.queued) }, ago(r.queued)),
        h('td', { class: 'num' }, h('button', { class: 'btn xs', type: 'button', onclick: () => syncLogModal(x, r) }, icon('terminal'), 'Log')))))))
      : h('div', { class: 'card-b' }, emptyState('history', 'No runs yet', can('operator') ? 'Press Run now to run it the first time.' : 'It has not run yet.'))));
  if (x.kind === 'archive') {
    const ups = (x.uploads || []).slice().reverse();
    const dn = (id) => { const d = (x.dests || []).find((y) => y.id === id); return d ? destLabel(d) : 'a removed destination'; };
    colMain.append(h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('h2', {}, icon('download'), 'Archives kept'),
      h('span', { class: 'sub' }, x.keep ? 'the newest ' + x.keep + ' per destination; older ones Dockup uploaded are removed' : 'every archive is kept')),
    ups.length ? h('div', { class: 'tbl-wrap' }, h('table', {}, h('thead', {}, h('tr', {}, h('th', {}, 'File'), many ? h('th', {}, 'Source') : null, h('th', {}, 'Where'), h('th', {}, 'Size'), h('th', {}, 'Run'), h('th', {}, 'Uploaded'))),
      h('tbody', {}, ups.map((u) => h('tr', {}, h('td', { class: 'm' }, u.name), many ? h('td', { class: 'nowrap' }, srcCell(x, u.src)) : null,
        h('td', {}, dn(u.dest) + (srcIndex(x, u.src) >= 0 && syncSources(x)[srcIndex(x, u.src)].into ? ' › ' + syncSources(x)[srcIndex(x, u.src)].into : '')), h('td', { class: 'm' }, gbytes(u.size)), h('td', { class: 'm' }, '#' + u.run),
        h('td', { class: 'm mute', title: fmtDate(u.time) }, ago(u.time)))))))
      : h('div', { class: 'card-b faint' }, 'Nothing uploaded yet.')));
  }
}

// syncModal opens the sync editor: o.cur edits that sync, o.kind starts a new
// one of that kind. The editor is a page, like New compose project.
function syncModal(o) {
  go(o && o.cur ? '#/sync/' + o.cur.id + '/edit' : '#/sync/new' + (o && o.kind ? '?kind=' + o.kind : ''));
}
// pageSyncEdit creates or edits a sync, one section at a time: a rail of
// every section on the left, the chosen one on the right, and a save bar.
async function pageSyncEdit(id) {
  const main = shell('projects');
  if (!can('admin')) { main.append(emptyState('lock', 'Admins only', 'Only admins can create or change syncs.')); return; }
  const isNew = !id;
  const [cur, creds, gh] = await Promise.all([isNew ? null : api('GET', '/api/syncs/' + id), api('GET', '/api/credentials').catch(() => []), api('GET', '/api/github').catch(() => ({ installations: [] }))]);
  const kind0 = (/[?&]kind=(git|archive)/.exec(location.hash) || [])[1];
  const insts = (gh && gh.connected && gh.installations) || [];
  const clone = (v) => JSON.parse(JSON.stringify(v));
  const notify0 = creds.filter((c) => ALERT_KINDS[c.kind]);
  const alerts0 = cur ? (cur.alerts ? { off: !!cur.alerts.off, events: cur.alerts.events || [], credIds: cur.alerts.credIds || [] } : { off: true, events: SYNC_ALERT_DEF.slice(), credIds: [] })
    : { off: notify0.length !== 1, events: SYNC_ALERT_DEF.slice(), credIds: notify0.length === 1 ? [notify0[0].id] : [] };
  // every source: where it is read, and the target branch (git) or folder
  // under every destination (archive) it goes to. The first is the sync's
  // source; the rest are sent as more.
  const srcRow = (r, toBranch, folder, sid) => ({ id: sid || '', repo: (r && r.repo) || '', branch: (r && r.branch) || 'main', credentialId: (r && r.credentialId) || '',
    installation: (r && r.installation) || 0, toBranch: toBranch || '', folder: folder || '' });
  const f = cur ? clone({ name: cur.name, kind: cur.kind, target: cur.target || { repo: '', branch: 'main' }, force: !!cur.force, format: cur.format || 'zip',
    dests: cur.dests || [], keep: cur.keep || 0, onPush: !!cur.onPush, cron: cur.cron || '', disabled: !!cur.disabled, alerts: alerts0,
    sources: [srcRow(cur.source, (cur.target && cur.target.branch) || 'main', cur.folder)].concat((cur.more || []).map((m) => srcRow(m.repo, m.branch, m.folder, m.id))) })
    : { name: '', kind: kind0 || 'git', target: { repo: '', branch: 'main' }, force: false, format: 'zip', dests: [], keep: 10, onPush: true, cron: '', disabled: false, alerts: alerts0,
      sources: [srcRow(null, 'main', '')] };
  const MAX_SOURCES = 10;
  // where a source goes, compared the way the hub compares them
  const intoOf = (y) => (f.kind === 'git' ? (y.toBranch || '').trim() : (y.folder || '').trim().replace(/^\/+|\/+$/g, '')).toLowerCase();
  const dupMsg = () => {
    const seen = {};
    for (let i = 0; i < f.sources.length; i++) {
      const k = intoOf(f.sources[i]);
      if (f.kind === 'git' && !k) continue;
      if (k in seen) return 'Sources ' + (seen[k] + 1) + ' and ' + (i + 1) + ' both go to ' + (f.kind === 'git' ? 'branch ' + k : k ? 'folder ' + k : 'the destination itself')
        + '. Give each source its own ' + (f.kind === 'git' ? 'branch.' : 'folder.');
      seen[k] = i;
    }
    return '';
  };
  // the body the hub takes: the first source as source (with its target
  // branch or folder), the others as more
  const payload = () => {
    const [a, ...rest] = f.sources;
    const repo = (y) => ({ repo: y.repo, branch: y.branch || 'main', credentialId: y.credentialId, installation: y.installation });
    return Object.assign({}, f, { sources: undefined, source: repo(a), target: Object.assign({}, f.target, { branch: a.toBranch || 'main' }), folder: a.folder,
      more: rest.map((y) => ({ id: y.id, repo: repo(y), branch: y.toBranch, folder: y.folder })), commitAs: commitAsOut() });
  };
  // Commit as: push the source's files as one new commit by this person
  const ca0 = cur && cur.commitAs;
  const ca = { on: !!ca0, name: (ca0 && ca0.name) || '', email: (ca0 && ca0.email) || '', own: !!(ca0 && ca0.committerName),
    committerName: (ca0 && ca0.committerName) || '', committerEmail: (ca0 && ca0.committerEmail) || '', message: (ca0 && ca0.message) || '' };
  const commitAsOut = () => f.kind === 'git' && ca.on ? { name: ca.name.trim(), email: ca.email.trim(), committerName: ca.own ? ca.committerName.trim() : '',
    committerEmail: ca.own ? ca.committerEmail.trim() : '', message: ca.message.trim() } : null;
  let credList = creds;
  // typing refreshes the rail (its summaries and states) without redrawing the section
  const txt = (obj, k, ph) => h('input', { class: 'inp mono', value: obj[k] || '', placeholder: ph, spellcheck: 'false', autocomplete: 'off', oninput: (e) => { obj[k] = e.target.value.trim(); updNav(); } });
  const reloadCreds = async (then) => { credList = await api('GET', '/api/credentials').catch(() => credList); draw(); if (then) then(); };
  // how a repository is reached: public, a saved token or SSH key, or the GitHub App
  const accessSel = (r, write) => {
    const val = r.installation ? 'gh:' + r.installation : r.credentialId ? 'cred:' + r.credentialId : '';
    const git = credList.filter((c) => c.kind === 'git-token' || c.kind === 'ssh-key');
    const sel = h('select', { class: 'inp', onchange: () => {
      const v = sel.value;
      if (v === 'new') { sel.value = val; credModal({ kind: 'git-token', onSaved: (cid) => { r.credentialId = cid; r.installation = 0; reloadCreds(); } }); return; }
      r.installation = v.startsWith('gh:') ? parseInt(v.slice(3), 10) : 0;
      r.credentialId = v.startsWith('cred:') ? v.slice(5) : '';
      updNav();
    } },
    h('option', { value: '', selected: !val }, 'Public: no credential'),
    git.length ? h('optgroup', { label: 'Saved credentials' }, git.map((c) => h('option', { value: 'cred:' + c.id, selected: val === 'cred:' + c.id }, c.name + (c.kind === 'ssh-key' ? ' (SSH key)' : ' (token)')))) : null,
    insts.length ? h('optgroup', { label: 'GitHub App' }, insts.map((i) => h('option', { value: 'gh:' + i.id, selected: val === 'gh:' + i.id }, 'GitHub App on ' + i.account))) : null,
    h('option', { value: 'new' }, '+ Add an access token…'));
    return nfL('Access', sel, write ? 'Needs write access. A token: contents read and write. The GitHub App: Contents: Read and write in its settings on GitHub.' : 'Read access is enough.');
  };
  const repoFields = (r, write, noBranch) => h('div', { class: 'fgrid' },
    nfL(nfReq('Repository URL'), txt(r, 'repo', 'https://github.com/owner/repo.git'), 'https:// or git@ (with an SSH key).', 'full'),
    noBranch ? null : nfL(nfReq('Branch'), txt(r, 'branch', 'main'), write ? 'Created if it does not exist.' : null),
    accessSel(r, write));
  // Sources: one card per source, each with where it goes
  let dupEl = null;
  const sourcesBody = () => {
    const many = f.sources.length > 1;
    dupEl = h('div', { class: 'badc' });
    const cards = f.sources.map((y, i) => h('div', { class: 'ed-src' },
      h('div', { class: 'ed-src-h' }, h('b', {}, h('span', { class: 'ss-n' }, String(i + 1)), many || i > 0 ? 'Source ' + (i + 1) : 'Source'),
        i > 0 ? h('button', { type: 'button', class: 'icon-btn', title: 'Remove source ' + (i + 1), 'aria-label': 'Remove source ' + (i + 1), onclick: () => { f.sources.splice(i, 1); draw(); } }, icon('trash')) : null),
      h('div', { class: 'stack', style: { gap: '10px' } }, repoFields(y, false),
        h('div', { class: 'fgrid' }, f.kind === 'git'
          ? nfL(nfReq('Into target branch'), txt(y, 'toBranch', i === 0 ? 'main' : 'source-' + (i + 1)), 'The branch of the target repository this source is pushed to. Created if it does not exist.')
          : nfL('Into folder', txt(y, 'folder', many ? 'app-' + (i + 1) : 'optional'), many ? 'A folder under every destination, made if it is missing. Each source needs its own; one may leave it empty to go straight into the destination.'
            : 'Optional. A folder under every destination. Empty puts archives straight into the destination.')))));
    return [...cards,
      dupEl,
      f.sources.length < MAX_SOURCES ? h('div', {}, h('button', { type: 'button', class: 'btn sm ghost', onclick: () => { f.sources.push(srcRow(null, '', '')); draw(); } }, icon('plus'), 'Add another source'),
        h('span', { class: 'hint', style: { marginLeft: '8px' } }, f.kind === 'git' ? 'Several repositories into one target, each in its own branch.' : 'Several repositories to the same destinations, each in its own folder.')) : h('div', { class: 'hint' }, 'A sync can have up to ' + MAX_SOURCES + ' sources.'),
      many ? h('div', { class: 'hint' }, 'Each source runs on its own: a push to one source runs only that source, Run all runs every one, and each has its own history and alerts.') : null];
  };
  const seg = (items, on, set) => h('div', { class: 'seg' }, items.map(([v, l, ic]) => h('button', { type: 'button', class: on === v ? 'on' : '', onclick: () => { set(v); draw(); } }, ic ? icon(ic) : null, l)));
  const section = (title, sub, ...kids) => h('div', { class: 'stack', style: { gap: '10px' } }, h('div', {}, h('b', {}, title), sub ? h('div', { class: 'hint' }, sub) : null), ...kids);
  const destRow = (d, i) => {
    const mine = credList.filter((c) => c.kind === d.kind);
    const sel = h('select', { class: 'inp', onchange: () => {
      if (sel.value === 'new') { sel.value = d.credentialId || ''; credModal({ kind: d.kind, fixed: true, onSaved: (cid) => { d.credentialId = cid; reloadCreds(); } }); return; }
      d.credentialId = sel.value;
      updNav();
    } }, h('option', { value: '', selected: !d.credentialId }, mine.length ? 'Pick a credential' : 'No ' + CRED_KINDS[d.kind].t + ' credential yet'),
    mine.map((c) => h('option', { value: c.id, selected: d.credentialId === c.id }, c.name)), h('option', { value: 'new' }, '+ Add a ' + CRED_KINDS[d.kind].t + ' credential…'));
    const st = h('span', { class: 'al-status' });
    const probe = h('button', { type: 'button', class: 'btn xs', onclick: async () => {
      probe.disabled = true; clear(st).append(h('span', { class: 'hint' }, icon('loader', 'spin'), ' Checking…'));
      const c = credList.find((y) => y.id === d.credentialId);
      try {
        if (!c) throw new Error('Pick a credential first');
        await api('POST', '/api/credentials/probe', { id: c.id, name: c.name, kind: c.kind, bucket: d.bucket, folder: d.folder });
        clear(st).append(h('span', { class: 'okc' }, icon('check'), ' Reached, and it can upload'));
      } catch (e) { clear(st).append(h('span', { class: 'badc' }, icon('x'), ' ' + e.message)); } finally { probe.disabled = false; }
    } }, icon('shield'), 'Check');
    return h('div', { class: 'card', style: { padding: '12px' } }, h('div', { class: 'stack', style: { gap: '10px' } },
      h('div', { class: 'flex', style: { justifyContent: 'space-between', alignItems: 'center' } },
        seg([['s3', 'S3', 'box'], ['gdrive', 'Google Drive', 'google']], d.kind, (v) => { if (d.kind !== v) { d.kind = v; d.credentialId = ''; } }),
        h('button', { type: 'button', class: 'icon-btn', title: 'Remove', onclick: () => { f.dests.splice(i, 1); draw(); } }, icon('trash'))),
      h('div', { class: 'fgrid' }, nfL(nfReq('Credential'), sel),
        d.kind === 's3' ? nfL(nfReq('Bucket'), txt(d, 'bucket', 'my-code-backups')) : nfL(nfReq('Folder'), txt(d, 'folder', 'folder link or ID'), 'Open the folder in Drive and paste its address.'),
        d.kind === 's3' ? nfL('Folder in the bucket', txt(d, 'prefix', 'dockup/app'), 'Optional. Archives go under it.') : null),
      h('div', { class: 'cr-test' }, probe, st)));
  };
  // alerts: which runs send one, and the saved credentials they go to
  const alertBody = () => {
    const al = f.alerts;
    const notify = credList.filter((c) => ALERT_KINDS[c.kind]);
    const addCred = () => credModal({ kind: 'telegram', onSaved: (cid) => { if (!al.credIds.includes(cid)) al.credIds.push(cid); al.off = false; reloadCreds(); } });
    const status = h('span', { class: 'al-status' });
    const test = h('button', { type: 'button', class: 'btn xs', disabled: !al.credIds.length, onclick: async () => {
      test.disabled = true;
      clear(status).append(h('span', { class: 'hint' }, icon('loader', 'spin'), ' Sending…'));
      try {
        await api('POST', '/api/syncs/alerts/test', { name: f.name, credIds: al.credIds });
        clear(status).append(h('span', { class: 'okc' }, icon('check'), ' Test sent'));
        toast('Test alert sent');
      } catch (e) { clear(status).append(h('span', { class: 'badc' }, icon('x'), ' ' + e.message)); } finally { test.disabled = !al.credIds.length; }
    } }, icon('send'), 'Send test');
    const on = h('input', { type: 'checkbox', checked: !al.off, onchange: (e) => { al.off = !e.target.checked; draw(); } });
    const evs = h('div', { class: 'al-events' }, SYNC_ALERT_EVENTS.map(([k, l]) => h('label', { class: 'al-ev' },
      h('input', { type: 'checkbox', checked: al.events.includes(k), onchange: (e) => { al.events = e.target.checked ? al.events.concat(k) : al.events.filter((x) => x !== k); updNav(); } }), h('span', {}, l))));
    const pick = notify.length
      ? nfD(nfReq('Send with'), multiPick(notify.map((c) => ({ v: c.id, t: c.name, sub: credSummary(c) || CRED_KINDS[c.kind].t })), al.credIds, () => { test.disabled = !al.credIds.length; updNav(); },
        { placeholder: 'Pick saved credentials', add: { label: 'Add an alert credential', run: addCred } }), 'Saved credentials. Each one gets one message per alert.')
      : h('div', { class: 'al-nocred' }, icon('key'), h('span', { class: 'grow' }, 'No Telegram, Discord, Slack or email credential saved yet. Add one here or on the ', h('a', { href: '#/credentials' }, 'Credentials'), ' page.'),
        h('button', { type: 'button', class: 'btn sm', onclick: addCred }, icon('plus'), 'Add credential'));
    return [h('label', { class: 'check' }, on, h('div', {}, h('b', {}, 'Send alerts for this sync'), h('span', { class: 'hint' },
      'Pushes can start a sync many times a day. Failed and Works again only speak up when something changes; When it starts and Worked send on every run.'))),
    al.off ? null : nfD('Send when', evs, 'When it starts says what started the run: a push, the schedule, the webhook or a person.'),
    al.off ? null : pick,
    al.off || !notify.length ? null : h('div', { class: 'cr-test' }, test, status)];
  };
  const commitsBody = () => {
    const inp = (k, ph, mono) => h('input', { class: 'inp' + (mono ? ' mono' : ''), value: ca[k], placeholder: ph, spellcheck: 'false', autocomplete: 'off', oninput: (e) => { ca[k] = e.target.value; updNav(); } });
    const own = h('input', { type: 'checkbox', checked: ca.own, onchange: (e) => { ca.own = e.target.checked; draw(); } });
    return [section('How the target gets the changes', null,
      seg([['copy', 'Copy the source commits', 'copy'], ['as', 'Commit as one user', 'user']], ca.on ? 'as' : 'copy', (v) => { ca.on = v === 'as'; }),
      h('div', { class: 'hint' }, ca.on ? 'Each run adds one new commit, by the name and email below, holding the source branch’s files, on top of the target’s history. The source commits and their authors are not copied. Nothing is committed when the files already match.'
        : 'The target gets the source’s own commits, with their original authors.'),
      ca.on ? h('div', { class: 'fgrid' },
        nfL(nfReq('Name'), inp('name', 'Release Bot'), null),
        nfL(nfReq('Email'), inp('email', 'release-bot@example.com', true), 'GitHub shows the commit under an account only if this email is on that account. Pushing still uses the target’s access.')) : null,
      ca.on ? h('label', { class: 'check' }, own, h('div', {}, h('b', {}, 'Use a different committer'), h('span', { class: 'hint' }, 'Off: the same person is author and committer.'))) : null,
      ca.on && ca.own ? h('div', { class: 'fgrid' }, nfL(nfReq('Committer name'), inp('committerName', 'Dockup'), null), nfL(nfReq('Committer email'), inp('committerEmail', 'dockup@example.com', true), null)) : null,
      ca.on ? nfL('Commit message', inp('message', 'Sync {commit}: {subject}', true), 'Fills in {subject}, {commit} (short), {sha}, {branch}, {repo} and {date} from the source. Empty uses Sync {commit}: {subject}.') : null),
    ca.on ? section('When the target was changed outside Dockup', null,
      seg([['ff', 'Stop and change nothing', 'shield'], ['force', 'Overwrite: commit on top anyway', 'alert']], f.force ? 'force' : 'ff', (v) => { f.force = v === 'force'; }),
      h('div', { class: 'hint' }, f.force ? 'The new commit replaces those changes with the source’s files. Nothing is force-pushed: the target keeps every commit in its history.'
        : 'If someone pushed to the target since Dockup’s last commit, the run fails and tells you, and nothing is pushed. The first run always goes on top of what the target already has.'))
      : section('When the target has commits the source does not', null,
        seg([['ff', 'Stop and change nothing', 'shield'], ['force', 'Mirror: overwrite them', 'alert']], f.force ? 'force' : 'ff', (v) => { f.force = v === 'force'; }),
        h('div', { class: 'hint' }, f.force ? 'The target branch always ends up equal to the source. Replaced commits are kept on the hub (the run log names where), but they leave the target.'
          + (f.sources.length > 1 ? ' With several sources, each run force-pushes only that source’s own target branch; the target’s other branches are never touched or deleted.' : ' Only that one branch is pushed; the target’s other branches are never touched.')
          : 'Safe default: new source commits are fast-forwarded onto the target. If someone committed to the target directly, the run fails and tells you, and nothing is pushed.'))];
  };
  const archiveBody = () => {
    if (!f.dests.length) f.dests.push({ kind: 's3', credentialId: '', bucket: '', prefix: '', folder: '' });
    return [h('div', { class: 'fgrid' },
      nfD('Format', seg([['zip', '.zip', 'file'], ['tar.gz', '.tar.gz', 'file']], f.format, (v) => { f.format = v; })),
      nfL('Keep at each destination', h('input', { class: 'inp', type: 'number', min: '0', max: '1000', value: String(f.keep), oninput: (e) => { f.keep = Math.max(0, parseInt(e.target.value, 10) || 0); updNav(); } }),
        'The newest N archives. Older ones that Dockup uploaded are removed. 0 keeps all.')),
    section('Destinations', 'Each run uploads the archive to every destination.', ...f.dests.map(destRow),
      f.dests.length < 6 ? h('div', {}, h('button', { type: 'button', class: 'btn sm ghost', onclick: () => { f.dests.push({ kind: 's3', credentialId: '', bucket: '', prefix: '', folder: '' }); draw(); } }, icon('plus'), 'Add destination')) : null)];
  };
  const runsBody = () => {
    const push = h('input', { type: 'checkbox', checked: f.onPush, onchange: (e) => { f.onPush = e.target.checked; updNav(); } });
    const regen = cur && cur.webhookUrl ? h('input', { type: 'checkbox', checked: !!f.regenWebhook, onchange: (e) => { f.regenWebhook = e.target.checked; } }) : null;
    return [h('label', { class: 'check' }, push, h('div', {}, h('b', {}, 'On every push to the source branch'), h('span', { class: 'hint' },
      'GitHub repositories with the GitHub App installed start it by themselves. Anywhere else, add the sync’s webhook (shown on its page after saving) to the source repository.'))),
    nfL('Schedule', txt(f, 'cron', '0 2 * * *  (every night at 2:00)'), 'Optional, 5-field cron in the hub’s time zone. A scheduled run is skipped when the source has no new commits.'),
    h('div', { class: 'hint' }, 'Operators and admins can always run it by hand.'),
    regen ? h('label', { class: 'check' }, regen, h('div', {}, h('b', {}, 'Make a new webhook secret'), h('span', { class: 'hint' }, 'The old webhook stops working.'))) : null];
  };
  const checkRows = h('div', { class: 'stack', style: { gap: '6px' } });
  const runCheck = async () => {
    clear(checkRows).append(h('span', { class: 'hint' }, icon('loader', 'spin'), ' Reaching every end…'));
    try {
      const res = await api('POST', '/api/syncs/check', payload());
      clear(checkRows).append((res.rows || []).map((rw) => h('div', { class: rw.ok ? 'okc' : 'badc' }, icon(rw.ok ? 'check' : 'x'), ' ', h('b', {}, rw.what), ': ' + (rw.note || ''))));
    } catch (e) { clear(checkRows).append(h('div', { class: 'badc' }, icon('x'), ' ' + e.message)); }
  };
  const checkBody = () => [h('div', { class: 'hint' }, 'Reach ' + (f.sources.length > 1 ? 'every source' : 'the source') + (f.kind === 'git' ? ' and the target' : ' and every destination') + ' with the saved access before you ' + (isNew ? 'create the sync.' : 'save.') + ' Nothing is pushed or uploaded.'),
    h('div', {}, h('button', { type: 'button', class: 'btn', onclick: runCheck }, icon('shield'), 'Check connections')), checkRows];
  const generalBody = () => {
    const off = h('input', { type: 'checkbox', checked: !f.disabled, onchange: (e) => { f.disabled = !e.target.checked; updNav(); } });
    const name = h('input', { class: 'inp', value: f.name, maxlength: '60', placeholder: f.kind === 'git' ? 'Mirror app to backup org' : 'Nightly code backup', oninput: (e) => { f.name = e.target.value; updNav(); } });
    return [isNew ? nfD('What to sync', seg([['git', 'Repo to repo', 'branch'], ['archive', 'Repo to storage', 'box']], f.kind, (v) => { f.kind = v; })) : null,
      nfL(nfReq('Name'), name),
      h('label', { class: 'check' }, off, h('div', {}, h('b', {}, 'Turned on'), h('span', { class: 'hint' }, 'When off, pushes and the schedule do not start it; it still runs by hand.')))];
  };
  // the sections, their state on the rail and a one-line summary
  const destOk = (d) => d.credentialId && (d.kind === 's3' ? d.bucket : d.folder);
  const alertState = () => { const al = f.alerts; return al.off ? 'opt' : al.events.length && al.credIds.length ? 'done' : 'req'; };
  const SECS = {
    general: { title: 'General', sub: 'What it syncs, its name, and whether it runs by itself.', body: generalBody, state: () => f.name.trim() ? 'done' : 'req',
      sum: () => f.name.trim() ? (f.kind === 'git' ? 'repo → repo' : 'repo → storage') + ' · ' + f.name.trim() : 'needs a name' },
    source: { title: 'Sources', sub: '', body: sourcesBody,
      state: () => f.sources.every((y) => y.repo && (f.kind !== 'git' || (y.toBranch || '').trim())) && !dupMsg() ? 'done' : 'req',
      sum: () => {
        const a = f.sources[0];
        if (!a.repo) return 'needs a repository';
        if (dupMsg()) return 'two sources go to the same ' + (f.kind === 'git' ? 'branch' : 'folder');
        if (f.sources.length > 1) return f.sources.length + ' sources · ' + (f.sources.some((y) => !y.repo) ? 'one needs a repository' : f.kind === 'git' ? 'each into its own branch' : 'each into its own folder');
        return repoShort(a.repo) + ' · ' + (a.branch || 'main') + (f.kind === 'git' ? ' → ' + (a.toBranch || '…') : a.folder ? ' → ' + a.folder + '/' : '');
      } },
    target: { title: 'Target', sub: 'Repository 2. Each source is pushed to its own branch of it, picked under Sources. It is written to.', body: () => [repoFields(f.target, true, true)],
      state: () => f.target.repo ? 'done' : 'req', sum: () => f.target.repo ? repoShort(f.target.repo) + ' · ' + (f.sources.length > 1 ? f.sources.length + ' branches' : f.sources[0].toBranch || 'main') : 'needs a repository' },
    commits: { title: 'Commits', sub: 'Copy the source commits, or commit as one user; and what happens when the target changed.', body: commitsBody,
      state: () => ca.on && (!ca.name.trim() || !ca.email.trim() || (ca.own && (!ca.committerName.trim() || !ca.committerEmail.trim()))) ? 'req' : 'done',
      sum: () => ca.on ? 'commit as ' + (ca.name.trim() || '…') + (f.force ? ' · overwrite' : '') : f.force ? 'mirror (force push)' : 'fast-forward only' },
    archive: { title: 'Archive & destinations', sub: 'The file format, how many to keep, and where each archive goes.', body: archiveBody,
      state: () => f.dests.length && f.dests.every(destOk) ? 'done' : 'req',
      sum: () => '.' + f.format + ' · ' + countOf(f.dests.length, 'destination') + (f.keep ? ' · keeps ' + f.keep : '') },
    runs: { title: 'When it runs', sub: 'On push, on a schedule, or only by hand.', body: runsBody, state: () => 'done',
      sum: () => [f.onPush ? 'on push' : null, f.cron ? 'schedule' : null, 'by hand'].filter(Boolean).join(' · ') },
    alerts: { title: 'Alerts', sub: 'Hear about runs on Telegram, Discord, Slack or email.', body: alertBody, state: alertState,
      sum: () => f.alerts.off ? 'off' : f.alerts.events.length + ' event' + (f.alerts.events.length === 1 ? '' : 's') + ' · ' + countOf(f.alerts.credIds.length, 'credential') },
    check: { title: isNew ? 'Check & create' : 'Check', sub: 'Reach every end before saving.', body: checkBody, state: () => 'opt', sum: () => f.sources.length > 1 ? 'reach every end' : 'reach both ends' },
  };
  const order = () => f.kind === 'git' ? ['general', 'source', 'target', 'commits', 'runs', 'alerts', 'check'] : ['general', 'source', 'archive', 'runs', 'alerts', 'check'];
  const required = () => f.kind === 'git' ? ['general', 'source', 'target', 'commits'] : ['general', 'source', 'archive'];
  const firstMissing = () => required().find((sid) => SECS[sid].state() === 'req');
  const STATE_TXT = { done: 'done', req: 'required', opt: 'optional' };
  const pane = h('div', { class: 'ed-pane' });
  const rail = h('nav', { class: 'ed-rail', 'aria-label': 'Sections' });
  const counts = h('div', { class: 'ed-count' });
  let active = null, cards = {};
  const shake = (sid) => { const el = cards[sid] && cards[sid].el; if (!el) return; el.classList.remove('shake'); void el.offsetWidth; el.classList.add('shake'); };
  const numOf = (sid, i, st) => st === 'done' ? icon('check') : sid === 'check' ? icon('shield') : String(i + 1);
  function updNav() {
    let done = 0, total = 0;
    clear(rail);
    order().forEach((sid, i) => {
      const c = cards[sid]; if (!c) return;
      const st = SECS[sid].state();
      if (sid !== 'check') { total++; if (st === 'done') done++; }
      c.el.dataset.state = st;
      clear(c.num).append(numOf(sid, i, st));
      c.num.className = 'ed-num ' + st;
      c.stateChip.className = 'ed-state badge ' + ({ done: 'ok', req: 'bad' }[st] || 'mute') + (sid === 'check' ? ' hidden' : '');
      c.stateChip.textContent = STATE_TXT[st] || '';
      if (sid === 'check') rail.append(h('div', { class: 'ed-rail-sep' }));
      rail.append(h('button', { type: 'button', class: 'ed-step ' + st + (active === sid ? ' on' : ''), 'aria-current': active === sid ? 'step' : null, onclick: () => open(sid) },
        h('span', { class: 'ed-num sm ' + st }, numOf(sid, i, st)),
        h('span', { class: 'ed-step-t' }, h('b', {}, SECS[sid].title), h('span', {}, SECS[sid].sum()))));
    });
    if (dupEl) dupEl.textContent = dupMsg();
    const miss = firstMissing();
    clear(counts).append(h('div', { class: 'ed-bar' }, h('i', { style: { width: Math.round(100 * done / Math.max(1, total)) + '%' } })),
      h('span', {}, done + ' of ' + total + ' set'), miss ? h('span', { class: 'bad-t' }, SECS[miss].title + ' needs input') : null);
  }
  function open(sid, quiet) {
    const c = cards[sid]; if (!c) return;
    if (active === sid && !quiet) return;
    const back = active && cards[active] && cards[active].i > c.i;
    active = sid;
    clear(pane).append(c.el);
    if (!quiet) {
      c.el.classList.remove('in', 'in-back'); void c.el.offsetWidth; c.el.classList.add(back ? 'in-back' : 'in');
      try { history.replaceState(null, '', location.hash.split('?')[0] + '?sec=' + sid + (isNew ? '&kind=' + f.kind : '')); lastHash = location.hash; } catch (e) { /* ignore */ }
      const top = pane.getBoundingClientRect().top;
      if (top < 70) window.scrollTo({ top: window.scrollY + top - 80, behavior: 'smooth' });
    }
    updNav();
  }
  const next = (sid) => {
    const o = order(), i = o.indexOf(sid);
    if (isNew && required().includes(sid) && SECS[sid].state() === 'req') { toast(SECS[sid].title + ' needs input first', 'bad'); shake(sid); return; }
    if (o[i + 1]) open(o[i + 1]);
  };
  // draw builds every section card again (after a choice that changes what a
  // section shows) and keeps the open one in place
  function draw() {
    const o = order();
    cards = {};
    SECS.source.sub = f.kind === 'git' ? 'The repositories and branches to read (only read), and the target branch each one is pushed to.'
      : 'The branches to archive (only the newest commit is fetched), and the folder under every destination each one goes to.';
    o.forEach((sid, i) => {
      const d = SECS[sid];
      const num = h('span', { class: 'ed-num' }), stateChip = h('span', { class: 'ed-state' });
      const prev = o[i - 1], nx = o[i + 1];
      const foot = h('div', { class: 'ed-foot' },
        prev ? h('button', { type: 'button', class: 'btn ghost', onclick: () => open(prev) }, icon('left'), isNew ? 'Back' : SECS[prev].title) : h('span'),
        sid === 'check' && isNew ? h('button', { type: 'button', class: 'btn primary', onclick: () => save() }, icon('check'), 'Create sync')
          : nx ? h('div', { class: 'flex' }, isNew && !required().includes(sid) ? h('span', { class: 'hint' }, 'Optional: skip it if you do not need it.') : null,
            h('button', { type: 'button', class: 'btn ' + (isNew ? 'primary' : ''), onclick: () => next(sid) }, isNew ? 'Continue' : SECS[nx].title, icon('right'))) : h('span'));
      const el = h('section', { id: 'sec-' + sid, class: 'card ed-card' },
        h('div', { class: 'ed-head' }, num, h('div', { class: 'ed-title' }, h('b', {}, d.title), d.sub ? h('span', { class: 'ed-sub' }, d.sub) : null), stateChip),
        h('div', { class: 'ed-body' }, h('div', { class: 'stack' }, d.body()), foot));
      cards[sid] = { el, num, stateChip, i };
    });
    open(cards[active] ? active : o[0], true);
  }
  const saveBtn = h('button', { type: 'button', class: 'btn primary', onclick: () => save() }, icon('check'), isNew ? 'Create sync' : 'Save changes');
  const savebar = h('div', { class: 'savebar' }, h('div', { class: 's' }, h('span', { class: 'dot warn' }), isNew ? 'New sync' : 'Editing ' + cur.name),
    h('div', { class: 'flex' }, h('a', { class: 'btn ghost', href: cur ? '#/sync/' + cur.id : '#/sync' }, 'Cancel'),
      h('button', { type: 'button', class: 'btn', onclick: () => { open('check'); runCheck(); } }, icon('shield'), 'Check'), saveBtn));
  const save = async () => {
    const miss = firstMissing();
    if (miss) { toast(SECS[miss].title + ' needs input', 'bad'); open(miss); setTimeout(() => shake(miss), 60); return; }
    const al = f.alerts;
    if (!al.off && !al.events.length) { toast('Alerts: choose when to send, or turn alerts off', 'bad'); open('alerts'); return; }
    if (!al.off && !al.credIds.length) { toast('Alerts: pick a credential to send with, or turn alerts off', 'bad'); open('alerts'); return; }
    const out = Object.assign(payload(), { alerts: al.off && !al.credIds.length ? null : al });
    saveBtn.disabled = true;
    try {
      const res = cur ? await api('PUT', '/api/syncs/' + cur.id, out) : await api('POST', '/api/syncs', out);
      toast(cur ? 'Sync saved' : 'Sync created');
      go('#/sync/' + (cur ? cur.id : res.id));
    } catch (e) { fail(e); } finally { saveBtn.disabled = false; }
  };
  main.append(pageHeader([{ label: 'projects & sync', href: '#/projects' }, { label: 'sync', href: '#/sync' }, cur ? { label: cur.name, href: '#/sync/' + cur.id } : null, { label: isNew ? 'new' : 'edit' }].filter(Boolean),
    isNew ? 'New sync' : 'Edit ' + cur.name, { sub: isNew ? 'One step at a time, then a check before it is created. Runs on the hub; tokens and keys stay encrypted there and never appear in logs.'
      : 'Pick a section on the left. Tokens and keys stay encrypted on the hub and never appear in logs.',
    actions: [h('a', { class: 'btn ghost', href: cur ? '#/sync/' + cur.id : '#/sync' }, icon('left'), cur ? 'Back to sync' : 'All syncs')] }),
  h('div', { class: 'ed' }, h('aside', { class: 'ed-side' }, counts, rail), h('div', { class: 'ed-main' }, pane, savebar)));
  const m = /[?&]sec=([a-z]+)/.exec(location.hash);
  active = m && order().includes(m[1]) ? m[1] : null;
  draw();
}

// ---------- users: grouped by role, each with the ways they may sign in ----------
const ROLE_INFO = {
  admin: ['Admins', 'shield', 'Everything: projects, hooks, credentials, servers, users, settings. Root-equivalent.'],
  operator: ['Operators', 'rocket', 'Deploy, restart, roll back and cancel. Cannot change configuration.'],
  viewer: ['Viewers', 'eye', 'Read-only: dashboards, builds and logs.'],
};
const methodIcon = (id) => id === 'password' ? 'lock' : id === 'github' ? 'github' : id === 'google' ? 'google' : 'shield';
// one chip per allowed method: green when it works, yellow while it waits
// for its first sign-in (or a password)
// spSec: one numbered, titled section of a side panel form
function spSec(n, title, sub, ...content) {
  return h('section', { class: 'sp-sec' }, h('div', { class: 'sp-h' }, n ? h('span', { class: 'sp-n' }, n) : null, h('div', {}, h('b', {}, title), sub ? h('span', {}, sub) : null)),
    h('div', { class: 'sp-b' }, ...content));
}
function methodChips(sig) {
  const on = (sig || []).filter((m) => m.allowed);
  return h('div', { class: 'um-chips' }, on.length ? on.map((m) => h('span', { class: 'um-chip ' + (!m.configured ? 'bad' : m.ready ? 'ok' : 'wait'),
    title: !m.configured ? m.label + ' is not configured on this hub' : m.ready ? (m.id === 'password' ? 'Password set' : 'Linked') : (m.id === 'password' ? 'No password yet' : 'Links on the first sign-in') },
  icon(methodIcon(m.id)), m.label, m.ready ? icon('check') : h('i', {}, m.configured ? (m.id === 'password' ? 'no password' : 'not linked') : 'not configured'))) : h('span', { class: 'badc' }, 'no way to sign in'));
}
// the editor for one user's sign-in methods
function editMethods(u, done) {
  const me = u.id === boot.user.id;
  const sig = u.signIn || [];
  const on = new Set(sig.filter((m) => m.allowed).map((m) => m.id));
  const pw = h('input', { class: 'inp', type: 'password', autocomplete: 'new-password', placeholder: '10+ characters' });
  const hasPw = (sig.find((m) => m.id === 'password') || {}).ready;
  const body = h('div', { class: 'stack' });
  const draw = () => {
    clear(body).append(
      me ? h('div', { class: 'callout' }, icon('alert'), h('div', {}, h('b', {}, 'This is your account. '), 'Turning off the way you signed in now signs this browser out. Dockup refuses a change that leaves no admin able to sign in.')) : null,
      spSec(1, 'Ways to sign in', 'Choose every way this person may sign in. At least one.', h('div', { class: 'um-methods' }, sig.filter((m) => m.configured || on.has(m.id)).map((m) => {
        const checked = on.has(m.id);
        const st = m.id === 'password' ? (m.ready ? 'Password set' : 'No password yet: set one below') : m.ready ? 'Linked' : 'Links on the first sign-in with ' + (u.email || 'their email') + ', or from their Account page';
        return h('div', { class: 'um-m' + (checked ? ' on' : '') },
          h('label', { class: 'um-m-l' }, h('input', { type: 'checkbox', checked, onchange: (e) => { if (e.target.checked) on.add(m.id); else on.delete(m.id); draw(); } }),
            h('span', { class: 'um-m-ic' }, icon(methodIcon(m.id))), h('span', { class: 'grow' }, h('b', {}, m.label), h('span', {}, checked ? st : 'Off'))),
          m.id !== 'password' && m.ready ? h('button', { type: 'button', class: 'btn xs ghost', title: 'Forget the linked ' + m.label + ' account; the next sign-in links again', onclick: async () => {
            if (!(await confirmDialog('Unlink ' + m.label + ' from ' + (u.name || u.login) + '?', 'Their ' + m.label + ' sessions end. If ' + m.label + ' stays on, their next ' + m.label + ' sign-in links again.', { ok: 'Unlink' }))) return;
            try { await api('PUT', '/api/users/' + u.id, { unlink: m.id }); toast(m.label + ' unlinked'); done(); } catch (e) { fail(e); }
          } }, 'Unlink') : null);
      }))),
      on.has('password') ? spSec(2, 'Password', hasPw ? 'Leave empty to keep it. A new one signs them out everywhere.' : 'They need one to sign in with a password.',
        h('label', { class: 'f' }, hasPw ? 'New password (optional)' : 'Password (10+ characters)', pw)) : null,
      [...on].some((x) => x !== 'password') && !u.email ? h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, 'This account has no email, so a provider cannot link on first sign-in. They can still link it from their Account page after signing in with a password.')) : null,
      h('div', { class: 'hint' }, 'A provider links on the person\'s first sign-in with a verified email that matches the account, or when they press Link on their Account page while signed in.'));
  };
  draw();
  modal({ title: 'Sign-in methods for ' + (u.name || u.login), sub: u.email || u.login, side: true, body,
    actions: [{ label: 'Cancel', run: () => true }, { label: 'Save', kind: 'primary', run: async () => {
      const b = { methods: [...on] };
      if (on.has('password') && pw.value) b.password = pw.value;
      await api('PUT', '/api/users/' + u.id, b); toast('Sign-in methods saved'); done();
    } }] });
}
// an admin turns off someone's authenticator app or removes their passkeys
function resetSecurity(u) {
  const pick = { totp: !!u.totp, passkeys: false };
  const row = (k, label, sub) => h('label', { class: 'um-m' + (pick[k] ? ' on' : '') }, h('span', { class: 'um-m-l' },
    h('input', { type: 'checkbox', checked: pick[k], onchange: (e) => { pick[k] = e.target.checked; e.target.closest('.um-m').classList.toggle('on', pick[k]); } }),
    h('span', { class: 'grow' }, h('b', {}, label), h('span', {}, sub))));
  modal({ title: 'Reset two-step sign-in for ' + (u.name || u.login), sub: 'Use this when they lost the phone or key. They can set it up again from their Account page.',
    body: h('div', { class: 'um-methods' },
      u.totp ? row('totp', 'Turn off the authenticator app', 'Their next sign-in asks for no code') : null,
      u.passkeys ? row('passkeys', 'Remove ' + (u.passkeys === 1 ? 'their passkey' : 'all ' + u.passkeys + ' passkeys'), 'Sessions signed in with a passkey end now') : null),
    actions: [{ label: 'Cancel', run: () => true }, { label: 'Reset', kind: 'danger solid', run: async () => {
      if (!pick.totp && !pick.passkeys) throw new Error('Choose what to reset');
      await api('POST', '/api/users/' + u.id + '/security', pick); toast('Two-step sign-in reset for ' + (u.name || u.login)); route();
      return true;
    } }] });
}
// Project access: all projects with one role, or chosen servers and projects
// with a role on each. A server role covers every project on that server,
// including ones added later; where both apply, the higher role counts.
// st is { limited, role, access: Map(projectId -> role), servers: Map(serverId
// -> role) }; the editor changes it in place and calls changed() after each change.
function accessEditor(st, projects, servers, changed) {
  const body = h('div', { class: 'stack' });
  let q = '';
  const roleSel = (cur, on, label, set) => h('select', { class: 'inp sm ua-role', disabled: !on, 'aria-label': label, onchange: (e) => { set(e.target.value); changed(); } },
    ['viewer', 'operator', 'admin'].map((r) => h('option', { value: r, selected: (cur || 'viewer') === r }, ROLE_NAME[r])));
  const svName = (id) => (servers.find((s) => s.id === id) || {}).name || 'its server';
  const draw = () => {
    const opt = (lim, ic, title, sub) => h('button', { type: 'button', class: 'um-role' + (st.limited === lim ? ' on' : ''), onclick: () => { st.limited = lim; draw(); changed(); } },
      icon(ic), h('b', {}, title), h('span', {}, sub));
    const parts = [h('div', { class: 'um-roles' },
      opt(false, 'projects', 'All projects', 'One role on every project, now and later'),
      opt(true, 'lock', 'Selected servers and projects', 'Only what you pick: whole servers, single projects, or both'))];
    if (!st.limited) {
      parts.push(h('div', { class: 'f' }, 'Role on every project', h('div', { class: 'um-roles' }, ['viewer', 'operator', 'admin'].map((r) => h('button', { type: 'button', class: 'um-role ' + r + (st.role === r ? ' on' : ''), onclick: () => { st.role = r; draw(); changed(); } },
        icon(ROLE_INFO[r][1]), h('b', {}, ROLE_INFO[r][0].replace(/s$/, '')), h('span', {}, ROLE_INFO[r][2]))))));
    } else {
      // servers: a role on every project there
      const sList = h('div', { class: 'um-methods ua-list ua-servers' });
      const fillServers = () => {
        clear(sList);
        if (!servers.length) sList.append(h('div', { class: 'hint' }, 'There are no servers yet.'));
        servers.forEach((sv) => {
          const on = st.servers.has(sv.id);
          const sel = roleSel(st.servers.get(sv.id), on, 'Role on every project of ' + sv.name, (v) => { st.servers.set(sv.id, v); fillProjects(); });
          const n = projects.filter((p) => p.serverId === sv.id).length;
          sList.append(h('div', { class: 'um-m' + (on ? ' on' : '') },
            h('label', { class: 'um-m-l' }, h('input', { type: 'checkbox', checked: on, onchange: (e) => { if (e.target.checked) st.servers.set(sv.id, sel.value || 'viewer'); else st.servers.delete(sv.id); fillServers(); fillProjects(); changed(); } }),
              h('span', { class: 'grow ua-name' }, h('b', { title: sv.name }, sv.name), h('span', {}, (n === 1 ? '1 project' : n + ' projects') + ' now, and any added later'))),
            sel));
        });
      };
      // single projects
      const pList = h('div', { class: 'um-methods ua-list' });
      const fillProjects = () => {
        clear(pList);
        const shown = projects.filter((p) => !q || (p.name + ' ' + (p.folder || '') + ' ' + (p.server || '')).toLowerCase().includes(q));
        if (!projects.length) pList.append(h('div', { class: 'hint' }, 'There are no projects yet.'));
        else if (!shown.length) pList.append(h('div', { class: 'hint' }, 'No project matches.'));
        shown.forEach((p) => {
          const on = st.access.has(p.id);
          const via = st.servers.get(p.serverId);
          const sel = roleSel(st.access.get(p.id), on, 'Role on ' + p.name, (v) => { st.access.set(p.id, v); fillProjects(); });
          const where = [p.folder, p.server || svName(p.serverId)].filter(Boolean).join(' · ');
          const note = via ? (on && RANK[st.access.get(p.id)] > RANK[via] ? ROLE_NAME[st.access.get(p.id)] + ' here, above the server\'s ' + ROLE_NAME[via].toLowerCase()
            : ROLE_NAME[via] + ' through ' + svName(p.serverId)) : where;
          pList.append(h('div', { class: 'um-m' + (on || via ? ' on' : '') + (via && !on ? ' ua-via' : '') },
            h('label', { class: 'um-m-l' }, h('input', { type: 'checkbox', checked: on, onchange: (e) => { if (e.target.checked) st.access.set(p.id, sel.value || 'viewer'); else st.access.delete(p.id); fillProjects(); changed(); } }),
              h('span', { class: 'grow ua-name' }, h('b', { title: p.name }, p.name), h('span', { title: note }, note))),
            sel));
        });
      };
      fillServers(); fillProjects();
      parts.push(h('div', { class: 'f' }, 'Servers', h('span', { class: 'hint' }, 'A role on every project of the server, including projects added there later.'), sList),
        h('div', { class: 'f' }, 'Projects', h('span', { class: 'hint' }, 'A role on single projects. Where a server role also applies, the higher role counts.'),
          projects.length > 6 ? h('input', { class: 'inp', type: 'search', placeholder: 'Find a project', value: q, oninput: (e) => { q = e.target.value.trim().toLowerCase(); fillProjects(); } }) : null,
          pList),
        h('div', { class: 'hint' }, 'They see and act only on these servers and projects, and never users, settings, credentials, backups or new projects. An admin of a project can change its commands, so they can run commands on its server.'));
    }
    clear(body).append(...parts);
  };
  draw();
  return body;
}
// the body the users API takes for st
function accessBody(st) {
  if (!st.limited) return { limited: false, role: st.role };
  if (!st.access.size && !st.servers.size) throw new Error('Pick at least one server or project, or give access to all projects');
  return { limited: true, access: [...st.access].map(([project, role]) => ({ project, role })), servers: [...st.servers].map(([server, role]) => ({ server, role })) };
}
const accessState = (u) => ({ limited: !!(u && u.limited), role: u && !u.limited ? u.role : 'viewer',
  access: new Map(((u && u.access) || []).map((a) => [a.project, a.role])), servers: new Map(((u && u.servers) || []).map((g) => [g.server, g.role])) });
function editAccess(u, projects, servers, done) {
  const st = accessState(u);
  modal({ title: 'Access for ' + (u.name || u.login), sub: u.email || u.login, side: true,
    body: spSec(0, 'What they can use', 'Choose which servers and projects this person may use, and their role on each.', accessEditor(st, projects, servers, () => {})),
    actions: [{ label: 'Cancel', run: () => true }, { label: 'Save', kind: 'primary', run: async () => {
      await api('PUT', '/api/users/' + u.id, accessBody(st)); toast('Access saved'); done();
    } }] });
}
// chips naming a limited account's servers, projects and roles
function accessChips(u, byId, svById) {
  const chips = [];
  (u.servers || []).forEach((g) => { const sv = svById[g.server]; if (sv) chips.push(h('span', { class: 'um-chip ua-chip', title: ROLE_NAME[g.role] + ' on every project of ' + sv.name },
    icon('server'), h('span', { class: 'ua-chip-t' }, sv.name), h('i', {}, g.role))); });
  (u.access || []).forEach((a) => { const p = byId[a.project]; if (p) chips.push(h('span', { class: 'um-chip ua-chip', title: ROLE_NAME[a.role] + ' on ' + p.name },
    icon(ROLE_INFO[a.role][1]), h('span', { class: 'ua-chip-t' }, p.name), h('i', {}, a.role))); });
  const more = chips.length > 6 ? chips.length - 6 : 0;
  return h('div', { class: 'um-chips' }, chips.length ? chips.slice(0, 6) : h('span', { class: 'badc' }, 'nothing picked'),
    more ? h('span', { class: 'um-chip' }, '+' + more + ' more') : null);
}
let usersClosed = new Set();
async function pageUsers() {
  const main = shell('users'); if (adminOnly(main)) return;
  const [users, projects, servers] = await Promise.all([api('GET', '/api/users').catch((e) => { fail(e); return []; }), api('GET', '/api/projects').catch(() => []), api('GET', '/api/servers').catch(() => [])]);
  projects.sort((a, b) => a.name.localeCompare(b.name));
  servers.sort((a, b) => (b.local - a.local) || a.name.localeCompare(b.name));
  const byId = Object.fromEntries(projects.map((p) => [p.id, p]));
  const svById = Object.fromEntries(servers.map((sv) => [sv.id, sv]));
  const methods = [{ id: 'password', label: 'Password' }].concat(boot.providers.map((p) => ({ id: p.id, label: p.name })));
  const invite = () => {
    const f = { login: '', name: '', email: '', role: 'viewer', password: '' };
    const st = accessState(null);
    const accessEl = accessEditor(st, projects, servers, () => {});
    const on = new Set([boot.providers.length ? boot.providers[0].id : 'password']);
    const body = h('div', { class: 'stack' });
    const field = (k, label, attrs) => h('label', { class: 'f' }, label, h('input', Object.assign({ class: 'inp', value: f[k], oninput: (e) => { f[k] = e.target.value; } }, attrs || {})));
    const draw = () => {
      clear(body).append(
        spSec(1, 'Who they are', 'Shown in the top bar, the audit trail and build logs.',
          h('div', { class: 'fgrid' }, field('name', 'Display name', { placeholder: 'Alex Kim' }), field('email', 'Email' + ([...on].some((x) => x !== 'password') ? ' (required)' : ''), { type: 'email', placeholder: 'alex@company.com' }))),
        spSec(2, 'How they sign in', 'Pick every way they may sign in. At least one.',
          h('div', { class: 'um-roles' }, methods.map((m) => h('button', { type: 'button', class: 'um-role' + (on.has(m.id) ? ' on' : ''), onclick: () => { if (on.has(m.id)) on.delete(m.id); else on.add(m.id); draw(); } },
            icon(methodIcon(m.id)), h('b', {}, m.label), h('span', {}, m.id === 'password' ? 'Username and password you set now' : 'Links on their first ' + m.label + ' sign-in')))),
          on.has('password') ? h('div', { class: 'fgrid' }, field('login', 'Username', { autocomplete: 'off' }), field('password', 'Initial password (10+)', { type: 'password', autocomplete: 'new-password' })) : null,
          !boot.providers.length ? h('div', { class: 'hint' }, 'No SSO provider is configured, so only password sign-in is available. Add one in System Settings.') : null),
        spSec(3, 'What they can use', 'All projects with one role, or chosen servers and projects with a role on each.', accessEl));
    };
    draw();
    modal({ title: 'Add user', sub: 'Three short steps. You can change all of it later.', side: true, body, actions: [{ label: 'Cancel', run: () => true }, { label: 'Add user', kind: 'primary', run: async () => {
      if (!on.size) throw new Error('Choose at least one way to sign in');
      const acc = accessBody(st);
      await api('POST', '/api/users', Object.assign({ login: f.login.trim(), name: f.name.trim(), email: f.email.trim(), role: acc.role || 'viewer', password: f.password, methods: [...on] }, acc));
      toast('User added'); route();
    } }] });
  };
  const pending = users.filter((u) => u.invited);
  const limited = users.filter((u) => u.limited && !u.invited);
  const noWay = users.filter((u) => !(u.signIn || []).some((m) => m.allowed && m.configured));
  const needs2 = (u) => !u.invited && (topRole(u) === 'admin' || topRole(u) === 'operator') && !u.totp && !u.passkeys;
  const no2 = users.filter(needs2);
  const priv = users.filter((u) => !u.invited && (topRole(u) === 'admin' || topRole(u) === 'operator'));
  const full = (r) => users.filter((u) => u.role === r && !u.limited && !u.invited).length;
  // tiles, in the same style as every other page
  const tiles = h('div', { class: 'grid g4' },
    kpi({ ic: 'users', label: 'People', value: users.length, foot: full('admin') + ' admin · ' + full('operator') + ' operator · ' + full('viewer') + ' viewer' + (limited.length ? ' · ' + limited.length + ' limited' : '') }),
    kpi({ tone: no2.length ? 'bad' : 'ok', ic: 'shield', label: '2-step sign-in', value: (priv.length - no2.length) + ' / ' + priv.length,
      foot: no2.length ? no2.length + ' admin or operator without it' : priv.length ? 'Every admin and operator has it' : 'No admins or operators yet' }),
    kpi({ tone: pending.length ? 'warn' : 'ok', ic: 'mail', label: 'Waiting for first sign-in', value: pending.length, foot: pending.length ? 'Invites not used yet' : 'Everyone has signed in' }),
    kpi({ tone: noWay.length ? 'bad' : 'ok', ic: 'lock', label: 'No working sign-in', value: noWay.length, foot: noWay.length ? noWay.map((u) => u.name || u.login).slice(0, 2).join(', ') : 'Everyone has a way in' }));
  // the three roles, side by side, in plain words
  const ROLE_CAN = {
    admin: ['Everything operators can do', 'Change projects, hooks and credentials', 'Manage servers, users and settings'],
    operator: ['Deploy, restart and roll back', 'Cancel running builds', 'Cannot change configuration'],
    viewer: ['See dashboards, builds and logs', 'Cannot start or stop anything', 'Good for stakeholders and on-call readers'],
  };
  const roles = h('div', { class: 'card um-roleguide' },
    ['viewer', 'operator', 'admin'].map((r) => h('div', { class: 'um-rg r-' + r },
      h('div', { class: 'um-rg-h' }, h('span', { class: 'um-rg-ic' }, icon(ROLE_INFO[r][1])), h('div', {}, h('b', {}, ROLE_NAME[r]), h('span', {}, full(r) + ' with every project'))),
      h('ul', {}, ROLE_CAN[r].map((t) => h('li', {}, icon('check'), t))))),
    h('div', { class: 'um-rg um-rg-lim' }, h('div', { class: 'um-rg-h' }, h('span', { class: 'um-rg-ic' }, icon('lock')), h('div', {}, h('b', {}, 'Limited'), h('span', {}, limited.length + ' with selected access'))),
      h('p', {}, 'A role on chosen servers or projects only. They never see users, settings, credentials or backups.')));
  // the people table: search, a filter, and one row per person
  let q = '', show = 'all';
  const FILTERS = [['all', 'Everyone'], ['admin', 'Admins'], ['operator', 'Operators'], ['viewer', 'Viewers'], ['limited', 'Limited'], ['pending', 'Waiting']];
  const match = (u) => (show === 'all' || (show === 'pending' ? u.invited : show === 'limited' ? u.limited && !u.invited : !u.limited && !u.invited && u.role === show)) &&
    (!q || ((u.name || '') + ' ' + u.login + ' ' + (u.email || '')).toLowerCase().includes(q));
  const setRole = async (u, r) => {
    if (r === u.role) return;
    try { await api('PUT', '/api/users/' + u.id, { role: r }); toast((u.name || u.login) + ' is now ' + ROLE_NAME[r].toLowerCase()); route(); } catch (x) { fail(x); }
  };
  const resetPw = (u) => {
    const pw = h('input', { class: 'inp', type: 'password', autocomplete: 'new-password' });
    modal({ title: 'Reset password for ' + (u.name || u.login), sub: 'All of their sessions are signed out.', body: h('label', { class: 'f' }, 'New password (10+ chars)', pw),
      actions: [{ label: 'Cancel', run: () => true }, { label: 'Reset password', kind: 'primary', run: async () => { await api('PUT', '/api/users/' + u.id, { password: pw.value }); toast('Password reset'); route(); } }] });
  };
  const remove = async (u) => {
    if (!(await confirmDialog('Remove ' + (u.name || u.login) + '?', 'Their sessions and API tokens are revoked immediately.', { danger: true, ok: 'Remove user' }))) return;
    try { await api('DELETE', '/api/users/' + u.id); toast('User removed'); route(); } catch (e) { fail(e); }
  };
  const accessCell = (u) => {
    if (!u.limited) return h('div', { class: 'um-cell' }, h('b', {}, 'All projects'), h('span', {}, 'Now and any added later'));
    const sv = (u.servers || []).map((g) => [svById[g.server], g.role]).filter((x) => x[0]);
    const pr = (u.access || []).map((a) => [byId[a.project], a.role]).filter((x) => x[0]);
    const names = sv.map(([s, r]) => s.name + ' (' + ROLE_NAME[r].toLowerCase() + ')').concat(pr.map(([p, r]) => p.name + ' (' + ROLE_NAME[r].toLowerCase() + ')'));
    return h('div', { class: 'um-cell', title: names.join('\n') || 'Nothing picked' },
      h('b', {}, [sv.length ? countOf(sv.length, 'server') : '', pr.length ? countOf(pr.length, 'project') : ''].filter(Boolean).join(', ') || 'Nothing picked'),
      h('span', { class: 'ellip' }, names.slice(0, 2).join(', ') + (names.length > 2 ? ' +' + (names.length - 2) : '')));
  };
  const signCell = (u) => {
    const on = (u.signIn || []).filter((m) => m.allowed);
    const two = [u.passkeys ? countOf(u.passkeys, 'passkey') : '', u.totp ? 'Authenticator' : ''].filter(Boolean);
    return h('div', { class: 'um-cell' },
      h('div', { class: 'um-ways' }, on.length ? on.map((m) => h('span', { class: 'um-way ' + (!m.configured ? 'bad' : m.ready ? 'ok' : 'wait'),
        title: !m.configured ? m.label + ' is not configured on this hub' : m.ready ? (m.id === 'password' ? 'Password set' : 'Linked') : (m.id === 'password' ? 'No password yet' : 'Links on the first sign-in') },
        icon(methodIcon(m.id)), m.label, m.ready && m.configured ? null : h('em', {}, !m.configured ? 'not set up' : m.id === 'password' ? 'no password' : 'not linked'))) : h('span', { class: 'um-way bad' }, icon('alert'), 'No way to sign in')),
      needs2(u) ? h('span', { class: 'um-2 bad' }, icon('alert'), 'No 2-step: a password alone signs in') : two.length ? h('span', { class: 'um-2' }, icon('shield'), two.join(' · ')) : null);
  };
  const roleCell = (u, me) => {
    if (u.invited) return h('div', { class: 'um-cell' }, h('b', {}, u.limited ? 'Limited' : ROLE_NAME[u.role]), h('span', {}, 'Waiting for first sign-in'));
    if (u.limited) return h('div', { class: 'um-cell' }, h('b', {}, 'Limited'), h('span', {}, 'Highest role: ' + ROLE_NAME[topRole(u)].toLowerCase()));
    if (me) return h('div', { class: 'um-cell' }, h('b', {}, ROLE_NAME[u.role]), h('span', {}, 'You cannot change your own role'));
    return h('div', { class: 'um-seg', role: 'radiogroup', 'aria-label': 'Role for ' + (u.name || u.login) }, ['viewer', 'operator', 'admin'].map((r) =>
      h('button', { type: 'button', role: 'radio', 'aria-checked': r === u.role ? 'true' : 'false', class: r === u.role ? 'on' : '', title: ROLE_INFO[r][2], onclick: () => setRole(u, r) }, ROLE_NAME[r])));
  };
  const row = (u) => {
    const me = u.id === boot.user.id;
    const pwOn = (u.signIn || []).find((m) => m.id === 'password' && m.allowed);
    const av = h('span', { class: 'avatar um-av ' + topRole(u) }); av.append(avatarFace(u, av));
    return h('tr', { class: me ? 'um-me' : null },
      h('td', {}, h('div', { class: 'um-person' }, av, h('div', { class: 'um-cell' }, h('b', { class: 'ellip' }, u.name || u.login, me ? h('span', { class: 'um-you-t' }, ' · you') : null), h('span', { class: 'ellip' }, u.email || u.login)))),
      h('td', {}, roleCell(u, me)),
      h('td', {}, accessCell(u)),
      h('td', {}, signCell(u)),
      h('td', { class: 'm mute um-last' }, u.invited ? 'invited' : isZero(u.lastLogin) ? 'never' : ago(u.lastLogin)),
      h('td', { class: 'num' }, h('button', { type: 'button', class: 'icon-btn', 'aria-label': 'Actions for ' + (u.name || u.login), onclick: (e) => menu(e.currentTarget, [
        { header: u.name || u.login },
        me ? null : { label: 'Edit access', icon: 'projects', run: () => editAccess(u, projects, servers, route) },
        { label: 'Sign-in methods', icon: 'shield', run: () => editMethods(u, route) },
        pwOn ? { label: 'Reset password', icon: 'lock', run: () => resetPw(u) } : null,
        u.totp || u.passkeys ? { label: 'Reset 2-step sign-in', icon: 'key', run: () => resetSecurity(u) } : null,
        me ? null : '-',
        me ? null : { label: 'Remove user', icon: 'trash', danger: true, run: () => remove(u) }]) }, icon('more'))));
  };
  const tbody = h('tbody');
  const countEl = h('span', { class: 'um-count' });
  const drawRows = () => {
    const order = (u) => (u.invited ? 0 : u.limited ? 4 : { admin: 1, operator: 2, viewer: 3 }[u.role] || 5);
    const list = users.filter(match).sort((a, b) => (a.id === boot.user.id ? -1 : b.id === boot.user.id ? 1 : 0) || order(a) - order(b) || (a.name || a.login).localeCompare(b.name || b.login));
    clear(tbody).append(...(list.length ? list.map(row) : [h('tr', {}, h('td', { colspan: '6' }, h('div', { class: 'faint um-none' }, 'Nobody matches.')))]));
    countEl.textContent = list.length === users.length ? users.length + (users.length === 1 ? ' person' : ' people') : list.length + ' of ' + users.length;
  };
  const seg = h('div', { class: 'um-filter', role: 'tablist' });
  const drawSeg = () => clear(seg).append(...FILTERS.map(([k, l]) => {
    const n = users.filter((u) => k === 'all' || (k === 'pending' ? u.invited : k === 'limited' ? u.limited && !u.invited : !u.limited && !u.invited && u.role === k)).length;
    return k !== 'all' && !n ? null : h('button', { type: 'button', role: 'tab', class: show === k ? 'on' : '', 'aria-selected': show === k ? 'true' : 'false', onclick: () => { show = k; drawSeg(); drawRows(); } }, l, h('i', {}, n));
  }).filter(Boolean));
  drawSeg(); drawRows();
  const people = h('div', { class: 'card um-people' },
    h('div', { class: 'card-h um-tools' }, h('div', {}, h('h2', {}, icon('users'), 'People'), countEl),
      h('div', { class: 'um-tools-r' }, seg, h('input', { class: 'inp sm', type: 'search', placeholder: 'Find by name or email', 'aria-label': 'Find a person', oninput: (e) => { q = e.target.value.trim().toLowerCase(); drawRows(); } }))),
    h('div', { class: 'acc-tbl' }, h('table', { class: 'um-table' },
      h('thead', {}, h('tr', {}, h('th', {}, 'Person'), h('th', {}, 'Role'), h('th', {}, 'Access'), h('th', {}, 'Signs in with'), h('th', {}, 'Last sign-in'), h('th', { class: 'num' }, ''))),
      tbody)));
  main.append(pageHeader([{ label: 'admin' }, { label: 'users' }], 'Users & Roles', { sub: 'Who can do what, and every way each person may sign in.',
    actions: [h('button', { class: 'btn primary', type: 'button', onclick: invite }, icon('plus'), 'Add user')] }),
  tiles,
  no2.length ? h('div', { class: 'callout' }, icon('shield'), h('div', {},
    h('b', {}, no2.length === 1 ? '1 admin or operator has no 2-step sign-in: ' : no2.length + ' admins and operators have no 2-step sign-in: '),
    no2.map((u) => u.name || u.login).join(', ') + '. A stolen password, or a reset code alone, is enough to sign in as them. They see a reminder every day until they add an authenticator app or a passkey under Account & Security.')) : null,
  people, roles);
}

async function githubCard() {
  let g;
  try { g = await api('GET', '/api/github'); } catch (e) { return h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, 'GitHub App: ' + e.message)); }
  const body = h('div', { class: 'card-b stack' });
  githubCard.last = g;
  const card = h('div', { class: 'card', id: 'github-app-card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('git'), 'GitHub App'),
    h('div', { class: 'sub' }, 'Repository access, push-to-deploy and Sign in with GitHub, through one app that belongs to this Dockup.')),
    h('span', { class: 'badge ' + (g.connected ? 'ok' : 'mute') }, g.connected ? 'connected' : 'not connected')), body);
  const noHttps = g.https ? null : h('div', { class: 'callout' }, icon('alert'), h('div', {}, h('b', {}, 'Not on a public HTTPS address. '),
    'GitHub can only send push events and sign-in callbacks to the URL this hub is reached at. Set DOCKUP_URL=https://… first.'));
  if (!g.connected) {
    const org = h('input', { class: 'inp mono', placeholder: 'leave empty for your personal account', spellcheck: 'false' });
    const btn = h('button', { class: 'btn primary', type: 'button', onclick: async () => {
      btn.disabled = true;
      try {
        const m = await api('POST', '/api/github/manifest', { org: org.value.trim() });
        // GitHub's manifest flow is a form POST from the browser
        const form = h('form', { method: 'post', action: m.action, style: { display: 'none' } }, h('input', { type: 'hidden', name: 'manifest', value: m.manifest }));
        document.body.append(form); form.submit();
      } catch (e) { btn.disabled = false; fail(e); }
    } }, icon('git'), 'Create GitHub App');
    body.append(noHttps,
      h('div', { class: 'hint' }, 'Dockup asks GitHub to create a private app owned by you, with read-only access to code. You confirm it on GitHub, which sends its keys back to this hub only; they are stored encrypted and never leave it. Then you install the app on the repositories you deploy.'),
      h('label', { class: 'f', style: { maxWidth: '420px' } }, 'GitHub organization (optional)', org),
      h('div', {}, btn));
    return card;
  }
  const a = g.app;
  body.append(noHttps, g.error ? h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, g.error)) : null,
    h('div', { class: 'agent', style: { border: 0, padding: 0, background: 'none' } }, h('dl', { style: { maxWidth: '620px' } },
      h('dt', {}, 'App'), h('dd', {}, h('a', { href: a.htmlUrl }, a.name || a.slug)),
      h('dt', {}, 'Owner'), h('dd', {}, a.owner || '–'),
      h('dt', {}, 'Connected'), h('dd', {}, fmtDate(a.created) + (a.createdBy ? ' by ' + a.createdBy : '')),
      h('dt', {}, 'Sign in with GitHub'), h('dd', {}, g.envSignIn ? 'uses DOCKUP_GITHUB_CLIENT_ID' : 'enabled through the app'))),
    h('label', { class: 'f' }, 'Webhook (set on the app automatically)', h('div', { class: 'code-box' }, h('code', {}, g.webhookUrl), copyBtn(g.webhookUrl, 'Webhook URL'))),
    h('div', { class: 'tbl-wrap' }, g.installations.length ? h('table', {},
      h('thead', {}, h('tr', {}, h('th', {}, 'Installed on'), h('th', {}, 'Repositories'), h('th', {}, 'Projects'), h('th', { class: 'num' }, ''))),
      h('tbody', {}, g.installations.map((i) => h('tr', {},
        h('td', {}, h('b', {}, i.account), ' ', h('span', { class: 'hint' }, i.accountType === 'Organization' ? 'organization' : 'user'), i.suspended ? h('span', { class: 'badge warn', style: { marginLeft: '6px' } }, 'suspended') : null),
        h('td', { class: 'mute' }, i.selection === 'all' ? 'all repositories' : 'selected repositories'),
        h('td', { class: 'm' }, String(i.projects)),
        h('td', { class: 'num' }, h('a', { class: 'btn xs', href: i.htmlUrl }, 'Configure on GitHub'))))))
      : emptyState('git', 'Not installed yet', 'Install the app on the accounts and repositories you want to deploy from.')),
    h('div', { class: 'flex wrap' }, h('a', { class: 'btn primary', href: g.installUrl }, icon('plus'), 'Install on an account'),
      h('button', { class: 'btn danger', type: 'button', onclick: async () => {
        if (!(await confirmDialog('Disconnect the GitHub App?', 'Dockup forgets the app and its keys. Delete the app on GitHub too (its page opens), so the keys stop working there.', { danger: true, ok: 'Disconnect' }))) return;
        try { const r = await api('DELETE', '/api/github'); toast('GitHub App disconnected: delete it on GitHub as well'); if (r.htmlUrl) window.open(r.htmlUrl, '_blank', 'noopener'); route(); } catch (e) { fail(e); }
      } }, icon('power'), 'Disconnect')));
  return card;
}

const fmtSize = (n) => n >= 1 << 30 ? (n / (1 << 30)).toFixed(1) + ' GB' : n >= 1 << 20 ? (n / (1 << 20)).toFixed(1) + ' MB' : Math.max(1, Math.round(n / 1024)) + ' KB';

// What a backup collected from each server: files, and what it had to skip.
function serverReports(servers) {
  const rows = (servers || []).filter((s) => s.count || s.error || (s.skipped || []).length || (s.missing || []).length);
  if (!rows.length) return null;
  return h('div', { class: 'stack', style: { gap: '6px' } }, rows.map((s) => h('div', { class: 'callout ' + (s.error ? '' : 'info') },
    icon(s.error ? 'alert' : 'server'),
    h('div', {}, h('b', {}, s.name), ': ', s.error ? s.error : s.count + ' file' + (s.count === 1 ? '' : 's') + ' (' + fmtSize(s.bytes || 0) + ')',
      (s.missing || []).length ? h('div', { class: 'hint' }, 'Not found on the server: ', (s.missing || []).join(', ')) : null,
      (s.skipped || []).length ? h('div', { class: 'hint' }, 'Skipped: ', (s.skipped || []).join('; ')) : null))));
}

function backupBody(bk) {
  const out = h('div', { class: 'stack' });
  const hist = h('input', { type: 'checkbox', checked: true });
  const files = h('input', { type: 'checkbox', checked: true });
  const logs = h('input', { type: 'checkbox' });
  const pass = h('input', { class: 'inp', type: 'password', autocomplete: 'new-password', minlength: String(bk.minPassphrase) });
  const pass2 = h('input', { class: 'inp', type: 'password', autocomplete: 'new-password' });
  const conf = bk.confirm ? h('input', { class: 'inp' + (bk.confirm === 'code' ? ' mono' : ''), type: bk.confirm === 'code' ? 'text' : 'password',
    inputmode: bk.confirm === 'code' ? 'numeric' : null, autocomplete: bk.confirm === 'code' ? 'one-time-code' : 'current-password', placeholder: bk.confirm === 'code' ? '123456' : '' }) : null;
  const err = h('div', { class: 'err' });
  const result = h('div', {});
  const agents = bk.servers.filter((s) => !s.local && s.paths);
  const offline = agents.filter((s) => !s.online);
  const btn = h('button', { class: 'btn primary', type: 'button', onclick: async () => {
    err.textContent = '';
    if (pass.value.length < bk.minPassphrase) { err.textContent = 'Use a passphrase of at least ' + bk.minPassphrase + ' characters'; return; }
    if (pass.value !== pass2.value) { err.textContent = 'The passphrases do not match'; return; }
    if (conf && !conf.value.trim()) { err.textContent = bk.confirm === 'code' ? 'Enter the code from your authenticator app' : 'Enter your password'; return; }
    busy(btn, true, files.checked && agents.length ? 'Collecting files from servers…' : 'Making the backup…');
    try {
      const r = await api('POST', '/api/backup', { passphrase: pass.value, history: hist.checked, logs: logs.checked, serverFiles: files.checked, confirm: conf ? conf.value.trim() : '' });
      pass.value = ''; pass2.value = ''; if (conf) conf.value = '';
      clear(result).append(h('div', { class: 'callout info' }, icon('check'), h('div', { class: 'grow' }, h('b', {}, r.name), ' · ', fmtSize(r.size),
        h('div', { class: 'hint' }, 'The download stays here for 15 minutes. Keep the passphrase with it: without it the file cannot be opened.'))),
      h('div', {}, h('a', { class: 'btn primary', href: '/api/backup/file/' + r.id, download: r.name }, icon('download'), 'Download backup')),
      serverReports(r.servers));
      bk.backups = [{ time: new Date().toISOString(), by: boot.user.login, name: r.name, size: r.size }].concat(bk.backups || []);
      drawList();
    } catch (x) { err.textContent = x.message; } finally { busy(btn, false); }
  } }, icon('download'), 'Make backup');
  const list = h('div', {});
  const drawList = () => {
    clear(list);
    if (!(bk.backups || []).length) return;
    list.append(h('div', { class: 'tbl-wrap' }, h('table', {}, h('thead', {}, h('tr', {}, h('th', {}, 'Backup'), h('th', {}, 'Size'), h('th', {}, 'By'), h('th', {}, 'When'))),
      h('tbody', {}, bk.backups.map((b) => h('tr', {}, h('td', { class: 'm' }, b.name), h('td', {}, fmtSize(b.size)), h('td', {}, b.by), h('td', { title: fmtDate(b.time) }, ago(b.time))))))));
  };
  drawList();
  out.append(
    h('div', { class: 'hint' }, 'A backup holds every project, server, credential, user (with their passwords, authenticator apps and passkeys), setting and custom icon, encrypted as a whole with the passphrase you choose. Restore it on a fresh hub from its first-run screen. Your apps\' own volumes and databases are not part of it.'),
    h('label', { class: 'check' }, hist, h('div', {}, h('b', {}, 'Build history and audit log'), h('span', { class: 'hint' }, 'Build records, so history and rollbacks look as they did. History database now ' + fmtSize(bk.sizes.history || 0) + '.'))),
    h('label', { class: 'check' }, files, h('div', {}, h('b', {}, 'Server files'), h('span', { class: 'hint' }, 'Env files, required files and path-mode compose folders your projects use on each server. Folders over 200 MB and .git folders are skipped.' +
      (offline.length ? ' Offline now, so not collected: ' + offline.map((s) => s.name).join(', ') + '.' : '')))),
    h('label', { class: 'check' }, logs, h('div', {}, h('b', {}, 'Console logs'), h('span', { class: 'hint' }, 'The full output of every kept build: ' + fmtSize(bk.sizes.logs) + '.'))),
    h('div', { class: 'fgrid' }, h('label', { class: 'f' }, 'Passphrase', pass, h('span', { class: 'hint' }, 'At least ' + bk.minPassphrase + ' characters.')), h('label', { class: 'f' }, 'Same passphrase again', pass2)),
    conf ? h('label', { class: 'f' }, bk.confirm === 'code' ? 'Code from your authenticator app' : 'Your password', conf, h('span', { class: 'hint' }, 'A backup holds every secret of this hub, so Dockup asks you to confirm it is you.')) : null,
    err, h('div', {}, btn), result, list);
  return [out, moveCard(bk)];
}

// Moving this hub to another server, step by step.
function moveCard(bk) {
  const inst = bk.instance;
  const card = h('div', { class: 'stack', style: { marginTop: '18px', paddingTop: '16px', borderTop: '1px solid var(--line)' } }, h('b', {}, 'Move this hub to another server'));
  const reload = async () => { boot = await api('GET', '/api/boot'); route(); };
  if (inst.paused && (inst.pausedWhy === 'copied' || inst.pausedWhy === 'restored')) {
    card.append(h('div', { class: 'callout' }, icon('alert'), h('div', { class: 'grow' }, 'This hub was moved' + (inst.movedFrom ? ' from ' + inst.movedFrom : '') + '. Scheduled and webhook builds are paused until you finish the move.')),
      h('div', {}, h('a', { class: 'btn primary', href: '#/move' }, icon('check'), 'Finish move')));
    return card;
  }
  if (inst.movedTo) {
    card.append(h('div', { class: 'callout info' }, icon('check'), h('div', { class: 'grow' }, 'Agents were sent to ', h('b', {}, inst.movedTo),
      '. Agents that were offline follow when they next connect here, so keep this hub running until every agent shows online on the new one. Builds can no longer start here.')),
    h('div', {}, h('a', { class: 'btn', href: inst.movedTo + '/#/servers', target: '_blank', rel: 'noopener' }, icon('external'), 'Open the new hub')));
    return card;
  }
  if (inst.pausedWhy !== 'moving') {
    card.append(h('div', { class: 'hint' }, 'Dockup pauses scheduled and webhook builds here, you make a backup and restore it on the new server\'s first-run screen, then this hub sends every agent to the new address. Projects, servers, users and history come along; agents keep their tokens.'),
      h('div', {}, h('button', { class: 'btn', type: 'button', onclick: async () => {
        if (!(await confirmDialog('Move this hub?', 'Scheduled and webhook builds stop here now, so the old and the new hub never deploy at the same time. Manual deploys still work until the agents move. You can call the move off until then.', { ok: 'Start the move' }))) return;
        try { const r = await api('POST', '/api/move/start'); if (r.running) toast(r.running + ' build(s) still running: let them finish before you make the backup'); await reload(); } catch (x) { fail(x); }
      } }, icon('rocket'), 'Move this hub')));
    return card;
  }
  const url = h('input', { class: 'inp', placeholder: 'https://new-deploy.example.com', autocomplete: 'off' });
  const err = h('div', { class: 'err' });
  const go = h('button', { class: 'btn primary', type: 'button', onclick: async () => {
    err.textContent = '';
    busy(go, true, 'Checking the new hub…');
    try {
      const r = await api('POST', '/api/move/agents', { url: url.value.trim() });
      await alertDialog('Agents sent', r.sent + ' agent' + (r.sent === 1 ? '' : 's') + ' are switching to the new hub.' + ((r.offline || []).length ? ' Offline now, and following when they next connect here: ' + r.offline.join(', ') + '.' : ''), 'info');
      await reload();
    } catch (x) { err.textContent = x.message; } finally { busy(go, false); }
  } }, icon('send'), 'Point agents to the new hub');
  card.append(h('ol', { class: 'doc-list' },
    h('li', {}, 'Make a backup above, with server files on.'),
    h('li', {}, 'On the new server, start a fresh hub with the same compose file and choose Restore from backup on its first screen.'),
    h('li', {}, 'Enter the new hub\'s address below. Dockup checks that it is the restored copy, then sends every agent there.')),
  h('label', { class: 'f' }, 'New hub address', url), err,
  h('div', { class: 'flex' }, go, h('button', { class: 'btn ghost', type: 'button', onclick: async () => {
    try { await api('POST', '/api/move/cancel'); toast('Move called off: scheduled and webhook builds run again'); await reload(); } catch (x) { fail(x); }
  } }, 'Call off the move')));
  return card;
}

// Finish move: what to check on a hub that was copied or restored on a new
// server, before scheduled and webhook builds run again.
async function pageMove() {
  const main = shell('settings'); if (adminOnly(main)) return;
  let d;
  try { d = await api('GET', '/api/move'); } catch (e) { fail(e); return; }
  const inst = d.instance;
  main.append(pageHeader([{ label: 'admin' }, { label: 'settings', href: '#/settings?sec=backup' }, { label: 'finish move' }], 'Finish the move',
    { sub: inst.paused ? 'This hub ' + (inst.pausedWhy === 'restored' ? 'was restored from a backup' : 'was copied') + (inst.movedFrom ? ' of ' + inst.movedFrom : '') + '. Check these, then finish: scheduled and webhook builds stay paused until then.'
      : 'There is no move to finish on this hub.' }));
  if (!inst.paused || inst.pausedWhy === 'moving') { main.append(h('a', { class: 'btn', href: '#/settings?sec=backup' }, 'Back to Backup & move')); return; }
  const card = (title, ic, tone, body) => h('section', { class: 'card', style: { marginBottom: '14px' } }, h('div', { class: 'card-h' }, h('h3', {}, icon(ic), ' ', title),
    tone ? h('span', { class: 'badge ' + tone }, tone === 'ok' ? 'ready' : 'check') : null), h('div', { class: 'card-b stack' }, body));
  // agents
  const ag = d.agents || [];
  const off = ag.filter((a) => !a.online);
  main.append(card('Agents', 'server', off.length ? 'warn' : 'ok', ag.length ? [
    h('div', { class: 'tbl-wrap' }, h('table', {}, h('tbody', {}, ag.map((a) => h('tr', {}, h('td', {}, h('span', { class: 'dot sm ' + (a.online ? 'ok' : 'bad') }), ' ', a.name), h('td', { class: 'm' }, a.version || '–'), h('td', {}, a.online ? 'online here' : 'not connected yet')))))),
    off.length ? h('div', { class: 'hint' }, 'Agents switch on their own once the old hub sends them here (Point agents to the new hub, on the old hub). An agent that missed it can be pointed here by hand: ',
      h('code', {}, 'docker exec dockup-agent dockup agent set-hub ' + (d.url || location.origin)), ', then ', h('code', {}, 'docker restart dockup-agent'), '. Agents older than this release need DOCKUP_HUB changed instead.') : null]
    : h('div', { class: 'hint' }, 'This hub has no agents.')));
  // the hub's own server
  const lp = (d.local && d.local.projects) || [];
  const missing = lp.filter((p) => (p.missing || []).length);
  const redeploy = h('button', { class: 'btn primary', type: 'button', disabled: !lp.length, onclick: async () => {
    busy(redeploy, true, 'Queueing…');
    try { const r = await api('POST', '/api/servers/' + d.local.id + '/redeploy'); toast(r.queued + ' deploy' + (r.queued === 1 ? '' : 's') + ' queued'); } catch (x) { fail(x); } finally { busy(redeploy, false); }
  } }, icon('refresh'), 'Redeploy all ' + lp.length + ' project' + (lp.length === 1 ? '' : 's'));
  main.append(card('Projects on this server', 'box', missing.length ? 'warn' : lp.length ? null : 'ok', [
    h('div', { class: 'hint' }, lp.length ? 'Their stacks are not running here yet. Deploy them again to start them on this server; git projects are cloned on the first deploy.' : 'No project runs on the hub\'s own server.'),
    missing.length ? h('div', { class: 'callout' }, icon('alert'), h('div', {}, 'Files these projects use are not on this server yet: ', h('ul', { class: 'doc-list' },
      missing.map((p) => h('li', {}, h('b', {}, p.name), ': ', p.missing.join(', ')))), 'Copy them over, or take a new backup on the old hub with server files on.')) : null,
    lp.length ? h('div', {}, redeploy) : null]));
  // address
  if (d.urlChanged) {
    const a = d.address;
    const ghBtn = a.githubApp ? h('button', { class: 'btn sm', type: 'button', onclick: async () => {
      busy(ghBtn, true, 'Updating…');
      try { const r = await api('POST', '/api/move/github-hook'); toast('GitHub App webhook now goes to ' + r.url); } catch (x) { fail(x); } finally { busy(ghBtn, false); }
    } }, icon('git'), 'Update GitHub App webhook') : null;
    main.append(card('New address', 'globe', 'warn', [
      h('div', { class: 'hint' }, 'This hub runs at ', h('b', {}, d.url || '(no DOCKUP_URL)'), ' and the old one at ', h('b', {}, inst.oldUrl), '. These still point at the old address:'),
      h('ul', { class: 'doc-list' },
        (a.providers || []).length ? h('li', {}, 'Sign-in providers (', a.providers.join(', '), '): change the redirect URL at each provider to ', h('code', {}, a.callbackBase + '<provider>/callback'), '.') : null,
        a.githubApp ? h('li', {}, 'GitHub App: its webhook can be updated from here. Change its callback URL to ', h('code', {}, a.callbackBase + 'github/callback'), ' in the app\'s settings on GitHub.') : null,
        (a.webhooks || []).length ? h('li', {}, 'Project webhooks saved in other services (', a.webhooks.join(', '), '): they now start with ', h('code', {}, a.hookBase), '.') : null,
        (a.passkeyOnly || []).length ? h('li', {}, 'Passkeys only work on the address they were made for. These accounts sign in with passkeys only and need another way in first (an admin can reset their 2-step sign-in under Users & Roles): ', a.passkeyOnly.join(', '), '.')
          : h('li', {}, 'Passkeys only work on the address they were made for: people sign in another way once, then add a new passkey on their Account page.')),
      ghBtn ? h('div', {}, ghBtn) : null]));
  }
  main.append(card('Your apps\' data', 'container', null, h('div', { class: 'hint' }, 'Volumes, databases and uploads your stacks keep are not part of a Dockup backup. Move them with your usual tools before you redeploy, so the apps start with their data.')));
  const fin = h('button', { class: 'btn primary', type: 'button', onclick: async () => {
    if (!(await confirmDialog('Finish the move?', 'Scheduled builds and webhooks start running on this hub again. Make sure the old hub is stopped or its agents were sent here, so the two never deploy at the same time.', { ok: 'Finish move' }))) return;
    try { await api('POST', '/api/move/finish'); boot = await api('GET', '/api/boot'); toast('Move finished'); location.hash = '#/'; } catch (x) { fail(x); }
  } }, icon('check'), 'Finish move');
  main.append(h('div', { class: 'flex' }, fin));
}

async function pageSettings() {
  const main = shell('settings'); if (adminOnly(main)) return;
  const hq = new URLSearchParams(location.hash.split('?')[1] || '');
  if (hq.get('github_error')) toast(hq.get('github_error'), 'bad');
  else if (hq.get('github') === 'installed') toast('GitHub App installed: pick a repository when you create a project');
  const jump = hq.get('sec');
  let d, gcard, bk;
  try { [d, gcard, bk] = await Promise.all([api('GET', '/api/settings'), githubCard(), api('GET', '/api/backup')]); } catch (e) { fail(e); return; }
  const g = githubCard.last || {};
  const st = d.settings;
  const allow = h('textarea', { class: 'inp', rows: '4', placeholder: '@company.com\nalex@partner.io', spellcheck: 'false' });
  allow.value = (st.allowedEmail || []).join('\n');
  const signup = h('input', { type: 'checkbox', checked: st.allowSignup });
  const role = h('select', { class: 'inp' }, [['viewer', 'Viewer'], ['operator', 'Operator']].map(([v, l]) => h('option', { value: v, selected: st.defaultRole === v }, l)));
  const provs = [['github', 'GitHub', 'github', 'Through the GitHub App, or DOCKUP_GITHUB_CLIENT_ID / _SECRET'], ['google', 'Google Workspace', 'google', 'DOCKUP_GOOGLE_CLIENT_ID / _SECRET'], ['oidc', 'Corporate SSO (OIDC)', 'shield', 'DOCKUP_OIDC_ISSUER / _CLIENT_ID / _CLIENT_SECRET / _NAME']];
  // the body of the GitHub card, without its own frame
  const ghBody = gcard.querySelector('.card-b') || gcard;
  const items = [
    { id: 'github-app', title: 'GitHub App', icon: 'git', sub: 'Repository access, push-to-deploy and Sign in with GitHub, through one app that belongs to this Dockup.',
      state: () => g.connected ? (g.error ? 'warn' : 'done') : 'opt', stateText: () => g.connected ? (g.error ? 'error' : 'connected') : 'not connected',
      summary: () => g.connected ? ((g.app && (g.app.name || g.app.slug)) || 'connected') + ' · ' + (g.installations || []).length + ' installation' + ((g.installations || []).length === 1 ? '' : 's') : 'not connected', body: [ghBody] },
    { id: 'sso', title: 'Sign-in providers', icon: 'shield', sub: 'Configured with environment variables on the hub (restart after changes), or through the GitHub App. Which person may use which provider is set per user under Users & Roles.',
      state: () => d.providers.length ? (d.publicUrl ? 'done' : 'warn') : 'opt', stateText: () => d.providers.length + ' of 3 on',
      summary: () => d.providers.length ? provs.filter(([k]) => d.providers.includes(k)).map(([, l]) => l.split(' ')[0]).join(', ') : 'password only',
      body: [d.providers.length && !d.publicUrl ? h('div', { class: 'callout' }, icon('alert'), h('div', {}, 'DOCKUP_URL is not set: callback URLs are derived from the request Host header.')) : null,
        h('div', { class: 'pc-list' }, h('div', { class: 'pc-item ok' }, h('div', { class: 'ic' }, icon('lock')), h('div', { class: 'grow' }, h('b', {}, 'Password'), h('span', {}, 'Always available; turned on per user.'))),
          provs.map(([k, l, ic, envs]) => {
            const on = d.providers.includes(k);
            return h('div', { class: 'pc-item ' + (on ? 'ok' : '') }, h('div', { class: 'ic' }, icon(on ? 'check' : ic)),
              h('div', { class: 'grow', style: { minWidth: 0 } }, h('b', {}, l, ' ', h('span', { class: 'badge ' + (on ? 'ok' : 'mute') }, on ? 'enabled' : 'not configured')),
                on ? h('div', { class: 'code-box', style: { marginTop: '8px' } }, h('code', {}, d.callbacks[k]), copyBtn(d.callbacks[k], 'Callback URL')) : h('span', { class: 'm' }, envs)));
          })),
        h('div', { class: 'flex' }, h('a', { class: 'btn', href: '#/users' }, icon('users'), 'Choose who signs in how'))] },
    { id: 'signup', title: 'Auto sign-up', icon: 'users', sub: 'Let people from your organisation create their own account on first SSO sign-in.',
      state: () => st.allowSignup ? 'done' : 'opt', stateText: () => st.allowSignup ? 'on' : 'off',
      summary: () => st.allowSignup ? (st.allowedEmail || []).length + ' rule' + ((st.allowedEmail || []).length === 1 ? '' : 's') + ' · as ' + (st.defaultRole || 'viewer') : 'off: admins invite people',
      body: [h('label', { class: 'check' }, signup, h('div', {}, h('b', {}, 'Allow auto sign-up'), h('span', { class: 'hint' }, 'Only verified emails that match the allow-list. Without sign-up, admins add people under Users & Roles.'))),
        h('div', { class: 'fgrid' }, h('label', { class: 'f' }, 'Allowed emails / domains (one per line)', allow), h('label', { class: 'f' }, 'Role for new accounts', role, h('span', { class: 'hint' }, 'Admin can never be granted automatically.'))),
        h('div', {}, h('button', { class: 'btn primary', type: 'button', onclick: async () => {
          const body = { allowSignup: signup.checked, allowedEmail: allow.value.split('\n').map((x) => x.trim()).filter(Boolean), defaultRole: role.value };
          try { await api('PUT', '/api/settings', body); Object.assign(st, body); rp.refresh(); toast('Sign-up policy saved'); } catch (e) { fail(e); }
        } }, icon('check'), 'Save sign-up policy'))] },
    { id: 'instance', title: 'Instance', icon: 'info', sub: 'Version, address and how this hub reaches files and the network.',
      state: () => boot.tls && d.publicUrl ? 'done' : 'warn', stateText: () => boot.tls ? (d.publicUrl ? 'HTTPS' : 'no DOCKUP_URL') : 'HTTP',
      summary: () => d.version + ' · ' + (d.publicUrl || 'address from request').replace(/^https?:\/\//, ''),
      body: [!boot.tls ? h('div', { class: 'callout' }, icon('alert'), h('div', {}, h('b', {}, 'Not served over HTTPS. '), 'Put Caddy, nginx or Traefik with TLS in front, then set DOCKUP_URL=https://… and DOCKUP_TRUST_PROXY=1.')) : null,
        h('div', { class: 'in-grid' },
          [['Version', d.version, 'box'], ['Public URL', d.publicUrl || '(from request)', 'globe'], ['Transport', boot.tls ? 'HTTPS' : 'HTTP', 'lock', boot.tls ? 'ok' : 'warn'],
            ['Behind trusted proxy', d.trustProxy ? 'yes' : 'no', 'shield'],
            ['Server file access', !d.host || !d.host.container ? 'all paths (runs on the host)' : d.host.mounted ? 'host filesystem, read-only (' + d.host.root + ')' : 'only folders mounted into the container', 'file',
              d.host && d.host.container && !d.host.mounted ? 'warn' : 'ok']].map(([k, v, ic, tone]) =>
            h('div', { class: 'in-cell' + (tone ? ' ' + tone : '') }, h('span', { class: 'in-k' }, icon(ic), k), h('b', { class: 'm' }, v)))),
        d.host && d.host.container && !d.host.mounted ? h('div', { class: 'hint' }, 'Add ', h('code', {}, '- /:/host:ro'), ' to the container\'s volumes so env files anywhere on the server are found.') : null] },
    { id: 'backup', title: 'Backup & move', icon: 'download', sub: 'One encrypted file with everything this hub needs to carry on on another server, and the steps to move it.',
      state: () => bk.instance.paused ? 'warn' : bk.backups && bk.backups.length ? 'done' : 'opt',
      stateText: () => bk.instance.paused ? 'paused' : bk.backups && bk.backups.length ? 'backed up' : 'no backup yet',
      summary: () => bk.backups && bk.backups.length ? 'last backup ' + ago(bk.backups[0].time) : 'no backup yet', body: backupBody(bk) },
  ];
  const rp = railPage(items, { base: '#/settings' });
  main.append(pageHeader([{ label: 'admin' }, { label: 'settings' }], 'System Settings', { sub: 'GitHub, sign-in providers, sign-up policy and instance information.' }), rp.el);
  rp.open(jump && items.some((x) => x.id === jump) ? jump : items[0].id);
}

// Audit log: grouped by user, operation or day, like Builds & Logs. Each
// group is a collapsible card with its own summary; the column a group is
// keyed on is left out of its table.
const AUDIT_OPS = {
  login: ['Sign-in', 'lock'], setup: ['Sign-in', 'lock'], session: ['Sessions', 'user'], user: ['Users', 'users'], token: ['API tokens', 'key'],
  build: ['Builds', 'terminal'], project: ['Projects', 'folder'], server: ['Servers', 'server'], credential: ['Credentials', 'key'],
  github: ['GitHub', 'git'], settings: ['Settings', 'sliders'],
};
const opOf = (a) => (AUDIT_OPS[a.split('.')[0]] || [a.split('.')[0]])[0];
const AUDIT_GROUPS = [['user', 'User', 'user'], ['op', 'Operation', 'activity'], ['day', 'Day', 'clock'], ['none', 'None', 'list']];
let auditGroup = (() => { try { return localStorage.getItem('dockup-audit-group') || 'user'; } catch (e) { return 'user'; } })();
const auditClosed = new Set(), auditOpenAll = new Set();
async function logsAudit(main, ctx) {
  if (adminOnly(main)) return;
  const slot = h('div', { class: 'bg-wrap au' }, skeleton('rows')), chips = h('div', { class: 'pc-chips' }), groupSeg = h('div', { class: 'seg bg-seg' });
  const q = h('input', { class: 'inp flt', style: { width: '280px' }, placeholder: 'Search actor, action, target, IP…' });
  let t = null, list = [], op = '';
  q.addEventListener('input', () => { clearTimeout(t); t = setTimeout(load, 250); });
  const exp = h('a', { class: 'btn', href: '/api/audit?format=csv' }, icon('download'), 'Export CSV');
  ctx.acts.append(exp);
  main.append(h('div', { class: 'bg-bar' }, h('div', { class: 'filters' }, q), h('div', { class: 'flex', style: { gap: '8px' } }, h('span', { class: 'faint', style: { fontSize: '12px' } }, 'Group by'), groupSeg)),
    chips, slot);
  // pink: denied, failed or destructive; indigo: sign-in; green: builds
  const color = (a) => /failed|denied|delete|revoke|rotate/.test(a) ? 'bad' : /login|setup/.test(a) ? 'run' : /build/.test(a) ? 'ok' : 'mute';
  const dayKey = (t) => { const d = new Date(t); return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0'); };
  const dayLabel = (k) => {
    if (k === dayKey(Date.now())) return 'Today';
    if (k === dayKey(Date.now() - 864e5)) return 'Yesterday';
    const [y, m, d] = k.split('-').map(Number);
    return new Date(y, m - 1, d).toLocaleDateString(undefined, { weekday: 'long', month: 'short', day: 'numeric', year: y === new Date().getFullYear() ? undefined : 'numeric' });
  };
  const keyOf = (a) => auditGroup === 'user' ? (a.user || 'system') : auditGroup === 'op' ? opOf(a.action) : auditGroup === 'day' ? dayKey(a.time) : 'all';
  const table = (rows) => {
    const showU = auditGroup !== 'user';
    return h('table', {},
      h('thead', {}, h('tr', {}, h('th', {}, auditGroup === 'day' ? 'Time' : 'When'), showU ? h('th', {}, 'Actor') : null, h('th', {}, 'Action'), h('th', {}, 'Target'), h('th', {}, 'IP address'))),
      h('tbody', {}, rows.map((a) => h('tr', {},
        h('td', { class: 'm mute', title: new Date(a.time).toLocaleString() }, auditGroup === 'day' ? new Date(a.time).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit', second: '2-digit' }) : ago(a.time)),
        showU ? h('td', { class: 'm' }, a.user) : null,
        h('td', {}, h('span', { class: 'badge ' + color(a.action) }, a.action.replace(/\./g, '_'))),
        h('td', { class: 'm', title: a.target || '' }, a.target || '–'), h('td', { class: 'm mute' }, a.ip || '–')))));
  };
  const draw = () => {
    // operation chips filter the list; their counts follow the search
    const ops = [...new Set(list.map((a) => opOf(a.action)))].sort();
    if (op && !ops.includes(op)) op = '';
    clear(chips).append([''].concat(ops).map((o) => h('button', { type: 'button', class: 'pc-chip' + (op === o ? ' on' : ''), onclick: () => { op = o; draw(); } },
      o ? icon((Object.values(AUDIT_OPS).find(([l]) => l === o) || [0, 'list'])[1]) : null, o || 'All', h('span', {}, o ? list.filter((a) => opOf(a.action) === o).length : list.length))));
    clear(groupSeg).append(AUDIT_GROUPS.map(([k, l, ic]) => h('button', { type: 'button', class: auditGroup === k ? 'on' : '',
      onclick: () => { auditGroup = k; try { localStorage.setItem('dockup-audit-group', k); } catch (e) { /* not kept */ } draw(); } }, icon(ic), l)));
    const rows = list.filter((a) => !op || opOf(a.action) === op);
    if (!rows.length) { clear(slot).append(h('div', { class: 'card' }, emptyState('list', 'No events', q.value || op ? 'Nothing matches.' : 'Actions are recorded here.'))); return; }
    if (auditGroup === 'none') { clear(slot).append(h('div', { class: 'tbl-wrap' }, table(rows))); return; }
    const groups = new Map();
    for (const a of rows) { const k = keyOf(a); if (!groups.has(k)) groups.set(k, []); groups.get(k).push(a); }
    let keys = [...groups.keys()];
    if (auditGroup === 'day') keys.sort().reverse();
    else keys.sort((a, b) => new Date(groups.get(b)[0].time) - new Date(groups.get(a)[0].time)); // most recently active first
    clear(slot).append(keys.map((k) => {
      const g = groups.get(k), id = auditGroup + ':' + k;
      const bad = g.filter((a) => color(a.action) === 'bad').length;
      const fails = g.filter((a) => /login\.(failed|denied)/.test(a.action)).length;
      const others = auditGroup === 'user' ? new Set(g.map((a) => opOf(a.action))) : new Set(g.map((a) => a.user));
      const ips = new Set(g.map((a) => a.ip).filter(Boolean));
      const closed = auditClosed.has(id);
      const card = h('div', { class: 'card bg-card' + (closed ? ' closed' : '') + (fails ? ' has-bad' : '') });
      const head = h('button', { type: 'button', class: 'bg-head', 'aria-expanded': closed ? 'false' : 'true', onclick: () => {
        const now = !card.classList.contains('closed');
        card.classList.toggle('closed', now); head.setAttribute('aria-expanded', now ? 'false' : 'true');
        if (now) auditClosed.add(id); else auditClosed.delete(id);
      } },
        icon('down', 'bg-chev'),
        h('span', { class: 'bg-title' },
          auditGroup === 'user' ? h('span', { class: 'avatar sm' }, (k[0] || '?').toUpperCase()) : auditGroup === 'op' ? icon((Object.values(AUDIT_OPS).find(([l]) => l === k) || [0, 'list'])[1]) : null,
          h('b', {}, auditGroup === 'day' ? dayLabel(k) : k), h('span', { class: 'bg-n' }, g.length + (g.length === 1 ? ' event' : ' events'))),
        h('span', { class: 'bg-stats' },
          fails ? h('span', { class: 'badge bad', title: 'Failed or denied sign-ins' }, fails + ' failed sign-in' + (fails > 1 ? 's' : '')) : null,
          bad - fails > 0 ? h('span', { class: 'badge warn', title: 'Deletes, revokes and rotations' }, (bad - fails) + ' sensitive') : null,
          h('span', { class: 'badge mute' }, others.size + (auditGroup === 'user' ? (others.size === 1 ? ' operation' : ' operations') : (others.size === 1 ? ' person' : ' people'))),
          ips.size ? h('span', { class: 'm faint', title: [...ips].join(', ') }, ips.size + ' IP' + (ips.size > 1 ? 's' : '')) : null,
          h('span', { class: 'm faint', title: new Date(g[0].time).toLocaleString() }, '· latest ' + ago(g[0].time))));
      const all = auditOpenAll.has(id), cut = !all && g.length > 8;
      card.append(head, h('div', { class: 'bg-body' }, h('div', { class: 'bg-in' }, table(cut ? g.slice(0, 8) : g),
        g.length > 8 ? h('button', { type: 'button', class: 'bg-more', onclick: () => { if (all) auditOpenAll.delete(id); else auditOpenAll.add(id); draw(); } },
          all ? 'Show the latest 8' : 'Show all ' + g.length + ' events', icon(all ? 'down' : 'right')) : null)));
      return card;
    }));
  };
  async function load() {
    try {
      list = await api('GET', '/api/audit?q=' + encodeURIComponent(q.value.trim()));
      exp.href = '/api/audit?format=csv&q=' + encodeURIComponent(q.value.trim());
      draw();
    } catch (e) { fail(e); }
  }
  const seen = cached('/api/audit?q=');
  if (seen) { list = seen; draw(); settleShell(); }
  await load();
}

// =====================================================================
//  account
// =====================================================================
async function pageAccount() {
  const main = shell('account');
  const u = boot.user;
  const [sessions, tokens, meInfo, pks, rv] = await Promise.all([api('GET', '/api/me/sessions').catch(() => []), api('GET', '/api/tokens').catch(() => []), api('GET', '/api/me').catch(() => ({})),
    api('GET', '/api/me/passkeys').catch(() => ({ passkeys: [], unavailable: '' })), api('GET', '/api/me/reset-via').catch(() => null)]);
  const aq = new URLSearchParams(location.hash.split('?')[1] || '');
  if (aq.get('link_error')) toast(aq.get('link_error'), 'bad');
  else if (aq.get('linked')) toast(((boot.providers.find((x) => x.id === aq.get('linked')) || {}).name || aq.get('linked')) + ' is now linked to your account');
  if (aq.toString()) history.replaceState(null, '', location.pathname + '#/account');
  const sig = (meInfo.signIn || []).filter((m) => m.allowed || m.ready);
  const pwOn = sig.some((m) => m.id === 'password' && m.allowed && m.ready);
  const cur = h('input', { class: 'inp', type: 'password', autocomplete: 'current-password' });
  const nw = h('input', { class: 'inp', type: 'password', autocomplete: 'new-password' });
  const nw2 = h('input', { class: 'inp', type: 'password', autocomplete: 'new-password' });
  const newToken = () => {
    const name = h('input', { class: 'inp', placeholder: 'ci-github-actions' });
    const days = h('select', { class: 'inp' }, [['30', '30 days'], ['90', '90 days'], ['365', '1 year'], ['0', 'No expiry']].map(([v, l]) => h('option', { value: v, selected: v === '90' }, l)));
    const m = modal({ title: 'New API token', sub: 'Acts with your access (' + roleLabel(u) + '). Use as: Authorization: Bearer dk_…', body: [h('label', { class: 'f' }, 'Name', name), h('label', { class: 'f' }, 'Expires', days)],
      actions: [{ label: 'Cancel', run: () => true }, { label: 'Create token', kind: 'primary', run: async () => {
        const r = await api('POST', '/api/tokens', { name: name.value.trim(), days: parseInt(days.value, 10) });
        clear(m.el.querySelector('.modal-b')).append(h('div', { class: 'secret-once' }, h('b', {}, 'Copy your token now: it is not shown again.'), h('div', { class: 'code-box' }, h('code', {}, r.token), copyBtn(r.token, 'Token'))));
        clear(m.foot).append(h('button', { type: 'button', class: 'btn primary', onclick: () => { m.close(); route(); } }, 'Done'));
        return false;
      } }] });
  };
  const tr = topRole(u);
  const list = pks.passkeys || [];
  const totpOn = !!meInfo.totp;
  const linked = sig.filter((m) => m.allowed && m.ready);
  const idleSecs = sess.idle || ({ admin: 3600, operator: 1800, viewer: 900 }[tr] || 900);
  const rvOn = !!(rv && rv.current && rv.current.kind);
  const lastPk = list.reduce((a, p) => (!isZero(p.used) && (!a || new Date(p.used) > new Date(a)) ? p.used : a), null);
  // the same tiles as every other page: solid colour only when there is news
  const tiles = h('div', { class: 'grid g4' },
    kpi({ tone: totpOn ? 'ok' : tr !== 'viewer' ? 'warn' : null, ic: 'shield', label: 'Authenticator app', value: totpOn ? 'On' : 'Off',
      foot: totpOn ? 'A code after every password sign-in' : 'A stolen password alone gets in' }),
    kpi({ tone: list.length ? 'ok' : null, ic: 'key', label: 'Passkeys', value: list.length,
      foot: !list.length ? 'None yet' : lastPk ? 'Last used ' + ago(lastPk) : 'Not used yet' }),
    pwOn && rv ? kpi({ tone: rvOn ? 'ok' : null, ic: 'telegram', label: 'Reset messages', value: rvOn ? 'On' : 'Off',
      foot: rvOn ? (rv.current.kind === 'telegram' ? 'To your Telegram chat' : 'To your email') : 'Codes go to the server file only' })
      : kpi({ ic: 'lock', label: 'Ways to sign in', value: linked.length, foot: linked.map((m) => m.label).join(', ') || 'None linked' }),
    kpi({ tone: sessions.length > 1 ? 'info' : null, ic: 'globe', label: 'Active sessions', value: sessions.length,
      foot: 'Each ends after ' + idleText(idleSecs) + ' idle' }));
  const avatar = (() => { const a = h('span', { class: 'avatar acc-av' }); a.append(avatarFace(u, a)); return a; })();
  const profile = h('div', { class: 'card acc-profile' },
    h('div', { class: 'acc-id' }, avatar,
      h('div', { class: 'acc-id-t' }, h('h2', {}, u.name || u.login), h('div', { class: 'sub m' }, u.email || u.login),
        h('div', { class: 'acc-role' }, icon((ROLE_INFO[tr] || ROLE_INFO.viewer)[1]), h('b', {}, u.limited ? 'Limited to ' + roleLabel(u) : ROLE_NAME[tr] || u.role),
          h('span', {}, u.limited ? 'Reads only the projects and servers an admin gave you.' : (ROLE_INFO[tr] || ROLE_INFO.viewer)[2])))),
    h('div', { class: 'acc-ways' }, h('div', { class: 'um-lbl' }, 'Ways to sign in'),
      sig.map((m) => {
        const st = !m.allowed ? 'off' : m.ready ? 'ok' : 'warn';
        return h('div', { class: 'acc-way' },
          h('span', { class: 'st-chip s-' + st }, icon(st === 'ok' ? 'check' : methodIcon(m.id))),
          h('div', { class: 'grow' }, h('b', {}, m.label), h('span', {}, !m.allowed ? 'Turned off by an admin' : m.id === 'password' ? (m.ready ? 'Password set' : 'No password yet: ask an admin to set one') : m.ready ? 'Linked to your account' : 'Allowed, not linked yet')),
          m.allowed && !m.ready && m.id !== 'password' && m.configured ? h('a', { class: 'btn sm primary', href: '/auth/' + m.id + '/login?link=1' }, icon('plus'), 'Link') : null);
      }),
      h('div', { class: 'hint' }, 'An admin chooses which ways you may sign in, under Users & Roles.')));
  const pwCard = pwOn ? h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('lock'), 'Password'),
      h('div', { class: 'sub' }, 'Changing it signs out your other sessions.'))),
    h('form', { class: 'card-b stack', onsubmit: async (e) => {
      e.preventDefault();
      if (nw.value !== nw2.value) return toast('New passwords do not match', 'bad');
      try { await api('PUT', '/api/me/password', { current: cur.value, new: nw.value }); toast('Password changed: other sessions were signed out'); cur.value = nw.value = nw2.value = ''; } catch (x) { fail(x); }
    } }, h('label', { class: 'f' }, 'Current password', cur), h('div', { class: 'fgrid' }, h('label', { class: 'f' }, 'New password', nw), h('label', { class: 'f' }, 'Confirm', nw2)),
    h('div', { class: 'acc-act' }, h('button', { class: 'btn primary', type: 'submit' }, 'Update password'))))
    : h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('h2', {}, icon('shield'), 'Single sign-on')),
      h('div', { class: 'card-b' }, h('div', { class: 'sub' }, 'You sign in through ' + (linked.map((m) => m.label).join(' or ') || 'a provider') + '. That account\'s password is managed there; you can still add a passkey or an authenticator app below.')));
  const [authCard, pkCard] = securityCards(meInfo, pks);
  const sessCard = h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('globe'), 'Active sessions'),
      h('div', { class: 'sub' }, 'Browsers signed in to your account. As ' + (ROLE_NAME[tr] || u.role).toLowerCase() + ', a session ends after ' + idleText(idleSecs) + ' without activity; you get a warning two minutes before.')),
    sessions.length > 1 ? h('button', { class: 'btn sm danger', type: 'button', onclick: async () => { try { const r = await api('DELETE', '/api/me/sessions/others'); toast(r.revoked + ' session(s) signed out'); route(); } catch (e) { fail(e); } } }, 'Sign out other sessions') : null),
  h('div', { class: 'acc-tbl' }, h('table', {}, h('thead', {}, h('tr', {}, h('th', {}, 'Device'), h('th', {}, 'IP'), h('th', {}, 'Signed in'), h('th', {}, 'Last active'), h('th', {}, 'Expires'), h('th', { class: 'num' }, ''))),
    h('tbody', {}, sessions.sort((a, b) => b.current - a.current).map((s) => {
      const how = (s.method || '').startsWith('passkey:') ? ['key', 'Passkey'] : s.mfa ? ['shield', 'Password + code'] : null;
      return h('tr', { class: s.current ? 'acc-here' : null },
        h('td', {}, h('div', { class: 'acc-dev' }, h('span', { class: 'st-chip' + (s.current ? ' s-run' : '') }, icon(s.current ? 'check' : 'globe')),
          h('div', { class: 'grow' }, h('div', { class: 'ellip', style: { maxWidth: '340px' }, title: s.agent }, uaName(s.agent)),
            h('div', { class: 'acc-meta' }, s.current ? h('span', { class: 'acc-here-t' }, 'This browser') : null, how ? h('span', {}, icon(how[0]), how[1]) : null)))),
        h('td', { class: 'm' }, s.ip || '–'), h('td', { class: 'm mute' }, ago(s.created)), h('td', { class: 'm mute' }, ago(s.seen)), h('td', { class: 'm mute' }, fmtDate(s.expires)),
        h('td', { class: 'num' }, s.current ? null : h('button', { class: 'btn xs danger', type: 'button', onclick: async () => { try { await api('DELETE', '/api/me/sessions/' + s.id); toast('Session signed out'); route(); } catch (e) { fail(e); } } }, 'Revoke')));
    })))));
  const tokCard = h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('key'), 'API tokens'), h('div', { class: 'sub' }, 'For CI pipelines and scripts. Tokens carry your role.')),
      h('button', { class: 'btn sm go', type: 'button', onclick: newToken }, icon('plus'), 'New token')),
    tokens.length ? h('div', { class: 'acc-tbl' }, h('table', {}, h('thead', {}, h('tr', {}, h('th', {}, 'Name'), h('th', {}, 'Created'), h('th', {}, 'Last used'), h('th', {}, 'Expires'), h('th', { class: 'num' }, ''))),
      h('tbody', {}, tokens.map((t) => {
        const expired = !isZero(t.expires) && new Date(t.expires) < new Date();
        return h('tr', {}, h('td', { class: 'm cell-title' }, t.name), h('td', { class: 'm mute' }, fmtDate(t.created)), h('td', { class: 'm mute' }, isZero(t.used) ? 'never' : ago(t.used)),
          h('td', { class: 'm ' + (expired ? 'badc' : 'mute') }, isZero(t.expires) ? 'never' : expired ? 'expired' : fmtDate(t.expires)),
          h('td', { class: 'num' }, h('button', { class: 'btn xs danger', type: 'button', onclick: async () => {
            if (!(await confirmDialog('Revoke token ' + t.name + '?', 'Scripts using it stop working immediately.', { danger: true, ok: 'Revoke' }))) return;
            try { await api('DELETE', '/api/tokens/' + t.id); toast('Token revoked'); route(); } catch (e) { fail(e); }
          } }, 'Revoke')));
      })))) : h('div', { class: 'card-b' }, h('div', { class: 'faint' }, 'No API tokens.')));
  main.classList.add('gap-page');
  main.append(pageHeader([{ label: 'account' }], 'Account & Security', { sub: 'Your profile, how you sign in, and where you are signed in.' }),
    tiles, profile,
    h('div', { class: 'acc-pair' }, pwCard, pwOn && rv ? resetViaCard(rv) : null),
    h('div', { class: 'acc-pair' }, authCard, pkCard),
    sessCard, tokCard);
}
// Account page: where this person's password reset codes go.
function resetViaCard(rv) {
  const cur = rv.current && rv.current.kind ? rv.current : null;
  const opts = rv.options || [];
  const credName = (id) => (opts.find((o) => o.id === id) || {}).name || 'a saved credential';
  const pwField = () => h('input', { class: 'inp', type: 'password', autocomplete: 'current-password' });
  const edit = () => {
    const f = { credId: cur ? cur.credId : (opts[0] || {}).id || '', chatId: cur ? cur.chatId || '' : '' };
    const pw = pwField();
    const body = h('div', { class: 'stack' });
    const draw = () => {
      const kind = (opts.find((o) => o.id === f.credId) || {}).kind;
      clear(body).append(
        h('label', { class: 'f' }, 'Send with', h('select', { class: 'inp', onchange: (e) => { f.credId = e.target.value; draw(); } },
          opts.map((o) => h('option', { value: o.id, selected: o.id === f.credId }, (o.kind === 'telegram' ? 'Telegram: ' : 'Email: ') + o.name)))),
        kind === 'telegram' ? [h('label', { class: 'f' }, 'Your Telegram chat ID', h('input', { class: 'inp mono', value: f.chatId, inputmode: 'numeric', placeholder: '123456789', oninput: (e) => { f.chatId = e.target.value.trim(); } })),
          h('div', { class: 'hint' }, 'Open a private chat with the bot and send it /start, then get your ID from a bot such as @userinfobot. Group and channel IDs (they start with -) are not accepted: anyone in the group could read your code.')] : null,
        kind === 'email' ? h('div', { class: 'hint' }, rv.email ? 'Codes go to your account email, ' + rv.email + ', not to the credential\'s usual recipients.' : 'Your account has no email address: ask an admin to add one.') : null,
        rv.password ? h('label', { class: 'f' }, 'Your current password', pw) : null);
    };
    draw();
    modal({ title: 'Password reset messages', sub: 'Where your reset code goes when you press Forgot password on the sign-in page.', body, actions: [
      { label: 'Cancel', run: () => true },
      { label: 'Send a test', run: async () => { const r = await api('POST', '/api/me/reset-via/test', { credId: f.credId, chatId: f.chatId }); toast('Test sent by ' + r.via); return false; } },
      { label: 'Save', kind: 'primary', submit: true, run: async () => { await api('PUT', '/api/me/reset-via', { credId: f.credId, chatId: f.chatId, password: pw.value }); toast('Reset messages are on'); route(); } }] });
  };
  const off = () => {
    const pw = pwField();
    modal({ title: 'Turn off reset messages?', sub: 'Reset codes then appear only in the hub log and the reset file on the server.', body: rv.password ? h('label', { class: 'f' }, 'Your current password', pw) : null,
      actions: [{ label: 'Cancel', run: () => true }, { label: 'Turn off', kind: 'primary', run: async () => { await api('PUT', '/api/me/reset-via', { credId: '', password: pw.value }); toast('Reset messages turned off'); route(); } }] });
  };
  return h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('telegram'), 'Password reset messages'),
    h('div', { class: 'sub' }, 'Forgot your password? The reset code is always written to a protected file on the server. Set this up to get it in your own Telegram chat or inbox as well. It never goes to a project\'s alert channels.')),
    accState(!!cur)),
  h('div', { class: 'card-b stack' },
    cur ? h('div', { class: 'sub' }, 'Codes go to ' + (cur.kind === 'telegram' ? 'your Telegram chat ' + cur.chatId : 'your email ' + (rv.email || '')) + ', sent with ' + credName(cur.credId) + '.') : null,
    !opts.length ? h('div', { class: 'hint' }, 'An admin needs to save a Telegram bot or an email credential on the Credentials page first.')
      : h('div', { class: 'flex acc-act' }, h('button', { class: 'btn sm' + (cur ? '' : ' primary'), type: 'button', onclick: edit }, icon(cur ? 'edit' : 'plus'), cur ? 'Change' : 'Set up'),
        cur ? h('button', { class: 'btn sm danger', type: 'button', onclick: off }, 'Turn off') : null)));
}
// accState is the On/Off mark in an Account card's header: a solid square
// with a tick when on, a quiet square when off, and the word beside it
function accState(on, onTxt, offTxt) {
  return h('span', { class: 'acc-state' + (on ? ' on' : '') }, h('span', { class: 'st-chip s-' + (on ? 'ok' : 'off') }, icon(on ? 'check' : 'pause')), h('span', {}, on ? onTxt || 'On' : offTxt || 'Off'));
}
// Account page: authenticator app and passkeys.
function recoveryBox(codes) {
  const txt = 'Dockup recovery codes for ' + boot.user.login + ' on ' + (boot.instance || location.host) + '\nEach code signs you in once, in place of the authenticator code.\n\n' + codes.join('\n') + '\n';
  const url = URL.createObjectURL(new Blob([txt], { type: 'text/plain' }));
  onCleanup(() => URL.revokeObjectURL(url));
  return h('div', { class: 'secret-once' }, h('b', {}, 'Save these recovery codes now: they are not shown again.'),
    h('div', { class: 'sub' }, 'Each one works once, in place of a code from the app. Keep them somewhere other than your phone.'),
    h('div', { class: 'rc-grid' }, codes.map((c) => h('code', {}, c))),
    h('div', { class: 'flex' }, copyBtn(codes.join('\n'), 'Recovery codes'), h('a', { class: 'btn sm', href: url, download: 'dockup-recovery-codes.txt' }, icon('download'), 'Download')));
}
function codeModal(title, sub, ok, path, after) {
  const inp = h('input', { class: 'inp mono otp-inp', autocomplete: 'one-time-code', placeholder: '123456 or a recovery code', maxlength: '14', autofocus: true });
  const m = modal({ title, sub, body: h('label', { class: 'f' }, 'Code from your authenticator app', inp),
    actions: [{ label: 'Cancel', run: () => true }, { label: ok, kind: 'primary', submit: true, run: async () => {
      if (!inp.value.trim()) throw new Error('Enter a code');
      const r = await api('POST', path, { code: inp.value.trim() });
      return after(r, m);
    } }] });
}
function totpSetup() {
  const body = h('div', { class: 'stack' }, spinner());
  const code = h('input', { class: 'inp mono otp-inp', inputmode: 'numeric', autocomplete: 'one-time-code', placeholder: '123456', maxlength: '7' });
  const m = modal({ title: 'Set up an authenticator app', sub: 'Google Authenticator, Microsoft Authenticator, 1Password, Authy or any app that shows 6-digit codes.', body, wide: true,
    actions: [{ label: 'Cancel', run: () => true }, { label: 'Turn on', kind: 'primary', submit: true, run: async () => {
      if (!/^\d{6}$/.test(code.value.replace(/\s/g, ''))) throw new Error('Enter the 6-digit code the app shows');
      const r = await api('POST', '/api/me/totp', { code: code.value });
      clear(m.el.querySelector('.modal-b')).append(h('div', { class: 'callout ok' }, icon('check'), h('div', {}, 'The authenticator app is on. After a password or ' + (boot.providers.length ? 'provider ' : '') + 'sign-in, Dockup now asks for a code.')), recoveryBox(r.recovery));
      clear(m.foot).append(h('button', { type: 'button', class: 'btn primary', onclick: () => { m.close(); route(); } }, 'I saved them'));
      return false;
    } }] });
  api('POST', '/api/me/totp/setup').then((r) => {
    clear(body).append(h('div', { class: 'totp-setup' },
      r.qr ? h('img', { class: 'totp-qr', src: r.qr, alt: 'QR code for your authenticator app', width: '200', height: '200' }) : null,
      h('div', { class: 'stack' },
        h('div', {}, h('b', {}, '1. Scan the QR code'), h('div', { class: 'sub' }, 'Or add an account by hand with this key (time based):')),
        h('div', { class: 'code-box' }, h('code', {}, r.secret), copyBtn(r.secret.replace(/\s/g, ''), 'Key')),
        h('div', { class: 'hint' }, 'Account: ', r.account),
        h('label', { class: 'f' }, h('b', {}, '2. Enter the code the app shows'), code))));
    setTimeout(() => code.focus(), 30);
  }).catch((e) => { clear(body).append(h('div', { class: 'callout bad' }, icon('alert'), h('div', {}, e.message))); });
}
function securityCards(me, pks) {
  const list = pks.passkeys || [];
  const canPk = passkeySupported() && !pks.unavailable;
  if (canPk) passkeyPrefetch('create');
  const addPk = async (btn) => {
    busy(btn, true, 'Waiting for your device…');
    try {
      const p = await passkeyCreate(uaName(navigator.userAgent) + (installedApp() ? ' (installed app)' : ''));
      toast('Passkey added: ' + p.name + '. You can now sign in with it.');
      route();
    } catch (e) { fail(e); passkeyPrefetch('create'); } finally { busy(btn, false); }
  };
  const totpOn = !!me.totp;
  return [
    h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('shield'), 'Authenticator app'),
      h('div', { class: 'sub' }, 'A 6-digit code after your password' + (boot.providers.length ? ' or provider sign-in' : '') + '. Passkey sign-ins skip it.')),
      accState(totpOn)),
    h('div', { class: 'card-b stack' }, totpOn
      ? [h('div', { class: 'sub' }, 'Lost your phone? Use one of your recovery codes, then turn the app off and set it up again. An admin can also turn it off for you.'),
        h('div', { class: 'flex acc-act' },
          h('button', { class: 'btn sm', type: 'button', onclick: () => codeModal('New recovery codes', 'Your old recovery codes stop working.', 'Make new codes', '/api/me/totp/recovery', (r, m) => {
            clear(m.el.querySelector('.modal-b')).append(recoveryBox(r.recovery));
            clear(m.foot).append(h('button', { type: 'button', class: 'btn primary', onclick: () => m.close() }, 'I saved them'));
            return false;
          }) }, icon('refresh'), 'New recovery codes'),
          h('button', { class: 'btn sm danger', type: 'button', onclick: () => codeModal('Turn off the authenticator app?', 'Sign-in then needs only your password' + (boot.providers.length ? ' or provider' : '') + '.', 'Turn off', '/api/me/totp/disable', () => { toast('Authenticator app turned off'); route(); return true; }) }, 'Turn off'))]
      : [h('div', { class: 'sub' }, 'Adds a second step that a stolen password alone cannot pass. You get 10 recovery codes for when the phone is not at hand.'),
        h('div', { class: 'acc-act' }, h('button', { class: 'btn sm primary', type: 'button', onclick: totpSetup }, icon('plus'), 'Set up'))])),
    h('div', { class: 'card' }, h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, icon('key'), 'Passkeys'),
      h('div', { class: 'sub' }, 'Sign in with your fingerprint, face or device PIN instead of a password. No code needed.' +
        (installedApp() ? ' This installed app only sees the passkeys of the browser and Chrome profile it was installed from.' : ''))),
      canPk ? h('button', { class: 'btn sm go', type: 'button', onclick: (e) => addPk(e.currentTarget) }, icon('plus'), 'Add a passkey') : null),
    pks.unavailable ? h('div', { class: 'card-b' }, h('div', { class: 'callout' }, icon('info'), h('div', {}, pks.unavailable))) :
      !passkeySupported() ? h('div', { class: 'card-b' }, h('div', { class: 'callout' }, icon('info'), h('div', {}, 'This browser cannot use passkeys here.'))) : null,
    list.length ? h('div', { class: 'acc-tbl' }, h('table', {}, h('thead', {}, h('tr', {}, h('th', {}, 'Name'), h('th', {}, 'Added'), h('th', {}, 'Last used'), h('th', { class: 'num' }, ''))),
      h('tbody', {}, list.map((p) => h('tr', {}, h('td', { class: 'm cell-title' }, p.name, p.savedIn ? h('div', { class: 'faint', title: 'Where this passkey is saved: browsers and apps that use it offer it at sign-in' }, 'Saved in ' + p.savedIn) : null), h('td', { class: 'm mute' }, fmtDate(p.created)), h('td', { class: 'm mute' }, isZero(p.used) ? 'never' : ago(p.used)),
        h('td', { class: 'num' }, h('div', { class: 'flex', style: { justifyContent: 'flex-end' } },
          h('button', { class: 'btn xs ghost', type: 'button', onclick: async () => {
            const n = await promptDialog('Rename passkey', null, { value: p.name, label: 'Name', max: 60 });
            if (!n) return;
            try { await api('PUT', '/api/me/passkeys/' + p.id, { name: n }); toast('Passkey renamed'); route(); } catch (e) { fail(e); }
          } }, 'Rename'),
          h('button', { class: 'btn xs danger', type: 'button', onclick: async () => {
            if (!(await confirmDialog('Remove passkey ' + p.name + '?', 'It stops working for Dockup, and sessions it signed in are signed out. Also delete it from the device or password manager that holds it.', { danger: true, ok: 'Remove' }))) return;
            try { await api('DELETE', '/api/me/passkeys/' + p.id); toast('Passkey removed'); route(); } catch (e) { fail(e); }
          } }, 'Remove')))))))) : h('div', { class: 'card-b' }, h('div', { class: 'faint' }, 'No passkeys yet.')))];
}
function uaName(ua) {
  if (!ua) return 'Unknown device';
  const b = /Edg\//.test(ua) ? 'Edge' : /Firefox\//.test(ua) ? 'Firefox' : /Chrome\//.test(ua) ? 'Chrome' : /Safari\//.test(ua) ? 'Safari' : /curl/.test(ua) ? 'curl' : 'Browser';
  const o = /Windows/.test(ua) ? 'Windows' : /Mac OS X|Macintosh/.test(ua) ? 'macOS' : /Android/.test(ua) ? 'Android' : /iPhone|iPad/.test(ua) ? 'iOS' : /Linux/.test(ua) ? 'Linux' : '';
  return b + (o ? ' on ' + o : '');
}

// =====================================================================
//  onboarding: first-run guide + getting-started checklist
// =====================================================================
const OB_ITEMS = {
  admin: { t: 'Create your admin account', d: 'Done during setup.', ic: 'user' },
  server: { t: 'Connect a Docker host', d: 'Docker on this server, or an agent online.', ic: 'server', href: '#/welcome/server' },
  project: { t: 'Add your first project', d: 'A Compose stack from git or a folder.', ic: 'folder', href: '#/welcome/project' },
  deploy: { t: 'Run your first deploy', d: 'Watch it live; roll back any time.', ic: 'rocket', href: '#/welcome/deploy' },
  webhook: { t: 'Deploy on every git push', d: 'Add a project webhook in GitHub/GitLab.', ic: 'webhook' },
  team: { t: 'Invite your team', d: 'Viewers, operators and admins.', ic: 'users', href: '#/users' },
  agent: { t: 'Add another server', d: 'The agent needs no inbound ports.', ic: 'server', href: '#/servers' },
  credential: { t: 'Connect a private repo', d: 'Store a token or deploy key.', ic: 'key', href: '#/credentials' },
  sso: { t: 'Enable single sign-on', d: 'GitHub, Google or your OIDC.', ic: 'shield', href: '#/settings' },
};
const wiz = { serverId: null, projectId: null, kind: 'sample' };

async function getOnboarding() {
  try { return await api('GET', '/api/onboarding'); } catch (e) { return null; }
}
async function setDismissed(v) {
  try { await api('PUT', '/api/onboarding', { dismissed: v }); } catch (e) { fail(e); }
}

function gettingStarted(ob, onChange) {
  const steps = ob.steps;
  const done = steps.filter((s) => s.done).length;
  const firstGit = summary && summary.projects.find((p) => p.kind === 'git');
  const card = h('div', { class: 'gs' },
    h('div', { class: 'gs-h' },
      h('div', { class: 'flex gap12' }, brandMark(), h('div', {}, h('h2', {}, 'Get started with Dockup'),
        h('div', { class: 'sub', style: { marginTop: 0 } }, done + ' of ' + steps.length + ' done · the first four get your first stack live'))),
      h('div', { class: 'flex' },
        h('a', { class: 'btn sm primary', href: '#/welcome' }, icon('play'), 'Open the guide'),
        h('button', { class: 'btn sm ghost', type: 'button', title: 'Hide this checklist', onclick: async () => { await setDismissed(true); toast('Checklist hidden: reopen the guide from the account menu', 'info'); onChange(); } }, icon('x'), 'Dismiss'))),
    h('div', { class: 'gs-bar' }, h('i', { style: { width: Math.round(done / steps.length * 100) + '%' } })),
    h('div', { class: 'gs-items' }, steps.map((s) => {
      const it = OB_ITEMS[s.id] || { t: s.id, d: '' };
      let href = it.href;
      if (s.id === 'webhook') href = firstGit ? '#/projects/' + firstGit.id + '/webhook' : '#/projects/new';
      const inner = [h('span', { class: 'ck' }, s.done ? icon('check') : null),
        h('div', {}, h('b', {}, it.t, s.optional && !s.done ? h('span', { class: 'opt' }, 'optional') : null), h('span', {}, it.d))];
      return s.done || !href ? h('div', { class: 'gs-item' + (s.done ? ' done' : '') }, inner) : h('a', { class: 'gs-item', href }, inner);
    })));
  return card;
}

function celebrate() {
  if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  const colors = ['#6EA8FE', '#10B981', '#2563EB', '#F59E0B', '#EF4444', '#93C5FD'];
  const box = h('div', { class: 'confetti', 'aria-hidden': 'true' });
  for (let i = 0; i < 90; i++) {
    box.append(h('i', { style: { left: Math.random() * 100 + 'vw', background: colors[i % colors.length], animationDuration: (1.8 + Math.random() * 1.6) + 's',
      animationDelay: (Math.random() * 0.4) + 's', transform: 'rotate(' + Math.random() * 360 + 'deg)', width: (6 + Math.random() * 5) + 'px' } }));
  }
  document.body.append(box);
  setTimeout(() => box.remove(), 4200);
}

const OB_STEPS = [['intro', 'Welcome', 'A quick check of this hub.'], ['server', 'Choose a server', 'Where your first stack runs.'],
  ['project', 'First project', 'A sample, a repo or a folder.'], ['deploy', 'First deploy', 'Watch it go live, stage by stage.']];
const reducedMotion = () => !!(window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches);
const obFinish = async (to) => { await setDismissed(true); go(to || '#/'); };

// The guide keeps its frame (brand rail, top bar) mounted between steps,
// so only the step card slides in and out.
let obEls = null;
function obFrame() {
  if (obEls && obEls.root.isConnected) return false;
  const stepEls = OB_STEPS.map(([k, label, desc], i) => h('a', { href: '#/welcome/' + k, class: 'ob-step' },
    h('i', {}, h('span', { class: 'num' }, String(i + 1)), icon('check')), h('div', { class: 'ob-step-t' }, h('b', {}, label), h('span', {}, desc))));
  const fill = h('b');
  const steps = h('nav', { class: 'ob-steps', 'aria-label': 'Setup steps' }, h('span', { class: 'ob-track', 'aria-hidden': 'true' }, fill), stepEls);
  const count = h('span', { class: 'ob-count' });
  const mini = h('b');
  const stage = h('div', { class: 'ob-stage' });
  const root = h('div', { class: 'ob' },
    h('aside', { class: 'ob-rail' },
      h('div', { class: 'ab-bg', 'aria-hidden': 'true' }, h('i', { class: 'o1' }), h('i', { class: 'o2' }), h('i', { class: 'o3' }),
        h('span', { class: 'ab-ring' }, h('i')), h('span', { class: 'ab-ring r2' }, h('i'))),
      h('div', { class: 'ob-rail-top' }, h('a', { class: 'ab-logo', href: '#/', 'aria-label': 'Dockup home' }, brandMark(), wordmark()),
        h('span', { class: 'ab-ver' }, verLabel())),
      h('div', { class: 'ob-rail-mid' },
        h('span', { class: 'ob-eyebrow' }, h('i', { 'aria-hidden': 'true' }), 'Guided setup'),
        h('p', { class: 'ob-rail-h' }, 'Your first stack, ', h('em', {}, 'live'), ' in about two minutes.'),
        steps),
      h('div', { class: 'ob-rail-foot' }, h('span', {}, 'You can come back to this guide any time from the dashboard checklist.'),
        h('span', { class: 'ab-quip' }, 'Friday deploys: no longer a dare.'))),
    h('main', { class: 'ob-main' }, h('div', { class: 'am-bg', 'aria-hidden': 'true' }),
      h('header', { class: 'ob-top' },
        h('div', { class: 'ob-prog' }, count, h('span', { class: 'ob-mini', 'aria-hidden': 'true' }, mini)),
        h('div', { class: 'flex' }, themeBtn(), h('button', { class: 'btn ghost', type: 'button', onclick: () => obFinish('#/') }, 'Skip setup'))),
      h('div', { class: 'ob-wrap' }, stage)));
  clear($('#app')).append(root);
  obEls = { root, stepEls, fill, count, mini, stage, idx: -1 };
  return true;
}
function obPaint(idx) {
  const n = OB_STEPS.length;
  obEls.stepEls.forEach((el, i) => {
    el.classList.toggle('on', i === idx); el.classList.toggle('done', i < idx);
    if (i === idx) el.setAttribute('aria-current', 'step'); else el.removeAttribute('aria-current');
  });
  obEls.fill.style.setProperty('--p', String(idx / (n - 1)));
  obEls.mini.style.setProperty('--p', String((idx + 1) / n));
  obEls.count.textContent = 'Step ' + (idx + 1) + ' of ' + n;
}

async function pageWelcome(step) {
  if (!can('admin')) return go('#/');
  shellEls = null;
  step = OB_STEPS.some((s) => s[0] === step) ? step : 'intro';
  const idx = OB_STEPS.findIndex((s) => s[0] === step);
  const [ob] = await Promise.all([getOnboarding(), refreshSummary()]);
  if (!ob) return go('#/');
  const fresh = obFrame();
  const prev = fresh ? -1 : obEls.idx;
  if (fresh) obPaint(idx);
  const finish = obFinish;
  const body = h('div', { class: 'ob-card' });
  // swap the step card: the old one slides out while the new one slides in
  const mount = () => {
    const back = idx < prev;
    obEls.idx = idx; obPaint(idx);
    body.classList.add(prev < 0 ? 'in-first' : back ? 'in-back' : 'in');
    const still = reducedMotion();
    [...obEls.stage.children].forEach((old) => {
      if (still || prev < 0) return old.remove();
      old.classList.remove('in', 'in-back', 'in-first');
      old.classList.add('leaving'); if (back) old.classList.add('back');
      old.setAttribute('aria-hidden', 'true'); old.inert = true;
      setTimeout(() => old.remove(), 260);
    });
    obEls.stage.append(body);
  };
  const nav = (back, next) => h('div', { class: 'ob-actions' },
    back ? h('a', { class: 'btn ghost lg ob-back', href: '#/welcome/' + back }, icon('left'), 'Back') : h('span'), next);
  const servers = summary ? summary.servers : [];
  const local = servers.find((s) => s.local);
  if (!wiz.serverId) wiz.serverId = local && local.docker ? local.id : ((servers.find((s) => !s.local && s.online) || local || {}).id);

  // ---------- 1. welcome + system check ----------
  if (step === 'intro') {
    const hst = ob.host;
    const rows = [
      ['ok', 'Dockup hub is running', vTag(hst.version || 'dev')],
      [boot.user ? 'ok' : 'warn', 'Admin account', (boot.user.name || boot.user.login)],
      hst.docker ? ['ok', 'Docker Engine on this server', vTag(hst.docker)]
        : ['warn', 'Docker Engine on this server', 'not found', 'You can still deploy to other servers with the agent (next step), or install Docker here.'],
      hst.compose ? ['ok', 'Docker Compose', vTag(hst.compose)]
        : ['warn', 'Docker Compose', hst.docker ? 'plugin not found' : 'needs Docker', hst.docker ? 'Install the docker-compose-plugin package.' : null],
      hst.https ? ['ok', 'Secure connection', 'HTTPS']
        : ['warn', 'Secure connection', 'HTTP only', 'Fine for a first look. Before inviting your team, put Caddy, nginx or Traefik with TLS in front and set DOCKUP_URL.'],
    ];
    mount();
    body.append(
      h('div', { class: 'ob-hero' }, brandMark('badge xl'), h('div', {},
        h('h1', {}, 'Welcome to Dockup, ' + ((boot.user.name || boot.user.login).split(' ')[0]) + '.'),
        h('p', { class: 'lead' }, 'Push-to-deploy for Docker Compose. Let’s get your first stack live; it takes about two minutes.'))),
      h('div', { class: 'ob-features' },
        [['git', 'Git push → deploy', 'Webhooks, schedules and one-click rollback.'], ['terminal', 'Logs you can read', 'Every stage folded, failures explained.'], ['server', 'Agents, no open ports', 'Remote servers dial out to this hub.']]
          .map(([ic, t, d]) => h('div', { class: 'ob-feature' }, h('div', { class: 'ic' }, icon(ic)), h('b', {}, t), h('span', {}, d)))),
      h('div', { class: 'ob-h' }, 'System check'),
      h('div', { class: 'checks' }, rows.map(([st, t, v, hint], i) => h('div', { class: 'check-row', style: { animationDelay: (380 + i * 110) + 'ms' } },
        h('span', { class: 'st ' + st }, icon(st === 'ok' ? 'check' : 'alert')), h('div', {}, h('b', {}, t), hint ? h('span', { class: 'hint' }, hint) : null), h('span', { class: 'v' }, v)))),
      nav(null, h('a', { class: 'btn primary lg', href: '#/welcome/server' }, 'Let’s go', icon('right'))));
    return;
  }

  // ---------- 2. where to deploy ----------
  if (step === 'server') {
    const panel = h('div');
    const choices = h('div', { class: 'choices' });
    const draw = () => {
      clear(choices);
      const opts = servers.filter((s) => s.local || s.online);
      for (const s of opts) {
        const ok = s.local ? !!s.docker : s.online;
        choices.append(h('button', { type: 'button', class: 'choice' + (wiz.serverId === s.id ? ' sel' : ''), disabled: !ok, onclick: () => { wiz.serverId = s.id; clear(panel); draw(); } },
          h('span', { class: 'radio' }), h('div', { class: 'ic' }, icon('server')),
          h('b', {}, s.local ? 'This server' : s.name), h('span', {}, s.local ? (s.hostname || 'the hub') + (s.docker ? ' · Docker ' + s.docker : ' · Docker not found') : 'Agent online · ' + (s.hostname || '') + (s.docker ? ' · Docker ' + s.docker : '')),
          s.local && ok ? h('span', { class: 'faint', style: { fontSize: '11.5px' } }, 'Simplest: stacks run next to Dockup.') : null));
      }
      choices.append(h('button', { type: 'button', class: 'choice' + (wiz.serverId === 'new' ? ' sel' : ''), onclick: () => { wiz.serverId = 'new'; draw(); drawPanel(); } },
        h('span', { class: 'radio' }), h('div', { class: 'ic' }, icon('plus')), h('b', {}, 'Another server'),
        h('span', {}, 'Install a small agent on any Linux host with Docker. It dials out to this hub; no inbound ports needed.')));
    };
    const drawPanel = () => {
      clear(panel);
      if (wiz.serverId !== 'new') return;
      const name = h('input', { class: 'inp', placeholder: 'prod-eu-1', maxlength: '60' });
      const btn = h('button', { class: 'btn primary', type: 'button', onclick: async () => {
        if (!name.value.trim()) return toast('Give the server a name', 'bad');
        busy(btn, true, 'Creating…');
        try {
          const res = await api('POST', '/api/servers', { name: name.value.trim() });
          clear(panel).append(h('div', { class: 'ob-panel' }, tokenPanel(res, true)));
          wiz.serverId = res.id;
          const iv = setInterval(async () => {
            const list = await api('GET', '/api/servers').catch(() => []);
            const s = list.find((x) => x.id === res.id);
            if (s && s.online) { clearInterval(iv); toast(s.name + ' connected'); }
          }, 3000);
          onCleanup(() => clearInterval(iv));
        } catch (e) { fail(e); busy(btn, false); }
      } }, 'Create & get install command');
      panel.append(h('div', { class: 'ob-panel stack' }, h('label', { class: 'f' }, 'Name this server', h('div', { class: 'input-row' }, name, btn))));
      setTimeout(() => name.focus(), 30);
    };
    draw(); drawPanel();
    mount();
    body.append(h('h1', {}, 'Where should Dockup deploy?'), h('p', { class: 'lead' }, 'Pick the Docker host for your first project. You can add more servers any time.'),
      h('div', { class: 'mt16' }, choices), panel,
      nav('intro', h('button', { class: 'btn primary lg', type: 'button', onclick: () => {
        if (wiz.serverId === 'new') return toast('Create the server first, or pick an existing one', 'bad');
        go('#/welcome/project');
      } }, 'Continue', icon('right'))));
    return;
  }

  // ---------- 3. first project ----------
  if (step === 'project') {
    const target = servers.find((s) => s.id === wiz.serverId) || local;
    const localDocker = local && local.docker;
    if (wiz.kind === 'sample' && !localDocker) wiz.kind = 'git';
    const form = h('div');
    const choices = h('div', { class: 'choices' });
    const f = { name: '', repo: '', branch: 'main', composeFile: '', path: '' };
    const field = (k, label, attrs, hint) => h('label', { class: 'f' }, label, h('input', Object.assign({ class: 'inp' + (attrs && attrs.mono ? ' mono' : ''), value: f[k], oninput: (e) => { f[k] = e.target.value; } }, attrs || {})), hint ? h('span', { class: 'hint' }, hint) : null);
    const drawForm = () => {
      clear(form);
      if (wiz.kind === 'sample') {
        form.append(h('div', { class: 'ob-panel' }, h('div', { class: 'flex' }, icon('box'), h('b', {}, 'hello-dockup')),
          h('div', { class: 'hint mt8' }, 'Runs ', h('code', {}, 'traefik/whoami'), ' on this server: a tiny web service that answers with request details. It publishes no ports, so it can’t clash with anything. Remove it later with “Down” and “Delete”.')));
      } else if (wiz.kind === 'git') {
        form.append(h('div', { class: 'ob-panel fgrid' },
          field('name', 'Project name', { placeholder: 'payments-api' }),
          field('branch', 'Branch', { mono: true, placeholder: 'main' }),
          h('div', { class: 'full' }, field('repo', 'Repository URL', { mono: true, placeholder: 'https://github.com/acme/app.git' }, 'Public repos work right away. For private ones, add a credential later and select it in Configure.')),
          h('div', { class: 'full' }, field('composeFile', 'Compose file (optional)', { mono: true, placeholder: 'auto: compose.yaml, docker-compose.yml…' }))));
      } else {
        form.append(h('div', { class: 'ob-panel fgrid' },
          field('name', 'Project name', { placeholder: 'blog' }),
          field('path', 'Compose folder on the server', { mono: true, placeholder: '/opt/stacks/blog' }, 'An absolute path on ' + (target ? target.name : 'the server') + ' that contains compose.yaml.')));
      }
      setTimeout(() => { const i = form.querySelector('input'); if (i) i.focus(); }, 30);
    };
    const drawChoices = () => {
      clear(choices).append(
        h('button', { type: 'button', class: 'choice' + (wiz.kind === 'sample' ? ' sel' : ''), disabled: !localDocker, onclick: () => { wiz.kind = 'sample'; drawChoices(); drawForm(); } },
          h('span', { class: 'rec badge ok' }, 'Recommended'), h('div', { class: 'ic' }, icon('play')), h('b', {}, 'Try a sample stack'),
          h('span', {}, localDocker ? 'See a full deploy in ~30 seconds. No setup.' : 'Needs Docker on this server.')),
        h('button', { type: 'button', class: 'choice' + (wiz.kind === 'git' ? ' sel' : ''), onclick: () => { wiz.kind = 'git'; drawChoices(); drawForm(); } },
          h('span', { class: 'radio' }), h('div', { class: 'ic' }, icon('git')), h('b', {}, 'From a Git repository'), h('span', {}, 'Clone, build and deploy a repo with a compose file.')),
        h('button', { type: 'button', class: 'choice' + (wiz.kind === 'path' ? ' sel' : ''), onclick: () => { wiz.kind = 'path'; drawChoices(); drawForm(); } },
          h('span', { class: 'radio' }), h('div', { class: 'ic' }, icon('folder')), h('b', {}, 'From a folder on the server'), h('span', {}, 'Manage a stack that already lives on disk.')));
    };
    drawChoices(); drawForm();
    const create = h('button', { class: 'btn primary lg', type: 'button', onclick: async () => {
      busy(create, true, 'Creating…');
      try {
        let p;
        if (wiz.kind === 'sample') p = await api('POST', '/api/onboarding/sample');
        else {
          const src = wiz.kind === 'git' ? { kind: 'git', repo: f.repo.trim(), branch: f.branch.trim() || 'main', composeFile: f.composeFile.trim() } : { kind: 'path', path: f.path.trim() };
          p = await api('POST', '/api/projects', { name: f.name.trim(), serverId: (target || {}).id, source: src, params: [], notifyUrls: [] });
        }
        wiz.projectId = p.id; toast('Project ' + p.name + ' created');
        go('#/welcome/deploy');
      } catch (e) { fail(e); } finally { busy(create, false); }
    } }, 'Create project', icon('right'));
    mount();
    body.append(h('h1', {}, 'Add your first project'), h('p', { class: 'lead' }, 'A project is one Docker Compose stack on ' + (target ? target.name === 'local' ? 'this server' : target.name : 'a server') + '. Start with the sample to see the whole flow, or bring your own.'),
      h('div', { class: 'mt16' }, choices), form, nav('server', create));
    return;
  }

  // ---------- 4. first deploy ----------
  let pid = wiz.projectId || ob.sampleId || ob.firstProject;
  if (!pid) return go('#/welcome/project');
  let p;
  try { p = await api('GET', '/api/projects/' + pid); } catch (e) { return go('#/welcome/project'); }
  const sv = servers.find((s) => s.id === p.serverId);
  const area = h('div');
  const deployBtn = h('button', { class: 'btn go lg', type: 'button' }, icon('rocket'), 'Deploy ' + p.name);
  const hero = h('div', { class: 'deploy-hero' },
    h('div', {}, h('div', { class: 'flex' }, h('b', { style: { fontSize: '15px', color: 'var(--fg-strong)' } }, p.name), h('span', { class: 'tag' }, sv ? sv.name : '?')),
      h('div', { class: 'cell-sub', style: { maxWidth: '520px' } }, p.source.kind === 'git' ? p.source.repo + ' @ ' + p.source.branch : p.source.path)),
    deployBtn);
  const result = h('div');
  mount();
  body.append(h('h1', {}, 'Ship it'), h('p', { class: 'lead' }, 'Run the first deployment and watch every stage live. This is exactly what happens on each git push later.'),
    h('div', { class: 'mt16' }, hero), area, result);
  const showWin = (b) => {
    celebrate();
    const firstGit = p.source.kind === 'git' ? p : (summary.projects.find((x) => x.kind === 'git') || null);
    clear(result).append(h('div', { class: 'win mt16' },
      mascot('cheer', 'check', 'win-dh'), h('h1', { style: { justifyContent: 'center' } }, 'Your stack is live'),
      h('p', { class: 'lead', style: { margin: '6px auto 0' } }, p.name + ' deployed in ' + dur(buildDur(b) || 0) + ' on ' + (b.server || 'your server') + '. Nicely done.'),
      h('div', { class: 'next' },
        [[firstGit ? '#/projects/' + firstGit.id + '/webhook' : '#/projects/new', 'webhook', 'Deploy on every push', 'Add the webhook to GitHub or GitLab.'],
          ['#/users', 'users', 'Invite your team', 'Operators can deploy; viewers can watch.'],
          ['#/servers', 'server', 'Add another server', 'Run stacks anywhere with the agent.'],
          ['#/account', 'key', 'Automate with the API', 'Create a token for CI pipelines.']]
          .map(([href, ic, t, d]) => h('a', { href, onclick: () => setDismissed(true) }, h('span', { class: 'ic' }, icon(ic)), h('div', {}, h('b', {}, t), h('span', {}, d))))),
      h('div', { class: 'ob-actions', style: { justifyContent: 'center', gap: '10px' } },
        h('a', { class: 'btn lg', href: '#/projects/' + p.id, onclick: () => setDismissed(true) }, 'Open project'),
        h('button', { class: 'btn primary lg', type: 'button', onclick: () => finish('#/') }, 'Go to dashboard', icon('right')))));
    deployBtn.replaceWith(h('span', { class: 'badge ok' }, icon('check'), 'deployed'));
  };
  const showFail = (b) => {
    clear(result).append(h('div', { class: 'callout bad mt16' }, icon('alert'), h('div', { class: 'grow' }, h('b', {}, 'The deploy failed. '), b.reason || 'See the log for details.',
      h('div', { class: 'flex mt8 wrap' }, h('a', { class: 'btn sm', href: '#/builds/' + b.id }, icon('terminal'), 'Open full log'),
        h('a', { class: 'btn sm', href: '#/projects/' + p.id + '/edit' }, icon('edit'), 'Edit project'),
        h('button', { class: 'btn sm primary', type: 'button', onclick: () => run() }, icon('refresh'), 'Try again'),
        h('button', { class: 'btn sm ghost', type: 'button', onclick: () => finish('#/') }, 'Finish later')))));
    busy(deployBtn, false);
  };
  const run = async () => {
    busy(deployBtn, true, 'Deploying…'); clear(result);
    let b;
    try { b = await api('POST', '/api/projects/' + p.id + '/builds', { action: 'deploy' }); } catch (e) { fail(e); busy(deployBtn, false); return; }
    const stages = h('div', { class: 'mini-stages' });
    const con = h('div', { class: 'console mini' });
    const status = h('span', { class: 'm faint' }, 'queued…');
    clear(area).append(h('div', { class: 'mt16' }, h('div', { class: 'flex between' }, h('div', { class: 'ob-h', style: { margin: 0 } }, 'Live deployment #' + b.number), status), stages,
      h('div', { class: 'console-wrap' }, con)));
    let n = 0, buf = '';
    const add = (raw) => {
      const { ts, tx } = parseLine(raw);
      if (tx.startsWith('##[stage] ')) return;
      n++;
      con.append(h('div', { class: 'ln ' + lineClass(tx) }, h('span', { class: 'no' }, n), h('span', { class: 'tx' }, tx || ' ')));
      con.scrollTop = con.scrollHeight;
    };
    const drawStages = (nb) => {
      clear(stages).append((nb.stages || []).map((s) => h('div', { class: 'stage ' + s.status },
        h('span', { class: 'n' }, icon(s.status === 'success' ? 'check' : s.status === 'running' ? 'loader' : 'x'), STAGE_LABEL[s.name] || s.name),
        h('span', { class: 'd' }, s.status === 'running' ? '…' : dur(stageDur(s))))));
      status.textContent = nb.status === 'running' ? 'running · ' + dur(buildDur(nb) || 0) : nb.status;
    };
    const es = new EventSource('/api/builds/' + b.id + '/stream');
    onCleanup(() => es.close());
    es.addEventListener('log', (e) => { buf += JSON.parse(e.data); const parts = buf.split('\n'); buf = parts.pop(); parts.forEach(add); });
    es.addEventListener('build', (e) => drawStages(JSON.parse(e.data)));
    es.addEventListener('end', async () => {
      es.close(); if (buf) add(buf);
      const nb = await api('GET', '/api/builds/' + b.id).catch(() => null);
      if (!nb) return;
      drawStages(nb);
      if (nb.status === 'success') showWin(nb); else showFail(nb);
    });
  };
  deployBtn.addEventListener('click', run);
  body.append(nav('project', h('span')));
}

// =====================================================================
//  guide & tutorial
// =====================================================================
// Small builders for documentation pages. Text supports `code` and **bold**.
const md = (t) => richBold(t);
const dP = (t) => h('p', {}, md(t));
const dList = (items) => h('ul', { class: 'doc-list' }, items.map((t) => h('li', {}, md(t))));
const dSteps = (items) => h('ol', { class: 'doc-steps' }, items.map((t) => h('li', {}, Array.isArray(t) ? [h('b', { class: 'st-t' }, md(t[0])), h('div', {}, md(t[1]))] : md(t))));
const dCode = (label, text) => h('div', { class: 'doc-code' }, h('div', { class: 'doc-code-h' }, h('span', {}, label), copyBtn(text, label)), h('pre', { class: 'code' }, text));
const dNote = (kind, t) => h('div', { class: 'callout' + (kind ? ' ' + kind : '') }, icon(kind === 'info' ? 'info' : kind === 'bad' ? 'alert' : 'shield'), h('div', {}, md(t)));
const dTable = (head, rows) => h('div', { class: 'tbl-wrap' }, h('table', { class: 'doc-tbl' }, h('thead', {}, h('tr', {}, head.map((x) => h('th', {}, x)))),
  h('tbody', {}, rows.map((r) => h('tr', {}, r.map((c) => h('td', {}, md(c))))))));
const dH = (t) => h('h3', { class: 'doc-h3' }, t);

const SAMPLE_COMPOSE = `services:
  web:
    build: .                      # or: image: ghcr.io/acme/web:1.4.2
    restart: unless-stopped
    env_file: .env                # Dockup writes .env for git projects
    ports:
      - "\${WEB_PORT:-8080}:8080"
    volumes:
      - ./conf/firebase.json:/code/conf/firebase.json:ro   # a required file
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://localhost:8080/healthz"]
      interval: 10s
    depends_on: [db]

  db:
    image: postgres:16            # pin versions, never :latest in production
    restart: unless-stopped
    environment:
      POSTGRES_PASSWORD: \${DB_PASSWORD}
    volumes:
      - db-data:/var/lib/postgresql/data

volumes:
  db-data:`;
const SAMPLE_ENV = `# Server .env file or Dockup's encrypted variables
WEB_PORT=8080
DB_PASSWORD=change-me
# only if your code reads a file's location from a variable (any name it uses):
GOOGLE_APPLICATION_CREDENTIALS=/code/conf/firebase.json`;
const SAMPLE_GITIGNORE = `.env
secrets/
*.pem`;

const READY = [
  ['compose', 'The compose file is committed and runs with `docker compose up` on a clean machine'],
  ['secrets', 'No secrets in the repository: values are in a server .env file, encrypted variables or required files'],
  ['pinned', 'Images are pinned to versions (no `:latest` for production services)'],
  ['data', 'Persistent data lives in named volumes or host paths that are backed up'],
  ['health', 'A health check URL is set, so a broken release fails the deploy'],
  ['check', 'The pre-deploy check shows no problems'],
  ['first', 'The first deploy succeeded and the app answers'],
  ['auto', 'Deploys are automated: webhook, GitHub App or schedule'],
  ['notify', 'Failure notifications go to Slack, Discord or a webhook'],
  ['offline', 'An alert channel sends on **Server or service down** and **Back online**, so you hear when a server or a service stops'],
  ['rollback', 'A rollback has been tried once, so the team knows how'],
  ['https', 'Dockup is behind HTTPS and `DOCKUP_URL` is set'],
  ['backup', 'A Dockup backup from System Settings → Backup & move is kept somewhere safe, with its passphrase'],
  ['twostep', 'Admins sign in with a passkey or an authenticator app'],
];

// dCards: small tone cards for side-by-side ideas. tone carries meaning as
// everywhere else: ok, bad, warn, info, live, or none.
const dCards = (items) => h('div', { class: 'doc-cards' }, items.map(([ic, t, d, tone]) =>
  h('div', { class: 'doc-card' + (tone ? ' tone-' + tone : '') }, h('span', { class: 'ic' }, icon(ic)), h('b', {}, t), h('div', {}, md(d)))));

// Animated diagrams. Each one is a short sequence driven by one step clock
// (seq): step k marks the parts with data-s <= k as "on", holds the finished
// picture, then starts over, so every loop stays in order. The clock only
// runs while the diagram is on screen; reduced-motion users see the end state.
function seq(el, total, opts) {
  el._seq = Object.assign({ total, dt: 750, hold: 4, step: null }, opts || {});
  return el;
}
const ANIM = {
  // the path one deploy takes, lighting each stage in turn
  pipeline() {
    const st = ['Checkout', 'Prepare', 'Pre hook', 'Pull', 'Compose up', 'Health', 'Post hook'];
    const token = h('span', { class: 'an-token' });
    const el = h('div', { class: 'anim an-pipe', style: { '--n': st.length } },
      h('div', { class: 'an-pipe-row' }, st.map((x, i) => h('div', { class: 'an-st', dataset: { s: i + 1 } }, h('i', {}, icon('check')), h('span', {}, x))),
        h('div', { class: 'an-st live', dataset: { s: st.length + 1 } }, h('i', {}, icon('rocket')), h('span', {}, 'Live'))),
      h('div', { class: 'an-track' }, token),
      h('div', { class: 'an-cap' }, 'One deploy: every stage must pass before the next starts. A failure stops the run where it happened.'));
    return seq(el, st.length + 1, { dt: 700, step: (k, n) => { token.style.left = Math.min(1, k / n) * 100 + '%'; token.classList.toggle('on', k > 0); } });
  },
  // agents dial out to the hub; jobs flow down, logs flow back
  agent() {
    const el = h('div', { class: 'anim an-agent' },
      h('div', { class: 'an-box hub' }, icon('grid'), h('b', {}, 'Hub'), h('span', {}, 'this web app')),
      h('div', { class: 'an-wire' },
        h('div', { class: 'an-lane', dataset: { s: 1 } }, h('span', { class: 'an-pkt dial left' }), h('em', {}, '1. the agent connects out')),
        h('div', { class: 'an-lane', dataset: { s: 2 } }, h('span', { class: 'an-pkt job right' }, 'job'), h('em', {}, '2. a deploy job goes down')),
        h('div', { class: 'an-lane', dataset: { s: 4 } }, h('span', { class: 'an-pkt log left' }, 'log'), h('em', {}, '4. live log and result come back'))),
      h('div', { class: 'an-box srv' }, icon('server'), h('b', {}, 'Server'), h('span', {}, 'agent + Docker'),
        h('div', { class: 'an-ctr', dataset: { s: 3 } }, h('i'), h('i'), h('i')), h('em', { class: 'an-ctr-t', dataset: { s: 3 } }, '3. containers start')),
      h('div', { class: 'an-cap' }, 'No inbound ports on your servers: the agent opens the connection, the hub sends work down it.'));
    return seq(el, 4, { dt: 1300, hold: 2 });
  },
  // a failed release and the way back
  rollback() {
    const c = [['#13', 'ok', 'passed'], ['#14', 'ok', 'passed'], ['#15', 'ok', 'passed'], ['#16', 'bad', 'failed'], ['#17', 'back', 'rollback of #15']];
    const live = h('div', { class: 'an-live' }, icon('rocket'), 'live');
    const el = h('div', { class: 'anim an-roll' },
      h('div', { class: 'an-line' }, c.map(([n, t, l], i) => h('div', { class: 'an-c ' + t, dataset: { s: i === 4 ? 6 : i + 1 } }, h('i'), h('b', {}, n), h('span', {}, l)))),
      h('div', { class: 'an-arc', dataset: { s: 5 } }), live,
      h('div', { class: 'an-cap' }, '#16 failed, so production keeps running #15. "Roll back to #15" redeploys that exact commit as a new build, #17.'));
    // where "live" sits after each step: the newest passed build
    const at = [null, 0, 1, 2, 2, 2, 4];
    return seq(el, 6, { dt: 1000, hold: 3, step: (k) => { const x = at[Math.min(k, 6)]; live.classList.toggle('on', x !== null); if (x !== null) live.style.left = (10 + x * 20) + '%'; } });
  },
  // how the stage view fills in, build by build
  stages() {
    const rows = [['#9', 'ok', [1, 1, 1, 1, 1]], ['#8', 'bad', [1, 1, 1, 2, 0]], ['#7', 'ok', [1, 1, 3, 1, 1]]];
    let n = 0;
    const el = h('div', { class: 'anim an-sv' },
      h('div', { class: 'an-sv-g' }, h('span'), ['Checkout', 'Pull', 'Up', 'Health', 'Post'].map((x) => h('span', { class: 'hd' }, x)),
        rows.slice().reverse().map(([b, t, cells]) => { // oldest build first in time, shown newest on top
          const start = n; n += 6;
          return { b, t, cells, start };
        }).reverse().map(({ b, t, cells, start }) => [h('span', { class: 'bn ' + t, dataset: { s: start + 1 } }, b),
          cells.map((c, i) => h('span', { class: 'cl ' + ['none', 'ok', 'bad', 'slow'][c], dataset: { s: start + 2 + i } }, c === 2 ? 'failed' : c === 3 ? 'slow' : ''))])),
      h('div', { class: 'an-cap' }, 'Rows are builds (newest on top), columns are stages. Green passed, deeper green "slow" took much longer than usual, pink failed, empty was never reached.'));
    return seq(el, n, { dt: 260, hold: 10 });
  },
  // the colour language
  colors() {
    return dCards([['check', 'Green', 'Healthy. Passed. Nothing to do.', 'ok'], ['alert', 'Pink', 'Failing **now**. Look here first.', 'bad'],
      ['clock', 'Yellow', 'Needs attention soon: a server offline, a low pass rate.', 'warn'], ['activity', 'Indigo', 'Running, or plain information.', 'info'],
      ['grid', 'Lime', 'Where you are in the sidebar.', 'live']]);
  },
};
// run each diagram's step clock while it is on screen
function playWhenSeen(root) {
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const set = (el, k) => {
    const q = el._seq;
    el.querySelectorAll('[data-s]').forEach((x) => x.classList.toggle('on', +x.dataset.s <= k));
    if (q.step) q.step(k, q.total);
  };
  const timers = new Map();
  const start = (el) => {
    if (timers.has(el)) return;
    let k = 0;
    set(el, 0);
    timers.set(el, setInterval(() => { k = k >= el._seq.total + el._seq.hold ? 0 : k + 1; set(el, Math.min(k, el._seq.total)); }, el._seq.dt));
  };
  const stop = (el) => { clearInterval(timers.get(el)); timers.delete(el); };
  const all = [...root.querySelectorAll('.anim')].filter((a) => a._seq);
  if (reduce || !('IntersectionObserver' in window)) { all.forEach((a) => set(a, a._seq.total)); return; }
  const io = new IntersectionObserver((es) => es.forEach((e) => (e.isIntersecting ? start(e.target) : stop(e.target))), { threshold: 0.3 });
  all.forEach((a) => { set(a, a._seq.total); io.observe(a); });
  onCleanup(() => { io.disconnect(); timers.forEach((t) => clearInterval(t)); timers.clear(); });
}

const GUIDE = [
  { id: 'overview', title: 'How Dockup works', icon: 'activity', lead: 'Four ideas, and the path every deploy takes.', body: () => [
    dCards([
      ['grid', 'Hub', 'This web app. It stores projects, runs the queue and keeps every build log.', 'info'],
      ['server', 'Server', 'A machine with Docker that runs stacks: the hub\'s own, or a remote one running the Dockup agent.', null],
      ['folder', 'Project', 'One Docker Compose stack on one server, from a git repository or a folder on the server.', null],
      ['terminal', 'Build', 'One run of an action on a project (deploy, restart, pull, stop, down, rollback), with its own log.', null],
    ]),
    dH('How the hub and your servers talk'),
    ANIM.agent(),
    dH('What a deploy does'),
    ANIM.pipeline(),
    dP('Each stage is folded in the build console, with secrets masked. If a stage fails, the deploy stops there and the console explains the most likely fix.'),
    dH('Who can do what'),
    dCards([
      ['eye', 'Viewer', 'See projects, builds and logs.', null],
      ['rocket', 'Operator', 'Everything a viewer can, plus deploy, restart, stop and roll back to an earlier successful commit.', null],
      ['shield', 'Admin', 'Everything, including project settings, credentials, servers, users and system settings. Hooks and compose files run with full privileges, so only admins edit projects.', null],
    ]),
    dP('A role can cover every project, or only chosen servers and projects: see **Team, sign-in & access** below.'),
  ] },
  { id: 'screens', title: 'Find your way around', icon: 'grid', lead: 'Where everything lives, and how to read the colours.', body: () => [
    dH('Colour means status'),
    ANIM.colors(),
    dP('Big coloured cards are reserved for headline numbers; tables, logs and forms stay calm. A failure only turns a card pink while it is still the latest result: once a later build passes, the card says **Fixed since**.'),
    dH('The sidebar'),
    dP('Each section unfolds into its sub-pages while you are in it; the chevron opens or closes any section by hand, and your choice is kept.'),
    dTable(['Section', 'Inside'], [
      ['**Dashboard**', 'Your own board of widgets. It starts with four KPI tiles (pass rate, deployments today, servers online, syncs in step) and four chart panels, each a different kind of chart (builds per day as a stacked area, project health as one square per project, sync health as a gauge with a strip of the latest runs, projects per server as bars). Press **Customize** to drag widgets by their handle, resize them by the corner or from their menu, remove them, or **Add widgets** from a library of up to 4 chart panels (also a 10-week build calendar) and many KPI tiles (time to recover, failed builds, median deploy time with the change on the week before, queue, approvals, sync runs and more). **Reset** goes back to the default. KPI tiles take a solid status colour (green, amber, red or blue) with white text, the same tile on every page; chart panels stay white and show colour only in their bars, lines and segments. Dockhand shows the mood. Lines at the top say what needs you. Saved per account in this browser.'],
      ['**Projects & Sync**', 'Two parts with one tab strip. **Projects**: every project as a card in sections you can rename, collapse and drag cards between, as rows or a board of columns (Customize sets card width and size), filtered by folder chips. **Sync**: every sync as a card like a project card (source or how many sources, target, mode, triggers, last 12 runs, Run now), in sections by kind or by status, with the same filter, sort, Rows or Board and Customize. A sync\'s own page shows its last run, runs kept, how often it worked and a typical run time on top, the source → target flow and its runs beside short lists for when it runs, Commit as and Alerts. **New compose project**, **New sync** and **From a file** sit in the header; each project is also listed by name.'],
      ['**Activity & Logs**', 'One page, five sections: **Live now** (approvals, the build queue, what is down, running syncs, latest deployments), **Build logs** (every build, grouped by day, project, server or status), **Sync runs**, **Offline & skipped** and, for admins, the **Audit trail** with Export CSV.'],
      ['**Servers**', 'The hub and every agent: Add server, **Running stacks** to adopt, **Build slots**, and updating agents.'],
      ['**Credentials**', 'Git tokens and deploy keys, registry logins, secret text, alert channels, S3 and Google Drive keys (admins).'],
      ['**Users & Roles**', 'Tiles for people, 2-step sign-in, invites and anyone with no way in; a table of people you can search and filter by role, with a role switch on each row and a menu for **Edit access**, **Sign-in methods**, **Reset password**, **Reset 2-step sign-in** and **Remove**; and a guide to what each role can do. Add user and the editors open as a side panel in short numbered sections.'],
      ['**System Settings**', 'GitHub App, sign-in providers, auto sign-up, instance information and **Backup & move**.'],
    ]),
    dH('A project page'),
    dCards([
      ['grid', 'Overview', 'Last good build, whether it is failing now, stack health, average time, and the latest stage view.', null],
      ['columns', 'Stage view', 'The pipeline grid: one row per build, one column per stage.', null],
      ['history', 'Build control', 'Every build with its console, re-run and roll back.', null],
      ['box', 'Configuration', 'The settings, read-only, with an Edit link per section for admins.', null],
      ['loadbalancer', 'Load balancer', 'Run one service as 1 to 3 copies that start and stop with CPU load.', null],
      ['branch', 'Previews', 'A short-lived stack and link for each open pull request (git projects).', null],
      ['webhook', 'Webhook & API', 'The webhook URL and secret, and how to deploy from CI (project admins).', null],
    ]),
    dP('A project that deploys a Dockerfile also gets a **Compose** tab with the compose file Dockup writes for it. Admins can give each project its own logo under **Configure → General → Project icon**.'),
    dH('On your phone'),
    dP('The panel works on phone screens. Tabs at the bottom open Home, Projects, Logs (it reads **Approve** with a count when deploys wait) and Servers, and **Menu** opens the full side menu. Add it to your home screen to open it like an app.'),
    dH('Reading the stage view'),
    ANIM.stages(),
  ] },
  { id: 'prepare', n: 1, title: 'Prepare your repository', icon: 'git', lead: 'A stack that deploys cleanly anywhere is the whole trick. Do this before you open Dockup.', body: () => [
    dList([
      '**Commit a compose file**: `compose.yaml` or `docker-compose.yml` at the repository root, or anywhere you then point Dockup to.',
      '**Keep secrets out of git.** Refer to them as `${VARIABLES}` and give the values to Dockup (step 4). Add `.env` to `.gitignore`.',
      '**Pin image versions** (`postgres:16`, `ghcr.io/acme/web:1.4.2`). `:latest` changes under you and makes rollbacks meaningless.',
      '**Store data in named volumes** (or host paths you back up). Containers are recreated on every deploy.',
      '**Add a health endpoint** such as `/healthz` that answers 200 only when the app really works.',
      '**Use relative paths** for bind mounts and build contexts: they are resolved from the compose file\'s folder.',
      'Set `restart: unless-stopped`, so services come back after a server reboot.',
    ]),
    dCode('compose.yaml (example)', SAMPLE_COMPOSE),
    dCode('.gitignore', SAMPLE_GITIGNORE),
    dNote('info', 'Test it once on any machine: `docker compose config` must print the stack without errors, and `docker compose up` must start it from a fresh clone.'),
  ] },
  { id: 'server', n: 2, title: 'Pick the server', icon: 'server', lead: 'Where the stack will run.', body: () => [
    dList([
      '**This server**: works when the hub can reach Docker (the `/var/run/docker.sock` socket, or Docker installed for the .deb).',
      '**Another server**: open **Servers → Add server**, copy the install command and run it there. The agent appears online within seconds; it needs Docker with the compose plugin, and no inbound ports.',
    ]),
    dNote('', 'When Dockup itself runs in a container, any folder it must use on the host (compose folders, checkout folders) has to be mounted **at the same path inside and outside** the container, for example `- /opt/stacks:/opt/stacks`. Compose hands absolute paths to the host\'s Docker daemon.'),
  ] },
  { id: 'source', n: 3, title: 'Connect the source', icon: 'folder', lead: 'Projects → New compose project → General and Source & Compose.', body: () => [
    dTable(['Choose', 'When', 'Dockup will'], [
      ['**Git repository**', 'The stack lives in git (recommended).', 'Clone it, check out the branch on every deploy and record the commit, so you can roll back.'],
      ['**Compose path on server**', 'The stack is a folder you manage on the server.', 'Run compose in that folder as it is. No commits, so no rollback.'],
    ]),
    dH('Git access'),
    dList([
      '**Public repository**: nothing to set up.',
      '**GitHub**: connect the **GitHub App** under System Settings, install it on the repositories, then pick the repository from the list. Dockup uses short-lived tokens limited to that repository, and pushes deploy without a webhook.',
      '**Any other host**: add a credential under **Credentials**: a token for `https://` URLs, or a deploy key (SSH private key) for `git@` URLs. Never put a token in the URL.',
    ]),
    dNote('', 'Code is only fetched over **https://** or **SSH**. Plain `http://` and `git://` repositories are refused, because anyone on the way could change the code you deploy. On a closed network, `DOCKUP_ALLOW_INSECURE=1` lifts this.'),
    dH('The other fields'),
    dList([
      '**Branch**: what gets deployed, usually `main` or `production`.',
      '**Compose file**: leave it on auto for a root `compose.yaml`; otherwise give the path from the repository root, such as `deploy/docker-compose.prod.yml`. The pre-deploy check lists the compose files it finds, ready to pick.',
      '**Checkout folder** (optional): where the repository is cloned on the server. Empty uses Dockup\'s data folder. A chosen folder must be new or empty.',
      '**Name**: also decides the Compose project name, fixed when the project is created. Renaming later never orphans the running containers; two projects whose names would give the same Compose name on one server are refused.',
    ]),
    dH('Other ways to start a project'),
    dTable(['You have', 'Do this'], [
      ['**A stack already running on the server**', 'Servers → **Running stacks** (or **Find running stacks** in Source & Compose), then **Adopt**. Dockup makes a project with the same compose files and project name; nothing is redeployed.'],
      ['**Only a Dockerfile, no compose file**', 'Source & Compose → How it deploys → **Dockerfile only**. Dockup writes a small compose file at each deploy, outside your repository; the pre-deploy check offers this when it finds a Dockerfile.'],
      ['**Settings in a file**', 'Projects → **From a file**, or **Configure → Template** on a project: download a fill-in-the-blanks file, upload it filled in, or **Load from git** to read `.dockup/dockup.yml`. Every change is listed before you save; secrets are never in the file.'],
    ]),
    dNote('info', 'Tick **.dockup/dockup.yml in the source** under Source & Compose and each deploy reads the compose file, profiles, health check, hooks and trigger rules from the repository, like a Jenkinsfile. A mistake in the file fails the deploy with its line number.'),
  ] },
  { id: 'env', n: 4, title: 'Environment, secrets & files', icon: 'key', lead: 'Configuration Dockup supplies at deploy time, so nothing secret sits in git.', body: () => [
    dTable(['Mechanism', 'Use it for', 'How it reaches the stack'], [
      ['**Server .env file**', 'Values already kept in a file on the server.', 'Fills `${VARS}` in the compose file. For git projects it is also written as `.env` beside the compose file during the run, for `env_file: .env`.'],
      ['**Encrypted variables**', 'Secrets and settings you manage in Dockup.', 'Stored encrypted (AES-256-GCM); added after the server file, so they win. Masked in logs.'],
      ['**Deploy parameters**', 'Values chosen per deploy, such as `RUN_MIGRATIONS=yes`.', 'Asked on "Deploy with parameters" and exported as environment variables. Mark secret ones as secret.'],
      ['**Required files**', 'Files: a service-account `.json`, a TLS `.pem`, a license.', 'Copied from the server path to a path beside the compose file before every deploy, and kept for the containers.'],
    ]),
    dCode('.env (example)', SAMPLE_ENV),
    dH('Using a required file'),
    dSteps([
      ['Put the file on the server', 'For example `/etc/dockup/app/firebase.json`, readable by Dockup.'],
      ['Mount it in the compose file, as usual', '`- ./conf/firebase.json:/code/conf/firebase.json:ro`. The left side is relative to the compose file; the right side is wherever your app looks.'],
      ['Add it under Required files', 'Server path `/etc/dockup/app/firebase.json`, destination `conf/firebase.json`: the left side of that volume line. Dockup puts the file exactly there before every deploy, so the compose file needs no change and no variable.'],
      ['Need the path in .env?', 'The Required files panel shows it, ready to copy: `./conf/firebase.json`, relative to the compose file. Use it as the value of whichever variable your compose file reads (for example in a volume line). If your app itself reads the location, give it the path **inside** the container (`/code/conf/firebase.json`).'],
    ]),
    dNote('info', 'A container sees a file only once it is mounted with a volume line. The destination uses the same base as compose\'s `./` paths: the compose file\'s folder.'),
    dH('Private images and secrets for hooks'),
    dList([
      '**Registry logins**: add one under **Credentials → Add credential → Registry login** (Docker Hub, GHCR, Amazon ECR or any registry) and pick the servers it logs in on. A project can add its own under **Configure → Build Steps → Registry logins**. No `docker login` on the server is needed.',
      '**Hook secrets**: save a value as a **Secret text** credential, then name it under **Configure → Build Steps → Hook secrets**. The pre- and post-deploy commands get it as an environment variable; compose and the containers do not. It is masked in the log.',
    ]),
    dNote('', 'Agents get registry logins and hook secrets with each job, so update agents from **Servers** first.'),
  ] },
  { id: 'lifecycle', n: 5, title: 'Health check & hooks', icon: 'shield', lead: 'Build Steps & Lifecycle: make a bad release fail loudly instead of quietly.', body: () => [
    dList([
      '**Health check URL**: polled after deploy, rollback and restart until it answers below 400, for up to the timeout (60 seconds by default). If it never does, the build fails and you are notified.',
      '**Pre-deploy command**: runs in the compose folder before images are pulled and built; a failure stops the deploy. Good for backups or migrations that must run first.',
      '**Post-deploy command**: runs after a successful deploy, for example `docker image prune -f`.',
      '**Pull images before deploy** fetches newer images for services with an `image:`; **Build cache** picks whether deploys build with the Docker cache (faster) or without it (from scratch, `--no-cache`); the Deploy menu can run one deploy the other way.',
      '**Roll back when the health check fails** (on by default): if a deploy fails its health check, Dockup deploys the last good commit again by itself. It needs a health check URL and a git source, and does not wait for approval. It brings back code, not data, so turn it off if your pre-deploy hook changes the database in a way the old code cannot read.',
      '**Deploy timeout**: a build that runs longer (30 minutes unless you set 1 to 1440) is stopped and fails, so a hung pull or hook does not hold up the queue.',
    ]),
    dNote('', 'When Dockup runs in a container, `localhost` is Dockup, not your app. Use the server\'s address or the published port, for example `http://172.17.0.1:8080/healthz`.'),
  ] },
  { id: 'deploy', n: 6, title: 'Check, then deploy', icon: 'rocket', lead: 'Catch mistakes before they cost a failed deploy.', body: () => [
    dSteps([
      ['Run the pre-deploy check', 'In the project form, click **Check configuration**. It tests the server, repository access and branch, the compose file, env file and required files, and offers one-click fixes. Nothing is deployed.'],
      ['Create the project', 'Fix anything marked as a problem, then **Create project**.'],
      ['Deploy', 'Press **Deploy** on the project page and watch the console. Each stage turns green as it finishes; **Activity & Logs → Live now** shows it live too.'],
      ['Confirm', 'Open the app. The project page shows the commit that is live, its duration and the health result.'],
    ]),
    ANIM.pipeline(),
    dNote('info', 'If a deploy fails, open its console: a **Likely cause** box at the top names the failing stage, step, command and exit code with the telling log lines, and a hint says what to change. **Check configuration** on that page re-runs the check with your current settings.'),
    dP('Every deploy also records its compose file and env. The build page\'s **Compose & env** section shows what changed since the last good deploy, with secrets fingerprinted, never shown.'),
  ] },
  { id: 'automate', n: 7, title: 'Automate deploys', icon: 'webhook', lead: 'Deploy on push, on a schedule, or from CI.', body: () => [
    dH('Webhook from your git host'),
    dSteps([
      ['Copy the URL and secret', 'Project → **Webhook** tab: Payload URL and Secret.'],
      ['GitHub or Gitea', 'Repository Settings → Webhooks → Add webhook. Content type `application/json`, the secret, and "Just the push event". Dockup verifies the HMAC-SHA256 signature.'],
      ['GitLab', 'Settings → Webhooks. Put the secret in **Secret token** and tick Push events.'],
      ['Push', 'Only pushes to the project\'s branch deploy. Repositories connected through the GitHub App need no webhook at all.'],
    ]),
    dH('Schedule'),
    dP('Triggers & Scheduling → **Schedule**, in cron format (`0 3 * * *` is every day at 03:00 server time). Tick **Poll git** to deploy only when the branch has new commits.'),
    dH('From CI or scripts'),
    dCode('API trigger', 'curl -X POST -H "Authorization: Bearer dk_YOUR_TOKEN" -H "Content-Type: application/json" \\\n  -d \'{"action":"deploy"}\' ' + location.origin + '/api/projects/PROJECT_ID/builds'),
    dP('Create the token under **Account → API tokens**. Actions: `deploy`, `restart`, `pull`, `stop`, `down`, and `rollback` with `"commit"`.'),
    dH('Choose which pushes deploy'),
    dP('Triggers & Scheduling → **Trigger rules for pushes**: deploy on branch pushes, on tags only (`v*, release-*`), or both, and deploy only when some paths change or never for others (`docs/**`, `*.md`). Turned-away pushes are listed under **Skipped pushes** on Activity with the reason.'),
    dH('Deploy one project after another'),
    dP('Triggers & Scheduling → **Deploy chain**: tick the projects this one deploys after, for example the frontend after the API. It starts after a successful deploy of the earlier project; loops are refused.'),
    dH('Pull request previews'),
    dP('On the **Previews** tab, a project that uses the GitHub App can give every open pull request its own stack, port and link. It is redeployed on each push and removed when the pull request closes.'),
    dH('Copy code to another place'),
    dP('**Projects & Sync → Sync** keeps a branch of one repository in step with another (fast-forward only, or mirror), or sends it as a zip to S3, R2, B2, MinIO or Google Drive, on push, on a schedule or by hand.'),
    dP('**New sync** (in the header of Projects & Sync, beside **New compose project**) and a sync\'s **Edit** open the sync editor: a rail of sections on the left (General, Sources, Target or Archive & destinations, Commits, When it runs, Alerts, Check), one section at a time on the right, and a save bar. A new sync walks through them with **Continue** and ends with **Check & create**.'),
    dP('One sync can take several sources into one target. Under **Edit → Sources**, **Add another source** (up to 10): for repo to repo, each source has its own **Into target branch** of the one target repository; for repo to storage, each has its own **Into folder** under every destination (made if missing). Two sources can never go to the same branch or folder. Each source runs on its own: a push to one runs only that source, **Run all** runs every one, and the sync\'s page shows one row per source, each with its own link to its target branch or folder, its own last run (and why it failed), **Run**, log and webhook address. Mirror pushes only each source\'s own branch; the target\'s other branches are never touched.'),
    dP('To have the target show one person instead of the original authors, pick **Commit as one user** under a repo to repo sync\'s **Edit → Commits** and enter a name and email (and, if you like, a different committer and a message template). Each run then adds one new commit with the source\'s files on top of the target\'s history, and skips it when nothing changed. GitHub links the commit to an account only if the email is on it; pushing still uses the target\'s access.'),
    dP('Under a sync\'s **Edit → Alerts**, pick saved Telegram, Discord, Slack or email credentials and when it sends: **When it starts** (says whether a push, the webhook, the schedule or a person started it), **Worked**, **Failed**, **Works again** and **Cancelled**. New syncs start with Failed and Works again, so a sync that runs on every push stays quiet while all is well.'),
  ] },
  { id: 'operate', n: 8, title: 'Operate day to day', icon: 'terminal', lead: 'What the actions do, and staying informed.', body: () => [
    dH('When a deploy fails'),
    ANIM.rollback(),
    dP('A failed build\'s page leads with **Roll back to #N**, the last commit that deployed successfully, as long as the failure is still the latest result. You can only roll back to commits this project already deployed successfully, so nobody can ship an unreviewed branch this way.'),
    dH('The actions'),
    dTable(['Action', 'What happens'], [
      ['**Deploy**', 'Checkout, build and `docker compose up -d`, then the health check and hooks.'],
      ['**Roll back**', 'Redeploys the commit of an earlier successful build (Build control → Rollback here). The branch is not changed; the next normal deploy returns to its head.'],
      ['**Deploy branch**', 'Deploys another branch of a git project once, for testing (project admins). The saved branch is not changed; the next push, schedule or Deploy goes back to it.'],
      ['**Restart**', 'Restarts the running containers without rebuilding, then runs the health check.'],
      ['**Pull**', 'Fetches newer images.'],
      ['**Stop / Down**', 'Stop keeps the containers; Down removes them (volumes are kept).'],
    ]),
    dList([
      '**Notifications**: save a Telegram, Discord, Slack or email credential under Credentials, then in Retention & Alerts pick the service, choose the saved credentials and the events, and press Send test. Any other JSON endpoint goes under Generic webhooks.',
      '**Offline alerts**: tick **Server or service down** and **Back online** on an alert channel to hear when the project\'s server goes offline or a service of its stack stops. See below.',
      '**Activity & Logs → Live now**: what is running right now, with Cancel, deploys waiting for approval, what is down, running syncs and the latest deployments.',
      '**Activity & Logs → Build logs**: group by day to see what happened when, by project to compare stacks, or by status to clean up failures. **Sync runs** lists every run of every sync with its log, and **Offline & skipped** lists outages and pushes the trigger rules skipped.',
      '**History**: keep 50 builds per project by default (Retention & Alerts → Builds to keep); older logs are removed. Builds and the audit log live in a small SQLite file, `history.db`, so memory stays flat as history grows.',
      '**Activity & Logs → Audit trail**: every settings change, secret view and deploy is recorded (admins).',
    ]),
    dH('Server and service offline alerts'),
    dP('Dockup tells you once when a server or a service goes down, and once when it is back. It only uses what it already sees: whether the agent reports to the hub, and the state of the stack\'s containers. It is not a monitoring system; keep your own for metrics and URL checks.'),
    dTable(['What', 'Counts as down when', 'Set it in'], [
      ['**Server**', 'Its agent is not connected or stopped reporting, or Docker on it cannot be reached. The hub\'s own server only counts when Docker cannot be reached.', 'Servers → **⋯** → **Offline alerts**: on or off, the grace period (2 minutes by default) and saved credentials that also get them.'],
      ['**Service**', 'A container keeps restarting (3 restarts in 5 minutes) or is unhealthy, or none of its containers runs: it exited with an error, never started, is paused or was removed outside Dockup. Exit code 0 counts as a finished job, and the load balancer\'s stopped spare copies are fine.', 'Configure → Retention & Alerts → **Offline alerts**: on or off and the grace period (1 minute by default).'],
    ]),
    dList([
      'Alert channels that tick **Server or service down** get the down message, those that tick **Back online** get the recovery, with how long it lasted. New channels tick both.',
      'A server alert also goes to the channels of every project on it. Each saved credential gets one message, and services that go down together come in one message.',
      'No alert while Dockup deploys, restarts, stops or takes the stack down, for 45 seconds after, while an agent updates itself, or for a grace period after the hub restarts. After **Stop** or **Down** the project is not watched until its next deploy.',
      'Down servers and services show on the server card, the project page, the project card, on the Dashboard and under Activity & Logs, and each change is in the audit trail.',
      'Service alerts need agents of this version or later: older agents get a note on their server card, and their projects only get server alerts until they are updated.',
    ]),
  ] },
  { id: 'production', n: 9, title: 'Production safety & scale', icon: 'shield', lead: 'Optional settings for stacks where a bad release costs real money.', body: () => [
    dH('Production approvals'),
    dP('Triggers & Scheduling → **Production approvals**: every deploy and rollback waits until an admin of the project approves it, whatever started it. By default the person who started it cannot approve it; turn on self-approval if you are the only admin. Requests expire after 24 hours unless you set another time.'),
    dList([
      'Waiting deploys show on the Dashboard as a line that needs you, under Activity & Logs → Live now with **Approve** and **Reject**, in the top bar, on the project and on the build page. Every alert channel is told.',
      'Restart, stop, down and pull do not wait. An automatic rollback does not wait either.',
    ]),
    dH('Load balancer and autoscale'),
    dP('On the **Load balancer** tab, run one service as 1 to 3 copies behind a small load balancer on the project\'s server. Each deploy creates every copy and keeps one running; a copy starts when average CPU stays above your limit for 30 seconds, and stops after 5 minutes below the lower one.'),
    dList([
      'The service must not set `container_name` or publish a host port: remove its `ports:` line (`expose:` is fine). The load balancer publishes the port instead, so point your domain or reverse proxy at it.',
      'Copies must be interchangeable: keep sessions and uploads in a database, Redis or a shared volume.',
      'Changes apply on the next deploy.',
    ]),
    dH('Build slots'),
    dP('Servers → the server\'s **⋯** menu → **Build slots**: cap how many builds run on that server at once, so a small VPS does not run out of memory. Builds over the cap wait in the queue and start oldest first.'),
  ] },
  { id: 'team', title: 'Team, sign-in & access', icon: 'users', lead: 'Who can sign in, how, and what each person can touch.', body: () => [
    dH('Access per server and project'),
    dP('**Users & Roles → ⋯ → Edit access** gives each person either **All projects** with one role, or **Selected servers and projects** with a role on each. A server role covers every project on that server, including later ones; where two roles apply, the higher one counts.'),
    dP('Someone on selected servers and projects sees only those, everywhere (API tokens too), and never the hub-wide pages: users, settings, credentials, audit log, backups or Sync.'),
    dH('Passkeys and authenticator apps'),
    dList([
      '**Account & Security** opens with tiles for your authenticator app, passkeys, reset messages and sessions, and lets every person add a **passkey** (sign in with a fingerprint, face or device PIN, no password) and an **authenticator app** (a 6-digit code after the password or SSO sign-in, with 10 recovery codes).',
      'Passkeys need the hub on `https://` with a domain name and `DOCKUP_URL` set.',
      'Installed as an app (Chrome **Install** or Safari **Add to Dock**), Dockup only sees the passkeys of the browser and Chrome profile it was installed from, at the address it was installed from. The sign-in page warns when the app is on another address than `DOCKUP_URL`.',
      'Lost phone or key: use a recovery code, or an admin presses **Reset 2-step** on Users & Roles. If the only admin is locked out, start the hub once with `DOCKUP_RESET_2FA=<login>`.',
      'Admins and operators without an authenticator app or passkey get a reminder every day, and admins see a **No 2-step** chip on them in Users & Roles.',
    ]),
    dH('Forgot password'),
    dP('Press **Forgot password?** on the sign-in page and enter your username or email. Dockup makes a reset code that works once, for 15 minutes, and opens a panel right there that asks for it. It tries to get the code to you in this order:'),
    dList([
      '**Authenticator app**: if your account has one, type its 6-digit code (or a recovery code) in place of the reset code. With the reset code instead, the panel asks for the app\'s code too, so the reset code alone is not enough.',
      '**Your own reset channel**: your private Telegram chat or your email, set under **Account & Security → Password reset messages** (it needs your current password). Group chats and project alert channels never get the code.',
      '**The hub log** when there is no channel or sending fails: `docker logs dockup`.',
      '**A protected file on the server, always**: `docker exec dockup sh -c \'cat /var/lib/dockup/password-reset/*.txt\'`. The folder is 0700 and the file 0600; Dockup deletes it when the code is used or expires.',
    ]),
    dP('Type the code in the panel, then your new password. The code only works for the account you entered, and a reset signs out every session of the account, goes in the audit log and is reported to the other admins.'),
    dNote('', '`DOCKUP_DEV_MODE=1` skips the authenticator code on resets, for a hub on your own machine. Admins get a popup asking to turn it off when the hub is opened at a real address.'),
    dH('Sessions end when idle'),
    dP('After no activity, admins are signed out after 1 hour, operators after 30 minutes and viewers after 15 minutes, with a warning and **Stay signed in** two minutes before. API tokens are not affected.'),
  ] },
  { id: 'backup', title: 'Backups & moving', icon: 'download', lead: 'One encrypted file holds the whole hub, so moving to a new server feels like nothing changed.', body: () => [
    dList([
      '**Make a backup**: System Settings → **Backup & move**, or `docker exec -it dockup dockup backup --out /var/lib/dockup/hub.dockup`. It holds projects, servers, credentials, users with their passkeys, settings, project icons and, by default, build history and the env and required files from every server. Keep the passphrase with it: without it the file cannot be opened.',
      '**Restore**: on a fresh hub, choose **Restore from backup** on the first screen and enter the setup code, the file and the passphrase.',
      '**Move the hub**: press **Move this hub** on the old one (it stops scheduled and webhook deploys), back up, restore on the new server, enter the new address under **Point agents to the new hub** on the old one, then open **Finish move** on the new one and press **Redeploy all**.',
      '**Move an agent**: Servers → the server\'s menu → **Move to another machine**. Start the agent on the new machine with the same hub address and token; it takes the server over and gets its saved files back. Then press **Redeploy all** on the server card.',
    ]),
    dNote('', 'A backup never holds your apps\' volumes or databases: back those up yourself. Agents have to run the hub\'s version for their files to be collected.'),
  ] },
  { id: 'ready', title: 'Readiness checklist', icon: 'check', lead: 'Tick these off before you call a project production ready. Your ticks are saved in this browser.', body: () => {
    let st = {};
    try { st = JSON.parse(localStorage.getItem('dockup.guide.ready') || '{}'); } catch (e) { st = {}; }
    const count = h('b');
    const bar = h('i');
    const upd = () => { const n = READY.filter(([k]) => st[k]).length; count.textContent = n + ' of ' + READY.length; bar.style.width = Math.round(n / READY.length * 100) + '%'; };
    const list = h('div', { class: 'doc-ready' }, READY.map(([k, t]) => {
      const el = h('input', { type: 'checkbox', checked: !!st[k] });
      el.addEventListener('change', () => { st[k] = el.checked; localStorage.setItem('dockup.guide.ready', JSON.stringify(st)); upd(); });
      return h('label', { class: 'check' }, el, h('div', {}, md(t)));
    }));
    upd();
    return [h('div', { class: 'flex between' }, h('span', { class: 'hint' }, count, ' done'), h('div', { class: 'bar', style: { width: '200px' } }, bar)), list];
  } },
  { id: 'trouble', title: 'Troubleshooting', icon: 'alert', lead: 'The errors new projects hit most, and the fix.', body: () => [
    dTable(['You see', 'Do this'], [
      ['`no compose file found`', 'Set **Compose file** to the path shown in the error, or run the check and pick it from the list.'],
      ['`git clone` fails / `Authentication failed`', 'Private repository: connect the GitHub App or add a credential and select it. SSH URLs need a deploy key, https URLs a token.'],
      ['`branch not found`', 'Check the branch name; the check lists the branches it can see.'],
      ['`env file not found`', 'Use an absolute path on the server. When Dockup runs in Docker, mount the host read-only: `- /:/host:ro`.'],
      ['`required file ... not found`', 'Check the server path and that Dockup can read it (`chmod 644`, or 640 with Dockup\'s group).'],
      ['`not mounted into the Dockup container`', 'Add the volume line from the error to Dockup\'s compose file, same path on both sides, then `docker compose up -d`.'],
      ['`port is already allocated`', 'Another container or service uses that port. Change the published port in `.env` or stop the other service.'],
      ['`bind source path does not exist`', 'A volume points at a host path that is missing. Create it, or fix the path (relative to the compose file).'],
      ['Health check times out', 'Make sure the URL is reachable from Dockup (not `localhost` when Dockup runs in Docker), and raise the timeout for slow starts.'],
      ['Agent offline', 'On that server: `systemctl status dockup-agent` or `docker logs dockup-agent`. Deploys wait in the queue for 5 minutes.'],
      ['A Commit as sync stopped: changed outside Dockup', 'Someone pushed to the target after Dockup\'s last commit. Bring those changes into the source, or set **Edit → Commits → When the target was changed outside Dockup** to **Overwrite** to commit on top anyway (nothing is force-pushed).'],
      ['A Commit as commit shows no GitHub account', 'GitHub links a commit to an account only when its email is one of that account\'s emails. Add the email there, or use the account\'s `users.noreply.github.com` address.'],
      ['No sync alert came', 'Open the sync: its **Alerts** card shows whether alerts are on, the events and credentials picked, and the last alert with the reason it was not sent. **Send test** there checks the credentials.'],
      ['No offline alert came', 'Tick **Server or service down** on an alert channel of the project (or pick credentials under Servers → ⋯ → Offline alerts), check that the outage lasted longer than the grace period, and that the server card shows no note about an old agent.'],
      ['A service shows as down but runs fine', 'It may be a container left from earlier that exited with an error. Remove it, or redeploy: a deploy resets what Dockup expects to see.'],
      ['Agent stops with `DOCKUP_HUB uses plain http://`', 'Put the hub behind HTTPS and use that address. Localhost and Tailscale addresses are allowed; on a closed network set `DOCKUP_ALLOW_INSECURE=1` on the agent.'],
      ['`repo must use https:// or ssh`', 'Change the repository URL to its `https://` or `git@` form.'],
      ['`already uses the compose name`', 'Two projects on one server would share containers. Pick a more distinct project name.'],
      ['`you can only roll back to a commit this project deployed successfully`', 'Pick a build marked SUCCESS in Build control. To deploy something new, push it to the project\'s branch.'],
      ['Build says `waiting for a build slot`', 'The server\'s build slots are all in use. It starts when one frees up; raise the cap under Servers → ⋯ → Build slots.'],
      ['Build stays **Awaiting approval**', 'The project requires approval. A project admin other than you approves it under Activity & Logs → Live now or on the build page.'],
      ['Build `timed out`', 'It ran past the deploy timeout. Find the stuck step in the log, or raise the timeout under Build Steps & Lifecycle.'],
      ['`autoscale: service ... publishes host port`', 'Remove that service\'s `ports:` line (use `expose:`); the load balancer publishes the port.'],
      ['`dockup.yml has a mistake`', 'Fix the line named in the message in the repository and push; deploys fail until then.'],
      ['A push did not deploy', 'Look under **Activity & Logs → Offline & skipped**: the trigger rules may have turned it away, with the reason.'],
    ]),
  ] },
];

// One section of the guide at a time, in the same rail-and-pane layout as the
// project editor and System Settings. #/guide/<id> opens that section, and
// the side panel's guide items follow the one that is open.
let guideNav = null; // open guide page: switches sections without a reload
async function pageGuide(sec) {
  const main = shell('guide');
  const readyDone = () => { let st = {}; try { st = JSON.parse(localStorage.getItem('dockup.guide.ready') || '{}'); } catch (e) { st = {}; } return READY.filter(([k]) => st[k]).length; };
  const hero = h('div', { class: 'doc-hero card' }, h('div', { class: 'card-b' },
    h('h2', {}, icon('book'), 'Onboard a project, step by step'),
    h('p', {}, 'Eight steps take a Compose stack from a repository to an automated, monitored deploy. Most projects are live in ten minutes; the checklist at the end covers what production needs.'),
    h('div', { class: 'doc-path' }, GUIDE.filter((g) => g.n).map((g) => h('a', { href: '#/guide/' + g.id, onclick: (e) => { e.preventDefault(); rp.open(g.id); } },
      h('span', { class: 'doc-n' }, String(g.n)), g.title)))));
  // bodies are built once, so animations keep playing and ticks stay put
  // while you move between sections
  const bodies = GUIDE.map((g) => h('div', { class: 'doc-body' }, g.id === 'overview' ? hero : null, g.body()));
  playWhenSeen(h('div', {}, bodies));
  const items = GUIDE.map((g, i) => {
    const it = { id: g.id, title: g.title, icon: g.icon, num: g.n, sub: g.lead, cls: 'doc-sec', summary: () => g.lead || '', state: () => 'opt', stateText: () => '', body: [bodies[i]] };
    if (g.id === 'ready') {
      it.state = () => readyDone() === READY.length ? 'done' : 'opt';
      it.stateText = it.summary = () => readyDone() + ' of ' + READY.length + ' done';
      bodies[i].addEventListener('change', () => rp.refresh());
    }
    return it;
  });
  const count = h('div', { class: 'ed-count' });
  const rp = railPage(items, { cls: 'doc-rail', top: count,
    url: (id) => '#/guide/' + id,
    onOpen: (id, i) => {
      // the address changed in place: let the side panel select this section
      lastHash = location.hash; refreshNav();
      const g = GUIDE[i];
      clear(count).append(h('div', { class: 'ed-bar' }, h('i', { style: { width: Math.round(100 * (i + 1) / GUIDE.length) + '%' } })),
        h('span', {}, g.n ? 'Step ' + g.n + ' of ' + GUIDE.filter((x) => x.n).length : 'Section ' + (i + 1) + ' of ' + GUIDE.length));
    } });
  // printing gives the whole guide, not only the open section
  const printAll = h('div', { class: 'doc doc-print' });
  const fillPrint = () => {
    clear(printAll).append(hero.cloneNode(true), GUIDE.map((g) => h('section', { class: 'card doc-sec' },
      h('div', { class: 'card-h' }, h('div', {}, h('h2', {}, g.n ? h('span', { class: 'doc-n' }, String(g.n)) : icon(g.icon), g.title), g.lead ? h('div', { class: 'sub' }, g.lead) : null)),
      h('div', { class: 'card-b doc-body' }, g.body()))));
    printAll.querySelectorAll('.anim [data-s]').forEach((x) => x.classList.add('on'));
  };
  const emptyPrint = () => clear(printAll);
  window.addEventListener('beforeprint', fillPrint); window.addEventListener('afterprint', emptyPrint);
  onCleanup(() => { window.removeEventListener('beforeprint', fillPrint); window.removeEventListener('afterprint', emptyPrint); });
  main.append(pageHeader([{ label: 'help' }, { label: 'guide' }], 'Guide & tutorial', {
    sub: 'How to onboard a Docker Compose project the right way, from repository to production. Pick a section on the left.',
    actions: [h('button', { class: 'btn', type: 'button', onclick: () => window.print() }, icon('download'), 'Print or save as PDF'),
      can('admin') ? h('a', { class: 'btn primary', href: '#/projects/new' }, icon('plus'), 'New compose project') : null] }),
  rp.el, printAll);
  guideNav = (id) => {
    const t = id && GUIDE.some((g) => g.id === id) ? id : GUIDE[0].id;
    rp.open(t);
    if (location.hash !== '#/guide/' + t) { history.replaceState(null, '', '#/guide/' + t); lastHash = location.hash; refreshNav(); }
  };
  onCleanup(() => { guideNav = null; });
  guideNav(sec);
}
// "Learn more" link from a project-form section to the guide
const guideLink = (sec) => h('a', { class: 'learn', href: '#/guide/' + sec, target: '_blank', rel: 'noopener' }, icon('book'), 'Learn more');

// =====================================================================
//  router
// Popups after the panel loads: dev mode on a real address (admins), password
// resets of the last week (admins), and a daily reminder to set up 2-step
// sign-in (admins and operators without an authenticator app or passkey).
function nudges() {
  const u = boot.user;
  if (!u) return;
  if (boot.dev && boot.dev.exposed) {
    let warned = false;
    try { warned = sessionStorage.getItem('dockup-dev-warned') === '1'; sessionStorage.setItem('dockup-dev-warned', '1'); } catch (e) { /* storage unavailable */ }
    if (!warned) {
      modal({ title: 'Turn off dev mode', tone: 'danger', sub: 'This hub is open at ' + (boot.dev.address || location.host) + ', and DOCKUP_DEV_MODE=1 is still set.',
        body: h('div', { class: 'stack' },
          h('div', {}, 'In dev mode a password reset skips the authenticator code, so a reset code alone is enough to take over an account. That is fine on your own machine, not on a real address.'),
          h('b', {}, 'Remove this line from the environment of the dockup service in your compose file:'),
          h('div', { class: 'code-box' }, h('code', {}, 'DOCKUP_DEV_MODE: "1"')),
          h('b', {}, 'Then recreate the container:'),
          h('div', { class: 'code-box' }, h('code', {}, 'docker compose up -d'), copyBtn('docker compose up -d', 'Command'))),
        actions: [{ label: 'Remind me next time', run: () => true }] });
      return;
    }
  }
  if ((boot.resets || []).length) {
    const key = 'dockup-resets-seen:' + u.id;
    let seen = 0;
    try { seen = Number(localStorage.getItem(key)) || 0; } catch (e) { /* storage unavailable */ }
    const fresh = boot.resets.filter((x) => new Date(x.time).getTime() > seen);
    fresh.slice(0, 3).forEach((x) => toast(x.login + '\'s password was reset with a reset code ' + ago(x.time) + (x.how ? ' (' + x.how + ')' : '') + (x.ip ? ' from ' + x.ip : '') + '. Every session of that account was signed out.',
      'warn', { title: 'Password reset', ms: 0, action: { label: 'Audit trail', run: () => go('#/logs/audit') } }));
    if (fresh.length) { try { localStorage.setItem(key, String(Math.max(...fresh.map((x) => new Date(x.time).getTime())))); } catch (e) { /* storage unavailable */ } }
  }
  const role = topRole(u);
  if ((role !== 'admin' && role !== 'operator') || u.totp || u.passkeys || location.hash.startsWith('#/account')) return;
  const key = 'dockup-2step-later:' + u.id;
  let until = 0;
  try { until = Number(localStorage.getItem(key)) || 0; } catch (e) { /* storage unavailable */ }
  if (Date.now() < until) return;
  const later = () => { try { localStorage.setItem(key, String(Date.now() + 24 * 3600 * 1000)); } catch (e) { /* storage unavailable */ } };
  const admin = role === 'admin';
  modal({ title: 'Set up 2-step sign-in', tone: 'warn', sub: 'Your account signs in with a password alone. As ' + (admin ? 'an admin' : 'an operator') + ', that leaves your servers one password away from a stranger.',
    body: h('div', { class: 'stack' },
      h('b', {}, 'Without a second step:'),
      h('ul', { class: 'doc-list' },
        h('li', {}, 'Anyone who learns your password (reused elsewhere, typed into a phishing page, left in a .env file) can sign in as you.'),
        h('li', {}, admin ? 'As you, they could deploy any project, read and change env files, run commands on your servers, add users and change every setting.'
          : 'As you, they could deploy your projects, change their env files and run their commands on your servers.'),
        h('li', {}, 'A password reset code alone is enough to take over your account.'),
        h('li', {}, 'Admins see on Users & Roles who has not set it up.')),
      h('div', { class: 'sub' }, 'Add an authenticator app (a 6-digit code after your password) or a passkey (your fingerprint, face or device PIN). It takes about a minute. This reminder comes back every day until you do.')),
    onclose: later,
    actions: [{ label: 'Remind me tomorrow', run: () => true }, { label: 'Set up now', kind: 'primary', run: () => { go('#/account'); return true; } }] });
}

// =====================================================================
let leaveGuard = null;
let lastHash = location.hash;
function go(hash) { if (location.hash === hash) route(); else location.hash = hash; }
// an old address swaps itself for the new one, so Back does not bounce
function redirect(hash) { history.replaceState(null, '', location.pathname + location.search + hash); setTimeout(route, 0); }
async function route() {
  closeMenu();
  document.querySelectorAll('.overlay').forEach((o) => o.remove());
  // another section of the guide while it is open: just switch the pane
  const gp = location.hash.replace(/^#\/?/, '').split('?')[0].split('/');
  if (boot.user && guideNav && gp[0] === 'guide') { lastHash = location.hash; guideNav(gp[1]); return; }
  runCleanups();
  if (!boot.user) return renderAuth();
  lastHash = location.hash;
  const gen = ++routeGen;
  const parts = (location.hash.replace(/^#\/?/, '').split('?')[0] || '').split('/').filter(Boolean);
  // pages inside the frame scroll to the top when they are swapped in
  if (parts[0] === 'welcome') window.scrollTo(0, 0);
  try {
    const [a, b, c] = parts;
    if (!a) await pageDashboard();
    else if (a === 'projects' && !b) await pageProjects();
    else if (a === 'projects' && b === 'new') await pageEdit(null);
    else if (a === 'projects' && c === 'edit') await pageEdit(b);
    else if (a === 'projects') await pageProject(b, c);
    else if (a === 'logs') await pageLogs(b);
    // old addresses open their new place
    else if (a === 'activity') return redirect('#/logs');
    else if (a === 'builds' && b) await pageBuild(b);
    else if (a === 'builds') return redirect('#/logs/builds' + (location.hash.includes('?') ? '?' + location.hash.split('?')[1] : ''));
    else if (a === 'servers') await pageServers();
    else if (a === 'credentials') await pageCredentials();
    else if (a === 'sync' && b) await pageSync(b);
    else if (a === 'sync') await pageSyncs();
    else if (a === 'users') await pageUsers();
    else if (a === 'settings') await pageSettings(); // opens the section in ?sec=
    else if (a === 'audit') return redirect('#/logs/audit');
    else if (a === 'move') await pageMove();
    else if (a === 'account') await pageAccount();
    else if (a === 'welcome') await pageWelcome(b);
    else if (a === 'guide') await pageGuide(b);
    else { shell('').append(emptyState('alert', 'Page not found', 'That page does not exist.', h('a', { class: 'btn', href: '#/' }, 'Back to dashboard'))); }
  } catch (e) { if (e && e.status !== 401) { console.error(e); fail(e); } }
  finally { if (gen === routeGen) settleShell(); }
}
let leaveOk = false;
window.addEventListener('hashchange', async () => {
  if (leaveGuard && !leaveOk) {
    const msg = leaveGuard();
    if (msg) {
      const to = location.hash;
      history.replaceState(null, '', lastHash || '#/');
      const ok = typeof msg === 'function' ? await msg() : await confirmDialog('Leave this page?', msg, { ok: 'Leave page', cancel: 'Stay', danger: true });
      if (ok) { leaveOk = true; location.hash = to; }
      return;
    }
  }
  leaveOk = false;
  route();
});
window.addEventListener('beforeunload', (e) => { const g = leaveGuard && leaveGuard(); if (g && typeof g !== 'function') { e.preventDefault(); e.returnValue = ''; } }); // drafts save themselves

// Loading screen: greet the person by first name while the panel loads. The
// name from the last visit shows at once; /api/boot confirms or clears it.
const firstName = (u) => ((u && (u.name || u.login)) || '').trim().split(/\s+/)[0] || '';
function bootHello(name) {
  const el = document.getElementById('boot-hi');
  if (el) el.textContent = name ? 'Welcome ' + name : 'Welcome';
}
function rememberName(u) {
  try { if (u) localStorage.setItem('dockup-hello', firstName(u)); else localStorage.removeItem('dockup-hello'); } catch (e) { /* storage unavailable */ }
}
async function start() {
  try { bootHello(localStorage.getItem('dockup-hello') || ''); } catch (e) { bootHello(''); }
  try { boot = await api('GET', '/api/boot'); } catch (e) {
    clear($('#app')).append(h('div', { class: 'auth' }, h('div', { class: 'auth-card' }, h('div', { class: 'card' }, h('h3', {}, 'Cannot reach Dockup'), h('div', { class: 'sub' }, e.message),
      h('button', { class: 'btn primary', type: 'button', onclick: start }, 'Retry')))));
    return;
  }
  rememberName(boot.user);
  if (!boot.user) return renderAuth();
  sessionWatch(boot.session);
  bootHello(firstName(boot.user));
  cacheClear(boot.user.id); // another account's or an older version's data goes
  // start from the last summary this account saw, and fetch the new one meanwhile
  summary = cached('/api/dashboard');
  if (summary) refreshSummary(); else await refreshSummary();
  await route();
  nudges();
}
start();
})();
