// Which feature modules the server runs, and which pages belong to which.
import { ApiError } from '../api/client';
import type { NavItem } from './nav';

export const MODULES = [
  'cashflow',
  'goals',
  'savings',
  'credits',
  'investments',
  'insurance',
] as const;
export type ModuleName = (typeof MODULES)[number];

/**
 * The module a page belongs to, by the name of its route, or null for pages that are always
 * there (Overview, Net worth, Notifications, Settings, Login).
 */
export function moduleOfRoute(name: string | undefined): ModuleName | null {
  switch (name) {
    case 'cashflow':
    case 'cashflow-month':
    case 'cashflow-month-view':
      return 'cashflow';
    case 'accounts':
    case 'account':
    case 'goal':
      return 'goals';
    case 'savings':
    case 'saving':
      return 'savings';
    case 'credits':
    case 'contract':
      return 'credits';
    case 'insurance':
    case 'policy':
      return 'insurance';
    case 'investments':
    case 'entity':
    case 'instrument':
      return 'investments';
    default:
      return null;
  }
}

/**
 * Whether a module runs. `enabled` is what the server said, or null while that is not known yet,
 * and then nothing is hidden.
 */
export function isEnabled(enabled: readonly string[] | null, module: ModuleName | null): boolean {
  return module === null || enabled === null || enabled.includes(module);
}

/** The menu items of the modules that run. */
export function visibleNav(
  items: readonly NavItem[],
  enabled: readonly string[] | null,
): NavItem[] {
  return items.filter((item) => isEnabled(enabled, item.module ?? null));
}

/**
 * Reads another module's data for a page: null when the module does not run, known
 * from GET /info or from a 404, so the page simply leaves that part out.
 */
export async function readIfRunning<T>(
  running: boolean,
  read: () => Promise<T>,
): Promise<T | null> {
  if (!running) return null;
  try {
    return await read();
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) return null;
    throw error;
  }
}
