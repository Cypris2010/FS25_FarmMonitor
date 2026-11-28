// Run from the repository root: node --test tests/js/format.test.js
const test = require('node:test');
const assert = require('node:assert/strict');
const F = require('../../Server/static/lib/format.js');

const NNBSP = '\u202f'; // narrow no-break space, the French thousands separator

test('formatNumber follows the dashboard language', () => {
  assert.equal(F.formatNumber(17530, 'fr'), `17${NNBSP}530`);
  assert.equal(F.formatNumber(17530, 'de'), '17.530');
  assert.equal(F.formatNumber(17530, 'en'), '17,530');
});

test('formatNumber falls back to German for an unknown language', () => {
  assert.equal(F.formatNumber(17530, 'xx'), '17.530');
  assert.equal(F.formatNumber(17530, undefined), '17.530');
});

test('formatNumber shows a dash for missing values', () => {
  assert.equal(F.formatNumber(null, 'fr'), '—');
  assert.equal(F.formatNumber(undefined, 'de'), '—');
});

test('formatCurrency rounds to whole units with the same separator', () => {
  assert.equal(F.formatCurrency(9608.6, 'fr', '€'), `9${NNBSP}609 €`);
  assert.equal(F.formatCurrency(9608.6, 'de', '€'), '9.609 €');
  assert.equal(F.formatCurrency(9608.6, 'en', '$'), '9,609 $');
  assert.equal(F.formatCurrency(0, 'de', '€'), '—');
});

test('formatPricePerLiter keeps two to four decimals in the language format', () => {
  assert.equal(F.formatPricePerLiter(2.7719, 'fr', '€'), '2,7719 €/l');
  assert.equal(F.formatPricePerLiter(2.5, 'en', '€'), '2.50 €/l');
});
