import assert from 'node:assert/strict'

/** Keep in sync with src/controlInstallUrl.ts */
function controlInstallUrl(parts) {
  const { hostname, port, protocol } = parts
  let httpsPort = port
  if (protocol === 'http:') {
    if (!httpsPort || httpsPort === '80') {
      httpsPort = ''
    }
  } else if (protocol === 'https:' && httpsPort === '443') {
    httpsPort = ''
  }
  if (httpsPort) {
    return `https://${hostname}:${httpsPort}`
  }
  return `https://${hostname}`
}

assert.equal(
  controlInstallUrl({ protocol: 'http:', hostname: '203.0.113.10', port: '80' }),
  'https://203.0.113.10',
)
assert.equal(
  controlInstallUrl({ protocol: 'http:', hostname: '203.0.113.10', port: '' }),
  'https://203.0.113.10',
)
assert.equal(
  controlInstallUrl({ protocol: 'http:', hostname: 'panel.example', port: '80' }),
  'https://panel.example',
)
assert.equal(
  controlInstallUrl({ protocol: 'https:', hostname: 'panel.example', port: '443' }),
  'https://panel.example',
)
assert.equal(
  controlInstallUrl({ protocol: 'https:', hostname: 'panel.example', port: '' }),
  'https://panel.example',
)
assert.equal(
  controlInstallUrl({ protocol: 'https:', hostname: 'panel.example', port: '8443' }),
  'https://panel.example:8443',
)

console.log('controlInstallUrl checks ok')