// Number formatting for the dashboard, in the dashboard's language.
// Loaded as-is by the browser and unit-tested with node (tests/js/).
(function (root) {
  const LANGS = ['cs', 'de', 'en', 'es', 'fr', 'hu', 'ja', 'ko', 'nl', 'pl', 'pt', 'ro', 'tr', 'zh'];
  const REGION = { de: 'de-DE', en: 'en-US', fr: 'fr-FR' };

  // Same fallback as i18next (fallbackLng: 'de').
  function numberLocale(lang) {
    const code = LANGS.includes(lang) ? lang : 'de';
    return REGION[code] || code;
  }

  function formatNumber(n, lang) {
    if (n == null) return '—';
    return n.toLocaleString(numberLocale(lang));
  }

  function formatCurrency(n, lang, symbol) {
    if (n == null || n === 0) return '—';
    return n.toLocaleString(numberLocale(lang), { minimumFractionDigits: 0, maximumFractionDigits: 0 }) + ' ' + symbol;
  }

  function formatPricePerLiter(n, lang, symbol) {
    if (n == null || n === 0) return '—';
    return n.toLocaleString(numberLocale(lang), { minimumFractionDigits: 2, maximumFractionDigits: 4 }) + ' ' + symbol + '/l';
  }

  const api = { numberLocale, formatNumber, formatCurrency, formatPricePerLiter };
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  else root.FarmFormat = api;
})(this);
