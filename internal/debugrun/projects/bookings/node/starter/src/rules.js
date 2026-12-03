const MAX_HOURS = 4;

/** Whether two bookings of one room overlap. */
function overlaps(a, b) {
  const aStart = Date.parse(a.start), aEnd = Date.parse(a.end);
  const bStart = Date.parse(b.start), bEnd = Date.parse(b.end);
  const startsInside = aStart >= bStart && aStart <= bEnd;
  const endsInside = aEnd >= bStart && aEnd <= bEnd;
  return startsInside || endsInside;
}

/** Checks a new booking. Returns an error message, or null when it is fine. */
function checkBooking(body, room) {
  if (!body || typeof body !== 'object') return 'send a JSON object';
  if (!room) return 'no such room';
  if (typeof body.title !== 'string' || !body.title.trim()) return 'title is required';
  const start = new Date(body.start);
  const end = new Date(body.end);
  if (Number.isNaN(start.getTime()) || Number.isNaN(end.getTime())) return 'start and end must be ISO 8601 times';
  if (end <= start) return 'a booking ends after it starts';
  if (end.getUTCHours() - start.getUTCHours() > MAX_HOURS) return `a booking lasts at most ${MAX_HOURS} hours`;
  if (!Number.isInteger(body.attendees) || body.attendees < 1 || body.attendees >= room.capacity) {
    return `attendees is 1 to ${room.capacity}`;
  }
  return null;
}

module.exports = { overlaps, checkBooking, MAX_HOURS };
