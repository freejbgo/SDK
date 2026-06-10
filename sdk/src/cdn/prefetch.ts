/** CDN 连接优化 — preconnect / prefetch */
export class PrefetchManager {
  private done = new Set<string>();

  preconnect(domain: string): void {
    if (typeof document === 'undefined' || this.done.has(`pc:${domain}`)) return;
    const link = document.createElement('link');
    link.rel = 'preconnect';
    link.href = domain;
    link.crossOrigin = 'anonymous';
    document.head.appendChild(link);
    this.done.add(`pc:${domain}`);
  }

  prefetch(url: string): void {
    if (typeof document === 'undefined' || this.done.has(url)) return;
    const link = document.createElement('link');
    link.rel = 'prefetch';
    link.href = url;
    link.as = /\.(js|mjs)$/i.test(url) ? 'script' : /\.css$/i.test(url) ? 'style' : 'fetch';
    document.head.appendChild(link);
    this.done.add(url);
  }

  prefetchBatch(urls: string[]): void {
    urls.forEach((u) => this.prefetch(u));
  }
}
