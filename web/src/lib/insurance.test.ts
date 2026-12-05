import { afterEach, describe, expect, it } from 'vitest';
import { setLocale } from './i18n/index.svelte';
import type { InsurancePolicy } from '../api/client';
import { groupPolicies, policyKindLabel, totals } from './insurance';

function policy(over: Partial<InsurancePolicy>): InsurancePolicy {
  return {
    id: 1,
    name: 'Life',
    kind: 'life',
    insurer: 'Insurer',
    policyNumber: 'L-1',
    startMonth: '2026-01',
    endMonth: null,
    credit: null,
    status: 'active',
    notes: '',
    paymentCount: 0,
    totalPaidCents: 0,
    lastPaymentMonth: null,
    ...over,
  };
}

describe('groupPolicies', () => {
  it('splits by status, each by name', () => {
    const { active, ended } = groupPolicies([
      policy({ id: 1, name: 'Mortgage life' }),
      policy({ id: 2, name: 'Old home', status: 'ended' }),
      policy({ id: 3, name: 'Car cover' }),
    ]);
    expect(active.map((p) => p.id)).toEqual([3, 1]);
    expect(ended.map((p) => p.id)).toEqual([2]);
  });
});

describe('totals', () => {
  it('adds every premium and counts active and linked policies', () => {
    const sum = totals([
      policy({ id: 1, totalPaidCents: 5100, credit: 'Home' }),
      policy({ id: 2, totalPaidCents: 900, status: 'ended', credit: 'Old' }),
      policy({ id: 3, totalPaidCents: 3000 }),
    ]);
    expect(sum).toEqual({ paidCents: 9000, activeCount: 2, linkedCount: 2 });
  });
});

describe('policyKindLabel', () => {
  afterEach(() => setLocale('en'));

  it('is English by default', () => {
    expect(policyKindLabel('life')).toBe('Life');
    expect(policyKindLabel('health')).toBe('Health');
  });

  it('follows the language', () => {
    setLocale('pt');
    expect(policyKindLabel('life')).toBe('Vida');
    expect(policyKindLabel('home')).toBe('Habitação');
    expect(policyKindLabel('car')).toBe('Automóvel');
  });
});
