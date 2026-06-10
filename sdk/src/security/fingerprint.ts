/** 设备指纹采集 — 辅助服务端风控识别 */
export class FingerprintCollector {
  private cached: string | null = null;

  async collect(): Promise<string> {
    if (this.cached) return this.cached;

    if (typeof navigator === 'undefined') {
      this.cached = await this.hash('node-' + process.version);
      return this.cached;
    }

    const components = [
      navigator.userAgent,
      navigator.language,
      screen.width + 'x' + screen.height,
      screen.colorDepth.toString(),
      new Date().getTimezoneOffset().toString(),
      this.canvasFingerprint(),
    ];

    const raw = components.join('|');
    this.cached = await this.hash(raw);
    return this.cached;
  }

  private canvasFingerprint(): string {
    try {
      const canvas = document.createElement('canvas');
      const ctx = canvas.getContext('2d');
      if (!ctx) return '';
      ctx.textBaseline = 'top';
      ctx.font = '14px Arial';
      ctx.fillText('SDK盾', 2, 2);
      return canvas.toDataURL().slice(-50);
    } catch {
      return '';
    }
  }

  private async hash(input: string): Promise<string> {
    const data = new TextEncoder().encode(input);
    const hashBuffer = await crypto.subtle.digest('SHA-256', data);
    return Array.from(new Uint8Array(hashBuffer))
      .map((b) => b.toString(16).padStart(2, '0'))
      .join('')
      .slice(0, 32);
  }
}
