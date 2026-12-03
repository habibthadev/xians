<script lang="ts">
  const year = new Date().getFullYear();

  const productLinks = [
    { href: '/#features', label: 'Features' },
    { href: '/#how-it-works', label: 'How it works' },
    { href: '/#faq', label: 'FAQ' },
    { href: '/upload', label: 'Upload files' },
  ];
</script>

<footer class="border-t border-ink/5 bg-surface-alt">
  <div class="container-narrow py-10">
    <div class="flex flex-col gap-7 md:flex-row md:items-center md:justify-between">
      <div>
        <a href="/" class="font-ui text-lg font-bold tracking-tight text-ink transition-opacity hover:opacity-80">xians</a>
        <p class="mt-2 max-w-xs text-sm leading-relaxed text-body">
          Share files. Get a link. Done. No accounts, no compression, no hassle.
        </p>
      </div>

      <nav aria-label="Footer">
        <ul class="flex flex-wrap gap-x-8 gap-y-3">
          {#each productLinks as link}
            <li>
              <a href={link.href} class="text-sm font-medium text-body transition-colors hover:text-ink">{link.label}</a>
            </li>
          {/each}
        </ul>
      </nav>
    </div>

    <div class="mt-8 flex flex-col gap-2 border-t border-ink/5 pt-6 text-xs text-body md:flex-row md:items-center md:justify-between">
      <p>&copy; {year} xians. Files served at full quality, always.</p>
      <p>
        Built by
        <a href="https://habibthadev.tech" target="_blank" rel="noopener noreferrer" class="text-ink underline-offset-2 transition-opacity hover:opacity-80 hover:underline">
          habibthadev
        </a>
      </p>
    </div>
  </div>
</footer>
