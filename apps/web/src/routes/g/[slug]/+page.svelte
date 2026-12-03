<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import type { PageProps } from './$types';
  import type { FileInfo } from '@xians/shared-types';
  import PasswordGate from '$components/gallery/PasswordGate.svelte';
  import GalleryGrid from '$components/gallery/GalleryGrid.svelte';
  import SiteHeader from '$components/ui/SiteHeader.svelte';
  import SiteFooter from '$components/ui/SiteFooter.svelte';
  import Icon from '$components/ui/Icon.svelte';
  import { icons } from '$lib/icons';
  import { API_BASE } from '$lib/api/env';

  let { data }: PageProps = $props();

  // Seed the first paint from the SSR payload (grid, gate or error) so there's
  // no spinner swap and no layout shift. Lives in a closure because top-level
  // `data` reads trigger state_referenced_locally warnings.
  function seedFromData() {
    const ready = !data.requiresPassword && data.status === 200 && Array.isArray(data.files);
    return {
      unlocked: ready,
      // Only a failed SSR (status 0) starts in the loading state.
      loading:
        !ready && !data.requiresPassword && data.status !== 410 && data.status !== 404,
      galleryData: ready
        ? {
            files: data.files ?? [],
            createdAt: data.createdAt || '',
            expiresAt: data.expiresAt ?? null,
            downloadCount: data.downloadCount ?? 0,
            maxDownloads: data.maxDownloads ?? null,
            downloadLimitReached: data.downloadLimitReached ?? false,
          }
        : null,
      loadError:
        data.status === 410 ? ('expired' as const) : data.status === 404 ? ('notfound' as const) : null,
    };
  }

  const seed = seedFromData();

  let unlocked = $state(seed.unlocked);
  let loading = $state(seed.loading);
  let galleryData = $state<{
    files: FileInfo[];
    createdAt: string;
    expiresAt: string | null;
    downloadCount: number;
    maxDownloads: number | null;
    downloadLimitReached: boolean;
  } | null>(seed.galleryData);
  let loadError = $state<'expired' | 'notfound' | 'failed' | null>(seed.loadError);

  const siteUrl = 'https://xians.vercel.app';
  const ogUrl = $derived(
    `${siteUrl}/og?title=${encodeURIComponent(data.title || 'Gallery - xians')}&description=${encodeURIComponent(data.description || 'Shared media gallery')}`
  );

  async function fetchGallery(silent = false) {
    if (!silent) loading = true;
    loadError = null;
    try {
      const res = await fetch(`${API_BASE}/api/g/${data.slug}`, { credentials: 'include' });
      if (res.status === 401) {
        // Not unlocked (or the cookie was dropped) — show the password gate.
        unlocked = false;
        galleryData = null;
        return;
      }
      if (res.status === 410) {
        loadError = 'expired';
        return;
      }
      if (res.status === 404) {
        loadError = 'notfound';
        return;
      }
      if (!res.ok) {
        loadError = 'failed';
        return;
      }
      const json = await res.json();
      galleryData = {
        files: json.files || [],
        createdAt: json.createdAt,
        expiresAt: json.expiresAt,
        downloadCount: json.downloadCount ?? 0,
        maxDownloads: json.maxDownloads ?? null,
        downloadLimitReached: json.downloadLimitReached ?? false,
      };
      unlocked = true;
    } catch {
      loadError = 'failed';
    } finally {
      if (!silent) loading = false;
    }
  }

  async function handleUnlocked() {
    // Silent re-fetch: keep the gate (and its "Checking..." state) visible
    // until the fresh unlock cookie returns the gallery.
    await fetchGallery(true);
  }

  async function init() {
    if (data.requiresPassword) {
      // The browser may already hold a valid unlock cookie — probe it
      // before deciding to show the gate. Silent so the gate never flickers.
      await fetchGallery(true);
      return;
    }
    if (loading) {
      // SSR couldn't reach the API — retry from the client.
      await fetchGallery();
    }
  }

  onMount(() => {
    void init();
  });

  // The grid is the only top-aligned state; loading, gates and errors center
  // vertically so short content never leaves an awkward gap under the header.
  const showGrid = $derived(
    !loading &&
      !loadError &&
      unlocked &&
      galleryData !== null &&
      galleryData.files.length > 0 &&
      !galleryData.downloadLimitReached
  );
</script>

<svelte:head>
  <title>{data.title || 'Gallery - xians'}</title>
  <meta name="description" content={data.description || 'Shared media gallery'} />
  <meta name="robots" content="index, follow" />
  <meta property="og:title" content={data.title || 'Gallery - xians'} />
  <meta property="og:description" content={data.description || 'Shared media gallery'} />
  <meta property="og:type" content="website" />
  <meta property="og:url" content={`${page.url.origin}/g/${data.slug}`} />
  <meta property="og:image" content={ogUrl} />
  <meta property="og:image:width" content="1200" />
  <meta property="og:image:height" content="630" />
  <meta name="twitter:card" content="summary_large_image" />
  <meta name="twitter:title" content={data.title || 'Gallery - xians'} />
  <meta name="twitter:description" content={data.description || 'Shared media gallery'} />
