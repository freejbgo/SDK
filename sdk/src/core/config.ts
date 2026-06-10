import type { SDKShieldConfig } from '../types.js';

const DEFAULTS: Required<Pick<
  SDKShieldConfig,
  | 'platform'
  | 'autoIntercept'
  | 'autoInterceptXHR'
  | 'enableCDN'
  | 'enableEncryption'
  | 'enableSigning'
  | 'enableAntiDebug'
  | 'enableIntegrityCheck'
  | 'enableRateLimit'
  | 'maxRequestsPerSecond'
  | 'cdnPathPrefixes'
  | 'protectedPathPrefixes'
  | 'debug'
>> = {
  platform: 'web',
  autoIntercept: true,
  autoInterceptXHR: true,
  enableCDN: true,
  enableEncryption: true,
  enableSigning: true,
  enableAntiDebug: true,
  enableIntegrityCheck: true,
  enableRateLimit: true,
  maxRequestsPerSecond: 50,
  cdnPathPrefixes: ['/static/', '/assets/', '/images/', '/js/', '/css/', '/media/'],
  protectedPathPrefixes: ['/api/'],
  debug: false,
};

export class ConfigManager {
  private config: SDKShieldConfig;

  constructor(config: SDKShieldConfig) {
    this.validate(config);
    this.config = { ...DEFAULTS, ...config };
  }

  get<K extends keyof SDKShieldConfig>(key: K): SDKShieldConfig[K] {
    return this.config[key];
  }

  getAll(): Readonly<SDKShieldConfig> {
    return this.config;
  }

  update(partial: Partial<SDKShieldConfig>): void {
    this.config = { ...this.config, ...partial };
  }

  private validate(config: SDKShieldConfig): void {
    if (!config.appKey) throw new Error('[SDK盾] appKey is required');
    if (!config.serverUrl) throw new Error('[SDK盾] serverUrl is required');
    if (!config.secretKey && !config.accessToken) {
      throw new Error('[SDK盾] secretKey or accessToken is required');
    }
  }
}
