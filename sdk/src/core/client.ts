import { ConfigManager } from './config.js';
import { EventBus } from './events.js';
import { URLRewriter } from '../cdn/url-rewriter.js';
import { PrefetchManager } from '../cdn/prefetch.js';
import { RequestSigner } from '../security/signer.js';
import { RateLimiter } from '../security/rate-limiter.js';
import { ChallengeHandler } from '../security/challenge.js';
import { FingerprintCollector } from '../security/fingerprint.js';
import { DataEncryption } from '../security/encryption.js';
import { AntiDebug } from '../security/anti-debug.js';
import { ThreatReporter } from '../security/reporter.js';
import { installFetchInterceptor, uninstallFetchInterceptor } from '../interceptors/fetch.js';
import { installXHRInterceptor } from '../interceptors/xhr.js';
import type { SDKShieldConfig, SDKShieldStatus, ThreatEvent, RemoteConfig, CDNMode } from '../types.js';

export class SDKShield {
  private config: ConfigManager;
  private events = new EventBus();
  private urlRewriter: URLRewriter | null = null;
  private prefetchManager = new PrefetchManager();
  private signer: RequestSigner | null = null;
  private rateLimiter: RateLimiter | null = null;
  private challengeHandler = new ChallengeHandler();
  private fingerprint = new FingerprintCollector();
  private encryption = new DataEncryption();
  private antiDebug = new AntiDebug();
  private reporter: ThreatReporter;
  private initialized = false;
  private cdnMode: CDNMode = 'none';

  private stats = {
    requestCount: 0,
    blockedCount: 0,
    threatCount: 0,
    cdnRewriteCount: 0,
  };

  constructor(config: SDKShieldConfig) {
    this.config = new ConfigManager(config);
    const cfg = this.config.getAll();

    const secret = cfg.secretKey ?? cfg.accessToken!;
    this.signer = new RequestSigner(cfg.appKey, secret);
    this.reporter = new ThreatReporter(cfg.serverUrl, cfg.appKey, cfg.accessToken);

    if (cfg.cdnDomain) {
      this.urlRewriter = new URLRewriter(cfg.cdnDomain, cfg.cdnPathPrefixes ?? []);
    }

    if (cfg.enableRateLimit) {
      this.rateLimiter = new RateLimiter(
        cfg.maxRequestsPerSecond ?? 50,
        cfg.maxRequestsPerSecond ?? 50,
      );
    }
  }

  async init(): Promise<this> {
    if (this.initialized) return this;
    const cfg = this.config.getAll();

    await this.fetchRemoteConfig();
    this.setupCDN();

    if (cfg.enableEncryption) {
      await this.encryption.init(cfg.secretKey ?? cfg.accessToken!);
    }

    const deps = {
      config: this.config,
      events: this.events,
      urlRewriter: this.urlRewriter,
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
      console.info('[SDK盾] initialized', {
        appKey: cfg.appKey,
        cdnDomain: cfg.cdnDomain,
        apiGateway: cfg.apiGateway,
        cdnMode: this.cdnMode,
      });
    }

    return this;
  }

  private setupCDN(): void {
    const cfg = this.config.getAll();
    if (cfg.enableCDN && cfg.cdnDomain) {
      this.urlRewriter = new URLRewriter(cfg.cdnDomain, cfg.cdnPathPrefixes ?? []);
      this.prefetchManager.preconnect(cfg.cdnDomain);
    }
    if (cfg.apiGateway) {
      this.prefetchManager.preconnect(cfg.apiGateway);
    }
  }

  private async fetchRemoteConfig(): Promise<void> {
    const cfg = this.config.getAll();
    try {
      const res = await fetch(`${cfg.serverUrl}/api/config/${cfg.appKey}`);
      if (!res.ok) return;
      const remote: RemoteConfig = await res.json();
      this.cdnMode = remote.cdn?.mode ?? 'none';
      this.config.update({
        enableSigning: remote.enableSigning,
        enableEncryption: remote.enableEncryption,
        enableAntiDebug: remote.enableAntiDebug,
        enableIntegrityCheck: remote.enableIntegrityCheck,
        enableRateLimit: remote.enableRateLimit,
        enableCDN: remote.enableCDN,
        maxRequestsPerSecond: remote.maxRequestsPerSecond,
        protectedPathPrefixes: remote.protectedPathPrefixes,
        cdnPathPrefixes: remote.cdnPathPrefixes,
        cdnDomain: remote.cdn?.cdnDomain || cfg.cdnDomain,
        apiGateway: remote.cdn?.apiGateway || cfg.apiGateway,
      });
    } catch {
      // 使用本地配置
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

  cdnUrl(url: string): string {
    return this.urlRewriter?.rewrite(url) ?? url;
  }

  prefetch(urls: string | string[]): void {
    const list = Array.isArray(urls) ? urls : [urls];
    this.prefetchManager.prefetchBatch(list.map((u) => this.cdnUrl(u)));
  }

  async encrypt(data: string): Promise<string> {
    return this.encryption.encrypt(data);
  }

  async decrypt(data: string): Promise<string> {
    return this.encryption.decrypt(data);
  }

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
    this.setupCDN();
  }

  getStatus(): SDKShieldStatus {
    const cfg = this.config.getAll();
    return {
      initialized: this.initialized,
      appKey: cfg.appKey,
      platform: cfg.platform ?? 'web',
      cdnMode: this.cdnMode,
      cdnDomain: cfg.cdnDomain ?? '',
      apiGateway: cfg.apiGateway ?? '',
      interceptActive: this.initialized,
      requestCount: this.stats.requestCount,
      blockedCount: this.stats.blockedCount,
      threatCount: this.stats.threatCount,
      cdnRewriteCount: this.stats.cdnRewriteCount,
      antiDebugActive: cfg.enableAntiDebug ?? false,
    };
  }
}
