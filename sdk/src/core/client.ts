import { ConfigManager } from './config.js';
import { EventBus } from './events.js';
import { RequestSigner } from '../security/signer.js';
import { RateLimiter } from '../security/rate-limiter.js';
import { ChallengeHandler } from '../security/challenge.js';
import { FingerprintCollector } from '../security/fingerprint.js';
import { DataEncryption } from '../security/encryption.js';
import { AntiDebug } from '../security/anti-debug.js';
import { ThreatReporter } from '../security/reporter.js';
import { installFetchInterceptor, uninstallFetchInterceptor } from '../interceptors/fetch.js';
import { installXHRInterceptor } from '../interceptors/xhr.js';
import type { SDKShieldConfig, SDKShieldStatus, ThreatEvent, RemoteConfig } from '../types.js';

/**
 * SDK盾 主客户端 — 应用嵌入式安全防护。
 *
 * ```ts
 * const shield = new SDKShield({
 *   appKey: 'your-app-key',
 *   accessToken: 'your-token',
 *   serverUrl: 'https://console.example.com',
 * });
 * shield.init();
 * ```
 */
export class SDKShield {
  private config: ConfigManager;
  private events = new EventBus();
  private signer: RequestSigner | null = null;
  private rateLimiter: RateLimiter | null = null;
  private challengeHandler = new ChallengeHandler();
  private fingerprint = new FingerprintCollector();
  private encryption = new DataEncryption();
  private antiDebug = new AntiDebug();
  private reporter: ThreatReporter;
  private initialized = false;

  private stats = {
    requestCount: 0,
    blockedCount: 0,
    threatCount: 0,
  };

  constructor(config: SDKShieldConfig) {
    this.config = new ConfigManager(config);
    const cfg = this.config.getAll();

    const secret = cfg.secretKey ?? cfg.accessToken!;
    this.signer = new RequestSigner(cfg.appKey, secret);
    this.reporter = new ThreatReporter(cfg.serverUrl, cfg.appKey, cfg.accessToken);

    if (cfg.enableRateLimit) {
      this.rateLimiter = new RateLimiter(
        cfg.maxRequestsPerSecond ?? 50,
        cfg.maxRequestsPerSecond ?? 50,
      );
    }
  }

  /** 初始化 SDK盾：拉取远程配置、安装拦截器、启动防护 */
  async init(): Promise<this> {
    if (this.initialized) return this;
    const cfg = this.config.getAll();

    await this.fetchRemoteConfig();

    if (cfg.enableEncryption) {
      await this.encryption.init(cfg.secretKey ?? cfg.accessToken!);
    }

    const deps = {
      config: this.config,
      events: this.events,
      signer: this.signer,
      rateLimiter: this.rateLimiter,
      challengeHandler: this.challengeHandler,
      fingerprint: this.fingerprint,
      encryption: this.encryption,
      onThreat: (e: ThreatEvent) => this.handleThreat(e),
      stats: this.stats,
    };

    if (cfg.autoIntercept) installFetchInterceptor(deps);
    if (cfg.autoInterceptXHR) installXHRInterceptor(deps);

    if (cfg.enableAntiDebug) {
      this.antiDebug.start((e) => this.handleThreat(e));
    }

    this.initialized = true;

    if (cfg.debug) {
      console.info('[SDK盾] initialized', { appKey: cfg.appKey, platform: cfg.platform });
    }

    return this;
  }

  private async fetchRemoteConfig(): Promise<void> {
    const cfg = this.config.getAll();
    try {
      const res = await fetch(`${cfg.serverUrl}/api/config/${cfg.appKey}`);
      if (!res.ok) return;
      const remote: RemoteConfig = await res.json();
      this.config.update(remote);
    } catch {
      // 使用本地默认配置
    }
  }

  private handleThreat(event: ThreatEvent): void {
    this.stats.threatCount++;
    const cfg = this.config.getAll();
    cfg.onThreat?.(event);
    this.events.emitSecurity(event);
    this.fingerprint.collect().then((fp) => this.reporter.report(event, fp));
  }

  destroy(): void {
    uninstallFetchInterceptor();
    this.antiDebug.stop();
    this.initialized = false;
  }

  /** 加密敏感数据 */
  async encrypt(data: string): Promise<string> {
    return this.encryption.encrypt(data);
  }

  /** 解密数据 */
  async decrypt(data: string): Promise<string> {
    return this.encryption.decrypt(data);
  }

  /** 发起受保护请求 */
  async request(url: string, init?: RequestInit): Promise<Response> {
    return fetch(url, init);
  }

  async getFingerprint(): Promise<string> {
    return this.fingerprint.collect();
  }

  on(event: string, handler: (data: unknown) => void): () => void {
    return this.events.on(event, handler);
  }

  updateConfig(partial: Partial<SDKShieldConfig>): void {
    this.config.update(partial);
  }

  getStatus(): SDKShieldStatus {
    const cfg = this.config.getAll();
    return {
      initialized: this.initialized,
      appKey: cfg.appKey,
      platform: cfg.platform ?? 'web',
      interceptActive: this.initialized,
      requestCount: this.stats.requestCount,
      blockedCount: this.stats.blockedCount,
      threatCount: this.stats.threatCount,
      antiDebugActive: cfg.enableAntiDebug ?? false,
    };
  }
}
