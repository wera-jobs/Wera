import json

import pytest
from django.test import Client


@pytest.fixture(autouse=True)
def _db(db):
    yield


class Api:
    def __init__(self):
        self.client = Client()

    def call(self, user, method, path, body=None):
        h = {"X-User": user} if user else {}
        res = self.client.generic(method, path, data=json.dumps(body) if body is not None else "", content_type="application/json", headers=h)
        return res.status_code, (json.loads(res.content) if res.content else None)

    def spend(self, user, amount, **extra):
        """Adds an expense to the trip (USD; ada, bob and chen)."""
        group = extra.pop("group", "trip")
        body = {"description": "Dinner", "amount": amount, "currency": "USD", "paid_by": user, "split_between": ["ada", "bob", "chen"]}
        body.update(extra)
        return self.call(user, "POST", f"/groups/{group}/expenses", body)


@pytest.fixture
def api():
    return Api()
