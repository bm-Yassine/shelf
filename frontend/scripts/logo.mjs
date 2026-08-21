// The Shelf mark: two collectibles on a shelf, with a swap arc over them.
// One source of truth - the React component and every icon file use this.
export const GREEN = "#2f5d50";
export const CREAM = "#f7f1e6";
export const BRASS = "#e8b877";

/** the drawing itself, on a 64x64 grid, without any background */
export function mark({ cream = CREAM, brass = BRASS, green = GREEN } = {}) {
  return `
  <path d="M17 24.5 A 15.5 12.5 0 0 1 47 24.5" fill="none" stroke="${brass}"
        stroke-width="3.4" stroke-linecap="round"/>
  <path d="M13.9 23.6 L 20.1 23.6 L 17 29.4 Z" fill="${brass}"/>
  <path d="M43.9 23.6 L 50.1 23.6 L 47 29.4 Z" fill="${brass}"/>
  <rect x="11" y="45" width="42" height="5" rx="2.5" fill="${cream}"/>
  <path d="M15 50 l0 4 M49 50 l0 4" stroke="${cream}" stroke-width="3" stroke-linecap="round"/>
  <rect x="17" y="31" width="10.5" height="14" rx="1.8" fill="${cream}"/>
  <path d="M20.5 34 l0 8" stroke="${green}" stroke-width="1.6" stroke-linecap="round"/>
  <circle cx="41" cy="38" r="7" fill="${cream}"/>
  <circle cx="41" cy="38" r="2.3" fill="${green}"/>`;
}

/** the full tile: rounded green square with the mark on it */
export function tile(radius = 14) {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
  <rect width="64" height="64" rx="${radius}" fill="${GREEN}"/>${mark()}
</svg>`;
}
