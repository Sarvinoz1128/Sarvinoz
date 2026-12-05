export const SEASONS = [
  { id: 'spring', label: 'Bahor', icon: '🌱' },
  { id: 'summer', label: 'Yoz', icon: '☀️' },
  { id: 'autumn', label: 'Kuz', icon: '🍂' },
  { id: 'winter', label: 'Qish', icon: '❄️' },
];

export function detectSeasonByDate(date = new Date()) {
  const month = date.getMonth() + 1;
  if (month >= 3 && month <= 5) return 'spring';
  if (month >= 6 && month <= 8) return 'summer';
  if (month >= 9 && month <= 11) return 'autumn';
  return 'winter';
}

export function getInitialSeason() {
  const saved = localStorage.getItem('maktab_season');
  if (saved && SEASONS.some((s) => s.id === saved)) {
    return saved;
  }
  return detectSeasonByDate();
}

export function applySeasonTheme(seasonId) {
  document.documentElement.setAttribute('data-season', seasonId);
  localStorage.setItem('maktab_season', seasonId);
}
