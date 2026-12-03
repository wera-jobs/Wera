"""Run on Submit, never shown: the same bugs from other angles, and what must keep working."""


def t(hm):
    return f"2026-12-07T{hm}:00Z"


def titles(found):
    return [b["title"] for b in found]


def test_b1_back_to_back_the_other_way_round_and_across_offsets(api):
    api.book("ada", 1, t("10:00"), t("11:00"))
    assert api.book("bob", 1, t("09:00"), t("10:00"))[0] == 201
    assert api.book("chen", 1, "2026-12-07T12:00:00+01:00", t("12:00"))[0] == 201


def test_b2_still_refuses_one_more_than_fits(api):
    assert api.book("ada", 2, t("09:00"), t("10:00"), attendees=5)[0] == 400
    assert api.book("ada", 3, t("09:00"), t("10:00"), attendees=12)[0] == 201
    assert api.book("ada", 1, t("09:00"), t("10:00"), attendees=0)[0] == 400


def test_b3_refuses_the_same_slot_and_one_inside_another(api):
    api.book("ada", 3, t("09:00"), t("11:00"))
    assert api.book("bob", 3, t("09:00"), t("11:00"))[0] == 409
    assert api.book("bob", 3, t("09:30"), t("10:30"))[0] == 409
    assert api.book("bob", 3, t("08:00"), t("12:00"))[0] == 409
    assert api.book("bob", 1, t("08:00"), t("12:00"))[0] == 201


def test_b4_time_zones_behind_utc_too(api):
    # 03:00 UTC on Dec 8 is still Dec 7 in Los Angeles.
    api.book("ada", 1, "2026-12-08T03:00:00Z", "2026-12-08T04:00:00Z", title="Evening")
    api.book("ada", 1, t("15:00"), t("16:00"), title="Afternoon")
    _, la = api.call("ada", "GET", "/bookings?date=2026-12-07", headers={"X-Timezone": "America/Los_Angeles"})
    assert titles(la) == ["Afternoon", "Evening"]
    assert titles(api.call("ada", "GET", "/bookings?date=2026-12-07")[1]) == ["Afternoon"]


def test_b5_someone_elses_booking_stays_put(api):
    _, theirs = api.book("bob", 1, t("09:00"), t("10:00"))
    api.call("ada", "DELETE", f"/bookings/{theirs['id']}")
    assert len(api.call("ada", "GET", "/bookings?date=2026-12-07")[1]) == 1
    assert api.call("bob", "DELETE", f"/bookings/{theirs['id']}")[0] == 204


def test_b6_refuses_four_and_a_half_hours(api):
    assert api.book("ada", 1, t("09:00"), t("13:30"))[0] == 400


def test_b6_refuses_a_booking_past_midnight_that_runs_too_long(api):
    assert api.book("ada", 1, t("22:00"), "2026-12-08T03:00:00Z")[0] == 400


def test_b6_allows_exactly_four_hours(api):
    assert api.book("ada", 1, t("09:00"), t("13:00"))[0] == 201
    assert api.book("ada", 2, t("22:00"), "2026-12-08T01:00:00Z")[0] == 201


def test_r5_filters_by_room_and_sorts_by_start(api):
    api.book("ada", 1, t("11:00"), t("12:00"), title="B")
    api.book("ada", 2, t("09:00"), t("10:00"), title="other room")
    api.book("ada", 1, t("09:00"), t("10:00"), title="A")
    assert titles(api.call("ada", "GET", "/bookings?date=2026-12-07&room=1")[1]) == ["A", "B"]


def test_r6_refuses_broken_bookings(api):
    assert api.book("ada", 9, t("09:00"), t("10:00"))[0] == 400
    assert api.book("ada", 1, t("10:00"), t("09:00"))[0] == 400
    assert api.book("ada", 1, "tomorrow", t("09:00"))[0] == 400
    assert api.book("ada", 1, t("09:00"), t("10:00"), title="  ")[0] == 400


def test_r7_asks_who_you_are_and_checks_the_date(api):
    assert api.call(None, "GET", "/rooms")[0] == 401
    assert api.call("ada", "GET", "/bookings?date=7-12-2026")[0] == 400
