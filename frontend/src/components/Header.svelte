<script>
  import { SEASONS } from '../lib/seasons.js';

  let {
    activePage,
    onNavigate,
    user,
    selectedRegion,
    compareCount,
    season,
    onSeasonChange,
  } = $props();
</script>

<header class="site-header">
  <div class="container header-inner">
    <button class="brand" type="button" onclick={() => onNavigate('home')}>
      <span class="brand-mark">M</span>
      <span class="brand-text">
        <strong>Xususiy Maktablar</strong>
        <small>Taqqoslash va tanlash platformasi</small>
      </span>
    </button>

    <nav class="nav-links" aria-label="Asosiy navigatsiya">
      <button
        type="button"
        class="nav-item"
        class:active={activePage === 'home'}
        onclick={() => onNavigate('home')}
      >
        Bosh sahifa
      </button>
      <button
        type="button"
        class="nav-item"
        class:active={activePage === 'catalog' || activePage === 'detail'}
        onclick={() => onNavigate('catalog')}
      >
        Maktablar
      </button>
      <button
        type="button"
        class="nav-item"
        class:active={activePage === 'compare'}
        onclick={() => onNavigate('compare')}
      >
        Solishtirish
        {#if compareCount > 0}
          <span class="count-pill">{compareCount}</span>
        {/if}
      </button>
      {#if user?.role === 'admin'}
        <button
          type="button"
          class="nav-item"
          class:active={activePage === 'admin'}
          onclick={() => onNavigate('admin')}
        >
          Admin panel
        </button>
      {/if}
    </nav>

    <div class="header-actions">
      {#if selectedRegion && selectedRegion !== 'all'}
        <span class="badge" title="Tanlangan hudud">📍 {selectedRegion}</span>
      {/if}

      <label class="season-picker" title="4 faslga moslashuvchan rang rejimi">
        <select
          aria-label="Fasl mavzusi"
          value={season}
          onchange={(e) => onSeasonChange(e.currentTarget.value)}
        >
          {#each SEASONS as s}
            <option value={s.id}>{s.icon} {s.label}</option>
          {/each}
        </select>
      </label>

      <button
        type="button"
        class="btn btn-sm {user ? 'btn-outline' : 'btn-primary'}"
        onclick={() => onNavigate('account')}
      >
        {#if user}
          👤 {user.full_name.split(' ')[0]}
        {:else}
          Kirish / Kabinet
        {/if}
      </button>
    </div>
  </div>
</header>

<style>
  .site-header {
    position: sticky;
    top: 0;
    z-index: 50;
    background: rgba(255, 255, 255, 0.94);
    backdrop-filter: blur(10px);
    border-bottom: 1px solid var(--sky-border);
  }

  .header-inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding-top: 12px;
    padding-bottom: 12px;
    flex-wrap: wrap;
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
    background: none;
    border: none;
    padding: 0;
    cursor: pointer;
    text-align: left;
  }

  .brand-mark {
    width: 38px;
    height: 38px;
    border-radius: 10px;
    background: var(--hero-gradient);
    color: #ffffff;
    font-weight: 800;
    font-size: 18px;
    display: grid;
    place-items: center;
  }

  .brand-text {
    display: flex;
    flex-direction: column;
    line-height: 1.2;
  }

  .brand-text strong {
    font-size: 16px;
    color: var(--primary);
  }

  .brand-text small {
    font-size: 11px;
    color: var(--text-muted);
  }

  .nav-links {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }

  .nav-item {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    background: transparent;
    border: none;
    padding: 8px 13px;
    border-radius: 9px;
    font-size: 14px;
    font-weight: 600;
    color: var(--text-muted);
    cursor: pointer;
    transition: background-color 0.15s ease, color 0.15s ease;
  }

  .nav-item:hover {
    background: var(--sky-soft);
    color: var(--primary);
  }

  .nav-item.active {
    background: var(--sky);
    color: var(--primary);
  }

  .count-pill {
    background: var(--green);
    color: #ffffff;
    border-radius: 999px;
    font-size: 11px;
    padding: 1px 7px;
  }

  .header-actions {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .season-picker select {
    padding: 6px 10px;
    border-radius: 8px;
    border: 1px solid var(--sky-border);
    background: var(--season-accent-bg);
    color: var(--season-accent-text);
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
  }
</style>
