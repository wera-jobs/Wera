/** Reads an amount like "12.50" as whole cents, or returns null when it is not one. */
function parseAmount(text) {
  if (typeof text !== 'string' || !/^\d+\.\d{2}$/.test(text)) return null;
  const cents = Math.floor(parseFloat(text) * 100);
  return cents > 0 ? cents : null;
}

/** Splits cents evenly between people: { name: cents }. */
function splitEvenly(cents, people) {
  const shares = {};
  for (const p of people) shares[p] = Math.round(cents / people.length);
  return shares;
}

module.exports = { parseAmount, splitEvenly };
