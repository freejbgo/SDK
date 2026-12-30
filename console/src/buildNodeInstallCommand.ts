export function shellSingleQuote(value: string): string {
  return `'${value.replace(/'/g, `'\\''`)}'`
}

function shellHeredoc(path: string, body: string, baseDelimiter: string): string {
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

export function buildNodeInstallCommand(
  out: { id: string; secret: string; serverCertPem: string; serverKeyPem: string },
  controlUrl: string,
): string {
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