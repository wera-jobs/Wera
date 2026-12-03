from tasks import clock


def test_r1_creates_a_task_and_reads_it_back(api):
    status, made = api.add("ada", "  Pay rent ", "2026-12-05")
    assert made["title"] == "Pay rent"
    assert made["done"] is False
    status, got = api.call("ada", "GET", f"/tasks/{made['id']}")
    assert status == 200
    assert got == made


def test_r2_asks_who_you_are(api):
    status, _ = api.call(None, "GET", "/tasks")
    assert status == 401


def test_r3_deletes_a_task(api):
    _, made = api.add("ada", "Call mum", "2026-12-05")
    assert api.call("ada", "DELETE", f"/tasks/{made['id']}")[0] == 204
    assert api.call("ada", "GET", f"/tasks/{made['id']}")[0] == 404


def test_r4_lists_only_your_tasks_soonest_due_first(api):
    api.add("ada", "Later", "2026-12-20")
    api.add("bob", "Not mine", "2026-12-01")
    api.add("ada", "Sooner", "2026-12-02")
    _, body = api.call("ada", "GET", "/tasks")
    assert [t["title"] for t in body["tasks"]] == ["Sooner", "Later"]
    assert body["total"] == 2


def test_b1_pages_through_every_task_exactly_once(api):
    for i in range(1, 6):
        api.add("ada", f"Task {i}", f"2026-12-0{i}")
    seen = []
    for page in (1, 2, 3):
        _, body = api.call("ada", "GET", f"/tasks?page={page}&per_page=2")
        seen += [t["title"] for t in body["tasks"]]
    assert seen == ["Task 1", "Task 2", "Task 3", "Task 4", "Task 5"]


def test_b2_answers_201_created_for_a_new_task(api):
    status, _ = api.add("ada", "Buy milk", "2026-12-05")
    assert status == 201


def test_b3_refuses_a_title_with_nothing_in_it_but_spaces(api):
    status, _ = api.add("ada", "    ", "2026-12-05")
    assert status == 400


def test_b4_due_today_means_today_where_the_user_is(api):
    # 23:30 in London on Dec 4 is already 00:30 on Dec 5 in Lagos.
    clock.set_now("2026-12-04T23:30:00Z")
    api.add("ada", "Submit report", "2026-12-05")
    _, body = api.call("ada", "GET", "/tasks/due-today", headers={"X-Timezone": "Africa/Lagos"})
    assert [t["title"] for t in body["tasks"]] == ["Submit report"]


def test_b5_does_not_show_you_someone_elses_task(api):
    _, theirs = api.add("bob", "Private", "2026-12-05")
    status, _ = api.call("ada", "GET", f"/tasks/{theirs['id']}")
    assert status == 404
