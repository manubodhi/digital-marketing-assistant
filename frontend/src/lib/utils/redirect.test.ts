import { describe, it, expect } from 'vitest';
import { getSafeRedirect } from './redirect';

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
});
