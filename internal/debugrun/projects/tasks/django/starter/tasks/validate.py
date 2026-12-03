"""Checks the body of a new task. Returns an error message, or None when it is fine."""
from datetime import date


def check_new_task(body):
    if not isinstance(body, dict):
        return "send a JSON object"
    title, due = body.get("title"), body.get("due")
    if not isinstance(title, str) or len(title) == 0:
        return "title is required"
    if len(title.strip()) > 200:
        return "title is at most 200 characters"
    try:
        date.fromisoformat(due)
    except (TypeError, ValueError):
        return "due must be YYYY-MM-DD"
    if len(due) != 10:
        return "due must be YYYY-MM-DD"
    return None
