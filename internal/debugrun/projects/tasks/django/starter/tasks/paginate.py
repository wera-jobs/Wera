"""Paging a list: page starts at 1."""


def paginate(items, page, per_page):
    start = (page - 1) * per_page
    return items[start : start + per_page - 1]


def page_params(query):
    """Reads page and per_page from a query, with defaults and limits."""

    def number(name, default):
        try:
            return int(query.get(name, default))
        except (TypeError, ValueError):
            return default

    page = max(1, number("page", 1))
    per_page = min(100, max(1, number("per_page", 20)))
    return page, per_page
