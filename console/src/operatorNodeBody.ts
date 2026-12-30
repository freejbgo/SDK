export type OperatorNodeAddressForm = {
  name: string
  region: string
  isp: string
  dialAddrsText: string
  egressIpsText: string
  dialAddrs6Text: string
  egressIps6Text: string
}

export type OperatorNodeAddressBody = {
  name: string
  dialAddrs: string[]
  egressIps: string[]
  region: string
  isp: string
  dialAddrs6?: string[]
  egressIps6?: string[]
  nodeGroupId?: string
}

export type OperatorNodeBodyErrorKey =
  | 'ipListRequired'
  | 'ipListMismatch'
  | 'ip6ListRequired'
  | 'ip6ListMismatch'

export function parseIpList(raw: string): string[] {
  return raw
    .split(/[\n,]+/)
    .map((s) => s.trim())
    .filter((s) => s.length > 0)
}

export function buildOperatorNodeAddressBody(
  src: OperatorNodeAddressForm,
):
  | { ok: true; body: OperatorNodeAddressBody }
  | { ok: false; errorKey: OperatorNodeBodyErrorKey } {
  const dialAddrs = parseIpList(src.dialAddrsText)
  const egressIps = parseIpList(src.egressIpsText)
  if (dialAddrs.length === 0 || egressIps.length === 0) {
    return { ok: false, errorKey: 'ipListRequired' }
  }
  if (dialAddrs.length !== egressIps.length) {
    return { ok: false, errorKey: 'ipListMismatch' }
  }
  const dialAddrs6 = parseIpList(src.dialAddrs6Text)
  const egressIps6 = parseIpList(src.egressIps6Text)
  const hasV6 = dialAddrs6.length > 0 || egressIps6.length > 0
  if (hasV6 && (dialAddrs6.length === 0 || egressIps6.length === 0)) {
    return { ok: false, errorKey: 'ip6ListRequired' }
  }
  if (dialAddrs6.length !== egressIps6.length) {
    return { ok: false, errorKey: 'ip6ListMismatch' }
  }
  const body: OperatorNodeAddressBody = {
    name: src.name.trim(),
    dialAddrs,
    egressIps,
    region: src.region.trim(),
    isp: src.isp.trim(),
  }
  if (dialAddrs6.length > 0) {
    body.dialAddrs6 = dialAddrs6
    body.egressIps6 = egressIps6
  }
  return { ok: true, body }
}

export function joinAddressList(addrs: string[] | null | undefined): string {
  if (!addrs || addrs.length === 0) {
    return ''
  }
  return addrs.join('\n')
}