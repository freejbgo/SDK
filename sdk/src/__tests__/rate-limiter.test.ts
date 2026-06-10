import { describe, it, expect } from 'vitest';
import { RateLimiter } from '../security/rate-limiter.js';

describe('RateLimiter', () => {
  it('allows requests within limit', () => {
    const limiter = new RateLimiter(5, 5);
    for (let i = 0; i < 5; i++) {
      expect(limiter.tryAcquire()).toBe(true);
    }
  });

  it('blocks requests exceeding limit', () => {
    const limiter = new RateLimiter(2, 2);
    expect(limiter.tryAcquire()).toBe(true);
    expect(limiter.tryAcquire()).toBe(true);
    expect(limiter.tryAcquire()).toBe(false);
  });
});
