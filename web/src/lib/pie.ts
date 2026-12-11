// Slices for the pie charts. Pure, so they are tested without a browser.

export interface PiePart {
  key: string;
  label: string;
  cents: number;
  /** A CSS colour, usually a variable such as var(--series-1). */
  color: string;
}

export interface PieSlice extends PiePart {
  /** The part of the whole, from 0 to 1. */
  share: number;
  /** Where the slice starts and ends, in radians clockwise from twelve o'clock. */
  start: number;
  end: number;
}

/**
 * The slices of the parts worth drawing: those above zero, in the given order,
 * each with its share of their sum. A part at or below zero has no size in a
 * pie, so it is left out.
 */
export function pieSlices(parts: readonly PiePart[]): PieSlice[] {
  const drawn = parts.filter((p) => p.cents > 0);
  const total = drawn.reduce((sum, p) => sum + p.cents, 0);
  let angle = 0;
  return drawn.map((p) => {
    const share = p.cents / total;
    const slice = { ...p, share, start: angle, end: angle + share * 2 * Math.PI };
    angle = slice.end;
    return slice;
  });
}

/** The SVG path of a pie slice centred on (cx, cy). A whole circle is drawn as two halves. */
export function slicePath(cx: number, cy: number, r: number, start: number, end: number): string {
  const point = (angle: number) =>
    `${(cx + r * Math.sin(angle)).toFixed(2)},${(cy - r * Math.cos(angle)).toFixed(2)}`;
  if (end - start >= 2 * Math.PI - 1e-9) {
    return `M${point(0)} A${r},${r} 0 1 1 ${point(Math.PI)} A${r},${r} 0 1 1 ${point(0)} Z`;
  }
  const large = end - start > Math.PI ? 1 : 0;
  return `M${cx},${cy} L${point(start)} A${r},${r} 0 ${large} 1 ${point(end)} Z`;
}
