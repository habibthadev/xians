<script lang="ts">
  import gsap from 'gsap';
  import Icon from '$components/ui/Icon.svelte';
  import { icons } from '$lib/icons';
  import type { FileInfo } from '@xians/shared-types';
  import { API_BASE } from '$lib/api/env';

  let {
    file,
    slug,
    onclose,
  }: {
    file: FileInfo;
    slug: string;
    onclose: () => void;
  } = $props();

  let overlay: HTMLDivElement;
  let content: HTMLDivElement;

  const viewUrl = $derived(`${API_BASE}/api/g/${slug}/files/${file.id}/view`);
  const downloadUrl = $derived(`${API_BASE}/api/g/${slug}/files/${file.id}`);
  const isVideo = $derived(file.contentType.startsWith('video/'));

  let failed = $state(false);

  $effect(() => {
    file.id;
    failed = false;
  });

  $effect(() => {
    const ctx = gsap.context(() => {
      gsap.fromTo(overlay, { opacity: 0 }, { opacity: 1, duration: 0.2 });
      gsap.fromTo(content, { scale: 0.95, opacity: 0 }, { scale: 1, opacity: 1, duration: 0.3, ease: 'power3.out' });
    });

    function handleKey(e: KeyboardEvent) {
      if (e.key === 'Escape') onclose();
    }
    window.addEventListener('keydown', handleKey);

    return () => {
      ctx.revert();
      window.removeEventListener('keydown', handleKey);
    };
  });

  function close() {
    gsap.to(overlay, { opacity: 0, duration: 0.2 });
    gsap.to(content, { scale: 0.95, opacity: 0, duration: 0.2, onComplete: onclose });
  }
</script>

<div
  bind:this={overlay}
  class="fixed inset-0 z-50 flex items-center justify-center bg-ink/80 p-4 backdrop-blur-sm"
  onclick={close}
  onkeydown={(e) => e.key === 'Escape' && close()}
  role="dialog"
  tabindex="-1"
>
  <div
    bind:this={content}
    class="relative max-h-[90vh] max-w-[90vw] overflow-hidden rounded-3xl bg-surface"
    onclick={(e) => e.stopPropagation()}
  >
    <div class="flex items-center justify-between border-b border-surface-alt px-6 py-4">
      <p class="truncate text-sm font-medium text-ink">{file.originalName}</p>
      <div class="flex items-center gap-3">
        <a
          href={downloadUrl}
          download
          class="btn-primary !px-4 !py-2 !text-xs"
        >
          <Icon icon={icons.download} size={14} />
          Download
        </a>
        <button onclick={close} class="flex h-9 w-9 items-center justify-center rounded-full text-body transition-colors hover:bg-surface-alt hover:text-ink" aria-label="Close">
          <Icon icon={icons.close} size={20} />
        </button>
      </div>
    </div>
    <div class="flex items-center justify-center p-4">
      {#if failed}
        <div class="flex flex-col items-center gap-4 rounded-3xl bg-surface-alt px-10 py-12 text-center">
          <Icon icon={isVideo ? icons.video : icons.image} size={48} />
          <p class="text-sm text-body">Preview unavailable — your browser can't open this format.</p>
          <a href={downloadUrl} download class="btn-primary !px-4 !py-2 !text-xs">Download</a>
        </div>
      {:else if isVideo}
        <video src={viewUrl} controls onerror={() => (failed = true)} class="max-h-[70vh] max-w-full rounded-xl"></video>
      {:else}
        <img src={viewUrl} alt={file.originalName} onerror={() => (failed = true)} class="max-h-[70vh] max-w-full rounded-xl object-contain" />
      {/if}
    </div>
  </div>
</div>
