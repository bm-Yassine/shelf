// Renders the Shelf mark into the PNG sizes browsers and phones ask for.
//   node scripts/make-icons.mjs
import sharp from "sharp";
import { writeFile } from "node:fs/promises";
import { tile } from "./logo.mjs";

// A .ico is just a small header plus, these days, embedded PNGs. sharp has no
// ICO writer, so we assemble one ourselves - it keeps the tab icon ours in
// older browsers that ask for /favicon.ico and ignore the SVG.
async function ico(source, sizes) {
  const pngs = await Promise.all(
    sizes.map((size) => sharp(source).resize(size, size).png().toBuffer()),
  );

  const header = Buffer.alloc(6);
  header.writeUInt16LE(0, 0); // reserved
  header.writeUInt16LE(1, 2); // 1 = icon
  header.writeUInt16LE(sizes.length, 4);

  let offset = 6 + sizes.length * 16;
  const entries = pngs.map((png, i) => {
    const entry = Buffer.alloc(16);
    entry.writeUInt8(sizes[i] >= 256 ? 0 : sizes[i], 0); // width
    entry.writeUInt8(sizes[i] >= 256 ? 0 : sizes[i], 1); // height
    entry.writeUInt8(0, 2); // palette size
    entry.writeUInt8(0, 3); // reserved
    entry.writeUInt16LE(1, 4); // colour planes
    entry.writeUInt16LE(32, 6); // bits per pixel
    entry.writeUInt32LE(png.length, 8);
    entry.writeUInt32LE(offset, 12);
    offset += png.length;
    return entry;
  });

  return Buffer.concat([header, ...entries, ...pngs]);
}

const svg = Buffer.from(tile());
// apple rounds its own corners, so that one gets a square tile
const appleSvg = Buffer.from(tile(0));

async function png(source, size, name) {
  const buf = await sharp(source).resize(size, size).png().toBuffer();
  await writeFile(new URL(`../public/${name}`, import.meta.url), buf);
  console.log(`  public/${name} (${size}x${size})`);
}

await png(svg, 192, "icon-192.png");
await png(svg, 512, "icon-512.png");
await png(appleSvg, 180, "apple-touch-icon.png");

await writeFile(new URL("../public/favicon.ico", import.meta.url), await ico(svg, [16, 32, 48]));
console.log("  public/favicon.ico (16/32/48)");

console.log("icons done.");
