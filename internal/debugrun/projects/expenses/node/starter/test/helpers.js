// Starts the app on a random port and calls it as a given user.
const app = require('../src/app');
const store = require('../src/store');

async function start() {
  store.reset();
  const server = await new Promise((resolve) => {
    const s = app.listen(0, '127.0.0.1', () => resolve(s));
  });
  const base = `http://127.0.0.1:${server.address().port}`;
  const call = async (user, method, path, body) => {
    const res = await fetch(base + path, {
      method,
      headers: { 'Content-Type': 'application/json', ...(user ? { 'X-User': user } : {}) },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    const text = await res.text();
    return { status: res.status, body: text ? JSON.parse(text) : null };
  };
  /** Adds an expense to the trip (USD; ada, bob and chen). */
  const spend = (user, amount, extra = {}) =>
    call(user, 'POST', `/groups/${extra.group || 'trip'}/expenses`, {
      description: 'Dinner', amount, currency: 'USD', paid_by: user, split_between: ['ada', 'bob', 'chen'], ...extra,
    });
  return { call, spend, close: () => new Promise((r) => server.close(r)) };
}

module.exports = { start };
