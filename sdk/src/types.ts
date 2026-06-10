/** SDK盾 全局配置 */
export interface SDKShieldConfig {
  /** 平台分配的应用 Key（控制台创建应用后获取） */
  appKey: string;
  /** 应用密钥（服务端签名使用，浏览器端使用 accessToken） */
  secretKey?: string;
  /** 访问令牌（浏览器 / App 端推荐） */
  accessToken?: string;
  /** SDK盾 服务端地址，用于配置拉取与事件上报 */
  serverUrl: string;
  /** 平台类型 */
  platform?: 'web' | 'android' | 'ios' | 'node';
  /** 是否自动拦截全局 fetch */
  autoIntercept?: boolean;
  /** 是否自动拦截 XMLHttpRequest */
  autoInterceptXHR?: boolean;
  /** 是否启用通信加密 */
  enableEncryption?: boolean;
  /** 是否启用请求签名 */
  enableSigning?: boolean;
  /** 是否启用防调试检测 */
  enableAntiDebug?: boolean;
  /** 是否启用完整性校验 */
  enableIntegrityCheck?: boolean;
  /** 是否启用客户端限流 */
  enableRateLimit?: boolean;
  /** 每秒最大请求数 */
  maxRequestsPerSecond?: number;
  /** 需防护的 API 路径前缀 */
  protectedPathPrefixes?: string[];
  /** 挑战验证回调 */
  onChallenge?: (challenge: ChallengeInfo) => Promise<string>;
  /** 安全威胁回调 */
  onThreat?: (threat: ThreatEvent) => void;
  /** 调试模式 */
  debug?: boolean;
}

/** 人机挑战信息 */
export interface ChallengeInfo {
  type: 'captcha' | 'js-challenge' | 'turnstile';
  challengeId: string;
  payload: Record<string, unknown>;
}

/** 安全威胁事件 */
export interface ThreatEvent {
  type:
    | 'rate-limited'
    | 'challenge-required'
    | 'blocked'
    | 'signed'
    | 'debug-detected'
    | 'tamper-detected'
    | 'suspicious-env';
  level: 'low' | 'medium' | 'high' | 'critical';
  timestamp: number;
  detail: Record<string, unknown>;
}

/** 请求签名头 */
export interface SignedHeaders {
  'X-SDK-Shield-Timestamp': string;
  'X-SDK-Shield-Nonce': string;
  'X-SDK-Shield-Signature': string;
  'X-SDK-Shield-App-Key': string;
}

/** SDK 运行状态 */
export interface SDKShieldStatus {
  initialized: boolean;
  appKey: string;
  platform: string;
  interceptActive: boolean;
  requestCount: number;
  blockedCount: number;
  threatCount: number;
  antiDebugActive: boolean;
}

/** 远程配置（从控制台下发） */
export interface RemoteConfig {
  enableSigning: boolean;
  enableEncryption: boolean;
  enableAntiDebug: boolean;
  enableIntegrityCheck: boolean;
  enableRateLimit: boolean;
  maxRequestsPerSecond: number;
  protectedPathPrefixes: string[];
}
