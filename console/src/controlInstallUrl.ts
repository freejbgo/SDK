/** URL nodes use for --control-url; always https even when the panel is on HTTP :80. */
export function controlInstallUrl(parts: {
  hostname: string
  port: string
  protocol: string
}): string {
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