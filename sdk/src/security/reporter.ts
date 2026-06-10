import type { ThreatEvent } from '../types.js';

/**
 * 安全事件上报 — 将威胁事件实时上报至 SDK盾 控制台。
 */
export class ThreatReporter {
  constructor(
    private serverUrl: string,
    private appKey: string,
    private accessToken?: string,
  ) {}

  async report(event: ThreatEvent, fingerprint?: string): Promise<void> {
    try {
      await fetch(`${this.serverUrl}/api/events`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(this.accessToken ? { Authorization: `Bearer ${this.accessToken}` } : {}),
        },
        body: JSON.stringify({
          appKey: this.appKey,
          type: event.type,
          level: event.level,
          detail: event.detail,
          fingerprint,
          timestamp: event.timestamp,
        }),
      });
    } catch {
      // 上报失败不影响业务
    }
  }
}
