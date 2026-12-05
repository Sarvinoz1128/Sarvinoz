const TOKEN_KEY = 'maktab_token';

export function getStoredToken() {
  return localStorage.getItem(TOKEN_KEY) || '';
}

export function setStoredToken(token) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token);
  } else {
    localStorage.removeItem(TOKEN_KEY);
  }
}

async function request(path, options = {}) {
  const token = getStoredToken();
  const headers = {
    'Content-Type': 'application/json',
    ...(options.headers || {}),
  };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const res = await fetch(path, { ...options, headers });
  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = { error: text };
  }
  if (!res.ok) {
    throw new Error((data && data.error) || `Server xatosi (${res.status})`);
  }
  return data;
}

export const api = {
  register: (payload) =>
    request('/api/auth/register', { method: 'POST', body: JSON.stringify(payload) }),
  login: (payload) =>
    request('/api/auth/login', { method: 'POST', body: JSON.stringify(payload) }),
  me: () => request('/api/me'),
  updateRegion: (region) =>
    request('/api/me/region', { method: 'PUT', body: JSON.stringify({ region }) }),

  listSchools: (params = {}) => {
    const qs = new URLSearchParams();
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== '' && v !== false) {
        qs.set(k, String(v));
      }
    });
    const suffix = qs.toString() ? `?${qs.toString()}` : '';
    return request(`/api/schools${suffix}`);
  },
  getSchool: (id) => request(`/api/schools/${id}`),
  compareSchools: (ids) => request(`/api/schools/compare?ids=${ids.join(',')}`),
  listFacilities: () => request('/api/facilities'),
  listNews: (schoolId) => request(schoolId ? `/api/news?school_id=${schoolId}` : '/api/news'),
  listRegions: () => request('/api/regions'),

  adminCreateSchool: (payload) =>
    request('/api/admin/schools', { method: 'POST', body: JSON.stringify(payload) }),
  adminUpdateSchool: (id, payload) =>
    request(`/api/admin/schools/${id}`, { method: 'PUT', body: JSON.stringify(payload) }),
  adminDeleteSchool: (id) =>
    request(`/api/admin/schools/${id}`, { method: 'DELETE' }),
  adminAddImage: (schoolId, payload) =>
    request(`/api/admin/schools/${schoolId}/images`, { method: 'POST', body: JSON.stringify(payload) }),
  adminDeleteImage: (imageId) =>
    request(`/api/admin/images/${imageId}`, { method: 'DELETE' }),
  adminCreateFacility: (payload) =>
    request('/api/admin/facilities', { method: 'POST', body: JSON.stringify(payload) }),
  adminCreateNews: (payload) =>
    request('/api/admin/news', { method: 'POST', body: JSON.stringify(payload) }),
  adminDeleteNews: (id) =>
    request(`/api/admin/news/${id}`, { method: 'DELETE' }),
};
