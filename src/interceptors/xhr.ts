import type { ConfigManager } from '../core/config.js';
import type { URLRewriter } from '../cdn/url-rewriter.js';
import type { RequestSigner } from '../security/signer.js';
import type { RateLimiter } from '../security/rate-limiter.js';
import type { FingerprintCollector } from '../security/fingerprint.js';

export interface XHRInterceptorDeps {
  config: ConfigManager;
  urlRewriter: URLRewriter;
  signer: RequestSigner | null;
  rateLimiter: RateLimiter | null;
  fingerprint: FingerprintCollector;
  stats: { requestCount: number; blockedCount: number; cdnRewriteCount: number };
}

/**
 * 拦截 XMLHttpRequest.open / setRequestHeader / send，
 * 为不支持 fetch 的旧代码路径提供同等防护。
 */
export function installXHRInterceptor(deps: XHRInterceptorDeps): void {
  if (typeof XMLHttpRequest === 'undefined') return;

  const originalOpen = XMLHttpRequest.prototype.open;
  const originalSend = XMLHttpRequest.prototype.send;
  const originalSetHeader = XMLHttpRequest.prototype.setRequestHeader;

  const xhrMeta = new WeakMap<XMLHttpRequest, { method: string; url: string; headers: Record<string, string> }>();

  XMLHttpRequest.prototype.open = function (method: string, url: string | URL, ...rest: unknown[]) {
    let finalUrl = String(url);
    const rewritten = deps.urlRewriter.rewrite(finalUrl);
    if (rewritten) {
      deps.stats.cdnRewriteCount++;
      finalUrl = rewritten;
    }
    xhrMeta.set(this, { method, url: finalUrl, headers: {} });
    return originalOpen.apply(this, [method, finalUrl, ...rest] as Parameters<typeof originalOpen>);
  };

  XMLHttpRequest.prototype.setRequestHeader = function (name: string, value: string) {
    xhrMeta.get(this)?.headers && (xhrMeta.get(this)!.headers[name] = value);
    return originalSetHeader.apply(this, [name, value]);
  };

  XMLHttpRequest.prototype.send = function (body?: Document | XMLHttpRequestBodyInit | null) {
    const cfg = deps.config.getAll();
    deps.stats.requestCount++;

    if (cfg.enableRateLimit && deps.rateLimiter && !deps.rateLimiter.tryAcquire()) {
      deps.stats.blockedCount++;
      Object.defineProperty(this, 'status', { value: 429 });
      Object.defineProperty(this, 'responseText', { value: '{"error":"Rate limit exceeded"}' });
      this.dispatchEvent(new Event('load'));
      return;
    }

    const meta = xhrMeta.get(this);
    if (meta) {
      const needsProtection = cfg.protectedPathPrefixes?.some((p) => {
        try {
          return new URL(meta.url, location.origin).pathname.startsWith(p);
        } catch {
          return false;
        }
      });

      if (needsProtection) {
        deps.fingerprint.collect().then((fp) => {
          originalSetHeader.call(this, 'X-Shield-Fingerprint', fp);
        });

        if (cfg.enableSigning && deps.signer) {
          deps.signer.sign(meta.method, meta.url, body ? String(body) : undefined).then((signed) => {
            Object.entries(signed).forEach(([k, v]) => originalSetHeader.call(this, k, v));
          });
        }
      }

      if (cfg.accessToken) {
        originalSetHeader.call(this, 'Authorization', `Bearer ${cfg.accessToken}`);
      }
    }

    return originalSend.apply(this, [body]);
  };
}
