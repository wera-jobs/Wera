// The current time. Tests set it with setNow(); the app always asks now().
let fixed = null;

function now() {
  return fixed ? new Date(fixed) : new Date();
}

function setNow(iso) {
  fixed = iso;
}

/** The calendar date (YYYY-MM-DD) of an instant in an IANA time zone. */
function dateIn(instant, timeZone) {
  const parts = new Intl.DateTimeFormat('en-CA', { timeZone, year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(instant);
  const get = (t) => parts.find((p) => p.type === t).value;
  return `${get('year')}-${get('month')}-${get('day')}`;
}

/** Today's date in UTC. */
function todayUTC() {
  return now().toISOString().slice(0, 10);
}

module.exports = { now, setNow, dateIn, todayUTC };
