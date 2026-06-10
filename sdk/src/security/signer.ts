import type { SignedHeaders } from '../types.js';

/** 请求签名器 — HMAC-SHA256，防篡改、防重放 */
export class RequestSigner {
  constructor(
    private appKey: string,
    private secret: string,
  ) {}

  async sign(method: string, url: string, body?: string): Promise<SignedHeaders> {
    const timestamp = Math.floor(Date.now() / 1000).toString();
    const nonce = this.generateNonce();
    const signature = await this.computeSignature(method, url, timestamp, nonce, body);

    return {
      'X-SDK-Shield-Timestamp': timestamp,
      'X-SDK-Shield-Nonce': nonce,
      'X-SDK-Shield-Signature': signature,
      'X-SDK-Shield-App-Key': this.appKey,
    };
  }

  private async computeSignature(
    method: string,
    url: string,
    timestamp: string,
    nonce: string,
    body?: string,
  ): Promise<string> {
    const payload = [method.toUpperCase(), url, timestamp, nonce, body ?? ''].join('\n');
    return this.hmacSha256(payload, this.secret);
  }

  private async hmacSha256(message: string, secret: string): Promise<string> {
    const encoder = new TextEncoder();
    const key = await crypto.subtle.importKey(
      'raw',
      encoder.encode(secret),
      { name: 'HMAC', hash: 'SHA-256' },
      false,
      ['sign'],
    );
    const signature = await crypto.subtle.sign('HMAC', key, encoder.encode(message));
    return Array.from(new Uint8Array(signature))
      .map((b) => b.toString(16).padStart(2, '0'))
      .join('');
  }

  private generateNonce(): string {
    const array = new Uint8Array(16);
    crypto.getRandomValues(array);
    return Array.from(array, (b) => b.toString(16).padStart(2, '0')).join('');
  }
}
