<script lang="ts">
  import Dropzone from '$components/upload/Dropzone.svelte';
  import FileQueue from '$components/upload/FileQueue.svelte';
  import UploadSettings from '$components/upload/UploadSettings.svelte';
  import UploadSuccess from '$components/upload/UploadSuccess.svelte';
  import SiteHeader from '$components/ui/SiteHeader.svelte';
  import SiteFooter from '$components/ui/SiteFooter.svelte';
  import Icon from '$components/ui/Icon.svelte';
  import { icons } from '$lib/icons';

  let files: File[] = $state([]);
  let step: 'drop' | 'queue' | 'settings' | 'success' = $state('drop');
  let batchId: string = $state('');
  let slug: string = $state('');
  let ownerToken: string = $state('');

  const stepLabels = ['Upload', 'Options', 'Share'] as const;
  const stepIndex: Record<string, number> = { drop: 0, queue: 0, settings: 1, success: 2 };
  const activeStep = $derived(stepIndex[step]);

  function handleFilesSelected(selected: File[]) {
    files = selected;
    step = 'queue';
  }

  function handleComplete(slug_: string, ownerToken_: string) {
    slug = slug_;
    ownerToken = ownerToken_;
    step = 'success';
  }

  function handleBack() {
    files = [];
    step = 'drop';
  }
</script>

<svelte:head>
  <title>Upload - xians</title>
</svelte:head>

<SiteHeader />

<div class="relative flex fill-viewport flex-col bg-surface px-5 py-12">
  <div class="relative mx-auto my-auto w-full max-w-2xl">
    <div class="w-full rounded-[1.75rem] border border-ink/5 bg-surface/90 px-6 py-8 shadow-window backdrop-blur-sm md:px-10 md:py-10">
      <div class="mb-10 w-full">
        <div class="flex items-center justify-between">
          {#each stepLabels as label, i}
            <div class="flex items-center gap-2.5 {i < stepLabels.length - 1 ? 'flex-1' : ''}">
              <span
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-xs font-bold transition-colors duration-300
                  {i <= activeStep ? 'bg-accent text-white shadow-card' : 'border border-line bg-surface-alt text-body'}"
              >
                {#if i < activeStep}
                  <Icon icon={icons.check} size={14} />
                {:else}
                  {i + 1}
                {/if}
              </span>
              <span class="hidden text-xs font-medium sm:block {i <= activeStep ? 'text-ink' : 'text-body'}">{label}</span>
              {#if i < stepLabels.length - 1}
                <span class="mx-2 h-0.5 flex-1 {i < activeStep ? 'bg-accent' : 'bg-line'}"></span>
              {/if}
            </div>
          {/each}
        </div>
      </div>

      {#if step === 'drop'}
        <div class="mb-10 w-full text-center">
          <p class="heading-md text-ink">Upload files</p>
          <p class="mt-3 text-sm text-body">Drop your files to get started.</p>
        </div>
        <Dropzone onFilesSelected={handleFilesSelected} />
      {:else if step === 'queue'}
        <div class="w-full text-center">
          <p class="heading-md text-ink">Your files</p>
          <p class="mt-3 text-sm text-body">{files.length} file{files.length !== 1 ? 's' : ''} selected</p>
        </div>
        <div class="mt-8 w-full">
          <FileQueue
            {files}
            onBatchInit={(id: string) => (batchId = id)}
            onBack={handleBack}
            onProceed={() => (step = 'settings')}
          />
        </div>
      {:else if step === 'settings'}
        <UploadSettings {batchId} onComplete={handleComplete} onBack={() => (step = 'queue')} />
      {:else if step === 'success'}
        <UploadSuccess {slug} {ownerToken} onNewUpload={handleBack} />
      {/if}
    </div>
  </div>
</div>

<SiteFooter />
