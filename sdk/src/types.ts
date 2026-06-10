/** CDN 模式 */
export type CDNMode = 'third_party' | 'self_hosted' | 'none';

/** CDN 提供商 */
export type CDNProvider = 'cloudflare' | 'aliyun' | 'tencent' | 'aws' | 'custom';

/** SDK盾 全局配置 */
export interface SDKShieldConfig {
  appKey: string;
  secretKey?: string;
  accessToken?: string;
  serverUrl: string;
  /** CDN 加速域名（可由控制台远程下发） */
  cdnDomain?: string;
  /** API 防护网关域名 */
  apiGateway?: string;
  platform?: 'web' | 'android' | 'ios' | 'node';
  autoIntercept?: boolean;
  autoInterceptXHR?: boolean;
  /** 是否启用 CDN 加速 */
  enableCDN?: boolean;
  enableEncryption?: boolean;
  enableSigning?: boolean;
  enableAntiDebug?: boolean;
  enableIntegrityCheck?: boolean;
  enableRateLimit?: boolean;
  maxRequestsPerSecond?: number;
  cdnPathPrefixes?: string[];
  protectedPathPrefixes?: string[];
  onChallenge?: (challenge: ChallengeInfo) => Promise<string>;
  onThreat?: (threat: ThreatEvent) => void;
  debug?: boolean;
}

export interface ChallengeInfo {
  type: 'captcha' | 'js-challenge' | 'turnstile';
  challengeId: string;
  payload: Record<string, unknown>;
}

export interface ThreatEvent {
  type:
    | 'rate-limited'
    | 'challenge-required'
    | 'blocked'
    | 'signed'
    | 'cdn-rewrite'
    | 'debug-detected'
    | 'tamper-detected'
    | 'suspicious-env';
  level: 'low' | 'medium' | 'high' | 'critical';
  timestamp: number;
  detail: Record<string, unknown>;
}

export interface SignedHeaders {
  'X-SDK-Shield-Timestamp': string;
  'X-SDK-Shield-Nonce': string;
  'X-SDK-Shield-Signature': string;
  'X-SDK-Shield-App-Key': string;
}

export interface SDKShieldStatus {
  initialized: boolean;
  appKey: string;
  platform: string;
  cdnMode: CDNMode;
  cdnDomain: string;
  apiGateway: string;
  interceptActive: boolean;
  requestCount: number;
  blockedCount: number;
  threatCount: number;
  cdnRewriteCount: number;
  antiDebugActive: boolean;
}

/** 远程配置（控制台下发） */
export interface RemoteConfig {
  enableSigning: boolean;
  enableEncryption: boolean;
  enableAntiDebug: boolean;
  enableIntegrityCheck: boolean;
  enableRateLimit: boolean;
  enableCDN: boolean;
  maxRequestsPerSecond: number;
  protectedPathPrefixes: string[];
  cdnPathPrefixes: string[];
  cdn: {
    mode: CDNMode;
    provider: CDNProvider;
    cdnDomain: string;
    originDomain: string;
    apiGateway: string;
  };
}
