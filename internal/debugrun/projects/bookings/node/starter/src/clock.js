/** The calendar date (YYYY-MM-DD) of an instant in an IANA time zone. */
function dateIn(instant, timeZone) {
  const parts = new Intl.DateTimeFormat('en-CA', { timeZone, year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(instant);
  const get = (t) => parts.find((p) => p.type === t).value;
  return `${get('year')}-${get('month')}-${get('day')}`;
}

/** The calendar date (YYYY-MM-DD) of an instant in UTC. */
function dateUTC(instant) {
  return instant.toISOString().slice(0, 10);
}

module.exports = { dateIn, dateUTC };
