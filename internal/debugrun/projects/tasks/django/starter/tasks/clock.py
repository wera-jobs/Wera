"""The current time. Tests set it with set_now(); the app always asks now()."""
from datetime import datetime, timezone
from zoneinfo import ZoneInfo

_fixed = None


def now():
    return _fixed or datetime.now(timezone.utc)


def set_now(iso):
    global _fixed
    _fixed = datetime.fromisoformat(iso.replace("Z", "+00:00")) if iso else None


def date_in(instant, tz_name):
    """The calendar date of an instant in an IANA time zone."""
    return instant.astimezone(ZoneInfo(tz_name)).date()


def today_utc():
    """Today's date in UTC."""
    return now().astimezone(timezone.utc).date()
