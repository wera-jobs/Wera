const ROOMS = [
  { id: 1, name: 'Kilimanjaro', capacity: 8 },
  { id: 2, name: 'Zanzibar', capacity: 4 },
  { id: 3, name: 'Serengeti', capacity: 12 },
];

function room(id) {
  return ROOMS.find((r) => r.id === id) || null;
}

module.exports = { ROOMS, room };
