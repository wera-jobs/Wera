GROUPS = [
    {"id": "trip", "name": "Zanzibar trip", "currency": "USD", "members": ["ada", "bob", "chen"]},
    {"id": "flat", "name": "Flat 4B", "currency": "KES", "members": ["ada", "dee"]},
]


def group(group_id):
    return next((g for g in GROUPS if g["id"] == group_id), None)


def groups_of(user):
    return [g for g in GROUPS if user in g["members"]]
