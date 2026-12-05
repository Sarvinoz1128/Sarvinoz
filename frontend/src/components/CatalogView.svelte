<script>
  import SchoolCard from './SchoolCard.svelte';

  let {
    schools = [],
    facilities = [],
    regions = [],
    filters,
    compareIds = [],
    loading = false,
    onFilterChange,
    onResetFilters,
    onViewSchool,
    onToggleCompare,
    onGoCompare,
  } = $props();
</script>

<section class="container catalog-page">
  <div class="page-head">
    <div>
      <h1>Xususiy maktablar katalogi</h1>
      <p>Hudud, manzil, kontrakt narxi va qulayliklar bo'yicha o'zingizga mos maktabni tanlang.</p>
    </div>

    {#if compareIds.length > 0}
      <button type="button" class="btn btn-green" onclick={onGoCompare}>
        Solishtirish ({compareIds.length}) →
      </button>
    {/if}
  </div>

  <div class="card filter-panel">
    <div class="filter-grid">
      <div>
        <label class="field-label" for="filter-q">Nomi yoki manzil</label>
        <input
          id="filter-q"
          class="input"
          type="text"
          placeholder="Qidiruv..."
          value={filters.q}
          oninput={(e) => onFilterChange({ q: e.currentTarget.value })}
        />
      </div>

      <div>
        <label class="field-label" for="filter-region">Hudud</label>
        <select
          id="filter-region"
          class="select"
          value={filters.region}
          onchange={(e) => onFilterChange({ region: e.currentTarget.value })}
        >
          <option value="all">Barcha hududlar</option>
          {#each regions as reg}
            <option value={reg}>{reg}</option>
          {/each}
        </select>
      </div>

      <div>
        <label class="field-label" for="filter-max">Maksimal narx (so'm/oy)</label>
        <input
          id="filter-max"
          class="input"
          type="number"
          min="0"
          step="500000"
          placeholder="Masalan: 5000000"
          value={filters.max_price}
          oninput={(e) => onFilterChange({ max_price: e.currentTarget.value })}
        />
      </div>

      <div>
        <label class="field-label" for="filter-facility">Qulaylik</label>
        <select
          id="filter-facility"
          class="select"
          value={filters.facility_id}
          onchange={(e) => onFilterChange({ facility_id: e.currentTarget.value })}
        >
          <option value="">Barcha qulayliklar</option>
          {#each facilities as fac}
            <option value={String(fac.id)}>{fac.name}</option>
          {/each}
        </select>
      </div>

      <div>
        <label class="field-label" for="filter-sort">Tartiblash</label>
        <select
          id="filter-sort"
          class="select"
          value={filters.sort}
          onchange={(e) => onFilterChange({ sort: e.currentTarget.value })}
        >
          <option value="central">Markaziy joylashuv bo'yicha</option>
          <option value="price_asc">Arzon narxdan qimmatga</option>
          <option value="price_desc">Qimmat narxdan arzonga</option>
        </select>
      </div>
    </div>

    <div class="filter-footer">
      <label class="checkbox-label">
        <input
          type="checkbox"
          checked={filters.is_central}
          onchange={(e) => onFilterChange({ is_central: e.currentTarget.checked })}
        />
        <span>Faqat markaziy hududda joylashgan maktablar</span>
      </label>

      <div class="filter-meta">
        <span>Topildi: <strong>{schools.length}</strong> ta maktab</span>
        <button type="button" class="btn btn-outline btn-sm" onclick={onResetFilters}>
          Filtrlarni tozalash
        </button>
      </div>
    </div>
  </div>

  {#if loading}
    <div class="card empty-state">Maktablar yuklanmoqda...</div>
  {:else if schools.length === 0}
    <div class="card empty-state">
      <p>Berilgan filtrlar bo'yicha maktab topilmadi.</p>
      <button type="button" class="btn btn-primary btn-sm" onclick={onResetFilters}>
        Barcha maktablarni ko'rsatish
      </button>
    </div>
  {:else}
    <div class="grid-3">
      {#each schools as school (school.id)}
        <SchoolCard
          {school}
          isCompared={compareIds.includes(school.id)}
          {onViewSchool}
          {onToggleCompare}
        />
      {/each}
    </div>
  {/if}
</section>

<style>
  .catalog-page {
    padding-top: 28px;
    padding-bottom: 48px;
  }

  .page-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 14px;
    margin-bottom: 20px;
    flex-wrap: wrap;
  }

  .page-head h1 {
    margin: 0 0 4px;
    font-size: 26px;
  }

  .page-head p {
    margin: 0;
    color: var(--text-muted);
    font-size: 14px;
  }

  .filter-panel {
    padding: 18px;
    margin-bottom: 24px;
  }

  .filter-grid {
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: 12px;
  }

  .filter-footer {
    margin-top: 14px;
    padding-top: 14px;
    border-top: 1px solid var(--border);
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
  }

  .checkbox-label {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-size: 14px;
    font-weight: 500;
    cursor: pointer;
  }

  .filter-meta {
    display: flex;
    align-items: center;
    gap: 12px;
    font-size: 14px;
    color: var(--text-muted);
  }

  .empty-state {
    padding: 36px;
    text-align: center;
    color: var(--text-muted);
  }

  @media (max-width: 980px) {
    .filter-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }

  @media (max-width: 560px) {
    .filter-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
