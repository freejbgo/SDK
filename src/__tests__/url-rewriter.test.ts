import { describe, it, expect } from 'vitest';
import { URLRewriter } from '../cdn/url-rewriter.js';

describe('URLRewriter', () => {
  const rewriter = new URLRewriter('https://cdn.example.com', ['/static/', '/assets/']);

  it('rewrites matching static paths to CDN domain', () => {
    const result = rewriter.rewrite('https://origin.com/static/app.js');
    expect(result).toBe('https://cdn.example.com/static/app.js');
  });

  it('does not rewrite non-matching paths', () => {
    const result = rewriter.rewrite('https://origin.com/api/users');
    expect(result).toBeNull();
  });

  it('does not double-rewrite CDN URLs', () => {
    const result = rewriter.rewrite('https://cdn.example.com/static/app.js');
    expect(result).toBeNull();
  });

  it('rewrites batch of URLs', () => {
    const urls = [
      'https://origin.com/static/a.js',
      'https://origin.com/api/data',
      'https://origin.com/assets/logo.png',
    ];
    const map = rewriter.rewriteBatch(urls);
    expect(map.size).toBe(2);
    expect(map.get(urls[0])).toBe('https://cdn.example.com/static/a.js');
    expect(map.get(urls[2])).toBe('https://cdn.example.com/assets/logo.png');
  });
});
