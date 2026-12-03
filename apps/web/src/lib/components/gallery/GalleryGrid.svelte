<script lang="ts">
  import { tick } from 'svelte';
  import gsap from 'gsap';
  import type { FileInfo } from '@xians/shared-types';
  import MediaCard from './MediaCard.svelte';
  import Lightbox from './Lightbox.svelte';
  import Icon from '$components/ui/Icon.svelte';
  import { icons } from '$lib/icons';
  import { API_BASE } from '$lib/api/env';

  let {
    files,
    slug,
    createdAt,
    expiresAt,
    downloadCount,
    maxDownloads,
  }: {
    files: FileInfo[];
    slug: string;
    createdAt: string;
    expiresAt: string | null;
    downloadCount: number;
    maxDownloads: number | null;
  } = $props();

  let grid: HTMLDivElement;
  let lightboxFile: FileInfo | null = $state(null);

  const reducedMotion = $derived(
    typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
  );

  $effect(() => {
    if (reducedMotion || !grid) return;
    const ctx = gsap.context(() => {
      gsap.fromTo(
        grid.children,
        { y: 30, opacity: 0 },
        { y: 0, opacity: 1, duration: 0.4, stagger: 0.06, ease: 'power3.out' }
      );
    }, grid);
    return () => ctx.revert();
  });

  const zipUrl = $derived(`${API_BASE}/api/g/${slug}/zip`);
  const totalSize = $derived(files.reduce((sum, f) => sum + f.sizeBytes, 0));
</script>

<div>
  <div class="mb-8 rounded-[1.5rem] border border-ink/5 bg-surface p-6 shadow-card md:p-7">
    <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
      <div class="flex items-start gap-4">
        <span class="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-accent-tint text-accent shadow-card">
          <Icon icon={icons.image} size={22} />
        </span>
        <div>
          <p class="font-display text-2xl text-ink uppercase">Gallery</p>
          <div class="mt-3 flex flex-wrap gap-2">
            <span class="inline-flex items-center gap-1.5 rounded-full bg-accent-tint px-3 py-1.5 text-xs font-medium text-accent">
              <Icon icon={icons.image} size={13} />
              {files.length} file{files.length !== 1 ? 's' : ''}
            </span>
            <span class="inline-flex items-center gap-1.5 rounded-full border border-line bg-surface-alt px-3 py-1.5 text-xs font-medium text-body">
              {(totalSize / 1024 / 1024).toFixed(1)} MB total
            </span>
            {#if expiresAt}
              <span class="inline-flex items-center gap-1.5 rounded-full border border-line bg-surface-alt px-3 py-1.5 text-xs font-medium text-body">
                <Icon icon={icons.clock} size={13} />
                Expires {new Date(expiresAt).toLocaleDateString()}
              </span>
            {/if}
            {#if maxDownloads != null && maxDownloads > 0}
              <span class="inline-flex items-center gap-1.5 rounded-full border border-line bg-surface-alt px-3 py-1.5 text-xs font-medium text-body">
                <Icon icon={icons.download} size={13} />
                {downloadCount}/{maxDownloads} downloads
              </span>
            {/if}
          </div>
        </div>
      </div>
      <a href={zipUrl} class="btn-primary shrink-0">
        <Icon icon={icons.download} size={15} />
        Download all
      </a>
    </div>
  </div>

  <div bind:this={grid} class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
    {#each files as file}
      <MediaCard {file} {slug} onclick={() => (lightboxFile = file)} />
    {/each}
  </div>
</div>

{#if lightboxFile}
  <Lightbox file={lightboxFile} {slug} onclose={() => (lightboxFile = null)} />
{/if}
