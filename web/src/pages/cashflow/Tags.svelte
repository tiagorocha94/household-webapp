<script lang="ts">
  import { api, type CashflowTagTotal } from '../../api/client';
  import Async from '../../components/Async.svelte';
  import SortHeader from '../../components/SortHeader.svelte';
  import { periodRange, tagCategoryShares, yearsOf } from '../../lib/cashflow';
  import { t } from '../../lib/i18n/index.svelte';
  import { formatCents, formatPercent } from '../../lib/money';
  import { Resource } from '../../lib/resource.svelte';
  import { href } from '../../lib/router.svelte';
  import { sortRows, toggleSort, type Sort } from '../../lib/sort';

  const months = new Resource(() => api.cashflowMonths());

  /** The year being shown, or null for all time. */
  let year = $state<string | null>(null);
  let tags = $state(load(null));
  /** The tags whose category split is open. */
  let open = $state<string[]>([]);

  function load(next: string | null) {
    const { from, to } = periodRange(next);
    return new Resource(() => api.cashflowTags(from, to));
  }

  function choose(next: string | null) {
    year = next;
    open = [];
    tags = load(next);
  }

  function toggle(tag: string) {
    open = open.includes(tag) ? open.filter((x) => x !== tag) : [...open, tag];
  }

  type Column = 'tag' | 'expense' | 'count';
  const values: Record<Column, (x: CashflowTagTotal) => string | number> = {
    tag: (x) => x.tag,
    expense: (x) => x.expenseCents,
    count: (x) => x.movementCount,
  };
  let sort = $state<Sort<Column> | null>(null);
  const onsort = (column: Column) => (sort = toggleSort(sort, column));
</script>

<h1>{t('cashflow.tagsTitle')}</h1>
<p class="muted"><a href={href('/cashflow')}>{t('cashflow.title')}</a></p>

<Async resource={months}>
  {#snippet children(list)}
    <div class="filters" role="group" aria-label={t('cashflow.tagsPeriod')}>
      <button type="button" aria-pressed={year === null} onclick={() => choose(null)}>
        {t('cashflow.tagsAllTime')}
      </button>
      {#each yearsOf(list) as y (y)}
        <button type="button" aria-pressed={year === y} onclick={() => choose(y)}>{y}</button>
      {/each}
    </div>
  {/snippet}
</Async>

<Async resource={tags}>
  {#snippet children(list)}
    {#if list.length === 0}
      <p class="muted">{t('cashflow.tagsNone')}</p>
    {:else}
      <table class="ledger">
        <thead>
          <tr>
            <SortHeader label={t('cashflow.tagsTag')} column="tag" {sort} {onsort} />
            <SortHeader label={t('cashflow.expenses')} column="expense" {sort} {onsort} numeric />
            <SortHeader label={t('cashflow.movements')} column="count" {sort} {onsort} numeric />
          </tr>
        </thead>
        <tbody>
          {#each sortRows(list, sort, values) as x (x.tag)}
            {@const isOpen = open.includes(x.tag)}
            <tr>
              <td>
                <button
                  type="button"
                  class="toggle"
                  aria-expanded={isOpen}
                  aria-label={t(isOpen ? 'cashflow.tagsHide' : 'cashflow.tagsShow', { tag: x.tag })}
                  onclick={() => toggle(x.tag)}
                >
                  <span aria-hidden="true">{isOpen ? '▾' : '▸'}</span>
                  {x.tag}
                </button>
              </td>
              <td class="num">{formatCents(x.expenseCents)}</td>
              <td class="num">{x.movementCount}</td>
            </tr>
            {#if isOpen}
              {#each tagCategoryShares(x) as c (c.category)}
                <tr class="split">
                  <td>{c.category}</td>
                  <td class="num">{formatCents(c.cents)} · {formatPercent(c.sharePct)}</td>
                  <td></td>
                </tr>
              {/each}
            {/if}
          {/each}
        </tbody>
      </table>
      <p class="muted note">{t('cashflow.tagsNote')}</p>
    {/if}
  {/snippet}
</Async>

<style>
  .toggle {
    border: 0;
    background: transparent;
    padding: 0;
    font: inherit;
    color: inherit;
    cursor: pointer;
  }
  .split td {
    color: var(--muted);
    font-size: 0.9rem;
  }
  .split td:first-child {
    padding-left: 1.4rem;
  }
  .note {
    margin-top: 1rem;
  }
</style>
