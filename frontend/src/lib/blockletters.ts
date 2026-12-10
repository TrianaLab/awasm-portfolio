// Turns ANSI-shadow block lettering into SVG rectangles. Rendered as text,
// the glyphs never meet edge to edge (anti-aliasing at fractional sizes
// leaves hairline seams), so the hero draws them instead.

export type Rect = { x: number; y: number; w: number; h: number };

/** One character cell is W×H units; double lines are T thick. */
export const W = 10;
export const H = 20;
const T = 2;
const XA = 2; // inner vertical line
const XB = 6; // outer vertical line
const YA = 7; // upper horizontal line
const YB = 12; // lower horizontal line

const hl = (x0: number, x1: number, y: number): Rect => ({ x: x0, y, w: x1 - x0, h: T });
const vl = (x: number, y0: number, y1: number): Rect => ({ x, y: y0, w: T, h: y1 - y0 });

const GLYPHS: Record<string, Rect[]> = {
  '█': [{ x: 0, y: 0, w: W, h: H }],
  '═': [hl(0, W, YA), hl(0, W, YB)],
  '║': [vl(XA, 0, H), vl(XB, 0, H)],
  '╗': [hl(0, XB + T, YA), vl(XB, YA, H), hl(0, XA + T, YB), vl(XA, YB, H)],
  '╔': [hl(XA, W, YA), vl(XA, YA, H), hl(XB, W, YB), vl(XB, YB, H)],
  '╚': [vl(XA, 0, YB + T), hl(XA, W, YB), vl(XB, 0, YA + T), hl(XB, W, YA)],
  '╝': [vl(XB, 0, YB + T), hl(0, XB + T, YB), vl(XA, 0, YA + T), hl(0, XA + T, YA)],
};

/** Rectangles for a multi-line block of art, plus its size in units. */
export function blockLetters(art: string): { rects: Rect[]; width: number; height: number } {
  const lines = art.split('\n');
  const rects: Rect[] = [];
  let cols = 0;
  lines.forEach((line, row) => {
    const chars = [...line];
    cols = Math.max(cols, chars.length);
    chars.forEach((ch, col) => {
      for (const r of GLYPHS[ch] ?? []) {
        rects.push({ x: r.x + col * W, y: r.y + row * H, w: r.w, h: r.h });
      }
    });
  });
  return { rects, width: cols * W, height: lines.length * H };
}
