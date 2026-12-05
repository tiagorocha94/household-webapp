<script lang="ts">
  import type { InsurancePolicy } from '../../api/client';
  import { api } from '../../api/client';
  import Async from '../../components/Async.svelte';
  import Pill from '../../components/Pill.svelte';
  import SortHeader from '../../components/SortHeader.svelte';
  import Stat from '../../components/Stat.svelte';
  import Stats from '../../components/Stats.svelte';
  import { t } from '../../lib/i18n/index.svelte';
  import { groupPolicies, policyKindLabel, totals } from '../../lib/insurance';
  import { formatCents } from '../../lib/money';
  import { formatMonth } from '../../lib/month';
  import { Resource } from '../../lib/resource.svelte';
  import { href } from '../../lib/router.svelte';
  import { sortRows, toggleSort, type Sort } from '../../lib/sort';

  const policies = new Resource(() => api.insurance());

  type Column = 'name' | 'kind' | 'insurer' | 'credit' | 'paid' | 'last';
  const values: Record<Column, (p: InsurancePolicy) => string | number> = {
    name: (p) => p.name,
    kind: (p) => policyKindLabel(p.kind),
    insurer: (p) => p.insurer,
    credit: (p) => p.credit ?? '',
    paid: (p) => p.totalPaidCents,
    last: (p) => p.lastPaymentMonth ?? '',
  };
  let sort = $state<Sort<Column> | null>(null);
  const onsort = (column: Column) => (sort = toggleSort(sort, column));
</script>

{#snippet table(rows: InsurancePolicy[])}
  <table class="ledger">
    <thead>
      <tr>
        <SortHeader label={t('insurance.policy')} column="name" {sort} {onsort} />
        <SortHeader label={t('insurance.kindColumn')} column="kind" {sort} {onsort} />
        <SortHeader label={t('insurance.insurer')} column="insurer" {sort} {onsort} />
        <SortHeader label={t('insurance.credit')} column="credit" {sort} {onsort} />
        <SortHeader label={t('insurance.paidSoFar')} column="paid" {sort} {onsort} numeric />
        <SortHeader label={t('insurance.lastPayment')} column="last" {sort} {onsort} />
      </tr>
    </thead>
    <tbody>
      {#each sortRows(rows, sort, values) as p (p.id)}
        <tr>
          <td><a href={href(`/insurance/${p.id}`)}>{p.name}</a></td>
          <td><Pill text={policyKindLabel(p.kind)} tone="neutral" /></td>
          <td class="muted">{p.insurer}</td>
          <td class="muted">{p.credit ?? '—'}</td>
          <td class="num">{formatCents(p.totalPaidCents)}</td>
          <td class="muted">{p.lastPaymentMonth ? formatMonth(p.lastPaymentMonth) : '—'}</td>
        </tr>
      {/each}
    </tbody>
  </table>
{/snippet}

<h1>{t('insurance.title')}</h1>

<Async resource={policies} what="insurance">
  {#snippet children(list)}
    {#if list.length === 0}
      <p class="muted">{t('insurance.empty')}</p>
    {:else}
      {@const { active, ended } = groupPolicies(list)}
      {@const sum = totals(list)}
      <Stats>
        <Stat
          label={t('insurance.paidSoFar')}
          value={formatCents(sum.paidCents)}
          note={t(
            sum.activeCount === 1 ? 'insurance.activePoliciesOne' : 'insurance.activePoliciesOther',
            { count: sum.activeCount },
          )}
        />
        <Stat
          label={t('insurance.linked')}
          value={String(sum.linkedCount)}
          note={t('insurance.linkedNote')}
        />
      </Stats>

      <section class="section">
        <h2>{t('insurance.active')}</h2>
        {#if active.length === 0}
          <p class="muted">{t('insurance.noActive')}</p>
        {:else}
          {@render table(active)}
        {/if}
      </section>
      {#if ended.length > 0}
        <section class="section">
          <h2>{t('insurance.ended')}</h2>
          {@render table(ended)}
        </section>
      {/if}
    {/if}
  {/snippet}
</Async>
