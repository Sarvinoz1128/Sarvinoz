<script>
  let {
    user,
    regions = [],
    onLogin,
    onRegister,
    onUpdateRegion,
    onLogout,
    onGoRegionSchools,
  } = $props();

  let mode = $state('login');
  let fullName = $state('');
  let email = $state('');
  let password = $state('');
  let region = $state('Toshkent - Chilonzor');
  let profileRegion = $state('');
  let errorMsg = $state('');
  let successMsg = $state('');
  let busy = $state(false);

  $effect(() => {
    if (user) {
      profileRegion = user.region || 'Toshkent - Chilonzor';
    }
  });

  async function submitAuth(e) {
    e.preventDefault();
    errorMsg = '';
    successMsg = '';
    busy = true;
    try {
      if (mode === 'login') {
        await onLogin({ email, password });
      } else {
        await onRegister({ full_name: fullName, email, password, region });
      }
    } catch (err) {
      errorMsg = err.message;
    } finally {
      busy = false;
    }
  }

  async function saveRegion(e) {
    e.preventDefault();
    errorMsg = '';
    successMsg = '';
    busy = true;
    try {
      await onUpdateRegion(profileRegion);
      successMsg = "Joylashuv hududingiz saqlandi va maktablar filtriga qo'llandi.";
    } catch (err) {
      errorMsg = err.message;
    } finally {
      busy = false;
    }
  }

  function fillDemo(demoEmail, demoPassword) {
    mode = 'login';
    email = demoEmail;
    password = demoPassword;
    errorMsg = '';
  }
</script>

