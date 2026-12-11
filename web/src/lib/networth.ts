// The net worth history: how the figure changed. Pure,
// so it is tested without a browser.
import type { NetWorthMonth } from '../api/client';

export interface NetWorthChange {
  /** The month the change is measured from. */
  since: string;
  netCents: number;
  creditCents: number;
}

/**
 * The change in net worth and in credit owed over the last `back` months with
 * data; null when the history is too short to look that far back.
 */
export function changeOver(months: readonly NetWorthMonth[], back = 3): NetWorthChange | null {
  if (months.length <= back) return null;
  const last = months[months.length - 1];
  const from = months[months.length - 1 - back];
  return {
    since: from.month,
    netCents: last.netCents - from.netCents,
    creditCents: last.creditCents - from.creditCents,
  };
}
