// Paging a list: page starts at 1.
function paginate(items, page, perPage) {
  const start = (page - 1) * perPage;
  return items.slice(start, start + perPage - 1);
}

/** Reads page and per_page from a query, with defaults and limits. */
function pageParams(query) {
  const page = Math.max(1, parseInt(query.page, 10) || 1);
  const perPage = Math.min(100, Math.max(1, parseInt(query.per_page, 10) || 20));
  return { page, perPage };
}

module.exports = { paginate, pageParams };
