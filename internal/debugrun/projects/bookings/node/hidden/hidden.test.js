// Run on Submit, never shown: the same bugs from other angles, and what must keep working.
const { test, beforeEach, afterEach } = require('node:test');
const assert = require('node:assert/strict');
const { start } = require('../test/helpers');

let api;
beforeEach(async () => { api = await start(); });
afterEach(async () => { await api.close(); });

const T = (hm) => `2026-12-07T${hm}:00Z`;

test('B1 back to back the other way round, and across offsets', async () => {
  await api.book('ada', 1, T('10:00'), T('11:00'));
  assert.equal((await api.book('bob', 1, T('09:00'), T('10:00'))).status, 201);
  assert.equal((await api.book('chen', 1, '2026-12-07T12:00:00+01:00', T('12:00'))).status, 201);
});

test('B2 still refuses one more than fits', async () => {
  assert.equal((await api.book('ada', 2, T('09:00'), T('10:00'), { attendees: 5 })).status, 400);
  assert.equal((await api.book('ada', 3, T('09:00'), T('10:00'), { attendees: 12 })).status, 201);
  assert.equal((await api.book('ada', 1, T('09:00'), T('10:00'), { attendees: 0 })).status, 400);
});

test('B3 refuses the same slot and one inside another', async () => {
  await api.book('ada', 3, T('09:00'), T('11:00'));
  assert.equal((await api.book('bob', 3, T('09:00'), T('11:00'))).status, 409);
  assert.equal((await api.book('bob', 3, T('09:30'), T('10:30'))).status, 409);
  assert.equal((await api.book('bob', 3, T('08:00'), T('12:00'))).status, 409);
  assert.equal((await api.book('bob', 1, T('08:00'), T('12:00'))).status, 201);
});

test('B4 time zones behind UTC too', async () => {
  // 03:00 UTC on Dec 8 is still Dec 7 in Los Angeles.
  await api.book('ada', 1, '2026-12-08T03:00:00Z', '2026-12-08T04:00:00Z', { title: 'Evening' });
  await api.book('ada', 1, T('15:00'), T('16:00'), { title: 'Afternoon' });
  const la = await api.call('ada', 'GET', '/bookings?date=2026-12-07', undefined, { 'X-Timezone': 'America/Los_Angeles' });
  assert.deepEqual(la.body.map((b) => b.title), ['Afternoon', 'Evening']);
  const utc = await api.call('ada', 'GET', '/bookings?date=2026-12-07');
  assert.deepEqual(utc.body.map((b) => b.title), ['Afternoon']);
});

test("B5 someone else's booking stays put", async () => {
  const theirs = await api.book('bob', 1, T('09:00'), T('10:00'));
  await api.call('ada', 'DELETE', `/bookings/${theirs.body.id}`);
  assert.equal((await api.call('ada', 'GET', '/bookings?date=2026-12-07')).body.length, 1);
  assert.equal((await api.call('bob', 'DELETE', `/bookings/${theirs.body.id}`)).status, 204);
});

test('B6 refuses four and a half hours', async () => {
  assert.equal((await api.book('ada', 1, T('09:00'), T('13:30'))).status, 400);
});

test('B6 refuses a booking past midnight that runs too long', async () => {
  assert.equal((await api.book('ada', 1, T('22:00'), '2026-12-08T03:00:00Z')).status, 400);
});

test('B6 allows exactly four hours', async () => {
  assert.equal((await api.book('ada', 1, T('09:00'), T('13:00'))).status, 201);
  assert.equal((await api.book('ada', 2, T('22:00'), '2026-12-08T01:00:00Z')).status, 201);
});

test('R5 filters by room and sorts by start', async () => {
  await api.book('ada', 1, T('11:00'), T('12:00'), { title: 'B' });
  await api.book('ada', 2, T('09:00'), T('10:00'), { title: 'other room' });
  await api.book('ada', 1, T('09:00'), T('10:00'), { title: 'A' });
  assert.deepEqual((await api.call('ada', 'GET', '/bookings?date=2026-12-07&room=1')).body.map((b) => b.title), ['A', 'B']);
});

test('R6 refuses broken bookings', async () => {
  assert.equal((await api.book('ada', 9, T('09:00'), T('10:00'))).status, 400);
  assert.equal((await api.book('ada', 1, T('10:00'), T('09:00'))).status, 400);
  assert.equal((await api.book('ada', 1, 'tomorrow', T('09:00'))).status, 400);
  assert.equal((await api.book('ada', 1, T('09:00'), T('10:00'), { title: '  ' })).status, 400);
});

test('R7 asks who you are and checks the date', async () => {
  assert.equal((await api.call(null, 'GET', '/rooms')).status, 401);
  assert.equal((await api.call('ada', 'GET', '/bookings?date=7-12-2026')).status, 400);
});
