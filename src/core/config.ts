import type { ShieldCDNConfig } from '../types.js';

const DEFAULTS: Required<Pick<
  ShieldCDNConfig,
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
  private config: ShieldCDNConfig;

  constructor(config: ShieldCDNConfig) {
    this.validate(config);
    this.config = { ...DEFAULTS, ...config };
  }

  get<K extends keyof ShieldCDNConfig>(key: K): ShieldCDNConfig[K] {
    return this.config[key];
  }

  getAll(): Readonly<ShieldCDNConfig> {
    return this.config;
  }

  update(partial: Partial<ShieldCDNConfig>): void {
    this.config = { ...this.config, ...partial };
  }

  private validate(config: ShieldCDNConfig): void {
    if (!config.appId) throw new Error('[ShieldCDN] appId is required');
    if (!config.cdnDomain) throw new Error('[ShieldCDN] cdnDomain is required');
    if (!config.secretKey && !config.accessToken) {
      throw new Error('[ShieldCDN] secretKey or accessToken is required');
    }
  }
}
