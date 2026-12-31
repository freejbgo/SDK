export function formatInstant(iso: string, timezone: string, locale: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return iso
  }
  try {
    return new Intl.DateTimeFormat(locale, {
      timeZone: timezone,
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false,
    }).format(date)
  } catch {
    return iso
  }
}

/** Value for &lt;input type="datetime-local"&gt; from a UTC instant in the given IANA zone. */
export function instantToDatetimeLocalValue(iso: string, timeZone: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  try {
    const parts = new Intl.DateTimeFormat('en-CA', {
      timeZone,
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      hour12: false,
    }).formatToParts(date)
    const pick = (type: string) => parts.find((p) => p.type === type)?.value ?? ''
    let hour = pick('hour')
    if (hour === '24') {
      hour = '00'
    }
    return `${pick('year')}-${pick('month')}-${pick('day')}T${hour}:${pick('minute')}`
  } catch {
    return iso.length >= 16 ? iso.slice(0, 16) : iso
  }
}

/** Parse datetime-local wall time in timeZone to API UTC instant (nanosecond Z suffix). */
export function datetimeLocalValueToInstant(local: string, timeZone: string): string {
  const m = local.match(/^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$/)
  if (!m) {
    return local
  }
  const [, y, mo, d, h, mi] = m
  let guess = Date.UTC(Number(y), Number(mo) - 1, Number(d), Number(h), Number(mi))
  for (let i = 0; i < 5; i++) {
    const shown = instantToDatetimeLocalValue(new Date(guess).toISOString(), timeZone)
    if (shown === local) {
      return new Date(guess).toISOString().replace(/\.\d{3}Z$/, '.000000000Z')
    }
    const parts = shown.match(/^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$/)
    if (!parts) {
      break
    }
    const target = Date.UTC(Number(y), Number(mo) - 1, Number(d), Number(h), Number(mi))
    const actual = Date.UTC(
      Number(parts[1]),
      Number(parts[2]) - 1,
      Number(parts[3]),
      Number(parts[4]),
      Number(parts[5]),
    )
    guess += target - actual
  }
  return new Date(guess).toISOString().replace(/\.\d{3}Z$/, '.000000000Z')
}
