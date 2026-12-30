/** Join node dial/egress address arrays for tables; never throws on null/legacy API shapes. */
export function formatAddressList(addrs: string[] | null | undefined): string {
  if (!addrs || addrs.length === 0) {
    return '—'
  }
  return addrs.join(', ')
}