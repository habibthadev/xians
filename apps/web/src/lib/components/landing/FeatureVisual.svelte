<script lang="ts">
  import Icon from '$components/ui/Icon.svelte';
  import { icons } from '$lib/icons';

  let { variant }: { variant: 'speed' | 'rules' | 'simple' } = $props();

  const panels: Record<string, string> = {
    speed: 'bg-accent-tint',
    rules: 'bg-lilac',
    simple: 'bg-ill-mint/30',
  };

  const ttlOptions = ['24 hours', '7 days', '30 days', 'Never'];
</script>

<!--
  Decorative UI mock for each feature row. aria-hidden — the feature copy
  beside it carries the actual content.
-->
<div
  aria-hidden="true"
  class="relative flex aspect-[4/3] items-center justify-center overflow-hidden rounded-3xl border border-ink/5 {panels[variant]} p-6 shadow-card transition-all duration-300 hover:shadow-lift"
>
  <div class="relative w-full max-w-[330px] space-y-3 rounded-2xl border border-ink/5 bg-surface p-4 shadow-card">
    {#if variant === 'speed'}
      <div class="flex items-center justify-between">
        <span class="text-xs font-semibold text-ink">Uploading 3 files</span>
        <span class="rounded-full bg-accent-tint px-2 py-0.5 text-[10px] font-semibold text-accent">Direct to cloud</span>
      </div>

      <div class="flex items-center gap-3 rounded-xl border border-line p-2.5">
        <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-ill-mint/40 text-ink">
          <Icon icon={icons.image} size={14} />
        </span>
        <div class="min-w-0 flex-1">
          <p class="truncate text-[11px] font-semibold text-ink">sunset-frames.jpg</p>
        </div>
        <span class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-ill-mint text-ink">
          <Icon icon={icons.check} size={11} />
        </span>
      </div>

      <div class="flex items-center gap-3 rounded-xl border border-line p-2.5">
        <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-accent-tint text-accent">
          <Icon icon={icons.video} size={14} />
        </span>
        <div class="min-w-0 flex-1">
          <p class="truncate text-[11px] font-semibold text-ink">product-demo.mp4</p>
          <div class="mt-1.5 h-1.5 overflow-hidden rounded-full bg-surface-alt">
            <div class="h-full w-[68%] rounded-full bg-accent"></div>
          </div>
        </div>
        <span class="shrink-0 text-[10px] font-semibold text-accent">68%</span>
      </div>

      <div class="flex items-center gap-3 rounded-xl border border-line p-2.5">
        <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-ill-orange/30 text-ink">
          <Icon icon={icons.gif} size={14} />
        </span>
        <div class="min-w-0 flex-1">
          <p class="truncate text-[11px] font-semibold text-ink">reaction-loop.gif</p>
          <div class="mt-1.5 h-1.5 overflow-hidden rounded-full bg-surface-alt">
            <div class="h-full w-[30%] rounded-full bg-accent"></div>
          </div>
        </div>
        <span class="shrink-0 text-[10px] font-semibold text-accent">30%</span>
      </div>

      <p class="pt-1 text-center text-[10px] font-medium text-body">Zero buffering · full quality, always</p>
    {:else if variant === 'rules'}
      <div class="flex items-center justify-between">
        <span class="text-xs font-semibold text-ink">Link settings</span>
        <span class="flex h-5 w-5 items-center justify-center rounded-full bg-ink text-white">
          <Icon icon={icons.lock} size={11} />
        </span>
      </div>

      <div>
        <p class="text-[10px] font-medium text-body">Link expires after</p>
        <div class="mt-1.5 flex flex-wrap gap-1.5">
          {#each ttlOptions as opt}
            <span
              class="rounded-full border px-2 py-1 text-[10px] font-semibold {opt === '7 days'
                ? 'border-accent bg-accent text-white'
                : 'border-line text-body'}"
            >{opt}</span>
          {/each}
        </div>
      </div>

      <div class="flex items-center gap-2 rounded-xl border border-line px-3 py-2.5">
        <Icon icon={icons.lock} size={13} class="text-body" />
        <span class="flex-1 font-mono text-[11px] tracking-widest text-ink">••••••••</span>
        <span class="rounded-full bg-ill-mint/40 px-2 py-0.5 text-[9px] font-semibold text-ink">On</span>
      </div>

      <div class="flex items-center gap-2 rounded-xl border border-line px-3 py-2.5">
        <Icon icon={icons.download} size={13} class="text-body" />
        <span class="flex-1 text-[11px] font-medium text-ink">Max downloads</span>
        <span class="text-[11px] font-semibold text-ink">10</span>
      </div>

      <p class="pt-1 text-center text-[10px] font-medium text-body">Only people with the password get in</p>
    {:else}
      <div class="flex items-center justify-between">
        <span class="text-xs font-semibold text-ink">Your link is ready</span>
        <span class="flex h-5 w-5 items-center justify-center rounded-full bg-ill-mint text-ink">
          <Icon icon={icons.check} size={11} />
        </span>
      </div>

      <div class="flex items-center gap-2.5 rounded-xl border border-accent/20 bg-accent-tint p-3">
        <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-ink text-white">
          <Icon icon={icons.copy} size={13} />
        </span>
        <div class="min-w-0 flex-1">
          <p class="truncate font-mono text-[11px] font-semibold text-ink">xians.vercel.app/g/8k2m-q7f</p>
        </div>
        <span class="shrink-0 rounded-full bg-accent px-2.5 py-1 text-[10px] font-semibold text-white">Copy</span>
      </div>

      <div class="flex flex-wrap gap-1.5">
        <span class="rounded-full bg-ill-orange/25 px-2.5 py-1 text-[10px] font-semibold text-ink">No account needed</span>
        <span class="rounded-full bg-ill-mint/40 px-2.5 py-1 text-[10px] font-semibold text-ink">Full quality</span>
        <span class="rounded-full bg-accent-tint px-2.5 py-1 text-[10px] font-semibold text-accent">Expiring</span>
      </div>

      <div class="rounded-xl rounded-br-sm bg-ink p-3">
        <p class="text-[11px] leading-relaxed text-white">
          Sent it to Maya — she downloaded at full quality, no sign-up. <span class="text-ill-mint">✓</span>
        </p>
      </div>
    {/if}
  </div>
</div>
