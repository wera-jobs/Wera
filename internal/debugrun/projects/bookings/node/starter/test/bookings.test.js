const { test, beforeEach, afterEach } = require('node:test');
const assert = require('node:assert/strict');
const { start } = require('./helpers');

let api;
beforeEach(async () => { api = await start(); });
afterEach(async () => { await api.close(); });

const T = (hm) => `2026-12-07T${hm}:00Z`;

test('R1 books a room and reads it back', async () => {
  const made = await api.book('ada', 1, T('09:00'), T('10:00'), { title: ' Standup ' });
  assert.equal(made.status, 201);
  assert.equal(made.body.title, 'Standup');
  const got = await api.call('ada', 'GET', `/bookings/${made.body.id}`);
  assert.deepEqual(got.body, made.body);
});

test('R2 lists the rooms', async () => {
  const res = await api.call('ada', 'GET', '/rooms');
  assert.deepEqual(res.body.map((r) => r.name), ['Kilimanjaro', 'Zanzibar', 'Serengeti']);
});

test('R3 refuses a booking that overlaps another', async () => {
  await api.book('ada', 1, T('09:00'), T('10:30'));
  const res = await api.book('bob', 1, T('10:00'), T('11:00'));
  assert.equal(res.status, 409);
});

test('R4 cancels your own booking', async () => {
  const made = await api.book('ada', 1, T('09:00'), T('10:00'));
  assert.equal((await api.call('ada', 'DELETE', `/bookings/${made.body.id}`)).status, 204);
  assert.equal((await api.call('ada', 'GET', `/bookings/${made.body.id}`)).status, 404);
});

test('B1 books back to back: one starts the minute another ends', async () => {
  await api.book('ada', 2, T('09:00'), T('10:00'));
  const res = await api.book('bob', 2, T('10:00'), T('11:00'));
  assert.equal(res.status, 201);
});

test('B2 a room for 4 takes 4 people', async () => {
  const res = await api.book('ada', 2, T('09:00'), T('10:00'), { attendees: 4 });
  assert.equal(res.status, 201);
});

test('B3 refuses a booking that wraps around another', async () => {
  await api.book('ada', 3, T('10:00'), T('11:00'));
  const res = await api.book('bob', 3, T('09:00'), T('12:00'));
  assert.equal(res.status, 409);
});

test("B4 lists a day's bookings by the user's calendar", async () => {
  // 23:30 UTC on Dec 6 is 00:30 on Dec 7 in Lagos.
  await api.book('ada', 1, '2026-12-06T23:30:00Z', '2026-12-07T00:30:00Z', { title: 'Late call' });
  const res = await api.call('ada', 'GET', '/bookings?date=2026-12-07', undefined, { 'X-Timezone': 'Africa/Lagos' });
  assert.deepEqual(res.body.map((b) => b.title), ['Late call']);
});

test("B5 does not let you cancel someone else's booking", async () => {
  const theirs = await api.book('bob', 1, T('09:00'), T('10:00'));
  assert.equal((await api.call('ada', 'DELETE', `/bookings/${theirs.body.id}`)).status, 404);
  assert.equal((await api.call('bob', 'GET', `/bookings/${theirs.body.id}`)).status, 200);
});
