export function shellSingleQuote(value: string): string {
  return `'${value.replace(/'/g, `'\\''`)}'`
}

function pemToBase64(pem: string): string {
  const normalized = pem.replace(/\r\n/g, '\n').replace(/\r/g, '\n')
  const bytes = new TextEncoder().encode(normalized)
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i]!)
  }
  return btoa(binary)
}

export function buildNodeInstallCommand(
  out: { id: string; secret: string; serverCertPem: string; serverKeyPem: string },
  controlUrl: string,
): string {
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