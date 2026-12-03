<script lang="ts">
  import Icon from '$components/ui/Icon.svelte';
  import { icons } from '$lib/icons';

  let { cta = true }: { cta?: boolean } = $props();
</script>

<nav class="sticky top-0 z-50 border-b border-ink/5 bg-surface/85 backdrop-blur-md">
  <div class="container-narrow flex items-center justify-between py-3.5">
    <a href="/" class="font-ui text-lg font-bold tracking-tight text-ink transition-opacity hover:opacity-80">xians</a>
    <div class="flex items-center gap-1 md:gap-2">
      <a
        href="/#features"
        class="hidden rounded-full px-4 py-2 text-sm font-medium text-body transition-colors hover:bg-surface-alt hover:text-ink md:block"
      >Features</a>
      <a
        href="/#how-it-works"
        class="hidden rounded-full px-4 py-2 text-sm font-medium text-body transition-colors hover:bg-surface-alt hover:text-ink md:block"
      >How it works</a>
      <a
        href="/#faq"
        class="hidden rounded-full px-4 py-2 text-sm font-medium text-body transition-colors hover:bg-surface-alt hover:text-ink md:block"
      >FAQ</a>
      {#if cta}
        <a href="/upload" class="btn-primary ml-2 !px-5 !py-2.5">
          Start uploading
          <Icon icon={icons.arrowRight} size={15} />
        </a>
      {/if}
    </div>
  </div>
</nav>
