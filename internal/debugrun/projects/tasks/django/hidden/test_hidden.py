"""Run on Submit, never shown: the same bugs from other angles, and what must keep working."""
from tasks import clock


def titles(body):
    return [t["title"] for t in body["tasks"]]


def test_b1_the_last_page_holds_the_remainder_with_other_page_sizes(api):
    for i in range(1, 8):
        api.add("ada", f"T{i}", f"2026-12-1{i}")
    seen = []
    for page in (1, 2, 3):
        seen += titles(api.call("ada", "GET", f"/tasks?page={page}&per_page=3")[1])
    assert seen == [f"T{i}" for i in range(1, 8)]
    assert titles(api.call("ada", "GET", "/tasks?page=4&per_page=1")[1]) == ["T4"]


def test_b2_still_201_when_the_title_needs_trimming(api):
    assert api.add("ada", " x ", "2026-12-05")[0] == 201


def test_b3_refuses_tabs_and_newlines_too_and_keeps_a_real_title(api):
    assert api.add("ada", "\t\n ", "2026-12-05")[0] == 400
    assert api.add("ada", " ok ", "2026-12-05")[0] < 300
    assert api.add("ada", "x" * 201, "2026-12-05")[0] == 400


def test_b4_time_zones_behind_utc_too(api):
    # 03:00 UTC on Dec 5 is still Dec 4 in Los Angeles.
    clock.set_now("2026-12-05T03:00:00Z")
    api.add("ada", "Yesterday in UTC", "2026-12-04")
    api.add("ada", "Today in UTC", "2026-12-05")
    _, body = api.call("ada", "GET", "/tasks/due-today", headers={"X-Timezone": "America/Los_Angeles"})
    assert titles(body) == ["Yesterday in UTC"]
    assert body["today"] == "2026-12-04"
    assert titles(api.call("ada", "GET", "/tasks/due-today")[1]) == ["Today in UTC"]


def test_b5_someone_elses_task_cannot_be_read_changed_or_deleted(api):
    _, theirs = api.add("bob", "Private", "2026-12-05")
    i = theirs["id"]
    assert api.call("ada", "GET", f"/tasks/{i}")[0] == 404
    assert api.call("ada", "PATCH", f"/tasks/{i}", {"done": True})[0] == 404
    assert api.call("ada", "DELETE", f"/tasks/{i}")[0] == 404
    assert api.call("bob", "GET", f"/tasks/{i}")[0] == 200


def test_b6_renaming_a_finished_task_keeps_it_finished(api):
    _, made = api.add("ada", "Draft", "2026-12-05")
    api.call("ada", "PATCH", f"/tasks/{made['id']}", {"done": True})
    _, renamed = api.call("ada", "PATCH", f"/tasks/{made['id']}", {"title": "Final"})
    assert renamed["title"] == "Final"
    assert renamed["done"] is True


def test_b6_a_task_can_still_be_reopened(api):
    _, made = api.add("ada", "Draft", "2026-12-05")
    api.call("ada", "PATCH", f"/tasks/{made['id']}", {"done": True})
    _, opened = api.call("ada", "PATCH", f"/tasks/{made['id']}", {"done": False})
    assert opened["done"] is False
    assert api.call("ada", "GET", "/tasks?status=done")[1]["total"] == 0


def test_r5_filters_by_status(api):
    _, a = api.add("ada", "A", "2026-12-01")
    api.add("ada", "B", "2026-12-02")
    api.call("ada", "PATCH", f"/tasks/{a['id']}", {"done": True})
    assert titles(api.call("ada", "GET", "/tasks?status=open")[1]) == ["B"]
    assert titles(api.call("ada", "GET", "/tasks?status=done")[1]) == ["A"]


def test_r6_refuses_a_bad_due_date_and_caps_per_page(api):
    assert api.add("ada", "A", "05/12/2026")[0] == 400
    for i in range(3):
        api.add("ada", f"T{i}", "2026-12-01")
    _, body = api.call("ada", "GET", "/tasks?per_page=1000")
    assert body["per_page"] == 100
    assert len(body["tasks"]) == 3


def test_r7_orders_by_due_date_then_by_creation(api):
    api.add("ada", "second", "2026-12-03")
    api.add("ada", "first", "2026-12-01")
    api.add("ada", "third", "2026-12-03")
    assert titles(api.call("ada", "GET", "/tasks")[1]) == ["first", "second", "third"]


def test_r8_a_done_task_is_not_due_today(api):
    clock.set_now("2026-12-05T12:00:00Z")
    _, t = api.add("ada", "Done already", "2026-12-05")
    api.call("ada", "PATCH", f"/tasks/{t['id']}", {"done": True})
    assert api.call("ada", "GET", "/tasks/due-today")[1]["tasks"] == []
