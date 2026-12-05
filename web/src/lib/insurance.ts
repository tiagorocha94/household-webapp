// How insurance policies are grouped and labelled. Pure, so it is tested without a browser.
import type { Contract, InsurancePolicy } from '../api/client';
import { t, type MessageKey } from './i18n/index.svelte';

/** The text for a policy kind, in the current language. */
export function policyKindLabel(kind: InsurancePolicy['kind']): string {
  return t(`insurance.kind.${kind}` as MessageKey);
}

/** Splits policies into active and ended, each by name. */
export function groupPolicies(policies: readonly InsurancePolicy[]): {
  active: InsurancePolicy[];
  ended: InsurancePolicy[];
} {
  const byName = (a: InsurancePolicy, b: InsurancePolicy) => a.name.localeCompare(b.name);
  return {
    active: policies.filter((p) => p.status === 'active').sort(byName),
    ended: policies.filter((p) => p.status === 'ended').sort(byName),
  };
}

export interface InsuranceTotals {
  /** Every premium paid, on every policy. */
  paidCents: number;
  activeCount: number;
  /** Policies that name a credit. */
  linkedCount: number;
}

/** The totals over every policy, ended ones included. */
export function totals(policies: readonly InsurancePolicy[]): InsuranceTotals {
  const sum: InsuranceTotals = { paidCents: 0, activeCount: 0, linkedCount: 0 };
  for (const p of policies) {
    sum.paidCents += p.totalPaidCents;
    if (p.status === 'active') sum.activeCount++;
    if (p.credit) sum.linkedCount++;
  }
  return sum;
}

/** The policies that name a credit, by the credit's name; active ones first, each by name. */
export function policiesOfCredit(
  policies: readonly InsurancePolicy[],
  creditName: string,
): InsurancePolicy[] {
  const { active, ended } = groupPolicies(policies.filter((p) => p.credit === creditName));
  return [...active, ...ended];
}

/**
 * What a credit really cost so far (ADR 024): what was paid on it plus every premium of the
 * policies linked to it, whatever the month.
 */
export function realCost(
  paidOnCreditCents: number,
  linked: readonly Pick<InsurancePolicy, 'totalPaidCents'>[],
): { insuranceCents: number; totalCents: number } {
  const insuranceCents = linked.reduce((sum, p) => sum + p.totalPaidCents, 0);
  return { insuranceCents, totalCents: paidOnCreditCents + insuranceCents };
}

/** The id of the credit a policy names, or null when the credits are not known or none has that name. */
export function creditIdByName(
  credits: readonly Pick<Contract, 'id' | 'name'>[] | null,
  name: string,
): number | null {
  return credits?.find((c) => c.name === name)?.id ?? null;
}
