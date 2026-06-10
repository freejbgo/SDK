import { describe, it, expect } from 'vitest';
import { URLRewriter } from '../cdn/url-rewriter.js';

describe('URLRewriter', () => {
  const rewriter = new URLRewriter('https://cdn.example.com', ['/static/', '/assets/']);

  it('rewrites static paths to CDN', () => {
    expect(rewriter.rewrite('https://origin.com/static/app.js')).toBe('https://cdn.example.com/static/app.js');
  });

  it('skips non-static paths', () => {
    expect(rewriter.rewrite('https://origin.com/api/users')).toBeNull();
  });
});
