/**
 * 数据加密模块 — AES-GCM 对称加密，保护敏感业务数据。
 */
export class DataEncryption {
  private key: CryptoKey | null = null;

  async init(secret: string): Promise<void> {
    const encoder = new TextEncoder();
    const keyMaterial = await crypto.subtle.importKey(
      'raw',
      encoder.encode(secret.padEnd(32, '0').slice(0, 32)),
      'AES-GCM',
      false,
      ['encrypt', 'decrypt'],
    );
    this.key = keyMaterial;
  }

  async encrypt(plaintext: string): Promise<string> {
    if (!this.key) throw new Error('[SDK盾] Encryption not initialized');
    const iv = crypto.getRandomValues(new Uint8Array(12));
    const encoded = new TextEncoder().encode(plaintext);
    const cipher = await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, this.key, encoded);
    const combined = new Uint8Array(iv.length + cipher.byteLength);
    combined.set(iv);
    combined.set(new Uint8Array(cipher), iv.length);
    return btoa(String.fromCharCode(...combined));
  }

  async decrypt(ciphertext: string): Promise<string> {
    if (!this.key) throw new Error('[SDK盾] Encryption not initialized');
    const combined = Uint8Array.from(atob(ciphertext), (c) => c.charCodeAt(0));
    const iv = combined.slice(0, 12);
    const data = combined.slice(12);
    const decrypted = await crypto.subtle.decrypt({ name: 'AES-GCM', iv }, this.key, data);
    return new TextDecoder().decode(decrypted);
  }
}
