import type { SecurityEvent } from '../types.js';

type EventHandler<T = unknown> = (data: T) => void;

/**
 * 轻量事件总线，用于 SDK 内部模块间通信及对外通知。
 */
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

  emitSecurity(event: SecurityEvent): void {
    this.emit('security', event);
  }
}
