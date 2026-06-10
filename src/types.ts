/** SDK 全局配置 */
export interface ShieldCDNConfig {
  /** 平台分配的 App ID */
  appId: string;
  /** 平台分配的密钥（仅用于服务端签名，浏览器端使用 token） */
  secretKey?: string;
  /** 访问令牌（浏览器端推荐） */
  accessToken?: string;
  /** CDN 加速域名，如 https://cdn.example.com */
  cdnDomain: string;
  /** API 防护网关域名，如 https://api-gw.example.com */
  apiGateway?: string;
  /** 是否自动拦截全局 fetch */
  autoIntercept?: boolean;
  /** 是否自动拦截 XMLHttpRequest */
  autoInterceptXHR?: boolean;
  /** 是否启用请求签名 */
  enableSigning?: boolean;
  /** 是否启用客户端限流 */
  enableRateLimit?: boolean;
  /** 每秒最大请求数（客户端限流） */
  maxRequestsPerSecond?: number;
  /** 需要走 CDN 加速的资源路径前缀 */
  cdnPathPrefixes?: string[];
  /** 需要走防护网关的 API 路径前缀 */
  protectedPathPrefixes?: string[];
  /** 挑战验证回调（人机验证通过后调用） */
  onChallenge?: (challenge: ChallengeInfo) => Promise<string>;
  /** 安全事件回调 */
  onSecurityEvent?: (event: SecurityEvent) => void;
  /** 调试模式 */
  debug?: boolean;
}

/** 人机挑战信息 */
export interface ChallengeInfo {
  type: 'captcha' | 'js-challenge' | 'turnstile';
  challengeId: string;
  payload: Record<string, unknown>;
}

/** 安全事件 */
export interface SecurityEvent {
  type: 'rate-limited' | 'challenge-required' | 'blocked' | 'signed' | 'cdn-rewrite';
  timestamp: number;
  detail: Record<string, unknown>;
}

/** 请求签名结果 */
export interface SignedHeaders {
  'X-Shield-Timestamp': string;
  'X-Shield-Nonce': string;
  'X-Shield-Signature': string;
  'X-Shield-App-Id': string;
}

/** CDN 重写规则 */
export interface CDNRule {
  pattern: RegExp;
  replacement: string;
}

/** SDK 运行状态 */
export interface SDKStatus {
  initialized: boolean;
  appId: string;
  cdnDomain: string;
  interceptActive: boolean;
  requestCount: number;
  blockedCount: number;
  cdnRewriteCount: number;
}
