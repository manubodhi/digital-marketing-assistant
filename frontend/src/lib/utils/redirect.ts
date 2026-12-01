/**
 * Validates that a post-auth redirect target resolves strictly within the current origin.
 * Blocks scheme-relative (`//`), backslash-bypass (`/\`), and external-origin URLs.
 */
export function getSafeRedirect(rawRedirect: string | null | undefined, origin: string): string | null {
	if (!rawRedirect) return null;

	const trimmed = rawRedirect.trim();
	if (!trimmed.startsWith('/') || trimmed.startsWith('//') || trimmed.startsWith('/\\')) {
		return null;
	}
	if (/[\x00-\x1f\\]/.test(trimmed.slice(0, 4))) {
		return null;
	}

	try {
		const parsed = new URL(trimmed, origin);
		if (parsed.origin !== origin) {
			return null;
		}
		return `${parsed.pathname}${parsed.search}${parsed.hash}`;
	} catch {
		return null;
	}
}
