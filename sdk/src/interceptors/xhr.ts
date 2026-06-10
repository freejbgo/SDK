import type { ConfigManager } from '../core/config.js';
import type { URLRewriter } from '../cdn/url-rewriter.js';
import type { RequestSigner } from '../security/signer.js';
import type { RateLimiter } from '../security/rate-limiter.js';
import type { FingerprintCollector } from '../security/fingerprint.js';
import type { ThreatEvent } from '../types.js';

export interface XHRInterceptorDeps {
  config: ConfigManager;
  urlRewriter: URLRewriter | null;
  signer: RequestSigner | null;
  rateLimiter: RateLimiter | null;
  fingerprint: FingerprintCollector;
  onThreat: (event: ThreatEvent) => void;
  stats: { requestCount: number; blockedCount: number; threatCount: number; cdnRewriteCount: number };
}

export function installXHRInterceptor(deps: XHRInterceptorDeps): void {
  if (typeof XMLHttpRequest === 'undefined') return;

  const originalOpen = XMLHttpRequest.prototype.open;
  const originalSend = XMLHttpRequest.prototype.send;
  const originalSetHeader = XMLHttpRequest.prototype.setRequestHeader;

  const xhrMeta = new WeakMap<XMLHttpRequest, { method: string; url: string }>();

  XMLHttpRequest.prototype.open = function (method: string, url: string | URL, ...rest: unknown[]) {
    let finalUrl = String(url);
    const cfg = deps.config.getAll();

    if (cfg.enableCDN && deps.urlRewriter) {
      const rewritten = deps.urlRewriter.rewrite(finalUrl);
      if (rewritten) {
        deps.stats.cdnRewriteCount++;
        finalUrl = rewritten;
      }
    }

    if (cfg.apiGateway && cfg.protectedPathPrefixes?.some((p) => {
      try { return new URL(finalUrl, location.origin).pathname.startsWith(p); } catch { return false; }
    })) {
      const parsed = new URL(finalUrl, location.origin);
      const gw = new URL(cfg.apiGateway);
      parsed.protocol = gw.protocol;
      parsed.hostname = gw.hostname;
      if (gw.port) parsed.port = gw.port;
      finalUrl = parsed.toString();
    }

    xhrMeta.set(this, { method, url: finalUrl });
    return originalOpen.apply(this, [method, finalUrl, ...rest] as Parameters<typeof originalOpen>);
  };

  XMLHttpRequest.prototype.send = function (body?: Document | XMLHttpRequestBodyInit | null) {
    const cfg = deps.config.getAll();
    deps.stats.requestCount++;

    if (cfg.enableRateLimit && deps.rateLimiter && !deps.rateLimiter.tryAcquire()) {
      deps.stats.blockedCount++;
      deps.onThreat({ type: 'rate-limited', level: 'medium', timestamp: Date.now(), detail: {} });
      Object.defineProperty(this, 'status', { value: 429 });
      this.dispatchEvent(new Event('load'));
      return;
    }

    const meta = xhrMeta.get(this);
    if (meta) {
      const isApi = cfg.protectedPathPrefixes?.some((p) => {
        try { return new URL(meta.url, location.origin).pathname.startsWith(p); } catch { return false; }
      });

      if (isApi) {
        deps.fingerprint.collect().then((fp) => originalSetHeader.call(this, 'X-SDK-Shield-Fingerprint', fp));
        if (cfg.enableSigning && deps.signer) {
          deps.signer.sign(meta.method, meta.url, body ? String(body) : undefined).then((signed) => {
            Object.entries(signed).forEach(([k, v]) => originalSetHeader.call(this, k, v));
          });
        }
      }
      if (cfg.accessToken) originalSetHeader.call(this, 'Authorization', `Bearer ${cfg.accessToken}`);
    }

    return originalSend.apply(this, [body]);
  };
}
