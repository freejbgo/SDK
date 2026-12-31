/** Keep in sync with src/buildNodeInstallCommand.ts */

function shellSingleQuote(value) {
  return `'${value.replace(/'/g, `'\\''`)}'`
}

function pemToBase64(pem) {
  const normalized = pem.replace(/\r\n/g, '\n').replace(/\r/g, '\n')
  return Buffer.from(normalized, 'utf8').toString('base64')
}

function buildNodeInstallCommand(out, controlUrl) {
  const run = [
    './node.sh',
    '--control-url',
    shellSingleQuote(controlUrl),
    '--node-id',
    shellSingleQuote(out.id),
    '--secret',
    shellSingleQuote(out.secret),
    '--server-cert-b64',
    shellSingleQuote(pemToBase64(out.serverCertPem)),
    '--server-key-b64',
    shellSingleQuote(pemToBase64(out.serverKeyPem)),
  ].join(' ')
  return `curl -fsSL https://github.com/freejbgo/SDK/raw/main/node.sh -o node.sh && chmod +x node.sh && ${run}`
}

const markerLine =
  'MIIBzDCCAXOgAwIBAgIQeTh5QK1OpdbKEeNbNpNYUjAKBggqhkjOPQQDAjAbMRkw'
const sampleCert = `-----BEGIN CERTIFICATE-----
${markerLine}
-----END CERTIFICATE-----
`

const cmd = buildNodeInstallCommand(
  {
    id: '11111111-1111-1111-1111-111111111111',
    secret: `nk_${'ab'.repeat(32)}`,
    serverCertPem: sampleCert,
    serverKeyPem: '-----BEGIN PRIVATE KEY-----\nMIIE\n-----END PRIVATE KEY-----\n',
  },
  'https://154.81.15.20',
)

if (!cmd.includes('--server-cert-b64') || cmd.includes('--server-cert-file')) {
  throw new Error('install command must use --server-cert-b64, not cert files')
}
if (cmd.includes("<<'") || cmd.includes('\n-----BEGIN')) {
  throw new Error('install command must be a single shell line (no heredoc)')
}
const certB64 = pemToBase64(sampleCert)
if (!cmd.includes(`'${certB64}'`)) {
  throw new Error('install command missing quoted cert b64')
}

console.log('buildNodeInstallCommand checks ok')