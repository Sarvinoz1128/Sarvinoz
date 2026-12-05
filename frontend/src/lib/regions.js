export const DEFAULT_REGIONS = [
  'Toshkent - Shayxontohur',
  'Toshkent - Chilonzor',
  'Toshkent - Yunusobod',
  "Toshkent - Mirzo Ulug'bek",
  'Toshkent - Yakkasaroy',
  'Toshkent - Olmazor',
  'Toshkent - Mirobod',
  'Samarqand - Markaz',
  'Buxoro - Markaz',
  "Farg'ona - Markaz",
];

export function mergeRegions(serverRegions = []) {
  return Array.from(new Set([...serverRegions, ...DEFAULT_REGIONS])).sort((a, b) =>
    a.localeCompare(b, 'uz')
  );
}

export function formatSum(amount) {
  if (!amount || amount <= 0) return "Kelishilgan holda";
  return new Intl.NumberFormat('uz-UZ').format(amount) + " so'm";
}

export function formatTuitionRange(min, max) {
  if (!min && !max) return "Narx ko'rsatilmagan";
  if (min && max && min !== max) {
    return `${new Intl.NumberFormat('uz-UZ').format(min)} – ${new Intl.NumberFormat('uz-UZ').format(max)} so'm / oy`;
  }
  return `${formatSum(min || max)} / oy`;
}
