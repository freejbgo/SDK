/**
 * CDN URL 重写器 — 将静态资源请求自动路由到 CDN 边缘节点，
 * 实现就近加速分发。
 */
export class URLRewriter {
  constructor(
    private cdnDomain: string,
    private pathPrefixes: string[],
  ) {}

  rewrite(url: string): string | null {
    try {
      const parsed = new URL(url, typeof location !== 'undefined' ? location.origin : undefined);

      if (this.isAlreadyCDN(parsed)) return null;

      const shouldRewrite = this.pathPrefixes.some((prefix) =>
        parsed.pathname.startsWith(prefix),
      );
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
      const cdnHost = new URL(this.cdnDomain).hostname;
      return parsed.hostname === cdnHost;
    } catch {
      return false;
    }
  }
}
