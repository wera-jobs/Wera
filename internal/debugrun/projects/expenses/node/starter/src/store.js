// An in-memory store of expenses. Good enough for one process.
let expenses = [];
let nextId = 1;

function reset() {
  expenses = [];
  nextId = 1;
}

function add(expense) {
  const e = { id: nextId++, ...expense };
  expenses.push(e);
  return structuredClone(e);
}

function forGroup(groupId) {
  return expenses.filter((e) => e.group === groupId).map((e) => structuredClone(e));
}

function remove(id) {
  expenses = expenses.filter((e) => e.id !== id);
}

module.exports = { reset, add, forGroup, remove };
