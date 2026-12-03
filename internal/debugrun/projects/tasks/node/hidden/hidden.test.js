// Run on Submit, never shown: the same bugs from other angles, and what must keep working.
const { test, beforeEach, afterEach } = require('node:test');
const assert = require('node:assert/strict');
const { start, clock } = require('../test/helpers');

let api;
beforeEach(async () => { api = await start(); });
afterEach(async () => { await api.close(); });

const add = (user, title, due) => api.call(user, 'POST', '/tasks', { title, due });

test('B1 the last page holds the remainder, with other page sizes', async () => {
  for (let i = 1; i <= 7; i++) await add('ada', `T${i}`, `2026-12-1${i}`);
  const all = [];
  for (let p = 1; p <= 3; p++) all.push(...(await api.call('ada', 'GET', `/tasks?page=${p}&per_page=3`)).body.tasks);
  assert.deepEqual(all.map((t) => t.title), ['T1', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7']);
  const single = await api.call('ada', 'GET', '/tasks?page=4&per_page=1');
  assert.deepEqual(single.body.tasks.map((t) => t.title), ['T4']);
});

test('B2 still 201 when the title needs trimming', async () => {
  assert.equal((await add('ada', ' x ', '2026-12-05')).status, 201);
});

test('B3 refuses tabs and newlines too, and keeps a real title', async () => {
  assert.equal((await add('ada', '\t\n ', '2026-12-05')).status, 400);
  assert.ok((await add('ada', ' ok ', '2026-12-05')).status < 300);
  assert.equal((await add('ada', 'x'.repeat(201), '2026-12-05')).status, 400);
});

test('B4 time zones behind UTC too', async () => {
  // 03:00 UTC on Dec 5 is still Dec 4 in Los Angeles.
  clock.setNow('2026-12-05T03:00:00Z');
  await add('ada', 'Yesterday in UTC', '2026-12-04');
  await add('ada', 'Today in UTC', '2026-12-05');
  const res = await api.call('ada', 'GET', '/tasks/due-today', undefined, { 'X-Timezone': 'America/Los_Angeles' });
  assert.deepEqual(res.body.tasks.map((t) => t.title), ['Yesterday in UTC']);
  assert.equal(res.body.today, '2026-12-04');
  const utc = await api.call('ada', 'GET', '/tasks/due-today');
  assert.deepEqual(utc.body.tasks.map((t) => t.title), ['Today in UTC']);
});

test("B5 someone else's task cannot be read, changed or deleted", async () => {
  const theirs = await add('bob', 'Private', '2026-12-05');
  const id = theirs.body.id;
  assert.equal((await api.call('ada', 'GET', `/tasks/${id}`)).status, 404);
  assert.equal((await api.call('ada', 'PATCH', `/tasks/${id}`, { done: true })).status, 404);
  assert.equal((await api.call('ada', 'DELETE', `/tasks/${id}`)).status, 404);
  assert.equal((await api.call('bob', 'GET', `/tasks/${id}`)).status, 200);
});

test('B6 renaming a finished task keeps it finished', async () => {
  const made = await add('ada', 'Draft', '2026-12-05');
  await api.call('ada', 'PATCH', `/tasks/${made.body.id}`, { done: true });
  const renamed = await api.call('ada', 'PATCH', `/tasks/${made.body.id}`, { title: 'Final' });
  assert.equal(renamed.body.title, 'Final');
  assert.equal(renamed.body.done, true);
});

test('B6 a task can still be reopened', async () => {
  const made = await add('ada', 'Draft', '2026-12-05');
  await api.call('ada', 'PATCH', `/tasks/${made.body.id}`, { done: true });
  const open = await api.call('ada', 'PATCH', `/tasks/${made.body.id}`, { done: false });
  assert.equal(open.body.done, false);
  const done = await api.call('ada', 'GET', '/tasks?status=done');
  assert.equal(done.body.total, 0);
});

test('R5 filters by status', async () => {
  const a = await add('ada', 'A', '2026-12-01');
  await add('ada', 'B', '2026-12-02');
  await api.call('ada', 'PATCH', `/tasks/${a.body.id}`, { done: true });
  assert.deepEqual((await api.call('ada', 'GET', '/tasks?status=open')).body.tasks.map((t) => t.title), ['B']);
  assert.deepEqual((await api.call('ada', 'GET', '/tasks?status=done')).body.tasks.map((t) => t.title), ['A']);
});

test('R6 refuses a bad due date and caps per_page', async () => {
  assert.equal((await add('ada', 'A', '05/12/2026')).status, 400);
  for (let i = 0; i < 3; i++) await add('ada', `T${i}`, '2026-12-01');
  const res = await api.call('ada', 'GET', '/tasks?per_page=1000');
  assert.equal(res.body.per_page, 100);
  assert.equal(res.body.tasks.length, 3);
});

test('R7 orders by due date, then by creation', async () => {
  await add('ada', 'second', '2026-12-03');
  await add('ada', 'first', '2026-12-01');
  await add('ada', 'third', '2026-12-03');
  assert.deepEqual((await api.call('ada', 'GET', '/tasks')).body.tasks.map((t) => t.title), ['first', 'second', 'third']);
});

test('R8 a done task is not due today', async () => {
  clock.setNow('2026-12-05T12:00:00Z');
  const t = await add('ada', 'Done already', '2026-12-05');
  await api.call('ada', 'PATCH', `/tasks/${t.body.id}`, { done: true });
  assert.equal((await api.call('ada', 'GET', '/tasks/due-today')).body.tasks.length, 0);
});
