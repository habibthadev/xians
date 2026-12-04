<script lang="ts">
  import Icon from '$components/ui/Icon.svelte';
  import { icons } from '$lib/icons';
  import type { FileInfo } from '@xians/shared-types';
  import { API_BASE } from '$lib/api/env';

  let {
    file,
    slug,
    onclick,
  }: {
    file: FileInfo;
    slug: string;
    onclick?: () => void;
  } = $props();

  const isVideo = $derived(file.contentType.startsWith('video/'));
  const isGif = $derived(file.contentType === 'image/gif');
  const viewUrl = $derived(`${API_BASE}/api/g/${slug}/files/${file.id}/view`);
  const downloadUrl = $derived(`${API_BASE}/api/g/${slug}/files/${file.id}`);

  let imgFailed = $state(false);
</script>

<div
  role="button"
  tabindex="0"
  class="group relative cursor-pointer overflow-hidden rounded-3xl border border-ink/5 bg-surface-alt shadow-card transition-all duration-300 hover:-translate-y-1 hover:shadow-lift"
  {onclick}
  onkeydown={(e) => e.key === 'Enter' && onclick?.()}
>
  {#if isVideo}
    <div class="flex aspect-video items-center justify-center bg-surface-alt">
      <div class="flex flex-col items-center gap-2 text-accent">
        <Icon icon={icons.video} size={40} />
        <span class="text-xs font-medium text-body">{file.contentType.split('/')[1].toUpperCase()}</span>
      </div>
    </div>
  {:else if imgFailed}
    <div class="flex aspect-square w-full flex-col items-center justify-center gap-2 bg-surface-alt text-body">
      <Icon icon={icons.image} size={40} />
      <span class="text-xs font-medium">{file.contentType.split('/')[1].toUpperCase()}</span>
    </div>
  {:else}
    <img
      src={viewUrl}
      alt={file.originalName}
      loading="lazy"
      onerror={() => (imgFailed = true)}
      class="aspect-square w-full object-cover transition-transform duration-500 group-hover:scale-[1.06]"
    />
  {/if}

  <div class="absolute inset-0 flex items-end bg-ink/75 p-4 opacity-0 transition-opacity duration-300 group-hover:opacity-100">
    <div class="flex w-full items-center justify-between">
      <p class="truncate text-sm font-medium text-white">{file.originalName}</p>
      <a href={downloadUrl} download class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-white/20 text-white transition-colors hover:bg-white/30" onclick={(e) => e.stopPropagation()}>
        <Icon icon={icons.download} size={16} />
      </a>
    </div>
  </div>

  <div class="absolute right-3 top-3">
    <span class="rounded-full bg-ink/70 px-2.5 py-1 text-xs font-medium text-white">
      {(file.sizeBytes / 1024 / 1024).toFixed(1)} MB
    </span>
  </div>
</div>
