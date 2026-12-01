<script lang="ts">
	import Button from '$lib/components/ui/Button.svelte';
	import Input from '$lib/components/ui/Input.svelte';
	import { UserPlus } from 'lucide-svelte';

	interface Props {
		isSubmitting?: boolean;
		onInvite: (email: string, role: 'admin' | 'member') => Promise<boolean>;
	}

	let { isSubmitting = false, onInvite }: Props = $props();

	let email = $state('');
	let role = $state<'admin' | 'member'>('member');
	let validationError = $state<string | null>(null);

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		validationError = null;

		const trimmedEmail = email.trim();
		if (!trimmedEmail || !trimmedEmail.includes('@')) {
			validationError = 'Please enter a valid teammate email address.';
			return;
		}

		const ok = await onInvite(trimmedEmail, role);
		if (ok) {
			email = '';
			role = 'member';
		}
	}
</script>

<section class="p-5 rounded-xl border border-border bg-card shadow-xs space-y-4">
	<div class="flex items-start justify-between gap-4">
		<div class="space-y-1">
			<h2 class="text-sm font-semibold text-foreground flex items-center gap-2">
				<UserPlus class="w-4 h-4 text-primary" />
				<span>Invite Team Member</span>
			</h2>
			<p class="text-xs text-muted-foreground">
				Send a 7-day invitation link to collaborate inside this workspace.
			</p>
		</div>
	</div>

	<form onsubmit={handleSubmit} class="grid grid-cols-1 sm:grid-cols-[1fr_160px_auto] gap-3 items-end">
		<Input
			id="invite-email"
			type="email"
			label="Email Address"
			placeholder="teammate@agency.com"
			bind:value={email}
			error={validationError ?? undefined}
			required
			disabled={isSubmitting}
		/>

		<div class="flex flex-col space-y-1.5 w-full text-left">
			<label for="invite-role" class="text-xs font-medium text-foreground">Role</label>
			<select
				id="invite-role"
				bind:value={role}
				disabled={isSubmitting}
				class="w-full h-[38px] px-3 text-sm bg-card text-foreground border border-input rounded-lg hover:border-border focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50"
			>
				<option value="member">Member</option>
				<option value="admin">Admin</option>
			</select>
		</div>

		<Button type="submit" variant="primary" size="md" loading={isSubmitting}>
			<span>Send Invite</span>
		</Button>
	</form>
</section>
