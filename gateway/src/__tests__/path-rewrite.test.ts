import { describe, it, expect } from 'vitest';

/** 与 gateway index.ts 中 pathRewrite 逻辑一致 */
function rewriteApiPath(path: string): string {
  return `/api${path}`;
}

describe('Gateway pathRewrite', () => {
  it('restores /api prefix stripped by express mount', () => {
    expect(rewriteApiPath('/user')).toBe('/api/user');
    expect(rewriteApiPath('/health')).toBe('/api/health');
  });

  it('handles nested paths', () => {
    expect(rewriteApiPath('/user/profile')).toBe('/api/user/profile');
  });
});
