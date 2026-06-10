/**
 * CDN URL 重写 — 将静态资源路由到 CDN 边缘（第三方或自建）。
 */
export class URLRewriter {
  constructor(
    private cdnDomain: string,
    private pathPrefixes: string[],
  ) {}

  rewrite(url: string): string | null {
    try {
      const base = typeof location !== 'undefined' ? location.origin : 'http://localhost';
      const parsed = new URL(url, base);

      if (this.isAlreadyCDN(parsed)) return null;

      const shouldRewrite = this.pathPrefixes.some((p) => parsed.pathname.startsWith(p));
      if (!shouldRewrite) return null;

      const cdnBase = new URL(this.cdnDomain);
      parsed.hostname = cdnBase.hostname;
      parsed.protocol = cdnBase.protocol;
      if (cdnBase.port) parsed.port = cdnBase.port;

      return parsed.toString();
    } catch {
      return null;
    }
  }

  rewriteBatch(urls: string[]): Map<string, string> {
    const result = new Map<string, string>();
    for (const url of urls) {
      const rewritten = this.rewrite(url);
      if (rewritten) result.set(url, rewritten);
    }
    return result;
  }

  private isAlreadyCDN(parsed: URL): boolean {
    try {
      return parsed.hostname === new URL(this.cdnDomain).hostname;
    } catch {
      return false;
    }
  }
}
