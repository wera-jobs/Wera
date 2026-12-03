def test_r1_adds_an_expense_and_splits_it(api):
    status, e = api.spend("ada", "12.00", split_between=["ada", "bob"])
    assert status == 201
    assert e["amount_cents"] == 1200
    assert e["shares"] == {"ada": 600, "bob": 600}


def test_r2_lists_your_groups(api):
    _, groups = api.call("dee", "GET", "/groups")
    assert [g["id"] for g in groups] == ["flat"]


def test_r3_works_out_who_owes_whom(api):
    api.spend("ada", "30.00")
    _, balances = api.call("bob", "GET", "/groups/trip/balances")
    assert balances == {"ada": 2000, "bob": -1000, "chen": -1000}


def test_r4_keeps_people_out_of_groups_they_are_not_in(api):
    assert api.spend("dee", "5.00")[0] == 404
    assert api.call("dee", "GET", "/groups/trip/expenses")[0] == 404


def test_b1_lists_expenses_newest_first(api):
    api.spend("ada", "1.00", description="Coffee")
    api.spend("ada", "2.00", description="Lunch")
    _, found = api.call("ada", "GET", "/groups/trip/expenses")
    assert [e["description"] for e in found] == ["Lunch", "Coffee"]


def test_b2_takes_an_amount_with_one_decimal(api):
    status, e = api.spend("ada", "12.5", split_between=["ada"])
    assert status == 201
    assert e["amount_cents"] == 1250


def test_b3_shares_add_up_to_the_amount_when_cents_do_not_divide(api):
    _, e = api.spend("ada", "10.00")
    assert sum(e["shares"].values()) == 1000
    assert sum(api.call("ada", "GET", "/groups/trip/balances")[1].values()) == 0


def test_b4_keeps_every_cent_of_19_99(api):
    _, e = api.spend("ada", "19.99", split_between=["ada"])
    assert e["amount_cents"] == 1999


def test_b5_does_not_show_a_groups_balances_to_outsiders(api):
    api.spend("ada", "30.00")
    assert api.call("dee", "GET", "/groups/trip/balances")[0] == 404
