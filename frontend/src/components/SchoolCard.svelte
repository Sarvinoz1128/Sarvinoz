<script>
  import { formatTuitionRange } from '../lib/regions.js';

  let {
    school,
    isCompared = false,
    onViewSchool,
    onToggleCompare,
  } = $props();

  let coverImage = $derived(
    school.images && school.images.length > 0
      ? school.images[0].image_url
      : '/images/school-1.svg'
  );
</script>

<article class="card school-card">
  <div class="thumb-wrap">
    <img src={coverImage} alt={school.name} loading="lazy" />
    <div class="thumb-badges">
      {#if school.is_central}
        <span class="badge badge-green">Markaziy joylashuv</span>
      {/if}
      <span class="badge">{school.region}</span>
    </div>
  </div>

  <div class="card-body">
    <h3>{school.name}</h3>
    <p class="address">📍 {school.address}</p>

    <div class="price-box">
      <span class="price-label">Kontrakt narxi:</span>
      <strong>{formatTuitionRange(school.tuition_min, school.tuition_max)}</strong>
    </div>

    <p class="quality-snippet">{school.education_quality || school.description}</p>

    {#if school.facilities && school.facilities.length > 0}
      <div class="facility-pills">
        {#each school.facilities.slice(0, 3) as fac}
          <span class="pill">{fac.name}</span>
        {/each}
        {#if school.facilities.length > 3}
          <span class="pill">+{school.facilities.length - 3}</span>
        {/if}
      </div>
    {/if}

    <div class="card-actions">
      <button type="button" class="btn btn-primary btn-sm" onclick={() => onViewSchool(school.id)}>
        Batafsil
      </button>
      <button
        type="button"
        class="btn btn-sm {isCompared ? 'btn-green' : 'btn-outline'}"
        onclick={() => onToggleCompare(school.id)}
      >
        {isCompared ? '✓ Solishtirishda' : '+ Solishtirish'}
      </button>
    </div>
  </div>
</article>

<style>
  .school-card {
    overflow: hidden;
    display: flex;
    flex-direction: column;
    transition: transform 0.16s ease, box-shadow 0.16s ease;
  }

  .school-card:hover {
    transform: translateY(-2px);
    box-shadow: var(--shadow-md);
  }

  .thumb-wrap {
    position: relative;
    height: 185px;
    background: var(--sky-soft);
    overflow: hidden;
  }

  .thumb-wrap img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .thumb-badges {
    position: absolute;
    top: 10px;
    left: 10px;
    right: 10px;
    display: flex;
    justify-content: space-between;
    gap: 6px;
    flex-wrap: wrap;
  }

  .card-body {
    padding: 16px;
    display: flex;
    flex-direction: column;
    gap: 10px;
    flex: 1;
  }

  h3 {
    margin: 0;
    font-size: 18px;
    color: var(--text);
  }

  .address {
    margin: 0;
    font-size: 13px;
    color: var(--text-muted);
  }

  .price-box {
    background: var(--sky-soft);
    border: 1px solid var(--sky-border);
    border-radius: 10px;
    padding: 8px 12px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .price-label {
    font-size: 11px;
    font-weight: 600;
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }

  .price-box strong {
    font-size: 14px;
    color: var(--primary);
  }

  .quality-snippet {
    margin: 0;
    font-size: 13px;
    color: var(--text-muted);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .facility-pills {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .pill {
    font-size: 11px;
    font-weight: 600;
    padding: 3px 8px;
    border-radius: 999px;
    background: #f1f5f9;
    color: #334155;
  }

  .card-actions {
    margin-top: auto;
    padding-top: 6px;
    display: flex;
    gap: 8px;
  }

  .card-actions .btn {
    flex: 1;
  }
</style>
