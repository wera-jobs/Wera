import json

import pytest
from django.test import Client


@pytest.fixture(autouse=True)
def _db(db):
    yield


class Api:
    def __init__(self):
        self.client = Client()

    def call(self, user, method, path, body=None, headers=None):
        h = dict(headers or {})
        if user:
            h["X-User"] = user
        res = self.client.generic(method, path, data=json.dumps(body) if body is not None else "", content_type="application/json", headers=h)
        return res.status_code, (json.loads(res.content) if res.content else None)

    def book(self, user, room, start, end, **extra):
        body = {"room": room, "title": "Meeting", "start": start, "end": end, "attendees": 2}
        body.update(extra)
        return self.call(user, "POST", "/bookings", body)


@pytest.fixture
def api():
    return Api()
