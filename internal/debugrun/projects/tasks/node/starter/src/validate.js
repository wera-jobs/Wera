// Checks the body of a new task. Returns an error message, or null when it is fine.
function checkNewTask(body) {
  if (!body || typeof body !== 'object') return 'send a JSON object';
  const { title, due } = body;
  if (typeof title !== 'string' || title.length === 0) return 'title is required';
  if (title.trim().length > 200) return 'title is at most 200 characters';
  if (typeof due !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(due) || Number.isNaN(Date.parse(due))) return 'due must be YYYY-MM-DD';
  return null;
}

module.exports = { checkNewTask };
