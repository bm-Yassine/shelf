// The Shelf mark: two collectibles on a shelf, with a swap arc over them.
// Same drawing as public/favicon.svg (see scripts/logo.mjs).
export function Logo({ size = 30 }: { size?: number }) {
  return (
    <svg
      viewBox="0 0 64 64"
      width={size}
      height={size}
      role="img"
      aria-label="Shelf"
      className="shrink-0"
    >
      <rect width="64" height="64" rx="14" fill="#2f5d50" />
      <path
        d="M17 24.5 A 15.5 12.5 0 0 1 47 24.5"
        fill="none"
        stroke="#e8b877"
        strokeWidth="3.4"
        strokeLinecap="round"
      />
      <path d="M13.9 23.6 L 20.1 23.6 L 17 29.4 Z" fill="#e8b877" />
      <path d="M43.9 23.6 L 50.1 23.6 L 47 29.4 Z" fill="#e8b877" />
      <rect x="11" y="45" width="42" height="5" rx="2.5" fill="#f7f1e6" />
      <path d="M15 50 l0 4 M49 50 l0 4" stroke="#f7f1e6" strokeWidth="3" strokeLinecap="round" />
      <rect x="17" y="31" width="10.5" height="14" rx="1.8" fill="#f7f1e6" />
      <path d="M20.5 34 l0 8" stroke="#2f5d50" strokeWidth="1.6" strokeLinecap="round" />
      <circle cx="41" cy="38" r="7" fill="#f7f1e6" />
      <circle cx="41" cy="38" r="2.3" fill="#2f5d50" />
    </svg>
  );
}
