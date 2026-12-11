<script lang="ts">
  import { pieSlices, slicePath, type PiePart } from '../lib/pie';
  import { formatCents } from '../lib/money';

  let { parts, summary }: { parts: PiePart[]; summary: string } = $props();

  const size = 200;
  const centre = size / 2;
  const radius = 92;
  const slices = $derived(pieSlices(parts));
  const percent = new Intl.NumberFormat(undefined, {
    style: 'percent',
    minimumFractionDigits: 0,
    maximumFractionDigits: 1,
  });
</script>

<figure class="pie">
  <svg viewBox="0 0 {size} {size}" role="img" aria-label={summary}>
    {#each slices as s (s.key)}
      <path d={slicePath(centre, centre, radius, s.start, s.end)} style:fill={s.color}>
        <title>{s.label}: {formatCents(s.cents)} ({percent.format(s.share)})</title>
      </path>
    {/each}
  </svg>
  <table class="legend">
    <tbody>
      {#each parts as p (p.key)}
        {@const slice = slices.find((s) => s.key === p.key)}
        <tr>
          <td><span class="swatch" style:background={p.color}></span>{p.label}</td>
          <td class="num">{formatCents(p.cents)}</td>
          <td class="num">{slice ? percent.format(slice.share) : '–'}</td>
        </tr>
      {/each}
    </tbody>
  </table>
</figure>

<style>
  .pie {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 1.2rem 2rem;
    margin: 0;
  }
  svg {
    width: 12rem;
    max-width: 100%;
    flex: none;
  }
  path {
    stroke: var(--bg);
    stroke-width: 1.5;
  }
  .legend {
    border-collapse: collapse;
  }
  .legend td {
    padding: 0.2rem 0.8rem 0.2rem 0;
    white-space: nowrap;
  }
  .num {
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  .swatch {
    display: inline-block;
    width: 0.8rem;
    height: 0.8rem;
    margin-right: 0.5rem;
    border-radius: 2px;
    vertical-align: -0.05rem;
  }
</style>
