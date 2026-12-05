<script lang="ts">
  import { api, type InsurancePayment } from '../../api/client';
  import Async from '../../components/Async.svelte';
  import Pill from '../../components/Pill.svelte';
  import SortHeader from '../../components/SortHeader.svelte';
  import Stat from '../../components/Stat.svelte';
  import Stats from '../../components/Stats.svelte';
  import { t } from '../../lib/i18n/index.svelte';
  import { creditIdByName, policyKindLabel } from '../../lib/insurance';
  import { isEnabled, readIfRunning } from '../../lib/modules';
  import { serverModules } from '../../lib/modules.svelte';
  import { formatCents } from '../../lib/money';
  import { formatMonth } from '../../lib/month';
  import { Resource } from '../../lib/resource.svelte';
  import { href } from '../../lib/router.svelte';
  import { sortRows, toggleSort, type Sort } from '../../lib/sort';

  let { id }: { id: number } = $props();

  const detail = new Resource(() => api.insurancePolicy(id));
  const payments = new Resource(() => api.insurancePayments(id));
  // To link the credit by its name; the name stays plain text without the credits module.
  const credits = new Resource(() =>
    readIfRunning(isEnabled(serverModules.enabled, 'credits'), () => api.credits()),
  );

  const pageSize = 24;
  let shown = $state(pageSize);

  type Column = 'month' | 'description' | 'amount';
  const values: Record<Column, (p: InsurancePayment) => string | number> = {
    month: (p) => p.month,
    description: (p) => p.description,
    amount: (p) => p.amountCents,
  };
  let sort = $state<Sort<Column> | null>(null);
  const onsort = (column: Column) => (sort = toggleSort(sort, column));
</script>

<p><a href={href('/insurance')}>{t('insurance.all')}</a></p>

<Async resource={detail} what="insurancePolicy">
  {#snippet children(p)}
    <h1>{p.name}</h1>
    <p class="muted">
      <Pill text={policyKindLabel(p.kind)} tone="neutral" />
      <Pill
        text={p.status === 'active' ? t('insurance.active') : t('insurance.ended')}
        tone={p.status === 'active' ? 'accent' : 'in'}
      />
      {p.insurer} · {t('insurance.policyNumber', { number: p.policyNumber })}
    </p>
    <Stats>
      <Stat label={t('insurance.paidSoFar')} value={formatCents(p.totalPaidCents)} />
      <Stat label={t('insurance.paymentCount')} value={String(p.paymentCount)} />
      <Stat
        label={t('insurance.lastPayment')}
        value={p.lastPaymentMonth ? formatMonth(p.lastPaymentMonth) : '—'}
      />
    </Stats>
    <p class="muted">
      {p.endMonth
        ? t('insurance.startedEnds', {
            start: formatMonth(p.startMonth),
            end: formatMonth(p.endMonth),
          })
        : t('insurance.started', { start: formatMonth(p.startMonth) })}
      {#if p.credit}
        {@const creditId = creditIdByName(credits.data ?? null, p.credit)}
        {#if creditId === null}
          {t('insurance.requiredBy', { credit: p.credit })}
        {:else}
          {t('insurance.requiredByLink')}
          <a href={href(`/credits/${creditId}`)}>{p.credit}</a>.
        {/if}
      {/if}
    </p>
    {#if p.notes}<p>{p.notes}</p>{/if}
  {/snippet}
</Async>

<section class="section">
  <h2>{t('insurance.payments')}</h2>
  <Async resource={payments}>
    {#snippet children(list)}
      {#if list.length === 0}
        <p class="muted">{t('insurance.noPayments')}</p>
      {:else}
        <table class="ledger">
          <thead>
            <tr>
              <SortHeader label={t('insurance.month')} column="month" {sort} {onsort} />
              <SortHeader label={t('insurance.description')} column="description" {sort} {onsort} />
              <SortHeader label={t('insurance.amount')} column="amount" {sort} {onsort} numeric />
            </tr>
          </thead>
          <tbody>
            {#each sortRows(list, sort, values).slice(0, shown) as payment (payment.id)}
              <tr>
                <td>{formatMonth(payment.month)}</td>
                <td class="muted">{payment.description}</td>
                <td class="num">{formatCents(payment.amountCents)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
        {#if list.length > shown}
          <p>
            <button type="button" onclick={() => (shown += pageSize)}>
              {t('insurance.showMore', { count: list.length - shown })}
            </button>
          </p>
        {/if}
      {/if}
    {/snippet}
  </Async>
</section>
