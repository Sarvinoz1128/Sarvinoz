<script>
  import { formatTuitionRange } from '../lib/regions.js';

  let {
    comparedSchools = [],
    allSchools = [],
    allFacilities = [],
    onRemoveCompare,
    onAddCompare,
    onViewSchool,
    onGoCatalog,
  } = $props();

  let selectedAddId = $state('');

  let availableToAdd = $derived(
    allSchools.filter((s) => !comparedSchools.some((c) => c.id === s.id))
  );

  function hasFacility(school, facilityId) {
    return (school.facilities || []).some((f) => f.facility_id === facilityId);
  }

  function handleAdd() {
    const id = Number(selectedAddId);
    if (id > 0) {
      onAddCompare(id);
      selectedAddId = '';
    }
  }
</script>

<section class="container compare-page">
  <div class="page-head">
    <div>
      <h1>Maktablarni solishtirish</h1>
      <p>Narx, joylashuv, ta'lim sifati va sharoitlarni yonma-yon taqqoslang (4 tagacha maktab).</p>
    </div>

    {#if comparedSchools.length < 4 && availableToAdd.length > 0}
      <div class="add-row">
        <select class="select" bind:value={selectedAddId}>
          <option value="">+ Yana maktab qo'shish...</option>
          {#each availableToAdd as s (s.id)}
            <option value={String(s.id)}>{s.name} ({s.region})</option>
          {/each}
        </select>
        <button type="button" class="btn btn-green btn-sm" onclick={handleAdd} disabled={!selectedAddId}>
          Qo'shish
        </button>
      </div>
    {/if}
  </div>

  {#if comparedSchools.length === 0}
    <div class="card empty-compare">
      <h3>Solishtirish uchun hali maktab tanlanmagan</h3>
      <p>Katalogdan kamida 2 ta xususiy maktabni tanlab, ularning sharoiti va narxlarini taqqoslang.</p>
      <button type="button" class="btn btn-primary" onclick={onGoCatalog}>
        Maktablar katalogiga o'tish
      </button>
    </div>
  {:else}
    <div class="card table-wrap">
      <table class="compare-table">
        <thead>
          <tr>
            <th>Mezonlar</th>
            {#each comparedSchools as school (school.id)}
              <th>
                <div class="col-head">
                  <img
                    src={school.images?.[0]?.image_url || '/images/school-1.svg'}
                    alt={school.name}
                  />
                  <strong>{school.name}</strong>
                  <div class="col-btns">
                    <button
                      type="button"
                      class="btn btn-primary btn-sm"
                      onclick={() => onViewSchool(school.id)}
                    >
                      Batafsil
                    </button>
                    <button
                      type="button"
                      class="btn btn-danger btn-sm"
                      onclick={() => onRemoveCompare(school.id)}
                    >
                      Olib tashlash
                    </button>
                  </div>
                </div>
              </th>
            {/each}
          </tr>
        </thead>
        <tbody>
          <tr>
            <td class="row-label">Hudud</td>
            {#each comparedSchools as school (school.id)}
              <td>{school.region}</td>
            {/each}
          </tr>
          <tr>
            <td class="row-label">Markaziy joylashuv</td>
            {#each comparedSchools as school (school.id)}
              <td>
                {#if school.is_central}
                  <span class="badge badge-green">Ha, markazda</span>
                {:else}
                  <span class="badge">Tinch / chetroq hudud</span>
                {/if}
              </td>
            {/each}
          </tr>
          <tr>
            <td class="row-label">Manzil</td>
            {#each comparedSchools as school (school.id)}
              <td>{school.address}</td>
            {/each}
          </tr>
          <tr>
            <td class="row-label">Kontrakt narxi</td>
            {#each comparedSchools as school (school.id)}
              <td class="price-cell">{formatTuitionRange(school.tuition_min, school.tuition_max)}</td>
            {/each}
          </tr>
          <tr>
            <td class="row-label">Ta'lim sifati</td>
            {#each comparedSchools as school (school.id)}
              <td>{school.education_quality || '—'}</td>
            {/each}
          </tr>
          <tr>
            <td class="row-label">Asosiy ustuvorliklar</td>
            {#each comparedSchools as school (school.id)}
              <td>{school.advantages || '—'}</td>
            {/each}
          </tr>
          {#each allFacilities as fac (fac.id)}
            <tr>
              <td class="row-label">{fac.name}</td>
              {#each comparedSchools as school (school.id)}
                <td>
                  {#if hasFacility(school, fac.id)}
                    <span class="check-yes">✓ Mavjud</span>
                  {:else}
                    <span class="check-no">—</span>
                  {/if}
                </td>
              {/each}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</section>

<style>
  .compare-page {
    padding-top: 28px;
    padding-bottom: 48px;
  }

  .page-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 16px;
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

  .add-row {
    display: flex;
    gap: 8px;
    align-items: center;
    min-width: 280px;
  }

  .empty-compare {
    padding: 40px 24px;
    text-align: center;
  }

  .empty-compare h3 {
    margin: 0 0 8px;
  }

  .empty-compare p {
    margin: 0 0 18px;
    color: var(--text-muted);
  }

  .table-wrap {
    overflow-x: auto;
  }

  .compare-table {
    width: 100%;
    border-collapse: collapse;
    min-width: 680px;
  }

  .compare-table th,
  .compare-table td {
    border-bottom: 1px solid var(--border);
    border-right: 1px solid var(--border);
    padding: 14px;
    vertical-align: top;
    text-align: left;
    font-size: 14px;
  }

  .compare-table th:last-child,
  .compare-table td:last-child {
    border-right: none;
  }

  .compare-table thead th {
    background: var(--sky-soft);
  }

  .row-label {
    font-weight: 700;
    color: var(--text);
    background: #fafcff;
    width: 190px;
  }

  .col-head {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 200px;
  }

  .col-head img {
    width: 100%;
    height: 110px;
    object-fit: cover;
    border-radius: 10px;
  }

  .col-btns {
    display: flex;
    gap: 6px;
  }

  .price-cell {
    font-weight: 700;
    color: var(--primary);
  }

  .check-yes {
    color: var(--green);
    font-weight: 700;
  }

  .check-no {
    color: #94a3b8;
  }
</style>
