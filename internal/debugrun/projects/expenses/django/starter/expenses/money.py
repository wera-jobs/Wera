import re


def parse_amount(text):
    """Reads an amount like "12.50" as whole cents, or returns None when it is not one."""
    if not isinstance(text, str) or not re.fullmatch(r"\d+\.\d{2}", text):
        return None
    cents = int(float(text) * 100)
    return cents if cents > 0 else None


def split_evenly(cents, people):
    """Splits cents evenly between people: {name: cents}."""
    shares = {}
    for p in people:
        shares[p] = round(cents / len(people))
    return shares
