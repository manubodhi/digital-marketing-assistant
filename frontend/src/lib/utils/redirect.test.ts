import { describe, it, expect } from 'vitest';
import { getSafeRedirect, isSafeOAuthAuthorizeURL } from './redirect';

describe('getSafeRedirect', () => {
	const origin = 'http://localhost:5173';

	it('allows valid relative internal paths with query and hash', () => {
		expect(getSafeRedirect('/accept-invite?token=abc-123#top', origin)).toBe(
			'/accept-invite?token=abc-123#top'
		);
		expect(getSafeRedirect('/ws-1/team', origin)).toBe('/ws-1/team');
	});

	it('blocks protocol-relative, backslash bypass, and external URLs', () => {
		expect(getSafeRedirect('https://evil.com/phish', origin)).toBeNull();
		expect(getSafeRedirect('//evil.com/phish', origin)).toBeNull();
		expect(getSafeRedirect('/\\evil.com', origin)).toBeNull();
		expect(getSafeRedirect('/\\\tevil.com', origin)).toBeNull();
		expect(getSafeRedirect('javascript:alert(1)', origin)).toBeNull();
		expect(getSafeRedirect('', origin)).toBeNull();
		expect(getSafeRedirect(null, origin)).toBeNull();
	});

	it('validates external OAuth authorize URLs safely', () => {
		expect(isSafeOAuthAuthorizeURL('https://accounts.google.com/o/oauth2/v2/auth')).toBe(true);
		expect(isSafeOAuthAuthorizeURL('http://127.0.0.1:4173/oauth/callback/google')).toBe(true);
		expect(isSafeOAuthAuthorizeURL('javascript:alert(1)')).toBe(false);
		expect(isSafeOAuthAuthorizeURL('http://evil.com/phish')).toBe(false);
	});
});
