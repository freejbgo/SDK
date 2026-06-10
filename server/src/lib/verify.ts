import crypto from 'crypto';

export interface VerifyResult {
  valid: boolean;
  appKey?: string;
  error?: string;
}

/** 验证 SDK 请求签名（网关与 server 共用） */
export function verifySDKSignature(
  method: string,
  url: string,
  headers: Record<string, string | string[] | undefined>,
  secretKey: string,
  maxAgeSec = 300,
): VerifyResult {
  const timestamp = String(headers['x-sdk-shield-timestamp'] ?? '');
  const nonce = String(headers['x-sdk-shield-nonce'] ?? '');
  const signature = String(headers['x-sdk-shield-signature'] ?? '');
  const appKey = String(headers['x-sdk-shield-app-key'] ?? '');

  if (!timestamp || !nonce || !signature || !appKey) {
    return { valid: false, error: '缺少签名头' };
  }

  const age = Math.abs(Date.now() / 1000 - Number(timestamp));
  if (age > maxAgeSec) {
    return { valid: false, appKey, error: '签名已过期' };
  }

  const payload = [method.toUpperCase(), url, timestamp, nonce, ''].join('\n');
  const expected = crypto.createHmac('sha256', secretKey).update(payload).digest('hex');

  if (signature !== expected) {
    return { valid: false, appKey, error: '签名无效' };
  }

  return { valid: true, appKey };
}
