const { test, beforeEach, afterEach } = require('node:test');
const assert = require('node:assert/strict');
const { start } = require('./helpers');

let api;
beforeEach(async () => { api = await start(); });
afterEach(async () => { await api.close(); });

const sum = (o) => Object.values(o).reduce((a, b) => a + b, 0);

test('R1 adds an expense and splits it', async () => {
  const res = await api.spend('ada', '12.00', { split_between: ['ada', 'bob'] });
  assert.equal(res.status, 201);
  assert.equal(res.body.amount_cents, 1200);
  assert.deepEqual(res.body.shares, { ada: 600, bob: 600 });
});

test('R2 lists your groups', async () => {
  const res = await api.call('dee', 'GET', '/groups');
  assert.deepEqual(res.body.map((g) => g.id), ['flat']);
});

test('R3 works out who owes whom', async () => {
  await api.spend('ada', '30.00');
  const res = await api.call('bob', 'GET', '/groups/trip/balances');
  assert.deepEqual(res.body, { ada: 2000, bob: -1000, chen: -1000 });
});

test('R4 keeps people out of groups they are not in', async () => {
  assert.equal((await api.spend('dee', '5.00')).status, 404);
  assert.equal((await api.call('dee', 'GET', '/groups/trip/expenses')).status, 404);
});

test('B1 lists expenses newest first', async () => {
  await api.spend('ada', '1.00', { description: 'Coffee' });
  await api.spend('ada', '2.00', { description: 'Lunch' });
  const res = await api.call('ada', 'GET', '/groups/trip/expenses');
  assert.deepEqual(res.body.map((e) => e.description), ['Lunch', 'Coffee']);
});

test('B2 takes an amount with one decimal', async () => {
  const res = await api.spend('ada', '12.5', { split_between: ['ada'] });
  assert.equal(res.status, 201);
  assert.equal(res.body.amount_cents, 1250);
});

test('B3 shares add up to the amount when cents do not divide', async () => {
  const res = await api.spend('ada', '10.00');
  assert.equal(sum(res.body.shares), 1000);
  assert.equal(sum((await api.call('ada', 'GET', '/groups/trip/balances')).body), 0);
});

test('B4 keeps every cent of 19.99', async () => {
  const res = await api.spend('ada', '19.99', { split_between: ['ada'] });
  assert.equal(res.body.amount_cents, 1999);
});

test("B5 does not show a group's balances to outsiders", async () => {
  await api.spend('ada', '30.00');
  assert.equal((await api.call('dee', 'GET', '/groups/trip/balances')).status, 404);
});
