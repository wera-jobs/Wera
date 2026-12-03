import json

import pytest
from django.test import Client

from tasks import clock


@pytest.fixture(autouse=True)
def _db(db):
    clock.set_now(None)
    yield
    clock.set_now(None)


class Api:
    def __init__(self):
        self.client = Client()

    def call(self, user, method, path, body=None, headers=None):
        h = dict(headers or {})
        if user:
            h["X-User"] = user
        res = self.client.generic(method, path, data=json.dumps(body) if body is not None else "", content_type="application/json", headers=h)
        return res.status_code, (json.loads(res.content) if res.content else None)

    def add(self, user, title, due):
        return self.call(user, "POST", "/tasks", {"title": title, "due": due})


@pytest.fixture
def api():
    return Api()
