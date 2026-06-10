/**
 * 资源预取器 — 利用 `<link rel="prefetch">` 和 `<link rel="preconnect">`
 * 提前建立连接并缓存关键资源。
 */
export class PrefetchManager {
  private prefetched = new Set<string>();

  preconnect(domain: string): void {
    if (typeof document === 'undefined') return;
    if (this.prefetched.has(`preconnect:${domain}`)) return;

    const link = document.createElement('link');
    link.rel = 'preconnect';
    link.href = domain;
    link.crossOrigin = 'anonymous';
    document.head.appendChild(link);
    this.prefetched.add(`preconnect:${domain}`);
  }

  prefetch(url: string): void {
    if (typeof document === 'undefined') return;
    if (this.prefetched.has(url)) return;

    const link = document.createElement('link');
    link.rel = 'prefetch';
    link.href = url;
    link.as = this.guessType(url);
    document.head.appendChild(link);
    this.prefetched.add(url);
  }

  prefetchBatch(urls: string[]): void {
    urls.forEach((url) => this.prefetch(url));
  }

  private guessType(url: string): string {
    if (/\.(js|mjs)$/i.test(url)) return 'script';
    if (/\.css$/i.test(url)) return 'style';
    if (/\.(png|jpg|jpeg|gif|webp|svg|ico)$/i.test(url)) return 'image';
    if (/\.(woff2?|ttf|eot)$/i.test(url)) return 'font';
    return 'fetch';
  }
}
