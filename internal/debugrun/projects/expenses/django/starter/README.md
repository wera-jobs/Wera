# Shared Expenses API

Splits costs inside a group (a trip, a flat), in Django. Each request names its user in
the `X-User` header (the gateway in front of this service sets it). Money is
sent as a string with at most two decimals (`"12"`, `"12.5"`, `"12.50"`) and
stored and returned as whole **cents**, so nothing is lost to rounding.

## Run the tests

Press **Run tests**. They are in `tests/`, written with pytest and
pytest-django, and use Django's test client against an in-memory SQLite
database.

## Rules

- Only a group's members can see it or add to it; to anyone else it does not exist (**404**).
- An expense is in the group's currency. Any other currency is refused (**400**).
- An expense is split evenly between `split_between`. When cents do not divide
  evenly, the first people in the list pay one cent more, so the shares always
  add up to the amount.
- Balances add up to zero: what someone paid minus their shares.
- Only the person who added an expense can delete it.

## Endpoints

| Method | Path | What it does |
| --- | --- | --- |
| `GET` | `/groups` | Your groups: `[{ id, name, currency, members }]`. |
| `POST` | `/groups/<id>/expenses` | Adds `{ description, amount, currency, paid_by, split_between }`. **201** and the expense. |
| `GET` | `/groups/<id>/expenses` | The group's expenses, **newest first**. |
| `GET` | `/groups/<id>/balances` | Each member's balance in cents: `{ "ada": 650, "bob": -325, ... }`. |
| `DELETE` | `/groups/<id>/expenses/<eid>` | Deletes it. **204**. |

An expense looks like `{ "id": 1, "description": "Dinner", "amount_cents": 1250, "currency": "USD", "paid_by": "ada", "split_between": ["ada", "bob"], "shares": { "ada": 625, "bob": 625 }, "created_by": "ada" }`.

## Layout

- `expenses/views.py`: the endpoints.
- `expenses/models.py`: the `Expense` model.
- `expenses/groups.py`: the groups and their members.
- `expenses/money.py`: reading amounts and splitting them.
- `expenses/middleware.py`: reads the user from the headers.
