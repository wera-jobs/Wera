const express = require('express');
const store = require('./store');
const { group: findGroup, groupsOf } = require('./groups');
const { parseAmount, splitEvenly } = require('./money');

const app = express();
app.use(express.json());

// Every request names its user; the gateway in front of us sets the header.
app.use((req, res, next) => {
  const user = req.get('X-User');
  if (!user) return res.status(401).json({ error: 'sign in first' });
  req.user = user;
  next();
});

const notFound = (res) => res.status(404).json({ error: 'group not found' });

/** The group in the URL when the user is in it. */
function myGroup(req) {
  const g = findGroup(req.params.id);
  return g && g.members.includes(req.user) ? g : null;
}

app.get('/groups', (req, res) => res.json(groupsOf(req.user)));

app.post('/groups/:id/expenses', (req, res) => {
  const g = myGroup(req);
  if (!g) return notFound(res);
  const body = req.body || {};
  if (typeof body.description !== 'string' || !body.description.trim()) return res.status(400).json({ error: 'description is required' });
  const cents = parseAmount(body.amount);
  if (cents == null) return res.status(400).json({ error: 'amount is a positive number with at most two decimals' });
  if (typeof body.currency !== 'string' || !/^[A-Za-z]{3}$/.test(body.currency)) return res.status(400).json({ error: 'currency is a 3-letter code' });
  if (!g.members.includes(body.paid_by)) return res.status(400).json({ error: 'paid_by must be in the group' });
  const people = body.split_between;
  if (!Array.isArray(people) || !people.length || new Set(people).size !== people.length || !people.every((p) => g.members.includes(p))) {
    return res.status(400).json({ error: 'split_between lists group members, each once' });
  }
  const expense = store.add({
    group: g.id, description: body.description.trim(), amount_cents: cents, currency: body.currency.toUpperCase(),
    paid_by: body.paid_by, split_between: people, shares: splitEvenly(cents, people), created_by: req.user,
  });
  res.status(201).json(expense);
});

app.get('/groups/:id/expenses', (req, res) => {
  const g = myGroup(req);
  if (!g) return notFound(res);
  res.json(store.forGroup(g.id).sort((a, b) => a.id - b.id));
});

app.get('/groups/:id/balances', (req, res) => {
  const g = findGroup(req.params.id);
  if (!g) return notFound(res);
  const balances = Object.fromEntries(g.members.map((m) => [m, 0]));
  for (const e of store.forGroup(g.id)) {
    balances[e.paid_by] += e.amount_cents;
    for (const [person, share] of Object.entries(e.shares)) balances[person] -= share;
  }
  res.json(balances);
});

app.delete('/groups/:id/expenses/:eid', (req, res) => {
  const g = myGroup(req);
  if (!g) return notFound(res);
  const e = store.forGroup(g.id).find((x) => x.id === Number(req.params.eid));
  if (!e || e.created_by !== req.user) return res.status(404).json({ error: 'expense not found' });
  store.remove(e.id);
  res.status(204).end();
});

module.exports = app;
