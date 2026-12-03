// An in-memory store of bookings. Good enough for one process.
let bookings = [];
let nextId = 1;

function reset() {
  bookings = [];
  nextId = 1;
}

function add(booking) {
  const b = { id: nextId++, ...booking };
  bookings.push(b);
  return { ...b };
}

function get(id) {
  const b = bookings.find((x) => x.id === id);
  return b ? { ...b } : null;
}

function all() {
  return bookings.map((b) => ({ ...b }));
}

function forRoom(room) {
  return bookings.filter((b) => b.room === room).map((b) => ({ ...b }));
}

function remove(id) {
  bookings = bookings.filter((b) => b.id !== id);
}

module.exports = { reset, add, get, all, forRoom, remove };
