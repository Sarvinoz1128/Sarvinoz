<script>
  import { formatTuitionRange } from '../lib/regions.js';

  let {
    school,
    isCompared = false,
    onBack,
    onToggleCompare,
  } = $props();

  let activeImgIndex = $state(0);

  $effect(() => {
    if (school?.id) {
      activeImgIndex = 0;
    }
  });

  let images = $derived(
    school?.images && school.images.length > 0
      ? school.images
      : [{ id: 0, image_url: '/images/school-1.svg', caption: school?.name || 'Maktab rasmi' }]
  );

  let currentImg = $derived(images[activeImgIndex] || images[0]);
</script>

<section class="container detail-page">
  <div class="top-bar">
    <button type="button" class="btn btn-outline btn-sm" onclick={onBack}>
      ← Katalogga qaytish
    </button>
    {#if school}
      <button
        type="button"
        class="btn btn-sm {isCompared ? 'btn-green' : 'btn-primary'}"
        onclick={() => onToggleCompare(school.id)}
      >
        {isCompared ? '✓ Solishtirish ro\'yxatida' : '+ Solishtirishga qo\'shish'}
      </button>
    {/if}
  </div>

  {#if !school}
    <div class="card loading-box">Maktab ma'lumotlari yuklanmoqda...</div>
  {:else}
    <div class="detail-grid">
      <div class="gallery-col">
        <div class="card main-photo">
          <img src={currentImg.image_url} alt={currentImg.caption || school.name} />
          {#if currentImg.caption}
            <div class="photo-caption">{currentImg.caption}</div>
          {/if}
        </div>

        {#if images.length > 1}
          <div class="thumbs">
            {#each images as img, idx (img.id || idx)}
              <button
                type="button"
                class="thumb-btn"
                class:active={idx === activeImgIndex}
                onclick={() => (activeImgIndex = idx)}
              >
                <img src={img.image_url} alt={img.caption || `Rasm ${idx + 1}`} />
              </button>
            {/each}
          </div>
        {/if}
      </div>

      <div class="info-col">
        <div class="card info-card">
          <div class="badges-row">
            <span class="badge">{school.region}</span>
            {#if school.is_central}
              <span class="badge badge-green">Markaziy hududda</span>
            {/if}
          </div>

          <h1>{school.name}</h1>
          <p class="address">📍 {school.address}</p>

          {#if school.latitude && school.longitude}
            <a
              class="map-link"
              href={`https://www.openstreetmap.org/?mlat=${school.latitude}&mlon=${school.longitude}#map=16/${school.latitude}/${school.longitude}`}
              target="_blank"
              rel="noreferrer"
            >
              🗺️ Xaritada aniq lokatsiyani ko'rish ({school.latitude.toFixed(4)}, {school.longitude.toFixed(4)})
            </a>
          {/if}

          <div class="tuition-banner">
            <span>Oylik kontrakt narxi</span>
            <strong>{formatTuitionRange(school.tuition_min, school.tuition_max)}</strong>
          </div>

          <div class="detail-section">
            <h3>Maktab haqida</h3>
            <p>{school.description || "Ma'lumot kiritilmagan."}</p>
          </div>

          <div class="detail-section">
            <h3>Ta'lim sifati</h3>
            <p>{school.education_quality || "Ma'lumot kiritilmagan."}</p>
          </div>

          <div class="detail-section">
            <h3>Ustuvorliklari va farqlari</h3>
            <p>{school.advantages || "Ma'lumot kiritilmagan."}</p>
          </div>
        </div>
      </div>
    </div>

    <div class="card facilities-card">
      <h2>Maktab sharoitlari va qulayliklari</h2>
      {#if !school.facilities || school.facilities.length === 0}
        <p class="muted">Qulayliklar ro'yxati hali kiritilmagan.</p>
      {:else}
        <div class="grid-2">
          {#each school.facilities as fac (fac.facility_id)}
            <div class="facility-item">
              <span class="fac-check">✓</span>
              <div>
                <strong>{fac.name}</strong>
                {#if fac.details}
                  <p>{fac.details}</p>
                {/if}
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </div>

    {#if school.news && school.news.length > 0}
      <div class="card facilities-card">
        <h2>Maktab yangiliklari va narx e'lonlari</h2>
        <div class="news-list">
          {#each school.news as item (item.id)}
            <div class="news-row">
              <div class="news-row-head">
                <strong>{item.title}</strong>
                <small>{item.published_at?.slice(0, 10)}</small>
              </div>
              <p>{item.content}</p>
            </div>
          {/each}
        </div>
      </div>
    {/if}
  {/if}
</section>

<style>
  .detail-page {
    padding-top: 24px;
    padding-bottom: 48px;
  }

  .top-bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    margin-bottom: 18px;
    flex-wrap: wrap;
  }

  .loading-box {
    padding: 36px;
    text-align: center;
    color: var(--text-muted);
  }

  .detail-grid {
    display: grid;
    grid-template-columns: 1.05fr 1fr;
    gap: 22px;
    margin-bottom: 22px;
  }

  .main-photo {
    overflow: hidden;
  }

  .main-photo img {
    width: 100%;
    height: 320px;
    object-fit: cover;
    display: block;
  }

  .photo-caption {
    padding: 10px 14px;
    font-size: 13px;
    color: var(--text-muted);
    background: var(--sky-soft);
    border-top: 1px solid var(--sky-border);
  }

  .thumbs {
    display: flex;
    gap: 10px;
    margin-top: 10px;
    flex-wrap: wrap;
  }

  .thumb-btn {
    border: 2px solid transparent;
    border-radius: 10px;
    overflow: hidden;
    padding: 0;
    width: 96px;
    height: 62px;
    cursor: pointer;
    background: #ffffff;
  }

  .thumb-btn.active {
    border-color: var(--primary);
  }

  .thumb-btn img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .info-card {
    padding: 22px;
  }

  .badges-row {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
    margin-bottom: 10px;
  }

  h1 {
    margin: 0 0 8px;
    font-size: 26px;
  }

  .address {
    margin: 0 0 8px;
    color: var(--text-muted);
    font-size: 14px;
  }

  .map-link {
    display: inline-block;
    font-size: 13px;
    font-weight: 600;
    color: var(--primary);
    margin-bottom: 14px;
  }

  .map-link:hover {
    text-decoration: underline;
  }

  .tuition-banner {
    background: var(--sky-soft);
    border: 1px solid var(--sky-border);
    border-radius: 12px;
    padding: 12px 16px;
    margin-bottom: 18px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .tuition-banner span {
    font-size: 12px;
    color: var(--text-muted);
    font-weight: 600;
  }

  .tuition-banner strong {
    font-size: 19px;
    color: var(--primary);
  }

  .detail-section {
    margin-bottom: 14px;
  }

  .detail-section h3 {
    margin: 0 0 4px;
    font-size: 15px;
    color: var(--text);
  }

  .detail-section p {
    margin: 0;
    font-size: 14px;
    color: var(--text-muted);
  }

  .facilities-card {
    padding: 22px;
    margin-bottom: 20px;
  }

  .facilities-card h2 {
    margin: 0 0 16px;
    font-size: 20px;
  }

  .facility-item {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    padding: 12px;
    border-radius: 10px;
    background: var(--sky-soft);
    border: 1px solid var(--sky-border);
  }

  .fac-check {
    width: 24px;
    height: 24px;
    border-radius: 999px;
    background: var(--green);
    color: #ffffff;
    font-weight: 700;
    font-size: 13px;
    display: grid;
    place-items: center;
    flex-shrink: 0;
  }

  .facility-item p {
    margin: 3px 0 0;
    font-size: 13px;
    color: var(--text-muted);
  }

  .news-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .news-row {
    padding: 14px;
    border-radius: 10px;
    border: 1px solid var(--border);
  }

  .news-row-head {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 4px;
  }

  .news-row p {
    margin: 0;
    font-size: 14px;
    color: var(--text-muted);
  }

  .muted {
    color: var(--text-muted);
  }

  @media (max-width: 860px) {
    .detail-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
