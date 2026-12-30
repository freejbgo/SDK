/** Keep in sync with src/buildNodeInstallCommand.ts */

function shellSingleQuote(value) {
  return `'${value.replace(/'/g, `'\\''`)}'`
}

function shellHeredoc(path, body, baseDelimiter) {
  let delimiter = baseDelimiter
  while (body.includes(delimiter)) {
    delimiter = `${delimiter}_`
  }
  let normalized = body.replace(/\r\n/g, '\n').replace(/\r/g, '\n')
  if (!normalized.endsWith('\n')) {
    normalized = `${normalized}\n`
  }
  return `cat > ${shellSingleQuote(path)} <<'${delimiter}'\n${normalized}${delimiter}`
}

function buildNodeInstallCommand(out, controlUrl) {
  const certPath = '/tmp/shield-node-server.crt'
  const keyPath = '/tmp/shield-node-server.key'
  const writeCerts = [
    shellHeredoc(certPath, out.serverCertPem, 'SHIELD_NODE_SERVER_CERT'),
    shellHeredoc(keyPath, out.serverKeyPem, 'SHIELD_NODE_SERVER_KEY'),
  ].join(' && ')
  const run = [
    './node.sh',
    '--control-url',
    shellSingleQuote(controlUrl),
    '--node-id',
    shellSingleQuote(out.id),
    '--secret',
    shellSingleQuote(out.secret),
    '--server-cert-file',
    shellSingleQuote(certPath),
    '--server-key-file',
    shellSingleQuote(keyPath),
  ].join(' ')
  return `curl -fsSL https://github.com/freejbgo/SDK/raw/main/node.sh -o node.sh && chmod +x node.sh && ${writeCerts} && ${run}`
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

if (!cmd.includes('--server-cert-file') || cmd.includes('--server-cert-b64')) {
  throw new Error('unexpected cert arguments in install command')
}
if (!cmd.includes(markerLine)) {
  throw new Error('PEM body missing from heredoc install command')
}

console.log('buildNodeInstallCommand checks ok')