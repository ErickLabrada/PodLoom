// YYYY-MM-DD as a local day, with the year only when it isn't this one and the
// day is far enough to be mistaken for a nearer one.
export function formatDay(day: string): string {
  const [year, month, date] = day.split('-').map(Number)
  const now = new Date()
  const monthsAhead = (year - now.getFullYear()) * 12 + (month - 1 - now.getMonth())
  const clear = year === now.getFullYear() || (monthsAhead > 0 && monthsAhead <= 6)
  return new Date(year, month - 1, date).toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: clear ? undefined : 'numeric' })
}

export const formatTime = (time: string) => new Date(time).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
