import type { ConfigManager } from '../core/config.js';
import type { EventBus } from '../core/events.js';
import type { URLRewriter } from '../cdn/url-rewriter.js';
import type { RequestSigner } from '../security/signer.js';
import type { RateLimiter } from '../security/rate-limiter.js';
import type { ChallengeHandler } from '../security/challenge.js';
import type { FingerprintCollector } from '../security/fingerprint.js';

export interface InterceptorDeps {
  config: ConfigManager;
  events: EventBus;
  urlRewriter: URLRewriter;
  signer: RequestSigner | null;
  rateLimiter: RateLimiter | null;
  challengeHandler: ChallengeHandler;
  fingerprint: FingerprintCollector;
  stats: { requestCount: number; blockedCount: number; cdnRewriteCount: number };
}

type FetchFn = typeof globalThis.fetch;

/**
 * 包装全局 fetch，自动注入 CDN 重写、签名、限流和指纹头。
 */
export function createFetchInterceptor(
  originalFetch: FetchFn,
  deps: InterceptorDeps,
): FetchFn {
  return async function shieldFetch(
    input: RequestInfo | URL,
    init?: RequestInit,
  ): Promise<Response> {
    const cfg = deps.config.getAll();
    deps.stats.requestCount++;

    // 客户端限流
    if (cfg.enableRateLimit && deps.rateLimiter && !deps.rateLimiter.tryAcquire()) {
      deps.stats.blockedCount++;
      deps.events.emitSecurity({
        type: 'rate-limited',
        timestamp: Date.now(),
        detail: { url: String(input) },
      });
      cfg.onSecurityEvent?.({
        type: 'rate-limited',
        timestamp: Date.now(),
        detail: { url: String(input) },
      });
      return new Response(JSON.stringify({ error: 'Rate limit exceeded' }), {
        status: 429,
        headers: { 'Content-Type': 'application/json' },
      });
    }

    let url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
    const method = init?.method ?? (input instanceof Request ? input.method : 'GET');

    // CDN URL 重写
    const rewritten = deps.urlRewriter.rewrite(url);
    if (rewritten) {
      deps.stats.cdnRewriteCount++;
      deps.events.emitSecurity({
        type: 'cdn-rewrite',
        timestamp: Date.now(),
        detail: { original: url, rewritten },
      });
      url = rewritten;
    }

    // 构建请求头
    const headers = new Headers(init?.headers ?? (input instanceof Request ? input.headers : undefined));

    // 防护 API 路径：注入签名和指纹
    const needsProtection = cfg.protectedPathPrefixes?.some((p) => {
      try {
        return new URL(url, location.origin).pathname.startsWith(p);
      } catch {
        return false;
      }
    });

    if (needsProtection) {
      const fingerprint = await deps.fingerprint.collect();
      headers.set('X-Shield-Fingerprint', fingerprint);

      if (cfg.enableSigning && deps.signer) {
        const body = init?.body ? String(init.body) : undefined;
        const signed = await deps.signer.sign(method, url, body);
        Object.entries(signed).forEach(([k, v]) => headers.set(k, v));
        deps.events.emitSecurity({
          type: 'signed',
          timestamp: Date.now(),
          detail: { url, method },
        });
      }
    }

    if (cfg.accessToken) {
      headers.set('Authorization', `Bearer ${cfg.accessToken}`);
    }

    const finalInit: RequestInit = { ...init, headers };
    const finalInput = input instanceof Request ? new Request(url, finalInit) : url;

    let response = await originalFetch(finalInput, input instanceof Request ? undefined : finalInit);

    // 挑战验证处理
    if (response.status === 403 && response.headers.has('X-Shield-Challenge-Id')) {
      const token = await deps.challengeHandler.handle(response, cfg.onChallenge);
      if (token) {
        headers.set('X-Shield-Challenge-Token', token);
        const retryInit = { ...finalInit, headers };
        response = await originalFetch(
          input instanceof Request ? new Request(url, retryInit) : url,
          input instanceof Request ? undefined : retryInit,
        );
      }
    }

    if (cfg.debug) {
      console.debug('[ShieldCDN]', method, url, response.status);
    }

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
