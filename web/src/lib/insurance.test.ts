import { afterEach, describe, expect, it } from 'vitest';
import { setLocale } from './i18n/index.svelte';
import type { InsurancePolicy } from '../api/client';
import {
  creditIdByName,
  groupPolicies,
  policiesOfCredit,
  policyKindLabel,
  realCost,
  totals,
} from './insurance';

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

describe('policiesOfCredit', () => {
  it('keeps the policies naming the credit, active ones first', () => {
    const linked = policiesOfCredit(
      [
        policy({ id: 1, name: 'Mortgage life', credit: 'Mortgage' }),
        policy({ id: 2, name: 'Car cover', credit: 'Car loan' }),
        policy({ id: 3, name: 'Health' }),
        policy({ id: 4, name: 'Earlier home', credit: 'Mortgage', status: 'ended' }),
        policy({ id: 5, name: 'Home', credit: 'Mortgage' }),
      ],
      'Mortgage',
    );
    expect(linked.map((p) => p.id)).toEqual([5, 1, 4]);
  });
});

describe('realCost', () => {
  it('adds every linked premium to what was paid on the credit', () => {
    expect(realCost(100000, [{ totalPaidCents: 3800 }, { totalPaidCents: 1200 }])).toEqual({
      insuranceCents: 5000,
      totalCents: 105000,
    });
  });

  it('is what was paid on the credit without policies', () => {
    expect(realCost(100000, [])).toEqual({ insuranceCents: 0, totalCents: 100000 });
  });
});

describe('creditIdByName', () => {
  const credits = [
    { id: 4, name: 'Mortgage' },
    { id: 7, name: 'Car loan' },
  ];

  it('finds the credit by its exact name', () => {
    expect(creditIdByName(credits, 'Car loan')).toBe(7);
  });

  it('is null for an unknown name or unknown credits', () => {
    expect(creditIdByName(credits, 'car loan')).toBeNull();
    expect(creditIdByName(null, 'Mortgage')).toBeNull();
  });
});
