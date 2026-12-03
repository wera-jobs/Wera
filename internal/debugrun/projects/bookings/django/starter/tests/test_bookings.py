def t(hm):
    return f"2026-12-07T{hm}:00Z"


def test_r1_books_a_room_and_reads_it_back(api):
    status, made = api.book("ada", 1, t("09:00"), t("10:00"), title=" Standup ")
    assert status == 201
    assert made["title"] == "Standup"
    _, got = api.call("ada", "GET", f"/bookings/{made['id']}")
    assert got == made


def test_r2_lists_the_rooms(api):
    _, rooms = api.call("ada", "GET", "/rooms")
    assert [r["name"] for r in rooms] == ["Kilimanjaro", "Zanzibar", "Serengeti"]


def test_r3_refuses_a_booking_that_overlaps_another(api):
    api.book("ada", 1, t("09:00"), t("10:30"))
    assert api.book("bob", 1, t("10:00"), t("11:00"))[0] == 409


def test_r4_cancels_your_own_booking(api):
    _, made = api.book("ada", 1, t("09:00"), t("10:00"))
    assert api.call("ada", "DELETE", f"/bookings/{made['id']}")[0] == 204
    assert api.call("ada", "GET", f"/bookings/{made['id']}")[0] == 404


def test_b1_books_back_to_back_one_starts_the_minute_another_ends(api):
    api.book("ada", 2, t("09:00"), t("10:00"))
    assert api.book("bob", 2, t("10:00"), t("11:00"))[0] == 201


def test_b2_a_room_for_4_takes_4_people(api):
    assert api.book("ada", 2, t("09:00"), t("10:00"), attendees=4)[0] == 201


def test_b3_refuses_a_booking_that_wraps_around_another(api):
    api.book("ada", 3, t("10:00"), t("11:00"))
    assert api.book("bob", 3, t("09:00"), t("12:00"))[0] == 409


def test_b4_lists_a_days_bookings_by_the_users_calendar(api):
    # 23:30 UTC on Dec 6 is 00:30 on Dec 7 in Lagos.
    api.book("ada", 1, "2026-12-06T23:30:00Z", "2026-12-07T00:30:00Z", title="Late call")
    _, found = api.call("ada", "GET", "/bookings?date=2026-12-07", headers={"X-Timezone": "Africa/Lagos"})
    assert [b["title"] for b in found] == ["Late call"]


def test_b5_does_not_let_you_cancel_someone_elses_booking(api):
    _, theirs = api.book("bob", 1, t("09:00"), t("10:00"))
    assert api.call("ada", "DELETE", f"/bookings/{theirs['id']}")[0] == 404
    assert api.call("bob", "GET", f"/bookings/{theirs['id']}")[0] == 200
