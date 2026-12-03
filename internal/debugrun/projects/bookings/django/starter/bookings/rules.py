from datetime import datetime

MAX_HOURS = 4


def parse_time(value):
    """An ISO 8601 time with an offset, or None."""
    if not isinstance(value, str):
        return None
    try:
        t = datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError:
        return None
    return t if t.tzinfo else None


def overlaps(a_start, a_end, b_start, b_end):
    """Whether two bookings of one room overlap."""
    starts_inside = a_start >= b_start and a_start <= b_end
    ends_inside = a_end >= b_start and a_end <= b_end
    return starts_inside or ends_inside


def check_booking(body, room):
    """Checks a new booking. Returns an error message, or None when it is fine."""
    if not isinstance(body, dict):
        return "send a JSON object"
    if room is None:
        return "no such room"
    title = body.get("title")
    if not isinstance(title, str) or not title.strip():
        return "title is required"
    start, end = parse_time(body.get("start")), parse_time(body.get("end"))
    if start is None or end is None:
        return "start and end must be ISO 8601 times with an offset"
    if end <= start:
        return "a booking ends after it starts"
    if end.hour - start.hour > MAX_HOURS:
        return f"a booking lasts at most {MAX_HOURS} hours"
    attendees = body.get("attendees")
    if not isinstance(attendees, int) or isinstance(attendees, bool) or attendees < 1 or attendees >= room["capacity"]:
        return f"attendees is 1 to {room['capacity']}"
    return None
