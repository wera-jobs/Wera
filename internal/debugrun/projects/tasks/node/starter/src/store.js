// An in-memory store of tasks. Good enough for one process.
let tasks = [];
let nextId = 1;

function reset() {
  tasks = [];
  nextId = 1;
}

function add(owner, title, due) {
  const task = { id: nextId++, title, due, done: false, owner };
  tasks.push(task);
  return { ...task };
}

function get(id) {
  const t = tasks.find((x) => x.id === id);
  return t ? { ...t } : null;
}

function forOwner(owner) {
  return tasks.filter((t) => t.owner === owner).map((t) => ({ ...t }));
}

function update(id, changes) {
  const t = tasks.find((x) => x.id === id);
  if (!t) return null;
  Object.assign(t, changes);
  return { ...t };
}

function remove(id) {
  const before = tasks.length;
  tasks = tasks.filter((t) => t.id !== id);
  return tasks.length < before;
}

module.exports = { reset, add, get, forOwner, update, remove };
