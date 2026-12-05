<script>
  import SchoolCard from './SchoolCard.svelte';

  let {
    schools = [],
    news = [],
    regions = [],
    selectedRegion,
    compareIds = [],
    onRegionSelect,
    onQuickSearch,
    onViewSchool,
    onToggleCompare,
    onNavigateCatalog,
  } = $props();

  let searchInput = $state('');

  let featuredSchools = $derived(schools.slice(0, 3));
  let latestNews = $derived(news.slice(0, 4));

  function handleSearchSubmit(e) {
    e.preventDefault();
    onQuickSearch({ q: searchInput.trim(), region: selectedRegion });
  }
</script>

<section class="hero">
  <div class="container hero-inner">
    <div class="hero-copy">
      <span class="badge badge-season">🏫 Ishonchli ta'lim tanlovi</span>
      <h1>Hududingizdagi eng qulay va sifatli xususiy maktablarni toping</h1>
      <p>
        Lokatsiya bo'yicha aniq manzil, markaziy joylashuv, shaffof kontrakt narxlari,
        sharoitlar va ta'lim sifatini bir joyda o'rganing hamda maktablarni o'zaro solishtiring.
      </p>

      <form class="hero-search card" onsubmit={handleSearchSubmit}>
        <input
          class="input"
          type="text"
          placeholder="Maktab nomi yoki manzili (masalan: Chilonzor, Navoiy)..."
          bind:value={searchInput}
        />
        <select
          class="select"
          aria-label="Hududni tanlang"
          value={selectedRegion}
          onchange={(e) => onRegionSelect(e.currentTarget.value)}
        >
          <option value="all">Barcha hududlar</option>
          {#each regions as reg}
            <option value={reg}>{reg}</option>
          {/each}
        </select>
        <button type="submit" class="btn btn-primary">Qidirish</button>
      </form>

      <div class="hero-shortcuts">
        <button
          type="button"
          class="btn btn-green btn-sm"
          onclick={() => onNavigateCatalog({ is_central: true })}
        >
          📍 Markaziy joylashuvdagi maktablar
        </button>
        <button
          type="button"
          class="btn btn-outline btn-sm"
          onclick={() => onNavigateCatalog({ sort: 'price_asc' })}
        >
          💳 Qulay kontrakt narxlari
        </button>
      </div>
    </div>
  </div>
</section>

<section class="container section-block">
  <div class="section-head">
    <div>
      <h2>Tavsiya etilgan xususiy maktablar</h2>
      <p>
        {#if selectedRegion && selectedRegion !== 'all'}
          <strong>{selectedRegion}</strong> hududidagi maktablar
        {:else}
          Barcha hududlardagi markaziy va qulay narxli maktablar
        {/if}
      </p>
    </div>
    <button type="button" class="btn btn-outline btn-sm" onclick={() => onNavigateCatalog({})}>
      Barchasini ko'rish →
    </button>
  </div>

  {#if featuredSchools.length === 0}
    <div class="card empty-box">
      <p>Tanlangan hudud bo'yicha hozircha maktab topilmadi. Barcha hududlarni ko'rishingiz mumkin.</p>
      <button type="button" class="btn btn-primary btn-sm" onclick={() => onRegionSelect('all')}>
        Barcha hududlarni ko'rsatish
      </button>
    </div>
  {:else}
    <div class="grid-3">
      {#each featuredSchools as school (school.id)}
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

<section class="container section-block">
  <div class="section-head">
    <div>
      <h2>Yangiliklar va narx-navolar</h2>
      <p>Maktablar sharoitlari, qabul va kontrakt narxlaridagi so'nggi yangilanishlar</p>
    </div>
  </div>

  <div class="grid-2">
    {#each latestNews as item (item.id)}
      <article class="card news-card">
        <div class="news-meta">
          <span class="badge">{item.school_name || 'Platforma yangiligi'}</span>
          <small>{item.published_at?.slice(0, 10)}</small>
        </div>
        <h3>{item.title}</h3>
        <p>{item.content}</p>
        {#if item.school_id}
          <button
            type="button"
            class="btn btn-outline btn-sm"
            onclick={() => onViewSchool(item.school_id)}
          >
            Maktabni ko'rish
          </button>
        {/if}
      </article>
    {/each}
  </div>
</section>

<style>
  .hero {
    background: var(--hero-gradient);
    color: #ffffff;
    padding: 46px 0 54px;
    margin-bottom: 32px;
  }

  .hero-copy {
    max-width: 820px;
  }

  .hero h1 {
    margin: 14px 0 10px;
    font-size: clamp(26px, 4vw, 38px);
    line-height: 1.2;
  }

  .hero p {
    margin: 0 0 22px;
    font-size: 16px;
    opacity: 0.94;
  }

  .hero-search {
    display: grid;
    grid-template-columns: 1.5fr 1fr auto;
    gap: 10px;
    padding: 10px;
    background: #ffffff;
  }

  .hero-shortcuts {
    margin-top: 14px;
    display: flex;
    gap: 10px;
    flex-wrap: wrap;
  }

  .section-block {
    margin-bottom: 42px;
  }

  .section-head {
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    gap: 12px;
    margin-bottom: 18px;
    flex-wrap: wrap;
  }

  .section-head h2 {
    margin: 0 0 4px;
    font-size: 22px;
    color: var(--text);
  }

  .section-head p {
    margin: 0;
    font-size: 14px;
    color: var(--text-muted);
  }

  .empty-box {
    padding: 28px;
    text-align: center;
  }

  .news-card {
    padding: 18px;
    display: flex;
    flex-direction: column;
    gap: 10px;
    align-items: flex-start;
  }

  .news-meta {
    width: 100%;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 8px;
  }

  .news-meta small {
    color: var(--text-muted);
  }

  .news-card h3 {
    margin: 0;
    font-size: 17px;
  }

  .news-card p {
    margin: 0;
    font-size: 14px;
    color: var(--text-muted);
  }

  @media (max-width: 760px) {
    .hero-search {
      grid-template-columns: 1fr;
    }
  }
</style>
