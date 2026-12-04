<script lang="ts">
  import gsap from 'gsap';
  import Icon from '$components/ui/Icon.svelte';
  import { icons } from '$lib/icons';
  import { ACCEPT } from '$lib/api/formats';

  let {
    onFilesSelected,
  }: {
    onFilesSelected: (files: File[]) => void;
  } = $props();

  let isDragging = $state(false);
  let zone: HTMLDivElement;
  let input: HTMLInputElement;

  $effect(() => {
    const ctx = gsap.context(() => {
      gsap.set(zone, { transformStyle: 'preserve-3d', willChange: 'transform, border-color' });
    }, zone);
    return () => ctx.revert();
  });

  function handleDragOver(e: DragEvent) {
    e.preventDefault();
    if (!isDragging) {
      isDragging = true;
      gsap.to(zone, { scale: 1.01, borderColor: '#2F6FEB', duration: 0.2, ease: 'power2.out' });
    }
  }

  function handleDragLeave() {
    isDragging = false;
    gsap.to(zone, { scale: 1, borderColor: 'rgba(11,18,32,0.15)', duration: 0.2, ease: 'power2.out' });
  }

  function handleDrop(e: DragEvent) {
    e.preventDefault();
    isDragging = false;
    gsap.to(zone, { scale: 1, duration: 0.2 });
    const files = Array.from(e.dataTransfer?.files || []);
    if (files.length > 0) onFilesSelected(files);
  }

  function handleFilePick(e: Event) {
    const files = Array.from((e.target as HTMLInputElement).files || []);
    if (files.length > 0) onFilesSelected(files);
  }

  function handlePaste(e: ClipboardEvent) {
    const items = Array.from(e.clipboardData?.items || []);
    const files: File[] = [];
    for (const item of items) {
      if (item.kind === 'file') {
        const file = item.getAsFile();
        if (file) files.push(file);
      }
    }
    if (files.length > 0) onFilesSelected(files);
  }
</script>

<svelte:window onpaste={handlePaste} />

<div
  bind:this={zone}
  role="button"
  tabindex="0"
  class={[
    'flex w-full cursor-pointer flex-col items-center gap-5 rounded-3xl border-2 border-dashed p-10 text-center transition-all duration-300 md:p-14',
    isDragging
      ? '!border-accent !bg-accent/5'
      : 'border-ink/15 bg-surface hover:border-accent/50 hover:bg-accent/5',
  ]}
  ondragover={handleDragOver}
  ondragleave={handleDragLeave}
  ondrop={handleDrop}
  onclick={() => input.click()}
  onkeydown={(e) => e.key === 'Enter' && input.click()}
>
  <span class="flex h-16 w-16 items-center justify-center rounded-2xl bg-accent text-white shadow-card">
    <Icon icon={icons.upload} size={30} />
  </span>
  <div>
    <p class="text-lg font-semibold text-ink">Drop files here</p>
    <p class="mt-2 text-sm text-body">or click to browse - paste from clipboard</p>
  </div>
  <div class="mt-2 flex flex-wrap items-center justify-center gap-2 text-xs text-body">
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">JPG</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">PNG</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">WebP</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">AVIF</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">GIF</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">HEIC</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">MP4</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">MOV</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">WebM</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">MKV</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">AVI</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5">3GP</span>
    <span class="rounded-full border border-line bg-surface px-3 py-1.5" title="BMP, TIFF, HEIF, MPEG, OGV, M4V">+6 more</span>
    <span>up to 100MB each</span>
  </div>
  <input bind:this={input} type="file" class="hidden" multiple accept={ACCEPT} onchange={handleFilePick} />
</div>
