/** Keep in sync with src/operatorNodeBody.ts (P847 patch body). */

function parseIpList(raw) {
  return raw
    .split(/[\n,]+/)
    .map((s) => s.trim())
    .filter((s) => s.length > 0)
}

function buildOperatorNodeAddressBody(src) {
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
  const body = {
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

const patchForm = {
  name: ' edited-node ',
  region: ' cn-west ',
  isp: ' telecom ',
  dialAddrsText: '203.0.113.10\n203.0.113.12',
  egressIpsText: '203.0.113.11, 203.0.113.13',
  dialAddrs6Text: '',
  egressIps6Text: '',
}

const built = buildOperatorNodeAddressBody(patchForm)
if (!built.ok) {
  throw new Error(`build failed: ${built.errorKey}`)
}
const json = JSON.stringify(built.body)
if (json.includes('host')) {
  throw new Error(`patch body must not include host: ${json}`)
}
if (built.body.name !== 'edited-node') {
  throw new Error(`name trim: ${built.body.name}`)
}
if (
  built.body.dialAddrs.join(',') !== '203.0.113.10,203.0.113.12' ||
  built.body.egressIps.length !== 2
) {
  throw new Error(`dial/egress lists: ${json}`)
}

console.log('operatorNodeBody patch checks ok')