const GROUPS = [
  { id: 'trip', name: 'Zanzibar trip', currency: 'USD', members: ['ada', 'bob', 'chen'] },
  { id: 'flat', name: 'Flat 4B', currency: 'KES', members: ['ada', 'dee'] },
];

function group(id) {
  return GROUPS.find((g) => g.id === id) || null;
}

function groupsOf(user) {
  return GROUPS.filter((g) => g.members.includes(user));
}

module.exports = { group, groupsOf };
