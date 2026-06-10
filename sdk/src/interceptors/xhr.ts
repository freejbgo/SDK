import type { ConfigManager } from '../core/config.js';
import type { RequestSigner } from '../security/signer.js';
import type { RateLimiter } from '../security/rate-limiter.js';
import type { FingerprintCollector } from '../security/fingerprint.js';
import type { ThreatEvent } from '../types.js';

export interface XHRInterceptorDeps {
  config: ConfigManager;
  signer: RequestSigner | null;
  rateLimiter: RateLimiter | null;
  fingerprint: FingerprintCollector;
  onThreat: (event: ThreatEvent) => void;
  stats: { requestCount: number; blockedCount: number; threatCount: number };
}

export function installXHRInterceptor(deps: XHRInterceptorDeps): void {
  if (typeof XMLHttpRequest === 'undefined') return;

  const originalOpen = XMLHttpRequest.prototype.open;
  const originalSend = XMLHttpRequest.prototype.send;
  const originalSetHeader = XMLHttpRequest.prototype.setRequestHeader;

  const xhrMeta = new WeakMap<XMLHttpRequest, { method: string; url: string }>();

  XMLHttpRequest.prototype.open = function (method: string, url: string | URL, ...rest: unknown[]) {
    xhrMeta.set(this, { method, url: String(url) });
    return originalOpen.apply(this, [method, url, ...rest] as Parameters<typeof originalOpen>);
  };

  XMLHttpRequest.prototype.send = function (body?: Document | XMLHttpRequestBodyInit | null) {
    const cfg = deps.config.getAll();
    deps.stats.requestCount++;

    if (cfg.enableRateLimit && deps.rateLimiter && !deps.rateLimiter.tryAcquire()) {
      deps.stats.blockedCount++;
      deps.onThreat({
        type: 'rate-limited',
        level: 'medium',
        timestamp: Date.now(),
        detail: {},
      });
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
          originalSetHeader.call(this, 'X-SDK-Shield-Fingerprint', fp);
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
