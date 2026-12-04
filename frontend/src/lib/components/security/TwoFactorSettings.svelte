<script lang="ts">
	import { toDataURL } from 'qrcode';
	import type { TwoFactorSetupData, TwoFactorStatusData } from '$lib/api/client';
	import Button from '$lib/components/ui/Button.svelte';
	import HelpTip from '$lib/components/ui/HelpTip.svelte';
	import Input from '$lib/components/ui/Input.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import { Check, Copy, KeyRound, RefreshCw, ShieldAlert, ShieldCheck } from 'lucide-svelte';

	interface Props {
		status: TwoFactorStatusData | null;
		setup: TwoFactorSetupData | null;
		backupCodes: string[] | null;
		hasPassword?: boolean;
		isLoading?: boolean;
		onSetup: () => Promise<boolean>;
		onEnable: (code: string) => Promise<boolean>;
		onDisable: (password: string, code: string) => Promise<boolean>;
		onRegenerateBackupCodes: (code: string) => Promise<boolean>;
		onDismissBackupCodes: () => void;
	}

	let {
		status,
		setup,
		backupCodes,
		hasPassword = true,
		isLoading = false,
		onSetup,
		onEnable,
		onDisable,
		onRegenerateBackupCodes,
		onDismissBackupCodes
	}: Props = $props();

	let qrDataUrl = $state<string | null>(null);
	let enableCode = $state('');
	let regenCode = $state('');
	let disablePassword = $state('');
	let disableCode = $state('');
	let showRegenForm = $state(false);
	let showDisableForm = $state(false);
	let copiedSecret = $state(false);
	let copiedBackupCodes = $state(false);

	$effect(() => {
		const uri = setup?.otpauthUrl;
		if (!uri) {
			qrDataUrl = null;
			return;
		}
		let cancelled = false;
		toDataURL(uri, { width: 176, margin: 1 })
			.then((url) => {
				if (!cancelled) {
					qrDataUrl = url;
				}
			})
			.catch(() => {
				if (!cancelled) {
					qrDataUrl = null;
				}
			});
		return () => {
			cancelled = true;
		};
	});

	async function copyText(text: string, target: 'secret' | 'codes') {
		try {
			await navigator.clipboard.writeText(text);
			if (target === 'secret') {
				copiedSecret = true;
				setTimeout(() => (copiedSecret = false), 2000);
			} else {
				copiedBackupCodes = true;
				setTimeout(() => (copiedBackupCodes = false), 2000);
			}
		} catch {
			// Ignore clipboard permission denials in automated environments
		}
	}

	async function handleEnableSubmit(e: SubmitEvent) {
		e.preventDefault();
		const ok = await onEnable(enableCode);
		if (ok) {
			enableCode = '';
		}
	}

	async function handleRegenSubmit(e: SubmitEvent) {
		e.preventDefault();
		const ok = await onRegenerateBackupCodes(regenCode);
		if (ok) {
			regenCode = '';
			showRegenForm = false;
		}
	}

	async function handleDisableSubmit(e: SubmitEvent) {
		e.preventDefault();
		const ok = await onDisable(disablePassword, disableCode);
		if (ok) {
			disablePassword = '';
			disableCode = '';
			showDisableForm = false;
		}
	}
</script>

