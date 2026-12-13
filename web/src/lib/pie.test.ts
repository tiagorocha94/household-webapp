import { describe, expect, it } from 'vitest';
import { pieSlices, slicePath, type PiePart } from './pie';

const part = (key: string, cents: number): PiePart => ({ key, label: key, cents, color: 'red' });

describe('pieSlices', () => {
  it('gives each part its share of the total, in order, around the circle', () => {
    const slices = pieSlices([part('a', 300), part('b', 100)]);
    expect(slices.map((s) => s.share)).toEqual([0.75, 0.25]);
    expect(slices[0].start).toBe(0);
    expect(slices[0].end).toBeCloseTo(1.5 * Math.PI);
    expect(slices[1].start).toBeCloseTo(1.5 * Math.PI);
    expect(slices[1].end).toBeCloseTo(2 * Math.PI);
  });

  it('leaves out parts that are zero or negative', () => {
    const slices = pieSlices([part('a', 100), part('cash', -50), part('b', 0), part('c', 100)]);
    expect(slices.map((s) => [s.key, s.share])).toEqual([
      ['a', 0.5],
      ['c', 0.5],
    ]);
  });

  it('has no slices when nothing is positive', () => {
    expect(pieSlices([part('a', 0), part('b', -1)])).toEqual([]);
    expect(pieSlices([])).toEqual([]);
  });
});

describe('slicePath', () => {
  it('draws a quarter from twelve to three o’clock', () => {
    expect(slicePath(50, 50, 40, 0, Math.PI / 2)).toBe(
      'M50,50 L50.00,10.00 A40,40 0 0 1 90.00,50.00 Z',
    );
  });

  it('marks a slice over half the circle as large', () => {
    expect(slicePath(50, 50, 40, 0, 1.5 * Math.PI)).toContain('0 1 1');
  });

  it('draws a whole circle as two arcs', () => {
    const d = slicePath(50, 50, 40, 0, 2 * Math.PI);
    expect(d.match(/A/g)).toHaveLength(2);
  });
});
