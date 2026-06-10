import type { CDNConfig } from '../types.js';

const DEFAULTS: Required<Pick<
  CDNConfig,
  | 'autoIntercept'
  | 'autoInterceptXHR'
  | 'enableSigning'
  | 'enableRateLimit'
  | 'maxRequestsPerSecond'
  | 'cdnPathPrefixes'
  | 'protectedPathPrefixes'
  | 'debug'
>> = {
  autoIntercept: true,
  autoInterceptXHR: true,
  enableSigning: true,
  enableRateLimit: true,
  maxRequestsPerSecond: 50,
  cdnPathPrefixes: ['/static/', '/assets/', '/images/', '/js/', '/css/'],
  protectedPathPrefixes: ['/api/'],
  debug: false,
};

export class ConfigManager {
  private config: CDNConfig;

  constructor(config: CDNConfig) {
    this.validate(config);
    this.config = { ...DEFAULTS, ...config };
  }

  get<K extends keyof CDNConfig>(key: K): CDNConfig[K] {
    return this.config[key];
  }

  getAll(): Readonly<CDNConfig> {
    return this.config;
  }

  update(partial: Partial<CDNConfig>): void {
    this.config = { ...this.config, ...partial };
  }

  private validate(config: CDNConfig): void {
    if (!config.appId) throw new Error('[CDN SDK] appId is required');
    if (!config.cdnDomain) throw new Error('[CDN SDK] cdnDomain is required');
    if (!config.secretKey && !config.accessToken) {
      throw new Error('[CDN SDK] secretKey or accessToken is required');
    }
  }
}
