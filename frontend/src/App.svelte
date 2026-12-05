<script>
  import { onMount } from 'svelte';
  import { api, getStoredToken, setStoredToken } from './lib/api.js';
  import { mergeRegions } from './lib/regions.js';
  import { applySeasonTheme, getInitialSeason } from './lib/seasons.js';
  import Header from './components/Header.svelte';
  import HomeView from './components/HomeView.svelte';
  import CatalogView from './components/CatalogView.svelte';
  import SchoolDetailView from './components/SchoolDetailView.svelte';
  import CompareView from './components/CompareView.svelte';
  import AccountView from './components/AccountView.svelte';
  import AdminView from './components/AdminView.svelte';

  let activePage = $state('home');
  let season = $state(getInitialSeason());
  let user = $state(null);

  let allSchools = $state([]);
  let filteredSchools = $state([]);
  let facilities = $state([]);
  let news = $state([]);
  let regions = $state(mergeRegions());

  let selectedSchool = $state(null);
  let compareIds = $state([]);
  let comparedSchools = $state([]);

  let loadingCatalog = $state(false);
  let apiError = $state('');

  let filters = $state({
    region: 'all',
    q: '',
    max_price: '',
    facility_id: '',
    is_central: false,
    sort: 'central',
  });

  function handleSeasonChange(nextSeason) {
    season = nextSeason;
    applySeasonTheme(nextSeason);
  }

  async function loadBaseData() {
    apiError = '';
    try {
      const [schoolsData, facData, newsData, regData] = await Promise.all([
        api.listSchools(),
        api.listFacilities(),
        api.listNews(),
        api.listRegions(),
      ]);
      allSchools = schoolsData || [];
      facilities = facData || [];
      news = newsData || [];
      regions = mergeRegions(regData || []);
    } catch (err) {
      apiError = `Backend bilan aloqa o'rnatilmadi: ${err.message}`;
    }
  }

  async function loadFilteredSchools() {
    loadingCatalog = true;
    try {
      const res = await api.listSchools(filters);
      filteredSchools = res || [];
    } catch (err) {
      apiError = err.message;
    } finally {
      loadingCatalog = false;
    }
  }

  async function loadComparison() {
    if (compareIds.length === 0) {
      comparedSchools = [];
      return;
    }
    try {
      comparedSchools = (await api.compareSchools(compareIds)) || [];
    } catch (err) {
      apiError = err.message;
    }
  }

  async function refreshAll() {
    await Promise.all([loadBaseData(), loadFilteredSchools(), loadComparison()]);
  }

  onMount(async () => {
    applySeasonTheme(season);
    if (getStoredToken()) {
      try {
        const me = await api.me();
        user = me;
        if (me?.region) {
          filters = { ...filters, region: me.region };
        }
      } catch {
        setStoredToken('');
      }
    }
    await refreshAll();
  });

  function navigate(page) {
    activePage = page;
    window.scrollTo({ top: 0, behavior: 'smooth' });
    if (page === 'compare') {
      loadComparison();
    }
  }

  async function viewSchool(id) {
    selectedSchool = null;
    activePage = 'detail';
    window.scrollTo({ top: 0, behavior: 'smooth' });
    try {
      selectedSchool = await api.getSchool(id);
    } catch (err) {
      apiError = err.message;
    }
  }

  function toggleCompare(id) {
    if (compareIds.includes(id)) {
      compareIds = compareIds.filter((item) => item !== id);
    } else if (compareIds.length < 4) {
      compareIds = [...compareIds, id];
    } else {
      compareIds = [...compareIds.slice(1), id];
    }
    if (activePage === 'compare') {
      loadComparison();
    }
  }

  async function updateFilters(patch) {
    filters = { ...filters, ...patch };
    await loadFilteredSchools();
  }

  async function resetFilters() {
    filters = {
      region: 'all',
      q: '',
      max_price: '',
      facility_id: '',
      is_central: false,
      sort: 'central',
    };
    await loadFilteredSchools();
  }

  async function handleQuickSearch({ q, region }) {
    filters = { ...filters, q: q || '', region: region || 'all' };
    activePage = 'catalog';
    await loadFilteredSchools();
  }

  async function handleRegionSelect(reg) {
    filters = { ...filters, region: reg || 'all' };
    await loadFilteredSchools();
  }

  async function handleNavigateCatalog(preset = {}) {
    filters = {
      region: filters.region,
      q: '',
      max_price: '',
      facility_id: '',
      is_central: Boolean(preset.is_central),
      sort: preset.sort || 'central',
    };
    activePage = 'catalog';
    await loadFilteredSchools();
  }

  async function handleLogin(creds) {
    const res = await api.login(creds);
    setStoredToken(res.token);
    user = res.user;
    if (res.user?.region) {
      filters = { ...filters, region: res.user.region };
      await loadFilteredSchools();
    }
    navigate(res.user?.role === 'admin' ? 'admin' : 'account');
  }

  async function handleRegister(payload) {
    const res = await api.register(payload);
    setStoredToken(res.token);
    user = res.user;
    if (res.user?.region) {
      filters = { ...filters, region: res.user.region };
      await loadFilteredSchools();
    }
    navigate('account');
  }

  async function handleUpdateRegion(region) {
    const updated = await api.updateRegion(region);
    user = updated;
    filters = { ...filters, region: updated.region || 'all' };
    await loadFilteredSchools();
  }

  function handleLogout() {
    setStoredToken('');
    user = null;
    navigate('home');
  }

  async function handleGoRegionSchools(region) {
    filters = { ...filters, region: region || 'all' };
    activePage = 'catalog';
    await loadFilteredSchools();
  }
