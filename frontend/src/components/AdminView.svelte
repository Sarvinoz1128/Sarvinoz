<script>
  import { api } from '../lib/api.js';
  import { formatTuitionRange } from '../lib/regions.js';

  let {
    schools = [],
    facilities = [],
    news = [],
    regions = [],
    onRefreshAll,
  } = $props();

  let statusMsg = $state('');
  let errorMsg = $state('');
  let editingId = $state(null);

  // School form state
  let sName = $state('');
  let sRegion = $state('Toshkent - Chilonzor');
  let sAddress = $state('');
  let sIsCentral = $state(true);
  let sLat = $state(41.3111);
  let sLng = $state(69.2797);
  let sMin = $state(3000000);
  let sMax = $state(5000000);
  let sQuality = $state('');
  let sAdvantages = $state('');
  let sDesc = $state('');
  let selectedFacilityMap = $state({});

  // Image form state
  let imgSchoolId = $state('');
  let imgUrl = $state('/images/school-1.svg');
  let imgCaption = $state('');

  // Facility form state
  let newFacName = $state('');

  // News form state
  let newsSchoolId = $state('');
  let newsTitle = $state('');
  let newsContent = $state('');

  function resetSchoolForm() {
    editingId = null;
    sName = '';
    sRegion = regions[0] || 'Toshkent - Chilonzor';
    sAddress = '';
    sIsCentral = true;
    sLat = 41.3111;
    sLng = 69.2797;
    sMin = 3000000;
    sMax = 5000000;
    sQuality = '';
    sAdvantages = '';
    sDesc = '';
    selectedFacilityMap = {};
  }

  function startEdit(school) {
    editingId = school.id;
    sName = school.name;
    sRegion = school.region;
    sAddress = school.address;
    sIsCentral = school.is_central;
    sLat = school.latitude || 41.3111;
    sLng = school.longitude || 69.2797;
    sMin = school.tuition_min;
    sMax = school.tuition_max;
    sQuality = school.education_quality || '';
    sAdvantages = school.advantages || '';
    sDesc = school.description || '';

    const map = {};
    for (const f of school.facilities || []) {
      map[f.facility_id] = { checked: true, details: f.details || '' };
    }
    selectedFacilityMap = map;
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }

  function toggleFacility(facId, checked) {
    const prev = selectedFacilityMap[facId] || { checked: false, details: '' };
    selectedFacilityMap = {
      ...selectedFacilityMap,
      [facId]: { ...prev, checked },
    };
  }

  function updateFacilityDetails(facId, details) {
    const prev = selectedFacilityMap[facId] || { checked: true, details: '' };
    selectedFacilityMap = {
      ...selectedFacilityMap,
      [facId]: { ...prev, checked: true, details },
    };
  }

  async function saveSchool(e) {
    e.preventDefault();
    errorMsg = '';
    statusMsg = '';

    const facList = Object.entries(selectedFacilityMap)
      .filter(([, val]) => val?.checked)
      .map(([fid, val]) => ({
        facility_id: Number(fid),
        details: val.details || '',
      }));

    const payload = {
      name: sName,
      region: sRegion,
      address: sAddress,
      is_central: sIsCentral,
      latitude: Number(sLat) || 0,
      longitude: Number(sLng) || 0,
      tuition_min: Number(sMin) || 0,
      tuition_max: Number(sMax) || 0,
      education_quality: sQuality,
      advantages: sAdvantages,
      description: sDesc,
      facilities: facList,
    };

    try {
      if (editingId) {
        await api.adminUpdateSchool(editingId, payload);
        statusMsg = 'Maktab ma\'lumotlari muvaffaqiyatli yangilandi.';
      } else {
        await api.adminCreateSchool(payload);
        statusMsg = 'Yangi xususiy maktab platformaga qo\'shildi.';
      }
      resetSchoolForm();
      await onRefreshAll();
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function removeSchool(id) {
    errorMsg = '';
    statusMsg = '';
    try {
      await api.adminDeleteSchool(id);
      if (editingId === id) resetSchoolForm();
      statusMsg = 'Maktab o\'chirildi.';
      await onRefreshAll();
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function addFacility(e) {
    e.preventDefault();
    errorMsg = '';
    statusMsg = '';
    try {
      await api.adminCreateFacility({ name: newFacName, icon: 'check' });
      newFacName = '';
      statusMsg = 'Yangi qulaylik qo\'shildi.';
      await onRefreshAll();
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function addImage(e) {
    e.preventDefault();
    errorMsg = '';
    statusMsg = '';
    if (!imgSchoolId) {
      errorMsg = 'Rasm qo\'shish uchun maktabni tanlang.';
      return;
    }
    try {
      await api.adminAddImage(Number(imgSchoolId), {
        image_url: imgUrl,
        caption: imgCaption,
        sort_order: 10,
      });
      imgCaption = '';
      statusMsg = 'Maktab rasmi qo\'shildi.';
      await onRefreshAll();
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function removeImage(imageId) {
    errorMsg = '';
    statusMsg = '';
    try {
      await api.adminDeleteImage(imageId);
      statusMsg = 'Rasm o\'chirildi.';
      await onRefreshAll();
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function publishNews(e) {
    e.preventDefault();
    errorMsg = '';
    statusMsg = '';
    try {
      await api.adminCreateNews({
        school_id: newsSchoolId ? Number(newsSchoolId) : null,
        title: newsTitle,
        content: newsContent,
      });
      newsTitle = '';
      newsContent = '';
      statusMsg = 'Yangilik va narx e\'loni chop etildi.';
      await onRefreshAll();
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function removeNews(id) {
    errorMsg = '';
    statusMsg = '';
    try {
      await api.adminDeleteNews(id);
      statusMsg = 'Yangilik o\'chirildi.';
      await onRefreshAll();
    } catch (err) {
      errorMsg = err.message;
    }
  }
</script>

<section class="container admin-page">
  <div class="admin-head">
    <div>
      <h1>Admin boshqaruv paneli</h1>
      <p>Yangi maktab qo'shish, sharoitlar, narx-navo va yangiliklarni doimiy yangilab borish.</p>
    </div>
  </div>

  {#if errorMsg}
    <div class="alert alert-error">{errorMsg}</div>
  {/if}
  {#if statusMsg}
    <div class="alert alert-success">{statusMsg}</div>
  {/if}

  <div class="admin-grid">
    <div class="card panel-card">
      <div class="panel-title">
        <h2>{editingId ? 'Maktabni tahrirlash' : 'Yangi xususiy maktab qo\'shish'}</h2>
        {#if editingId}
          <button type="button" class="btn btn-outline btn-sm" onclick={resetSchoolForm}>
            Bekor qilish
          </button>
        {/if}
      </div>

      <form onsubmit={saveSchool} class="form-stack">
        <div class="grid-2">
          <div>
            <label class="field-label" for="s-name">Maktab nomi</label>
            <input id="s-name" class="input" type="text" required bind:value={sName} />
          </div>
          <div>
            <label class="field-label" for="s-region">Hudud</label>
            <select id="s-region" class="select" bind:value={sRegion}>
              {#each regions as reg}
                <option value={reg}>{reg}</option>
              {/each}
            </select>
          </div>
        </div>

        <div>
          <label class="field-label" for="s-address">Aniq manzil</label>
          <input id="s-address" class="input" type="text" required bind:value={sAddress} />
        </div>

        <div class="grid-2">
          <div>
            <label class="field-label" for="s-min">Minimal kontrakt (so'm/oy)</label>
            <input id="s-min" class="input" type="number" min="0" step="100000" bind:value={sMin} />
          </div>
          <div>
            <label class="field-label" for="s-max">Maksimal kontrakt (so'm/oy)</label>
            <input id="s-max" class="input" type="number" min="0" step="100000" bind:value={sMax} />
          </div>
        </div>

        <div class="grid-2">
          <div>
            <label class="field-label" for="s-lat">Kenglik (Latitude)</label>
            <input id="s-lat" class="input" type="number" step="0.0001" bind:value={sLat} />
          </div>
          <div>
            <label class="field-label" for="s-lng">Uzunlik (Longitude)</label>
            <input id="s-lng" class="input" type="number" step="0.0001" bind:value={sLng} />
          </div>
        </div>

        <label class="checkbox-row">
          <input type="checkbox" bind:checked={sIsCentral} />
          <span>Hududning markaziy joyida joylashgan</span>
        </label>

        <div>
          <label class="field-label" for="s-quality">Ta'lim sifati</label>
          <textarea id="s-quality" class="textarea" rows="2" bind:value={sQuality}></textarea>
        </div>

        <div>
          <label class="field-label" for="s-adv">Ustuvorliklari</label>
          <textarea id="s-adv" class="textarea" rows="2" bind:value={sAdvantages}></textarea>
        </div>

        <div>
          <label class="field-label" for="s-desc">Maktab sharoitlari va tavsifi</label>
          <textarea id="s-desc" class="textarea" rows="2" bind:value={sDesc}></textarea>
        </div>

        <div>
          <span class="field-label">Maktabdagi qulayliklar</span>
          <div class="fac-assign-list">
            {#each facilities as fac (fac.id)}
              {@const stateItem = selectedFacilityMap[fac.id] || { checked: false, details: '' }}
              <div class="fac-assign-row">
                <label class="checkbox-row">
                  <input
                    type="checkbox"
                    checked={stateItem.checked}
                    onchange={(e) => toggleFacility(fac.id, e.currentTarget.checked)}
                  />
                  <span>{fac.name}</span>
                </label>
                {#if stateItem.checked}
                  <input
                    class="input"
                    type="text"
                    placeholder="Qo'shimcha izoh (ixtiyoriy)"
                    value={stateItem.details}
                    oninput={(e) => updateFacilityDetails(fac.id, e.currentTarget.value)}
                  />
                {/if}
              </div>
            {/each}
          </div>
        </div>

        <button type="submit" class="btn btn-green">
          {editingId ? 'O\'zgarishlarni saqlash' : '+ Maktabni qo\'shish'}
        </button>
      </form>
    </div>

    <div class="side-stack">
      <div class="card panel-card">
        <h2>Turli qulayliklarni qo'shish</h2>
        <form onsubmit={addFacility} class="inline-form">
          <input
            class="input"
            type="text"
            required
            placeholder="Masalan: Maktab kutubxonasi"
            bind:value={newFacName}
          />
          <button type="submit" class="btn btn-primary btn-sm">Qo'shish</button>
        </form>
      </div>

      <div class="card panel-card">
        <h2>Maktabga rasm qo'shish</h2>
        <form onsubmit={addImage} class="form-stack">
          <select class="select" bind:value={imgSchoolId} required>
            <option value="">Maktabni tanlang...</option>
            {#each schools as sc (sc.id)}
              <option value={String(sc.id)}>{sc.name}</option>
            {/each}
          </select>
          <input
            class="input"
            type="text"
            required
            placeholder="Rasm URL (masalan: /images/campus-lab.svg)"
            bind:value={imgUrl}
          />
          <input
            class="input"
            type="text"
            placeholder="Rasm izohi (masalan: Yangi laboratoriya)"
            bind:value={imgCaption}
          />
          <button type="submit" class="btn btn-primary btn-sm">Rasm qo'shish</button>
        </form>
      </div>

      <div class="card panel-card">
        <h2>Yangiliklar va narx-navo e'lon qilish</h2>
        <form onsubmit={publishNews} class="form-stack">
          <select class="select" bind:value={newsSchoolId}>
            <option value="">Umumiy platforma yangiligi</option>
            {#each schools as sc (sc.id)}
              <option value={String(sc.id)}>{sc.name}</option>
            {/each}
          </select>
          <input
            class="input"
            type="text"
            required
            placeholder="Yangilik sarlavhasi"
            bind:value={newsTitle}
          />
          <textarea
            class="textarea"
            rows="3"
            required
            placeholder="Kontrakt narxlari, chegirmalar yoki sharoitlar haqida batafsil..."
            bind:value={newsContent}
          ></textarea>
          <button type="submit" class="btn btn-green btn-sm">Chop etish</button>
        </form>
      </div>
    </div>
  </div>

  <div class="card panel-card list-section">
    <h2>Platformadagi maktablar ({schools.length})</h2>
    <div class="school-admin-list">
      {#each schools as school (school.id)}
        <div class="admin-school-row">
          <div>
            <strong>{school.name}</strong>
            <div class="muted-line">
              {school.region} • {formatTuitionRange(school.tuition_min, school.tuition_max)}
            </div>
            {#if school.images && school.images.length > 0}
              <div class="mini-images">
                {#each school.images as img (img.id)}
                  <span class="img-chip">
                    {img.caption || img.image_url}
                    <button
                      type="button"
                      class="chip-del"
                      title="Rasmni o'chirish"
                      onclick={() => removeImage(img.id)}
                    >
                      ×
                    </button>
                  </span>
                {/each}
              </div>
            {/if}
          </div>
          <div class="row-actions">
            <button type="button" class="btn btn-primary btn-sm" onclick={() => startEdit(school)}>
              Tahrirlash
            </button>
            <button type="button" class="btn btn-danger btn-sm" onclick={() => removeSchool(school.id)}>
              O'chirish
            </button>
          </div>
        </div>
      {/each}
    </div>
  </div>

  <div class="card panel-card list-section">
    <h2>E'lon qilingan yangiliklar ({news.length})</h2>
    <div class="school-admin-list">
      {#each news as item (item.id)}
        <div class="admin-school-row">
          <div>
            <strong>{item.title}</strong>
            <div class="muted-line">{item.school_name || 'Umumiy'} • {item.published_at?.slice(0, 10)}</div>
          </div>
          <button type="button" class="btn btn-danger btn-sm" onclick={() => removeNews(item.id)}>
            O'chirish
          </button>
        </div>
      {/each}
    </div>
  </div>
</section>

<style>
  .admin-page {
    padding-top: 28px;
    padding-bottom: 52px;
  }

  .admin-head {
    margin-bottom: 20px;
  }

  .admin-head h1 {
    margin: 0 0 4px;
    font-size: 26px;
  }

  .admin-head p {
    margin: 0;
    color: var(--text-muted);
    font-size: 14px;
  }

  .admin-grid {
    display: grid;
    grid-template-columns: 1.35fr 0.95fr;
    gap: 20px;
    align-items: start;
    margin-bottom: 22px;
  }

  .side-stack {
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  .panel-card {
    padding: 20px;
  }

  .panel-card h2 {
    margin: 0 0 14px;
    font-size: 18px;
  }

  .panel-title {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 10px;
    margin-bottom: 14px;
  }

  .panel-title h2 {
    margin: 0;
  }

  .form-stack {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .inline-form {
    display: flex;
    gap: 8px;
  }

  .checkbox-row {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-size: 14px;
    cursor: pointer;
  }

  .fac-assign-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 12px;
    border-radius: 10px;
    background: var(--sky-soft);
    border: 1px solid var(--sky-border);
  }

  .fac-assign-row {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .list-section {
    margin-bottom: 20px;
  }

  .school-admin-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .admin-school-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    padding: 12px 14px;
    border: 1px solid var(--border);
    border-radius: 10px;
    flex-wrap: wrap;
  }

  .muted-line {
    font-size: 13px;
    color: var(--text-muted);
  }

  .mini-images {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 6px;
  }

  .img-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--sky);
    color: var(--primary);
  }

  .chip-del {
    border: none;
    background: transparent;
    color: #b91c1c;
    font-weight: 700;
    cursor: pointer;
    padding: 0 2px;
  }

  .row-actions {
    display: flex;
    gap: 8px;
  }

  @media (max-width: 920px) {
    .admin-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
