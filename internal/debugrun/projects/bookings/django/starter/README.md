# Room Bookings API

Books the office's meeting rooms, in Django. Each request names its user in the `X-User`
header (the gateway in front of this service sets it), and may give the user's
time zone in `X-Timezone` (an IANA name such as `Africa/Lagos`; UTC when
missing). Times are ISO 8601 with an offset, such as `2026-12-07T09:00:00+01:00`.

## Run the tests

Press **Run tests**. They are in `tests/`, written with pytest and
pytest-django, and use Django's test client against an in-memory SQLite
database.

## Rules

- A booking ends after it starts and lasts **at most 4 hours**.
- `attendees` is 1 up to the room's capacity (a room for 4 takes 4).
- Two bookings of one room may not overlap. Back to back is fine: one can
  start the minute another ends.
- Only the person who made a booking can cancel it.

## Endpoints

| Method | Path | What it does |
| --- | --- | --- |
| `GET` | `/rooms` | The rooms: `[{ id, name, capacity }]`. |
| `POST` | `/bookings` | Books `{ room, title, start, end, attendees }`. **201** and the booking; **409** when it overlaps another; **400** when it breaks a rule. |
| `GET` | `/bookings?date=YYYY-MM-DD&room=ID` | Bookings that start on that date **in the user's time zone**, earliest first. `room` is optional. |
| `GET` | `/bookings/<id>` | One booking, or **404**. |
| `DELETE` | `/bookings/<id>` | Cancels it. **204**; **404** when it does not exist or is not yours. |

A booking looks like `{ "id": 1, "room": 2, "title": "Standup", "start": "...", "end": "...", "attendees": 4, "owner": "ada" }`.

## Layout

- `bookings/views.py`: the endpoints.
- `bookings/models.py`: the `Booking` model.
- `bookings/rooms.py`: the rooms.
- `bookings/rules.py`: checking a new booking against the rules.
- `bookings/clock.py`: dates in a time zone.
- `bookings/middleware.py`: reads the user and time zone from the headers.
