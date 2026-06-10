import { ConfigManager } from './config.js';
import { EventBus } from './events.js';
import { URLRewriter } from '../cdn/url-rewriter.js';
import { PrefetchManager } from '../cdn/prefetch.js';
import { RequestSigner } from '../security/signer.js';
import { RateLimiter } from '../security/rate-limiter.js';
import { ChallengeHandler } from '../security/challenge.js';
import { FingerprintCollector } from '../security/fingerprint.js';
import { installFetchInterceptor, uninstallFetchInterceptor } from '../interceptors/fetch.js';
import { installXHRInterceptor } from '../interceptors/xhr.js';
import type { ShieldCDNConfig, SDKStatus } from '../types.js';

/**
 * ShieldCDN SDK 主客户端。
 *
 * 用法：
 * ```ts
 * const sdk = new ShieldCDN({
 *   appId: 'your-app-id',
 *   accessToken: 'your-token',
 *   cdnDomain: 'https://cdn.example.com',
 * });
 * sdk.init();
 * ```
 */
export class ShieldCDN {
  private config: ConfigManager;
  private events = new EventBus();
  private urlRewriter: URLRewriter;
  private prefetchManager = new PrefetchManager();
  private signer: RequestSigner | null = null;
  private rateLimiter: RateLimiter | null = null;
  private challengeHandler = new ChallengeHandler();
  private fingerprint = new FingerprintCollector();
  private initialized = false;

  private stats = {
    requestCount: 0,
    blockedCount: 0,
    cdnRewriteCount: 0,
  };

  constructor(config: ShieldCDNConfig) {
    this.config = new ConfigManager(config);
    const cfg = this.config.getAll();

    this.urlRewriter = new URLRewriter(cfg.cdnDomain, cfg.cdnPathPrefixes ?? []);

    if (cfg.secretKey) {
      this.signer = new RequestSigner(cfg.appId, cfg.secretKey);
    } else if (cfg.accessToken) {
      this.signer = new RequestSigner(cfg.appId, cfg.accessToken);
    }

    if (cfg.enableRateLimit) {
      this.rateLimiter = new RateLimiter(
        cfg.maxRequestsPerSecond ?? 50,
        cfg.maxRequestsPerSecond ?? 50,
      );
    }
  }

  /** 初始化 SDK：安装拦截器、预连接 CDN 节点 */
  init(): this {
    if (this.initialized) return this;
    const cfg = this.config.getAll();

    const deps = {
      config: this.config,
      events: this.events,
      urlRewriter: this.urlRewriter,
      signer: this.signer,
      rateLimiter: this.rateLimiter,
      challengeHandler: this.challengeHandler,
      fingerprint: this.fingerprint,
      stats: this.stats,
    };

    if (cfg.autoIntercept) installFetchInterceptor(deps);
    if (cfg.autoInterceptXHR) installXHRInterceptor(deps);

    this.prefetchManager.preconnect(cfg.cdnDomain);
    if (cfg.apiGateway) this.prefetchManager.preconnect(cfg.apiGateway);

    this.initialized = true;

    if (cfg.debug) {
      console.info('[ShieldCDN] initialized', { appId: cfg.appId, cdnDomain: cfg.cdnDomain });
    }

    return this;
  }

  /** 销毁 SDK，恢复原始 fetch */
  destroy(): void {
    uninstallFetchInterceptor();
    this.initialized = false;
  }

  /** 手动重写单个 URL 到 CDN */
  cdnUrl(url: string): string {
    return this.urlRewriter.rewrite(url) ?? url;
  }

  /** 批量重写 URL */
  cdnUrls(urls: string[]): Record<string, string> {
    const map = this.urlRewriter.rewriteBatch(urls);
    const result: Record<string, string> = {};
    for (const url of urls) {
      result[url] = map.get(url) ?? url;
    }
    return result;
  }

  /** 预取资源 */
  prefetch(urls: string | string[]): void {
    const list = Array.isArray(urls) ? urls : [urls];
    this.prefetchManager.prefetchBatch(list.map((u) => this.cdnUrl(u)));
  }

  /** 手动发起受保护的请求 */
  async request(url: string, init?: RequestInit): Promise<Response> {
    return fetch(url, init);
  }

  /** 获取设备指纹 */
  async getFingerprint(): Promise<string> {
    return this.fingerprint.collect();
  }

  /** 监听 SDK 事件 */
  on(event: string, handler: (data: unknown) => void): () => void {
    return this.events.on(event, handler);
  }

  /** 更新配置 */
  updateConfig(partial: Partial<ShieldCDNConfig>): void {
    this.config.update(partial);
  }

  /** 获取运行状态 */
  getStatus(): SDKStatus {
    const cfg = this.config.getAll();
    return {
      initialized: this.initialized,
      appId: cfg.appId,
      cdnDomain: cfg.cdnDomain,
      interceptActive: this.initialized,
      requestCount: this.stats.requestCount,
      blockedCount: this.stats.blockedCount,
      cdnRewriteCount: this.stats.cdnRewriteCount,
    };
  }
}
