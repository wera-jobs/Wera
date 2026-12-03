const { test, beforeEach, afterEach } = require('node:test');
const assert = require('node:assert/strict');
const { start, clock } = require('./helpers');

let api;
beforeEach(async () => { api = await start(); });
afterEach(async () => { await api.close(); });

const add = (user, title, due) => api.call(user, 'POST', '/tasks', { title, due });

test('R1 creates a task and reads it back', async () => {
  const made = await add('ada', '  Pay rent ', '2026-12-05');
  assert.equal(made.body.title, 'Pay rent');
  assert.equal(made.body.done, false);
  const got = await api.call('ada', 'GET', `/tasks/${made.body.id}`);
  assert.equal(got.status, 200);
  assert.deepEqual(got.body, made.body);
});

test('R2 asks who you are', async () => {
  const res = await api.call(null, 'GET', '/tasks');
  assert.equal(res.status, 401);
});

test('R3 deletes a task', async () => {
  const made = await add('ada', 'Call mum', '2026-12-05');
  assert.equal((await api.call('ada', 'DELETE', `/tasks/${made.body.id}`)).status, 204);
  assert.equal((await api.call('ada', 'GET', `/tasks/${made.body.id}`)).status, 404);
});

test('R4 lists only your tasks, soonest due first', async () => {
  await add('ada', 'Later', '2026-12-20');
  await add('bob', 'Not mine', '2026-12-01');
  await add('ada', 'Sooner', '2026-12-02');
  const res = await api.call('ada', 'GET', '/tasks');
  assert.deepEqual(res.body.tasks.map((t) => t.title), ['Sooner', 'Later']);
  assert.equal(res.body.total, 2);
});

test('B1 pages through every task exactly once', async () => {
  for (let i = 1; i <= 5; i++) await add('ada', `Task ${i}`, `2026-12-0${i}`);
  const one = await api.call('ada', 'GET', '/tasks?page=1&per_page=2');
  const two = await api.call('ada', 'GET', '/tasks?page=2&per_page=2');
  const three = await api.call('ada', 'GET', '/tasks?page=3&per_page=2');
  const seen = [...one.body.tasks, ...two.body.tasks, ...three.body.tasks].map((t) => t.title);
  assert.deepEqual(seen, ['Task 1', 'Task 2', 'Task 3', 'Task 4', 'Task 5']);
});

test('B2 answers 201 Created for a new task', async () => {
  const res = await add('ada', 'Buy milk', '2026-12-05');
  assert.equal(res.status, 201);
});

test('B3 refuses a title with nothing in it but spaces', async () => {
  const res = await add('ada', '    ', '2026-12-05');
  assert.equal(res.status, 400);
});

test("B4 'due today' means today where the user is", async () => {
  // 23:30 in London on Dec 4 is already 00:30 on Dec 5 in Lagos.
  clock.setNow('2026-12-04T23:30:00Z');
  await add('ada', 'Submit report', '2026-12-05');
  const res = await api.call('ada', 'GET', '/tasks/due-today', undefined, { 'X-Timezone': 'Africa/Lagos' });
  assert.deepEqual(res.body.tasks.map((t) => t.title), ['Submit report']);
});

test("B5 does not show you someone else's task", async () => {
  const theirs = await add('bob', 'Private', '2026-12-05');
  const res = await api.call('ada', 'GET', `/tasks/${theirs.body.id}`);
  assert.equal(res.status, 404);
});