{#if isLoading && status === null && setup === null}
	<div class="p-6 rounded-xl border border-border bg-card space-y-4">
		<Skeleton class="h-5 w-48" />
		<Skeleton class="h-4 w-full max-w-md" />
		<Skeleton class="h-10 w-52 rounded-lg" />
	</div>
{:else}
	<div class="space-y-5">
		{#if backupCodes && backupCodes.length > 0}
			<section class="p-5 rounded-xl border border-border bg-card shadow-xs space-y-4">
				<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
					<div class="space-y-1">
						<h2 class="text-sm font-semibold text-foreground flex items-center gap-2">
							<KeyRound class="w-4 h-4 text-primary" />
							<span>Save Your Backup Recovery Codes</span>
						</h2>
						<p class="text-xs text-muted-foreground">
							Each code works once if you lose access to your authenticator app. Store them safely — they are shown only once.
						</p>
					</div>
					<div class="flex items-center gap-2 shrink-0">
						<Button
							variant="outline"
							size="sm"
							onclick={() => copyText(backupCodes.join('\n'), 'codes')}
						>
							{#if copiedBackupCodes}
								<Check class="w-3.5 h-3.5 mr-1.5 text-emerald-500" />
								<span>Copied</span>
							{:else}
								<Copy class="w-3.5 h-3.5 mr-1.5" />
								<span>Copy All</span>
							{/if}
						</Button>
						<Button variant="primary" size="sm" onclick={onDismissBackupCodes}>
							<span>Done</span>
						</Button>
					</div>
				</div>

				<div class="grid grid-cols-2 sm:grid-cols-5 gap-2">
					{#each backupCodes as code (code)}
						<div class="px-3 py-2 rounded-lg border border-border bg-muted text-foreground font-mono text-xs text-center select-all">
							{code}
						</div>
					{/each}
				</div>
			</section>
		{/if}

		<section class="p-5 rounded-xl border border-border bg-card shadow-xs space-y-5">
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
				<div class="space-y-1">
					<div class="flex items-center gap-2">
						<ShieldCheck class="w-4 h-4 text-primary" />
						<h2 class="text-sm font-semibold text-foreground inline-flex items-center gap-1.5">
							<span>Authenticator App (TOTP)</span>
							<HelpTip label="Help for TOTP Two-Factor Authentication" text="TOTP (Time-based One-Time Password) generates a rotating 6-digit code every 30 seconds in apps like Google Authenticator, Authy, or 1Password." />
						</h2>
						{#if status?.enabled}
							<span class="px-2 py-0.5 text-[11px] font-medium rounded-full border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400">
								Enabled
							</span>
						{:else}
							<span class="px-2 py-0.5 text-[11px] font-medium rounded-full border border-border bg-muted text-muted-foreground">
								Disabled
							</span>
						{/if}
					</div>
					<p class="text-xs text-muted-foreground">
						Add an extra verification step at sign-in using Google Authenticator, 1Password, or Authy.
					</p>
				</div>

				{#if !status?.enabled && !setup}
					<Button variant="primary" size="md" loading={isLoading} onclick={onSetup}>
						<span>Set Up 2FA</span>
					</Button>
				{/if}
			</div>

			{#if setup}
				<div class="pt-4 border-t border-border grid grid-cols-1 md:grid-cols-[auto_1fr] gap-6 items-start">
					<div class="flex flex-col items-center gap-2">
						{#if qrDataUrl}
							<div class="p-3 rounded-xl bg-white border border-border">
								<img src={qrDataUrl} alt="Authenticator QR code" class="w-44 h-44 block" />
							</div>
						{:else}
							<Skeleton class="w-44 h-44 rounded-xl" />
						{/if}
						<span class="text-[11px] text-muted-foreground">Scan with your authenticator app</span>
					</div>

					<div class="space-y-4">
						<div class="space-y-1.5">
							<p class="text-xs font-medium text-foreground">Or enter this setup key manually</p>
							<div class="flex items-center gap-2">
								<code class="px-3 py-2 rounded-lg border border-border bg-muted text-foreground font-mono text-xs break-all select-all">
									{setup.secret}
								</code>
								<Button
									variant="outline"
									size="sm"
									onclick={() => copyText(setup.secret, 'secret')}
								>
									{#if copiedSecret}
										<Check class="w-3.5 h-3.5 text-emerald-500" />
									{:else}
										<Copy class="w-3.5 h-3.5" />
									{/if}
									<span class="sr-only">Copy setup key</span>
								</Button>
							</div>
						</div>

						<form
							onsubmit={handleEnableSubmit}
							class="grid grid-cols-1 sm:grid-cols-[1fr_auto] gap-3 items-end"
						>
							<Input
								id="totp-enable-code"
								type="text"
								label="Verification Code"
								placeholder="6-digit code"
								bind:value={enableCode}
								required
								disabled={isLoading}
							/>
							<Button type="submit" variant="primary" size="md" loading={isLoading}>
								<span>Verify & Activate</span>
							</Button>
						</form>
					</div>
				</div>
			{:else if status?.enabled}
				<div class="pt-4 border-t border-border space-y-4">
					<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
						<p class="text-xs text-muted-foreground">
							Unused backup recovery codes remaining:
							<span class="font-semibold text-foreground">{status.backupCodesRemaining}</span>
						</p>
						<div class="flex items-center gap-2">
							<Button
								variant="outline"
								size="sm"
								onclick={() => {
									showRegenForm = !showRegenForm;
									showDisableForm = false;
								}}
							>
								<RefreshCw class="w-3.5 h-3.5 mr-1.5" />
								<span>Regenerate Backup Codes</span>
							</Button>
							<Button
								variant="outline"
								size="sm"
								onclick={() => {
									showDisableForm = !showDisableForm;
									showRegenForm = false;
								}}
							>
								<ShieldAlert class="w-3.5 h-3.5 mr-1.5 text-destructive" />
								<span>Disable 2FA</span>
							</Button>
						</div>
					</div>

					{#if showRegenForm}
						<form
							onsubmit={handleRegenSubmit}
							class="p-4 rounded-lg border border-border bg-muted/40 grid grid-cols-1 sm:grid-cols-[1fr_auto] gap-3 items-end"
						>
							<Input
								id="totp-regen-code"
								type="text"
								label="Current Authenticator Code"
								placeholder="123456"
								bind:value={regenCode}
								required
								disabled={isLoading}
							/>
							<Button type="submit" variant="primary" size="md" loading={isLoading}>
								<span>Generate New Codes</span>
							</Button>
						</form>
					{/if}

					{#if showDisableForm}
						<form
							onsubmit={handleDisableSubmit}
							class="p-4 rounded-lg border border-destructive/30 bg-destructive/5 space-y-3"
						>
							<p class="text-xs font-medium text-foreground">
								{#if hasPassword}
									Confirm your password and an authenticator or backup code to turn off two-factor protection.
								{:else}
									Confirm with an authenticator or backup code to turn off two-factor protection.
								{/if}
							</p>
							<div
								class="grid grid-cols-1 {hasPassword
									? 'sm:grid-cols-[1fr_1fr_auto]'
									: 'sm:grid-cols-[1fr_auto]'} gap-3 items-end"
							>
								{#if hasPassword}
									<Input
										id="totp-disable-password"
										type="password"
										label="Current Password"
										placeholder="••••••••"
										bind:value={disablePassword}
										required
										disabled={isLoading}
									/>
								{/if}
								<Input
									id="totp-disable-code"
									type="text"
									label="Authenticator or Backup Code"
									placeholder="123456"
									bind:value={disableCode}
									required
									disabled={isLoading}
								/>
								<Button type="submit" variant="destructive" size="md" loading={isLoading}>
									<span>Confirm Disable</span>
								</Button>
							</div>
						</form>
					{/if}
				</div>
			{/if}
		</section>
	</div>
{/if}
