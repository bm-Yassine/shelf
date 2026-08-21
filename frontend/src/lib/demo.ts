import type { Item } from "./api";

// Seeded sample listings are tagged "demo" by the backend seeder. The UI shows
// a badge for them so nobody mistakes generated filler for a real offer.
export const isDemo = (item: Item): boolean =>
  item.tags.some((t) => t.toLowerCase() === "demo");

/** the disclaimer the seeder prefixes to descriptions, stripped for display */
export const DEMO_NOTICE_RE = /^\[DEMO LISTING[^\]]*\]\s*/i;
export const withoutNotice = (text: string): string => text.replace(DEMO_NOTICE_RE, "");