</script>

<div class="app-shell">
  <Header
    {activePage}
    onNavigate={navigate}
    {user}
    selectedRegion={filters.region}
    compareCount={compareIds.length}
    {season}
    onSeasonChange={handleSeasonChange}
  />

  {#if apiError}
    <div class="container err-wrap">
      <div class="alert alert-error">{apiError}</div>
    </div>
  {/if}

  <main class="main-content">
    {#if activePage === 'home'}
      <HomeView
        schools={filteredSchools}
        {news}
        {regions}
        selectedRegion={filters.region}
        {compareIds}
        onRegionSelect={handleRegionSelect}
        onQuickSearch={handleQuickSearch}
        onViewSchool={viewSchool}
        onToggleCompare={toggleCompare}
        onNavigateCatalog={handleNavigateCatalog}
      />
    {:else if activePage === 'catalog'}
      <CatalogView
        schools={filteredSchools}
        {facilities}
        {regions}
        {filters}
        {compareIds}
        loading={loadingCatalog}
        onFilterChange={updateFilters}
        onResetFilters={resetFilters}
        onViewSchool={viewSchool}
        onToggleCompare={toggleCompare}
        onGoCompare={() => navigate('compare')}
      />
    {:else if activePage === 'detail'}
      <SchoolDetailView
        school={selectedSchool}
        isCompared={selectedSchool ? compareIds.includes(selectedSchool.id) : false}
        onBack={() => navigate('catalog')}
        onToggleCompare={toggleCompare}
      />
    {:else if activePage === 'compare'}
      <CompareView
        {comparedSchools}
        {allSchools}
        allFacilities={facilities}
        onRemoveCompare={toggleCompare}
        onAddCompare={toggleCompare}
        onViewSchool={viewSchool}
        onGoCatalog={() => navigate('catalog')}
      />
    {:else if activePage === 'account'}
      <AccountView
        {user}
        {regions}
        onLogin={handleLogin}
        onRegister={handleRegister}
        onUpdateRegion={handleUpdateRegion}
        onLogout={handleLogout}
        onGoRegionSchools={handleGoRegionSchools}
      />
    {:else if activePage === 'admin'}
      {#if user?.role === 'admin'}
        <AdminView
          schools={allSchools}
          {facilities}
          {news}
          {regions}
          onRefreshAll={refreshAll}
        />
      {:else}
        <div class="container err-wrap">
          <div class="card" style="padding: 28px; text-align: center;">
            <h2>Ruxsat cheklangan</h2>
            <p>Admin panelga kirish uchun administrator hisobi bilan tizimga kiring.</p>
            <button type="button" class="btn btn-primary" onclick={() => navigate('account')}>
              Kirish sahifasiga o'tish
            </button>
          </div>
        </div>
      {/if}
    {/if}
  </main>

  <footer class="site-footer">
    <div class="container footer-inner">
      <span>© 2026 Xususiy Maktablar Platformasi — Go + Svelte + SQLite</span>
      <span>4 faslga moslashuvchan dizayn • Ota-onalar uchun qulay tanlov</span>
    </div>
  </footer>
</div>

<style>
  .app-shell {
    min-height: 100vh;
    display: flex;
    flex-direction: column;
  }

  .main-content {
    flex: 1;
  }

  .err-wrap {
    padding-top: 18px;
  }

  .site-footer {
    border-top: 1px solid var(--sky-border);
    background: var(--surface);
    padding: 18px 0;
    margin-top: auto;
  }

  .footer-inner {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
    font-size: 13px;
    color: var(--text-muted);
  }
</style>
