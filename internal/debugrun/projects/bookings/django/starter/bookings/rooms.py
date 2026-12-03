ROOMS = [
    {"id": 1, "name": "Kilimanjaro", "capacity": 8},
    {"id": 2, "name": "Zanzibar", "capacity": 4},
    {"id": 3, "name": "Serengeti", "capacity": 12},
]


def room(room_id):
    return next((r for r in ROOMS if r["id"] == room_id), None)
