const express = require('express');
const store = require('./store');
const clock = require('./clock');
const { ROOMS, room: findRoom } = require('./rooms');
const { overlaps, checkBooking } = require('./rules');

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

const byStart = (a, b) => Date.parse(a.start) - Date.parse(b.start) || a.id - b.id;

app.get('/rooms', (req, res) => res.json(ROOMS));

app.post('/bookings', (req, res) => {
  const room = findRoom(req.body && req.body.room);
  const problem = checkBooking(req.body, room);
  if (problem) return res.status(400).json({ error: problem });
  const wanted = { start: req.body.start, end: req.body.end };
  if (store.forRoom(room.id).some((b) => overlaps(wanted, b))) {
    return res.status(409).json({ error: `${room.name} is booked then` });
  }
  const booking = store.add({
    room: room.id, title: req.body.title.trim(), start: req.body.start, end: req.body.end,
    attendees: req.body.attendees, owner: req.user,
  });
  res.status(201).json(booking);
});

app.get('/bookings', (req, res) => {
  const { date } = req.query;
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date || '')) return res.status(400).json({ error: 'date must be YYYY-MM-DD' });
  let found = store.all().filter((b) => clock.dateUTC(new Date(b.start)) === date);
  if (req.query.room) found = found.filter((b) => b.room === Number(req.query.room));
  res.json(found.sort(byStart));
});

app.get('/bookings/:id', (req, res) => {
  const booking = store.get(Number(req.params.id));
  if (!booking) return res.status(404).json({ error: 'booking not found' });
  res.json(booking);
});

app.delete('/bookings/:id', (req, res) => {
  const booking = store.get(Number(req.params.id));
  if (!booking) return res.status(404).json({ error: 'booking not found' });
  store.remove(booking.id);
  res.status(204).end();
});

module.exports = app;
