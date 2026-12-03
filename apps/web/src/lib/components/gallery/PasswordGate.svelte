<script lang="ts">
  import gsap from 'gsap';
  import Icon from '$components/ui/Icon.svelte';
  import { icons } from '$lib/icons';
  import Button from '$components/ui/Button.svelte';
  import { API_BASE } from '$lib/api/env';

  let {
    slug,
    onUnlocked,
  }: {
    slug: string;
    onUnlocked: () => void;
  } = $props();

  let password = $state('');
  let error = $state('');
  let isSubmitting = $state(false);
  let card: HTMLDivElement;
  let inputEl: HTMLInputElement;

  function shake() {
    if (!card) return;
    gsap.killTweensOf(card);
    gsap.fromTo(
      card,
      { x: -8 },
      {
        x: 8,
        duration: 0.06,
        repeat: 5,
        yoyo: true,
        ease: 'power1.inOut',
        // Land back at 0 so a failed attempt never leaves the card offset.
        onComplete: () => gsap.set(card, { x: 0 }),
      }
    );
  }

  async function submit() {
    if (isSubmitting) return;
    if (!password) {
      error = 'Enter the password to continue';
      shake();
      inputEl?.focus();
      return;
    }

    isSubmitting = true;
    error = '';
    try {
      const resp = await fetch(`${API_BASE}/api/g/${slug}/unlock`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        // Required for the browser to store the unlock cookie (Set-Cookie is
        // ignored on credentialed-less CORS responses).
        credentials: 'include',
        body: JSON.stringify({ password }),
      });
      if (!resp.ok) {
        const body = await resp.json().catch(() => ({ error: '' }));
        throw new Error(body.error || 'Wrong password');
      }
      onUnlocked();
    } catch (err) {
      error = (err as Error).message || 'Wrong password';
      shake();
      inputEl?.focus();
      inputEl?.select();
    } finally {
      isSubmitting = false;
    }
  }
</script>

<form
  onsubmit={(e) => {
    e.preventDefault();
    submit();
  }}
  class="mx-auto w-full max-w-md rounded-[1.75rem] border border-ink/5 bg-surface px-6 py-8 shadow-window sm:px-8"
>
  <div class="flex h-14 w-14 items-center justify-center rounded-2xl bg-accent-tint shadow-card">
    <Icon icon={icons.lock} size={26} class="text-accent" />
  </div>

  <p class="mt-5 font-display text-2xl text-ink uppercase">Password protected</p>
  <p class="mt-2 text-sm text-body">Enter the password to view these files.</p>

  <div bind:this={card} class="mt-6">
    <label for="gallery-password" class="mb-2 block text-sm font-medium text-ink">
      Password
    </label>
    <div class="relative">
      <span
        class="pointer-events-none absolute inset-y-0 left-0 flex w-11 items-center justify-center text-body"
      >
        <Icon icon={icons.lock} size={17} />
      </span>
      <input
        bind:this={inputEl}
        id="gallery-password"
        type="password"
        bind:value={password}
        placeholder="Enter password"
        autocomplete="current-password"
        autocapitalize="off"
        spellcheck="false"
        disabled={isSubmitting}
        class="input-base pl-11 {error ? '!border-danger focus:!border-danger focus:!ring-danger/20' : ''}"
      />
    </div>
    {#if error}
      <p class="mt-2 flex items-center gap-1.5 text-xs font-medium text-danger">
        <Icon icon={icons.alert} size={14} />
        {error}
      </p>
    {/if}

    <Button type="submit" variant="accent" disabled={isSubmitting} class="mt-4 w-full">
      {isSubmitting ? 'Checking...' : 'Unlock'}
    </Button>
  </div>
</form>
