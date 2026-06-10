import type { ThreatEvent } from '../types.js';

type EventHandler<T = unknown> = (data: T) => void;

export class EventBus {
  private handlers = new Map<string, Set<EventHandler>>();

  on<T = unknown>(event: string, handler: EventHandler<T>): () => void {
    if (!this.handlers.has(event)) {
      this.handlers.set(event, new Set());
    }
    this.handlers.get(event)!.add(handler as EventHandler);
    return () => this.off(event, handler);
  }

  off<T = unknown>(event: string, handler: EventHandler<T>): void {
    this.handlers.get(event)?.delete(handler as EventHandler);
  }

  emit<T = unknown>(event: string, data: T): void {
    this.handlers.get(event)?.forEach((handler) => {
      try {
        handler(data);
      } catch {
        // 用户回调异常不应影响 SDK 运行
      }
    });
  }

  emitSecurity(event: ThreatEvent): void {
    this.emit('threat', event);
  }
}
