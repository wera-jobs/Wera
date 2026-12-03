"""Dates in a time zone."""
from datetime import timezone
from zoneinfo import ZoneInfo


def date_in(instant, tz_name):
    """The calendar date of an instant in an IANA time zone."""
    return instant.astimezone(ZoneInfo(tz_name)).date()


def date_utc(instant):
    """The calendar date of an instant in UTC."""
    return instant.astimezone(timezone.utc).date()
