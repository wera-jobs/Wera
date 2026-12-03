const express = require('express');
const store = require('./store');
const clock = require('./clock');
const { paginate, pageParams } = require('./paginate');
const { checkNewTask } = require('./validate');

const app = express();
app.use(express.json());

// Every request names its user; the gateway in front of us sets the header.
app.use((req, res, next) => {
  const user = req.get('X-User');
  if (!user) return res.status(401).json({ error: 'sign in first' });
  req.user = user;
  req.timeZone = req.get('X-Timezone') || 'UTC';
  next();
});

const byDue = (a, b) => (a.due === b.due ? a.id - b.id : a.due < b.due ? -1 : 1);

app.get('/tasks', (req, res) => {
  const { page, perPage } = pageParams(req.query);
  let tasks = store.forOwner(req.user);
  if (req.query.status === 'open') tasks = tasks.filter((t) => !t.done);
  if (req.query.status === 'done') tasks = tasks.filter((t) => t.done);
  tasks.sort(byDue);
  res.json({ tasks: paginate(tasks, page, perPage), page, per_page: perPage, total: tasks.length });
});

app.post('/tasks', (req, res) => {
  const problem = checkNewTask(req.body);
  if (problem) return res.status(400).json({ error: problem });
  const task = store.add(req.user, req.body.title.trim(), req.body.due);
  res.status(200).json(task);
});

app.get('/tasks/due-today', (req, res) => {
  const today = clock.todayUTC();
  const tasks = store.forOwner(req.user).filter((t) => !t.done && t.due === today).sort(byDue);
  res.json({ today, tasks });
});

app.get('/tasks/:id', (req, res) => {
  const task = store.get(Number(req.params.id));
  if (!task) return res.status(404).json({ error: 'task not found' });
  res.json(task);
});

app.patch('/tasks/:id', (req, res) => {
  const task = store.get(Number(req.params.id));
  if (!task || task.owner !== req.user) return res.status(404).json({ error: 'task not found' });
  const changes = {};
  if (req.body.title !== undefined) {
    if (typeof req.body.title !== 'string' || !req.body.title.trim()) return res.status(400).json({ error: 'title is required' });
    changes.title = req.body.title.trim();
  }
  changes.done = req.body.done === true;
  res.json(store.update(task.id, changes));
});

app.delete('/tasks/:id', (req, res) => {
  const task = store.get(Number(req.params.id));
  if (!task || task.owner !== req.user) return res.status(404).json({ error: 'task not found' });
  store.remove(task.id);
  res.status(204).end();
});

module.exports = app;
