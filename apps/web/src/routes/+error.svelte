<script lang="ts">
  import { page } from '$app/state';
  import SiteHeader from '$components/ui/SiteHeader.svelte';
  import SiteFooter from '$components/ui/SiteFooter.svelte';
  import Icon from '$components/ui/Icon.svelte';
  import { icons } from '$lib/icons';

  let message = $derived(
    page.status === 404 ? "We couldn't find that page." :
    page.status === 410 ? 'This link has expired or been removed.' :
    'Something went wrong.'
  );
</script>

<svelte:head>
  <title>{page.status} — xians</title>
</svelte:head>

<SiteHeader />

<div class="flex fill-viewport flex-col px-5 py-16 text-center">
  <div class="m-auto flex flex-col items-center gap-8">
    <div class="flex h-28 w-28 items-center justify-center rounded-full bg-accent-tint text-accent">
      <Icon icon={icons.alert} size={56} />
    </div>
    <h1 class="font-display text-8xl font-normal text-ink">{page.status}</h1>
    <p class="max-w-md text-base text-body">{message}</p>
    <a href="/" class="btn-primary mt-4 gap-2">
      <Icon icon={icons.arrowLeft} size={16} />
      Go home
    </a>
  </div>
</div>

<SiteFooter />