</svelte:head>

<SiteHeader />

<div class="relative flex flex-col bg-surface">
  <!-- Identical box in every state; only inner alignment switches, so state
       swaps never move the container or the footer (CLS stays 0). -->
  <div
    class={showGrid
      ? 'relative mx-auto flex w-full max-w-6xl flex-col fill-viewport px-5 pb-20 pt-8 md:px-8'
      : 'relative mx-auto flex w-full max-w-6xl flex-col fill-viewport justify-center px-5 py-10 md:px-8'}
  >
    {#if loading}
      <div class="flex items-center justify-center">
        <div class="flex items-center gap-3 text-body">
          <svg class="h-5 w-5 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10" stroke-dasharray="31.4 31.4" stroke-linecap="round"/></svg>
          <span class="text-sm">Loading gallery...</span>
        </div>
      </div>
    {:else if loadError === 'expired'}
      <div class="flex flex-col items-center justify-center gap-6 text-center">
        <div class="flex h-20 w-20 items-center justify-center rounded-full bg-danger-tint text-danger">
          <Icon icon={icons.clock} size={40} />
        </div>
        <div>
          <p class="text-lg font-semibold text-ink">This gallery has expired</p>
          <p class="mx-auto mt-2 max-w-sm text-sm text-body">
            The link has passed its expiration date. Ask the sender for a fresh one.
          </p>
        </div>
        <a href="/" class="btn-primary">Go home</a>
      </div>
    {:else if loadError === 'notfound'}
      <div class="flex flex-col items-center justify-center gap-6 text-center">
        <div class="flex h-20 w-20 items-center justify-center rounded-full bg-surface-alt text-body">
          <Icon icon={icons.alert} size={40} />
        </div>
        <div>
          <p class="text-lg font-semibold text-ink">Gallery not found</p>
          <p class="mx-auto mt-2 max-w-sm text-sm text-body">
            This link may have expired or been removed. Ask the sender for a new one.
          </p>
        </div>
        <a href="/" class="btn-primary">Go home</a>
      </div>
    {:else if loadError}
      <div class="flex flex-col items-center justify-center gap-6 text-center">
        <div class="flex h-20 w-20 items-center justify-center rounded-full bg-danger-tint text-danger">
          <Icon icon={icons.alert} size={40} />
        </div>
        <div>
          <p class="text-lg font-semibold text-ink">Something went wrong</p>
          <p class="mx-auto mt-2 max-w-sm text-sm text-body">Failed to load gallery.</p>
        </div>
        <button onclick={() => fetchGallery()} class="btn-primary gap-2">
          <Icon icon={icons.reload} size={15} />
          Try again
        </button>
      </div>
    {:else if !unlocked}
      <PasswordGate slug={data.slug} onUnlocked={handleUnlocked} />
    {:else if galleryData?.downloadLimitReached}
      <div class="flex flex-col items-center justify-center gap-6 text-center">
        <div class="flex h-20 w-20 items-center justify-center rounded-full bg-accent-tint text-accent">
          <Icon icon={icons.download} size={40} />
        </div>
        <div>
          <p class="text-lg font-semibold text-ink">Download limit reached</p>
          <p class="mx-auto mt-2 max-w-sm text-sm text-body">
            This gallery has reached its maximum number of downloads. Ask the sender for a new link.
          </p>
        </div>
        <a href="/" class="btn-primary">Go home</a>
      </div>
    {:else if galleryData && galleryData.files.length > 0}
      <GalleryGrid
        files={galleryData.files}
        slug={data.slug}
        createdAt={galleryData.createdAt || ''}
        expiresAt={galleryData.expiresAt}
        downloadCount={galleryData.downloadCount}
        maxDownloads={galleryData.maxDownloads}
      />
    {:else if galleryData}
      <div class="flex flex-col items-center justify-center gap-6 text-center">
        <div class="flex h-20 w-20 items-center justify-center rounded-full bg-surface-alt text-body">
          <Icon icon={icons.image} size={40} />
        </div>
        <div>
          <p class="text-lg font-semibold text-ink">No files</p>
          <p class="mx-auto mt-2 max-w-sm text-sm text-body">This gallery has no files yet.</p>
        </div>
        <a href="/" class="btn-primary">Go home</a>
      </div>
    {:else}
      <div class="flex flex-col items-center justify-center gap-6 text-center">
        <div class="flex h-20 w-20 items-center justify-center rounded-full bg-surface-alt text-body">
          <Icon icon={icons.alert} size={40} />
        </div>
        <div>
          <p class="text-lg font-semibold text-ink">Gallery not found</p>
          <p class="mx-auto mt-2 max-w-sm text-sm text-body">
            This link may have expired or been removed. Ask the sender for a new one.
          </p>
        </div>
        <a href="/" class="btn-primary">Go home</a>
      </div>
    {/if}
  </div>
</div>

<SiteFooter />
