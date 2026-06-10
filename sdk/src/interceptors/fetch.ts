import type { ConfigManager } from '../core/config.js';
import type { EventBus } from '../core/events.js';
import type { URLRewriter } from '../cdn/url-rewriter.js';
import type { RequestSigner } from '../security/signer.js';
import type { RateLimiter } from '../security/rate-limiter.js';
import type { ChallengeHandler } from '../security/challenge.js';
import type { FingerprintCollector } from '../security/fingerprint.js';
import type { DataEncryption } from '../security/encryption.js';
import type { ThreatEvent } from '../types.js';

export interface InterceptorDeps {
  config: ConfigManager;
  events: EventBus;
  urlRewriter: URLRewriter | null;
  signer: RequestSigner | null;
  rateLimiter: RateLimiter | null;
  challengeHandler: ChallengeHandler;
  fingerprint: FingerprintCollector;
  encryption: DataEncryption;
  onThreat: (event: ThreatEvent) => void;
  stats: { requestCount: number; blockedCount: number; threatCount: number; cdnRewriteCount: number };
}

type FetchFn = typeof globalThis.fetch;

function resolveBase(): string {
  return typeof location !== 'undefined' ? location.origin : 'http://localhost';
}

export function createFetchInterceptor(originalFetch: FetchFn, deps: InterceptorDeps): FetchFn {
  return async function shieldFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
    const cfg = deps.config.getAll();
    deps.stats.requestCount++;

    if (cfg.enableRateLimit && deps.rateLimiter && !deps.rateLimiter.tryAcquire()) {
      deps.stats.blockedCount++;
      deps.onThreat({ type: 'rate-limited', level: 'medium', timestamp: Date.now(), detail: { url: String(input) } });
      return new Response(JSON.stringify({ error: 'Rate limit exceeded' }), { status: 429, headers: { 'Content-Type': 'application/json' } });
    }

    let url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
    const method = init?.method ?? (input instanceof Request ? input.method : 'GET');
    const headers = new Headers(init?.headers ?? (input instanceof Request ? input.headers : undefined));

    // CDN 加速：静态资源 URL 重写
    if (cfg.enableCDN && deps.urlRewriter) {
      const rewritten = deps.urlRewriter.rewrite(url);
      if (rewritten) {
        deps.stats.cdnRewriteCount++;
        deps.onThreat({ type: 'cdn-rewrite', level: 'low', timestamp: Date.now(), detail: { original: url, rewritten } });
        url = rewritten;
      }
    }

    const parsed = new URL(url, resolveBase());
    const isApi = cfg.protectedPathPrefixes?.some((p) => parsed.pathname.startsWith(p));

    // API 请求路由到防护网关
    if (isApi && cfg.apiGateway) {
      const gw = new URL(cfg.apiGateway);
      parsed.protocol = gw.protocol;
      parsed.hostname = gw.hostname;
      if (gw.port) parsed.port = gw.port;
      url = parsed.toString();
    }

    if (isApi) {
      const fp = await deps.fingerprint.collect();
      headers.set('X-SDK-Shield-Fingerprint', fp);

      if (cfg.enableSigning && deps.signer) {
        let body = init?.body ? String(init.body) : undefined;
        if (cfg.enableEncryption && body) {
          body = await deps.encryption.encrypt(body);
          headers.set('X-SDK-Shield-Encrypted', '1');
        }
        const signed = await deps.signer.sign(method, url, body);
        Object.entries(signed).forEach(([k, v]) => headers.set(k, v));
      }
    }

    if (cfg.accessToken) headers.set('Authorization', `Bearer ${cfg.accessToken}`);

    const finalInit: RequestInit = { ...init, headers };
    const finalInput = input instanceof Request ? new Request(url, finalInit) : url;

    let response = await originalFetch(finalInput, input instanceof Request ? undefined : finalInit);

    if (response.status === 403 && response.headers.has('X-SDK-Shield-Challenge-Id')) {
      const token = await deps.challengeHandler.handle(response, cfg.onChallenge);
      if (token) {
        headers.set('X-SDK-Shield-Challenge-Token', token);
        response = await originalFetch(
          input instanceof Request ? new Request(url, { ...finalInit, headers }) : url,
          input instanceof Request ? undefined : { ...finalInit, headers },
        );
      }
    }

    if (cfg.debug) console.debug('[SDK盾]', method, url, response.status);
    return response;
  };
}

let originalFetch: FetchFn | null = null;

export function installFetchInterceptor(deps: InterceptorDeps): void {
  if (originalFetch) return;
  originalFetch = globalThis.fetch.bind(globalThis);
  globalThis.fetch = createFetchInterceptor(originalFetch, deps);
}

export function uninstallFetchInterceptor(): void {
  if (originalFetch) {
    globalThis.fetch = originalFetch;
    originalFetch = null;
  }
}