<section class="container account-page">
  {#if !user}
    <div class="auth-layout">
      <div class="card auth-card">
        <div class="tabs">
          <button
            type="button"
            class="tab-btn"
            class:active={mode === 'login'}
            onclick={() => {
              mode = 'login';
              errorMsg = '';
            }}
          >
            Tizimga kirish
          </button>
          <button
            type="button"
            class="tab-btn"
            class:active={mode === 'register'}
            onclick={() => {
              mode = 'register';
              errorMsg = '';
            }}
          >
            Ro'yxatdan o'tish
          </button>
        </div>

        {#if errorMsg}
          <div class="alert alert-error">{errorMsg}</div>
        {/if}

        <form onsubmit={submitAuth} class="form-stack">
          {#if mode === 'register'}
            <div>
              <label class="field-label" for="auth-name">To'liq ismingiz</label>
              <input
                id="auth-name"
                class="input"
                type="text"
                required
                placeholder="Masalan: Dilnoza Karimova"
                bind:value={fullName}
              />
            </div>
          {/if}

          <div>
            <label class="field-label" for="auth-email">Email manzil</label>
            <input
              id="auth-email"
              class="input"
              type="email"
              required
              placeholder="name@example.com"
              bind:value={email}
            />
          </div>

          <div>
            <label class="field-label" for="auth-pass">Parol (kamida 6 belgi)</label>
            <input
              id="auth-pass"
              class="input"
              type="password"
              required
              minlength="6"
              placeholder="••••••"
              bind:value={password}
            />
          </div>

          {#if mode === 'register'}
            <div>
              <label class="field-label" for="auth-region">Joylashuv hududingiz</label>
              <select id="auth-region" class="select" bind:value={region}>
                {#each regions as reg}
                  <option value={reg}>{reg}</option>
                {/each}
              </select>
            </div>
          {/if}

          <button type="submit" class="btn btn-primary" disabled={busy}>
            {busy ? 'Kutilmoqda...' : mode === 'login' ? 'Kirish' : 'Shaxsiy kabinet yaratish'}
          </button>
        </form>
      </div>

      <div class="card demo-card">
        <h3>Sinov hisoblari</h3>
        <p>Platformani tez tekshirish uchun tayyor hisoblardan foydalanishingiz mumkin:</p>
        <div class="demo-item">
          <div>
            <strong>Admin hisobi</strong>
            <small>admin@maktab.uz / admin123</small>
          </div>
          <button
            type="button"
            class="btn btn-outline btn-sm"
            onclick={() => fillDemo('admin@maktab.uz', 'admin123')}
          >
            To'ldirish
          </button>
        </div>
        <div class="demo-item">
          <div>
            <strong>Foydalanuvchi hisobi</strong>
            <small>otaona@maktab.uz / user123</small>
          </div>
          <button
            type="button"
            class="btn btn-green btn-sm"
            onclick={() => fillDemo('otaona@maktab.uz', 'user123')}
          >
            To'ldirish
          </button>
        </div>
      </div>
    </div>
  {:else}
    <div class="card profile-card">
      <div class="profile-head">
        <div>
          <span class="badge {user.role === 'admin' ? 'badge-green' : ''}">
            {user.role === 'admin' ? 'Administrator' : 'Foydalanuvchi'}
          </span>
          <h1>{user.full_name}</h1>
          <p class="muted">{user.email}</p>
        </div>
        <button type="button" class="btn btn-danger btn-sm" onclick={onLogout}>
          Chiqish
        </button>
      </div>

      {#if errorMsg}
        <div class="alert alert-error">{errorMsg}</div>
      {/if}
      {#if successMsg}
        <div class="alert alert-success">{successMsg}</div>
      {/if}

      <form class="region-form" onsubmit={saveRegion}>
        <div>
          <label class="field-label" for="profile-region">Mening joylashuv hududim</label>
          <select id="profile-region" class="select" bind:value={profileRegion}>
            {#each regions as reg}
              <option value={reg}>{reg}</option>
            {/each}
          </select>
        </div>
        <div class="region-actions">
          <button type="submit" class="btn btn-green" disabled={busy}>
            Hududni saqlash
          </button>
          <button
            type="button"
            class="btn btn-primary"
            onclick={() => onGoRegionSchools(profileRegion)}
          >
            Hududimdagi maktablarni ko'rish →
          </button>
        </div>
      </form>
    </div>
  {/if}
</section>

<style>
  .account-page {
    padding-top: 32px;
    padding-bottom: 52px;
  }

  .auth-layout {
    display: grid;
    grid-template-columns: 1.2fr 0.8fr;
    gap: 22px;
    align-items: start;
  }

  .auth-card,
  .demo-card,
  .profile-card {
    padding: 24px;
  }

  .tabs {
    display: flex;
    gap: 8px;
    margin-bottom: 18px;
  }

  .tab-btn {
    flex: 1;
    padding: 10px;
    border-radius: 10px;
    border: 1px solid var(--sky-border);
    background: var(--sky-soft);
    color: var(--text-muted);
    font-weight: 600;
    cursor: pointer;
  }

  .tab-btn.active {
    background: var(--primary);
    border-color: var(--primary);
    color: #ffffff;
  }

  .form-stack {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .demo-card h3 {
    margin: 0 0 6px;
  }

  .demo-card p {
    margin: 0 0 16px;
    font-size: 14px;
    color: var(--text-muted);
  }

  .demo-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    padding: 12px;
    border-radius: 10px;
    background: var(--sky-soft);
    border: 1px solid var(--sky-border);
    margin-bottom: 10px;
  }

  .demo-item strong,
  .demo-item small {
    display: block;
  }

  .demo-item small {
    color: var(--text-muted);
  }

  .profile-card {
    max-width: 720px;
    margin: 0 auto;
  }

  .profile-head {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 12px;
    margin-bottom: 20px;
    padding-bottom: 18px;
    border-bottom: 1px solid var(--border);
  }

  .profile-head h1 {
    margin: 8px 0 4px;
    font-size: 24px;
  }

  .muted {
    margin: 0;
    color: var(--text-muted);
  }

  .region-form {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .region-actions {
    display: flex;
    gap: 10px;
    flex-wrap: wrap;
  }

  @media (max-width: 820px) {
    .auth-layout {
      grid-template-columns: 1fr;
    }
  }
</style>
