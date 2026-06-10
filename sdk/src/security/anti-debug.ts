import type { ThreatEvent } from '../types.js';

type ThreatCallback = (event: ThreatEvent) => void;

/**
 * 防调试检测 — 检测开发者工具、断点调试等黑客常用手段。
 */
export class AntiDebug {
  private timer: ReturnType<typeof setInterval> | null = null;
  private onThreat: ThreatCallback | null = null;

  start(onThreat: ThreatCallback): void {
    if (typeof window === 'undefined') return;
    this.onThreat = onThreat;

    // 检测窗口尺寸差异（DevTools 打开时常见）
    this.timer = setInterval(() => {
      const widthDiff = window.outerWidth - window.innerWidth > 160;
      const heightDiff = window.outerHeight - window.innerHeight > 160;
      if (widthDiff || heightDiff) {
        this.onThreat?.({
          type: 'debug-detected',
          level: 'high',
          timestamp: Date.now(),
          detail: { method: 'window-size', widthDiff, heightDiff },
        });
      }
    }, 2000);

    // debugger 时间检测
    const detectDebugger = () => {
      const start = performance.now();
      // eslint-disable-next-line no-debugger
      debugger;
      if (performance.now() - start > 100) {
        this.onThreat?.({
          type: 'debug-detected',
          level: 'critical',
          timestamp: Date.now(),
          detail: { method: 'debugger-timing' },
        });
      }
    };
    setInterval(detectDebugger, 5000);
  }

  stop(): void {
    if (this.timer) clearInterval(this.timer);
    this.timer = null;
  }
}
