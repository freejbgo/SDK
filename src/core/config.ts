import type { SDKConfig } from '../types.js';

const DEFAULTS: Required<Pick<
  SDKConfig,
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
  private config: SDKConfig;

  constructor(config: SDKConfig) {
    this.validate(config);
    this.config = { ...DEFAULTS, ...config };
  }

  get<K extends keyof SDKConfig>(key: K): SDKConfig[K] {
    return this.config[key];
  }

  getAll(): Readonly<SDKConfig> {
    return this.config;
  }

  update(partial: Partial<SDKConfig>): void {
    this.config = { ...this.config, ...partial };
  }

  private validate(config: SDKConfig): void {
    if (!config.appId) throw new Error('[SDK] appId is required');
    if (!config.cdnDomain) throw new Error('[SDK] cdnDomain is required');
    if (!config.secretKey && !config.accessToken) {
      throw new Error('[SDK] secretKey or accessToken is required');
    }
  }
}
