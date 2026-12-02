// Turn a date-ish value from the backend into just a year.
// Handles a plain year (1972), a unix timestamp in seconds (incl. negative
// ones for dates before 1970), or a date string ("1972-05-03").
export function toYear(value) {
  if (value == null || value === '') return ''

  if (typeof value === 'number') {
    if (value >= 0 && value < 10000) return value   // already a year
    return new Date(value * 1000).getUTCFullYear()  // unix seconds
  }

  const d = new Date(value)
  return isNaN(d) ? String(value).slice(0, 4) : d.getUTCFullYear()
}

// Turn a timestamp from the backend into "Dec 2, 2026".
// Handles unix seconds, ISO strings (Go's time.Time), and SQLite's
// "2026-12-02 21:05:00" (CURRENT_TIMESTAMP, which is UTC).
export function formatDate(value) {
  if (value == null || value === '') return ''

  let d
  if (typeof value === 'number') {
    d = new Date(value * 1000)
  } else if (/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/.test(value)) {
    d = new Date(value.replace(' ', 'T') + 'Z')
  } else {
    d = new Date(value)
  }

  return isNaN(d)
    ? String(value)
    : d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

// First letters of up to two words: "Christopher Nolan" → "CN"
export function initials(name) {
  return (name ?? '')
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((word) => word[0]?.toUpperCase() ?? '')
    .join('') || '?'
}

// Unix seconds → "YYYY-MM-DD" for <input type="date"> ('' if unknown)
export function toDateInput(seconds) {
  if (seconds == null || seconds === '') return ''
  const d = new Date(seconds * 1000)
  return isNaN(d) ? '' : d.toISOString().slice(0, 10)
}

// "YYYY-MM-DD" from <input type="date"> → unix seconds at UTC midnight (null if empty)
export function fromDateInput(value) {
  if (!value) return null
  const ms = Date.parse(value + 'T00:00:00Z')
  return isNaN(ms) ? null : Math.floor(ms / 1000)
}
