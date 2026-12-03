// Run on Submit, never shown: the same bugs from other angles, and what must keep working.
const { test, beforeEach, afterEach } = require('node:test');
const assert = require('node:assert/strict');
const { start } = require('../test/helpers');

let api;
beforeEach(async () => { api = await start(); });
afterEach(async () => { await api.close(); });

const sum = (o) => Object.values(o).reduce((a, b) => a + b, 0);

test('B1 newest first after a delete too', async () => {
  for (const d of ['One', 'Two', 'Three']) await api.spend('ada', '1.00', { description: d });
  const list = (await api.call('bob', 'GET', '/groups/trip/expenses')).body;
  await api.call('ada', 'DELETE', `/groups/trip/expenses/${list[2].id}`);
  assert.deepEqual((await api.call('bob', 'GET', '/groups/trip/expenses')).body.map((e) => e.description), ['Three', 'Two']);
});

test('B2 takes whole amounts, and still refuses three decimals', async () => {
  assert.equal((await api.spend('ada', '7', { split_between: ['ada'] })).body.amount_cents, 700);
  assert.equal((await api.spend('ada', '0.5', { split_between: ['ada'] })).body.amount_cents, 50);
  assert.equal((await api.spend('ada', '1.234')).status, 400);
  assert.equal((await api.spend('ada', '-1.00')).status, 400);
  assert.equal((await api.spend('ada', '0.00')).status, 400);
});

test('B3 the first people in the list pay the extra cents', async () => {
  const res = await api.spend('ada', '1.00');
  assert.deepEqual(res.body.shares, { ada: 34, bob: 33, chen: 33 });
  const two = await api.spend('bob', '0.02', { split_between: ['chen', 'ada', 'bob'] });
  assert.deepEqual(two.body.shares, { chen: 1, ada: 1, bob: 0 });
  assert.equal(sum((await api.call('chen', 'GET', '/groups/trip/balances')).body), 0);
});

test('B4 keeps every cent of amounts floats cannot hold', async () => {
  for (const [text, cents] of [['0.29', 29], ['1.15', 115], ['4.35', 435], ['1005.99', 100599]]) {
    assert.equal((await api.spend('ada', text, { split_between: ['ada'] })).body.amount_cents, cents, text);
  }
});

test('B5 outsiders cannot see any of a group', async () => {
  await api.spend('ada', '9.00');
  assert.equal((await api.call('dee', 'GET', '/groups/trip/balances')).status, 404);
  assert.equal((await api.call('chen', 'GET', '/groups/flat/balances')).status, 404);
  assert.equal((await api.call('dee', 'GET', '/groups/flat/balances')).status, 200);
});

test("B6 refuses an expense in another currency", async () => {
  assert.equal((await api.spend('ada', '5000.00', { currency: 'KES' })).status, 400);
  assert.deepEqual((await api.call('ada', 'GET', '/groups/trip/balances')).body, { ada: 0, bob: 0, chen: 0 });
});

test("B6 takes the group's own currency in any case", async () => {
  assert.equal((await api.spend('ada', '5.00', { currency: 'usd', split_between: ['ada'] })).status, 201);
  const flat = await api.call('dee', 'POST', '/groups/flat/expenses', { description: 'Rent', amount: '30000.00', currency: 'KES', paid_by: 'dee', split_between: ['ada', 'dee'] });
  assert.equal(flat.status, 201);
});

test('R5 only the person who added an expense deletes it', async () => {
  const e = await api.spend('ada', '6.00');
  assert.equal((await api.call('bob', 'DELETE', `/groups/trip/expenses/${e.body.id}`)).status, 404);
  assert.equal((await api.call('ada', 'DELETE', `/groups/trip/expenses/${e.body.id}`)).status, 204);
  assert.deepEqual((await api.call('ada', 'GET', '/groups/trip/balances')).body, { ada: 0, bob: 0, chen: 0 });
});

test('R6 refuses a split with outsiders or twice the same person', async () => {
  assert.equal((await api.spend('ada', '6.00', { split_between: ['ada', 'dee'] })).status, 400);
  assert.equal((await api.spend('ada', '6.00', { split_between: ['ada', 'ada'] })).status, 400);
  assert.equal((await api.spend('ada', '6.00', { paid_by: 'dee' })).status, 400);
  assert.equal((await api.spend('ada', '6.00', { description: ' ' })).status, 400);
});

test('R7 balances over several expenses', async () => {
  await api.spend('ada', '30.00');
  await api.spend('bob', '12.00', { split_between: ['bob', 'chen'] });
  assert.deepEqual((await api.call('ada', 'GET', '/groups/trip/balances')).body, { ada: 2000, bob: -400, chen: -1600 });
});
