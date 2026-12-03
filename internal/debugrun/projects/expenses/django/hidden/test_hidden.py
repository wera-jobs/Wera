"""Run on Submit, never shown: the same bugs from other angles, and what must keep working."""


def test_b1_newest_first_after_a_delete_too(api):
    for d in ("One", "Two", "Three"):
        api.spend("ada", "1.00", description=d)
    _, found = api.call("bob", "GET", "/groups/trip/expenses")
    api.call("ada", "DELETE", f"/groups/trip/expenses/{found[2]['id']}")
    assert [e["description"] for e in api.call("bob", "GET", "/groups/trip/expenses")[1]] == ["Three", "Two"]


def test_b2_takes_whole_amounts_and_still_refuses_three_decimals(api):
    assert api.spend("ada", "7", split_between=["ada"])[1]["amount_cents"] == 700
    assert api.spend("ada", "0.5", split_between=["ada"])[1]["amount_cents"] == 50
    assert api.spend("ada", "1.234")[0] == 400
    assert api.spend("ada", "-1.00")[0] == 400
    assert api.spend("ada", "0.00")[0] == 400


def test_b3_the_first_people_in_the_list_pay_the_extra_cents(api):
    assert api.spend("ada", "1.00")[1]["shares"] == {"ada": 34, "bob": 33, "chen": 33}
    _, two = api.spend("bob", "0.02", split_between=["chen", "ada", "bob"])
    assert two["shares"] == {"chen": 1, "ada": 1, "bob": 0}
    assert sum(api.call("chen", "GET", "/groups/trip/balances")[1].values()) == 0


def test_b4_keeps_every_cent_of_amounts_floats_cannot_hold(api):
    for text, cents in (("0.29", 29), ("1.15", 115), ("4.35", 435), ("1005.99", 100599)):
        assert api.spend("ada", text, split_between=["ada"])[1]["amount_cents"] == cents, text


def test_b5_outsiders_cannot_see_any_of_a_group(api):
    api.spend("ada", "9.00")
    assert api.call("dee", "GET", "/groups/trip/balances")[0] == 404
    assert api.call("chen", "GET", "/groups/flat/balances")[0] == 404
    assert api.call("dee", "GET", "/groups/flat/balances")[0] == 200


def test_b6_refuses_an_expense_in_another_currency(api):
    assert api.spend("ada", "5000.00", currency="KES")[0] == 400
    assert api.call("ada", "GET", "/groups/trip/balances")[1] == {"ada": 0, "bob": 0, "chen": 0}


def test_b6_takes_the_groups_own_currency_in_any_case(api):
    assert api.spend("ada", "5.00", currency="usd", split_between=["ada"])[0] == 201
    status, _ = api.call("dee", "POST", "/groups/flat/expenses", {"description": "Rent", "amount": "30000.00", "currency": "KES", "paid_by": "dee", "split_between": ["ada", "dee"]})
    assert status == 201


def test_r5_only_the_person_who_added_an_expense_deletes_it(api):
    _, e = api.spend("ada", "6.00")
    assert api.call("bob", "DELETE", f"/groups/trip/expenses/{e['id']}")[0] == 404
    assert api.call("ada", "DELETE", f"/groups/trip/expenses/{e['id']}")[0] == 204
    assert api.call("ada", "GET", "/groups/trip/balances")[1] == {"ada": 0, "bob": 0, "chen": 0}


def test_r6_refuses_a_split_with_outsiders_or_twice_the_same_person(api):
    assert api.spend("ada", "6.00", split_between=["ada", "dee"])[0] == 400
    assert api.spend("ada", "6.00", split_between=["ada", "ada"])[0] == 400
    assert api.spend("ada", "6.00", paid_by="dee")[0] == 400
    assert api.spend("ada", "6.00", description=" ")[0] == 400


def test_r7_balances_over_several_expenses(api):
    api.spend("ada", "30.00")
    api.spend("bob", "12.00", split_between=["bob", "chen"])
    assert api.call("ada", "GET", "/groups/trip/balances")[1] == {"ada": 2000, "bob": -400, "chen": -1600}
