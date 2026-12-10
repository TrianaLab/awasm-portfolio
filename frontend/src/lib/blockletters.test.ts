import { describe, it, expect } from 'vitest';
import { blockLetters, H, W } from './blockletters';

describe('blockLetters', () => {
  it('places a full block per █ and skips spaces and unknown characters', () => {
    const { rects, width, height } = blockLetters('█ x\n █');
    expect(rects).toEqual([
      { x: 0, y: 0, w: W, h: H },
      { x: W, y: H, w: W, h: H },
    ]);
    expect([width, height]).toEqual([3 * W, 2 * H]);
  });

  it('draws every box glyph the hero uses', () => {
    for (const ch of '═║╗╔╚╝') {
      expect(blockLetters(ch).rects.length, ch).toBeGreaterThan(0);
    }
  });
});
