import type { ConfigManager } from '../core/config.js';
import type { EventBus } from '../core/events.js';
import type { RequestSigner } from '../security/signer.js';
import type { RateLimiter } from '../security/rate-limiter.js';
import type { ChallengeHandler } from '../security/challenge.js';
import type { FingerprintCollector } from '../security/fingerprint.js';
import type { DataEncryption } from '../security/encryption.js';
import type { ThreatEvent } from '../types.js';

export interface InterceptorDeps {
  config: ConfigManager;
  events: EventBus;
  signer: RequestSigner | null;
  rateLimiter: RateLimiter | null;
  challengeHandler: ChallengeHandler;
  fingerprint: FingerprintCollector;
  encryption: DataEncryption;
  onThreat: (event: ThreatEvent) => void;
  stats: { requestCount: number; blockedCount: number; threatCount: number };
}

type FetchFn = typeof globalThis.fetch;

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

    if (cfg.enableRateLimit && deps.rateLimiter && !deps.rateLimiter.tryAcquire()) {
      deps.stats.blockedCount++;
      const event: ThreatEvent = {
        type: 'rate-limited',
        level: 'medium',
        timestamp: Date.now(),
        detail: { url: String(input) },
      };
      deps.onThreat(event);
      return new Response(JSON.stringify({ error: 'Rate limit exceeded' }), {
        status: 429,
        headers: { 'Content-Type': 'application/json' },
      });
    }

    let url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
    const method = init?.method ?? (input instanceof Request ? input.method : 'GET');

    const headers = new Headers(init?.headers ?? (input instanceof Request ? input.headers : undefined));

    const needsProtection = cfg.protectedPathPrefixes?.some((p) => {
      try {
        return new URL(url, typeof location !== 'undefined' ? location.origin : 'http://localhost').pathname.startsWith(p);
      } catch {
        return false;
      }
    });

    if (needsProtection) {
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

    if (cfg.accessToken) {
      headers.set('Authorization', `Bearer ${cfg.accessToken}`);
    }

    const finalInit: RequestInit = { ...init, headers };
    const finalInput = input instanceof Request ? new Request(url, finalInit) : url;

    let response = await originalFetch(finalInput, input instanceof Request ? undefined : finalInit);

    if (response.status === 403 && response.headers.has('X-SDK-Shield-Challenge-Id')) {
      const token = await deps.challengeHandler.handle(response, cfg.onChallenge);
      if (token) {
        headers.set('X-SDK-Shield-Challenge-Token', token);
        const retryInit = { ...finalInit, headers };
        response = await originalFetch(
          input instanceof Request ? new Request(url, retryInit) : url,
          input instanceof Request ? undefined : retryInit,
        );
      }
    }

    if (cfg.debug) {
      console.debug('[SDK盾]', method, url, response.status);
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
