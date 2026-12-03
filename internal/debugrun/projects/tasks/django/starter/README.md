# Tasks API

A small JSON API for personal to-do lists, in Django. Each request names its
user in the `X-User` header (the gateway in front of this service sets it), and
may give the user's time zone in `X-Timezone` (an IANA name such as
`Africa/Lagos`; UTC when missing).

## Run the tests

Press **Run tests**. They are in `tests/`, written with pytest and
pytest-django, and use Django's test client against an in-memory SQLite
database.

## Endpoints

| Method | Path | What it does |
| --- | --- | --- |
| `GET` | `/tasks?page=1&per_page=20&status=open` | The user's tasks, soonest due first. `page` starts at 1; `per_page` is 1 to 100 (20 by default); `status` is `open`, `done` or missing for both. Returns `{ tasks, page, per_page, total }`. |
| `POST` | `/tasks` | Creates a task from `{ title, due }`. `title` must have visible characters (at most 200); `due` is `YYYY-MM-DD`. Returns **201** and the task. |
| `GET` | `/tasks/due-today` | The user's open tasks due today, **in the user's time zone**. |
| `GET` | `/tasks/<id>` | One task. **404** when it does not exist or belongs to someone else. |
| `PATCH` | `/tasks/<id>` | Changes `title` and/or `done`. Fields not sent stay as they were. |
| `DELETE` | `/tasks/<id>` | Deletes it. **204**. |

A task looks like `{ "id": 1, "title": "Pay rent", "due": "2026-12-05", "done": false, "owner": "ada" }`.

## Layout

- `tasks/views.py`: the endpoints.
- `tasks/models.py`: the `Task` model.
- `tasks/paginate.py`: paging a list.
- `tasks/validate.py`: checking a new task.
- `tasks/clock.py`: the current time and dates in a time zone.
- `tasks/middleware.py`: reads the user and time zone from the headers.
