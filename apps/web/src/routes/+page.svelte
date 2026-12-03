<script lang="ts">
  import gsap from 'gsap';
  import SiteHeader from '$components/ui/SiteHeader.svelte';
  import SiteFooter from '$components/ui/SiteFooter.svelte';
  import Icon from '$components/ui/Icon.svelte';
  import FeatureVisual from '$components/landing/FeatureVisual.svelte';
  import { icons } from '$lib/icons';
  import { reveal, countUp } from '$animations/reveal';

  let openFaq: number | null = $state(null);
  let hero: HTMLElement;

  const faqs = [
    { q: 'What is xians?', a: 'Upload files, get a shareable link. No accounts, no compression, no hassle. That is the whole thing.' },
    { q: 'How long do links last?', a: 'You choose: 24 hours, 7 days, 30 days, or keep them forever. You can also limit by download count.' },
    { q: 'Is there a file size limit?', a: 'Each file can be up to 100MB. You can upload up to 20 files per batch.' },
    { q: 'Can I password-protect my links?', a: 'Yes. Add a password during upload. Only people with the password can access the files.' },
    { q: 'How do I delete my files?', a: 'Save the owner token shown after upload. Use it to delete files anytime before they expire.' },
  ];

  const heroChips = [
    { icon: icons.upload, label: '100MB per file', tint: 'bg-ill-blue/50' },
    { icon: icons.lock, label: 'Password protection', tint: 'bg-ill-mint/50' },
    { icon: icons.clock, label: 'Expiring links', tint: 'bg-ill-orange/40' },
  ];

  const features = [
    {
      mock: 'speed' as const,
      title: 'Built for speed',
      body: 'Direct-to-cloud uploads mean no waiting. Files are served at full quality, every time.',
      points: [
        'Direct-to-cloud uploads, zero server buffering',
        'Full quality — no compression, ever',
        'Up to 100MB per file, 20 files per batch',
        'Preview in the browser, download when you need it',
      ],
    },
    {
      mock: 'rules' as const,
      title: 'Your files, your rules',
      body: 'Password protection, expiring links, download limits. Full control over how your files are shared.',
      points: [
        'Password-protect any gallery',
        'Links expire after 24 hours, 7 days, 30 days — or never',
        'Cap the number of downloads',
        'Delete anytime with your owner token',
      ],
    },
    {
      mock: 'simple' as const,
      title: 'Simple as it gets',
      body: 'No accounts, no sign-ups, no tracking. Just upload and share. That is the whole promise.',
      points: [
        'No accounts, no sign-ups, no tracking',
        'Drag, click, or paste — works on any device',
        'Recipients download with no sign-up',
        'Viewing never counts against download limits',
      ],
    },
  ];

  const stats = [
    { value: 100, suffix: 'MB', label: 'Maximum file size' },
    { value: 20, suffix: '', label: 'Files per batch' },
    { value: 0, suffix: '', label: 'Accounts required' },
    { value: 4, suffix: '', label: 'Link lifetimes' },
  ];

  const steps = [
    { title: 'Drop your files', body: 'Drag, click, or paste. Works on any device. Up to 20 files, 100MB each.', color: 'bg-accent text-white' },
    { title: 'Get your link', body: 'Set options like password or expiry. Copy the shareable link.', color: 'bg-ink text-white' },
    { title: 'Share it', body: 'Send the link anywhere. Recipients download at full quality, no sign-up required.', color: 'bg-ill-mint text-ink' },
  ];

  $effect(() => {
    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const ctx = gsap.context(() => {
      if (reduced) return;

      gsap.fromTo(
        '.animate-up',
        { y: 24, opacity: 0 },
        { y: 0, opacity: 1, duration: 0.6, stagger: 0.1, ease: 'power3.out' }
      );
    }, hero);
    return () => ctx.revert();
  });
</script>

<svelte:head>
  <title>xians — Share files. Get a link. Done.</title>
</svelte:head>

<SiteHeader />

<section
  bind:this={hero}
  class="relative flex fill-viewport flex-col overflow-hidden bg-surface pt-12 pb-14 md:pt-14 md:pb-16"
>
  <div class="container-narrow relative my-auto flex flex-col items-center text-center">
    <div class="animate-up inline-flex items-center gap-2 rounded-full border border-accent/15 bg-accent-tint px-5 py-2.5 text-sm font-medium text-accent">
      <Icon icon={icons.flash} size={15} />
      Say hello to xians — your file companion
    </div>

    <h1 class="animate-up heading-xl mt-6 max-w-4xl text-ink">
      Share files.<br />Get a link.<br /><span class="text-accent">Done.</span>
    </h1>

    <p class="animate-up mt-5 max-w-md text-base leading-relaxed text-body">
      Upload files and get a shareable link instantly. No accounts, no compression, no quality loss.
    </p>

    <div class="animate-up mt-7 flex flex-col gap-4 sm:flex-row">
      <a href="/upload" class="btn-primary !px-8 !py-3.5">
        Start uploading
      </a>
      <a href="#how-it-works" class="btn-secondary !px-8 !py-3.5">
        How it works
      </a>
    </div>

    <div class="animate-up mt-7 flex flex-wrap items-center justify-center gap-3">
      {#each heroChips as chip}
        <span class="flex items-center gap-2.5 rounded-full border border-line bg-surface px-4 py-2.5 shadow-card transition-all duration-300 hover:-translate-y-0.5 hover:shadow-lift">
          <span class="flex h-8 w-8 items-center justify-center rounded-full {chip.tint}">
            <Icon icon={chip.icon} size={16} class="text-ink" />
          </span>
          <span class="text-sm font-medium text-ink">{chip.label}</span>
        </span>
      {/each}
    </div>

  </div>
</section>

<section class="section-gap bg-surface-alt" id="features">
  <div class="container-narrow" use:reveal={{ stagger: 0.14 }}>
    <div class="mb-14 flex flex-col gap-6 md:flex-row md:items-end md:justify-between" data-reveal>
      <div>
        <p class="eyebrow">Features</p>
        <h2 class="heading-lg mt-4 max-w-2xl text-ink">More than file sharing</h2>
      </div>
      <p class="max-w-md text-base leading-relaxed text-body">
        Upload files, share links, manage access, and track downloads. Everything you need, nothing you do not.
      </p>
    </div>

    <div class="space-y-14 md:space-y-20">
      {#each features as feature, i}
        <div class="flex flex-col items-center gap-8 md:flex-row md:gap-14">
          <div class="w-full md:w-[46%] {i % 2 === 1 ? 'md:order-2' : ''}" data-reveal>
            <FeatureVisual variant={feature.mock} />
          </div>
          <div class="w-full md:w-[54%] {i % 2 === 1 ? 'md:order-1' : ''}" data-reveal>
            <h3 class="heading-md text-ink">{feature.title}</h3>
            <p class="mt-4 max-w-lg text-base leading-relaxed text-body">{feature.body}</p>
            <ul class="mt-6 space-y-3">
              {#each feature.points as point}
                <li class="flex items-start gap-3">
                  <span class="mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-accent-tint text-accent">
                    <Icon icon={icons.check} size={12} />
                  </span>
                  <span class="text-sm leading-relaxed text-body">{point}</span>
                </li>
              {/each}
            </ul>
          </div>
        </div>
      {/each}
    </div>
  </div>
</section>

<section class="relative overflow-hidden bg-accent py-20 md:py-24">
  <div class="container-narrow relative" use:reveal={{ stagger: 0.1 }}>
    <div class="mb-12 flex flex-col gap-5 md:flex-row md:items-end md:justify-between" data-reveal>
      <div>
        <p class="text-xs font-semibold tracking-[0.18em] text-white/70 uppercase">The real limits</p>
        <h2 class="heading-lg mt-4 max-w-2xl text-white">Built for sharing, not signing up</h2>
      </div>
      <p class="max-w-md text-base leading-relaxed text-white/85">
        Stated plainly: what you can upload, how long it lasts, who can open it.
      </p>
    </div>
    <div class="grid grid-cols-2 gap-x-8 gap-y-10 md:grid-cols-4">
      {#each stats as stat}
        <div class="border-t-2 border-white/30 pt-5" data-reveal>
          <p class="font-display text-5xl leading-none text-white md:text-6xl" use:countUp={{ value: stat.value, suffix: stat.suffix }}>
            {stat.value}{stat.suffix}
          </p>
          <p class="mt-3 text-sm text-white">{stat.label}</p>
        </div>
      {/each}
    </div>
  </div>
</section>

<section class="section-gap bg-surface" id="how-it-works">
  <div class="container-narrow" use:reveal={{ stagger: 0.14 }}>
    <div class="mb-14 flex flex-col gap-6 md:flex-row md:items-end md:justify-between" data-reveal>
      <div>
        <p class="eyebrow">Three steps</p>
        <h2 class="heading-lg mt-4 text-ink">How it works</h2>
      </div>
      <p class="max-w-md text-base leading-relaxed text-body">
        That is it — drop your files, set the rules, send the link.
      </p>
    </div>

    <div class="relative grid gap-6 md:grid-cols-3 md:gap-8">
      <div class="absolute top-8 right-10 left-10 hidden h-0.5 bg-ink/10 md:block" aria-hidden="true"></div>
      {#each steps as step, i}
        <div
          class="relative rounded-3xl border border-ink/5 bg-surface-alt p-7 transition-all duration-300 hover:-translate-y-1 hover:shadow-lift"
          data-reveal
        >
          <div class="relative z-10 flex h-14 w-14 items-center justify-center rounded-2xl font-display text-2xl {step.color} shadow-card">
            {i + 1}
          </div>
          <h3 class="mt-6 font-display text-xl text-ink uppercase">{step.title}</h3>
          <p class="mt-3 text-sm leading-relaxed text-body">{step.body}</p>
        </div>
      {/each}
    </div>
  </div>
</section>

<section class="section-gap bg-surface-alt" id="faq">
  <div class="container-narrow" use:reveal={{ stagger: 0.1 }}>
    <div class="grid gap-10 md:grid-cols-[minmax(0,1fr)_minmax(0,1.5fr)] md:gap-16">
      <div class="relative" data-reveal>
        <p class="eyebrow">FAQ</p>
        <h2 class="heading-lg mt-4 text-ink">Frequently asked questions</h2>
        <p class="mt-5 max-w-sm text-base leading-relaxed text-body">
          Everything you might want to know before you drop your first file.
        </p>
        <span class="pointer-events-none absolute -bottom-16 left-0 hidden font-display text-[10rem] leading-none text-accent/10 select-none md:block" aria-hidden="true">?</span>
      </div>

      <div class="space-y-3">
        {#each faqs as faq, i}
          <div class="overflow-hidden rounded-2xl border border-ink/5 bg-surface transition-shadow duration-300 hover:shadow-card" data-reveal>
            <button
              onclick={() => openFaq = openFaq === i ? null : i}
              aria-expanded={openFaq === i}
              class="flex w-full items-center justify-between gap-4 px-5 py-4 text-left md:px-6"
            >
              <span class="text-base font-medium text-ink">{faq.q}</span>
              <span
                class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-accent text-white transition-transform duration-300 {openFaq === i ? 'rotate-45' : ''}"
                aria-hidden="true"
              >
                <Icon icon={icons.add} size={20} />
              </span>
            </button>
            <div class="grid transition-[grid-template-rows] duration-300 ease-out motion-reduce:transition-none {openFaq === i ? 'grid-rows-[1fr]' : 'grid-rows-[0fr]'}">
              <div class="overflow-hidden">
                <p class="px-5 pb-5 pr-16 text-sm leading-relaxed text-body md:px-6">{faq.a}</p>
              </div>
            </div>
          </div>
        {/each}
      </div>
    </div>
  </div>
</section>

<section class="section-gap bg-surface">
  <div class="container-narrow grid items-center gap-12 md:grid-cols-2 md:gap-16" use:reveal={{ stagger: 0.18 }}>
    <div class="max-w-xl" data-reveal>
      <p class="eyebrow">Get started</p>
      <h2 class="heading-lg mt-4 text-ink">Ready to share?</h2>
      <p class="mt-5 max-w-lg text-base leading-relaxed text-body">
        Drop your first file in and get a link back in seconds. No account, no wait.
      </p>
      <div class="mt-8 flex flex-wrap gap-4">
        <a href="/upload" class="btn-primary !px-8 !py-3.5">
          Start uploading
        </a>
        <a href="#how-it-works" class="btn-secondary !px-8 !py-3.5">
          See how it works
        </a>
      </div>
    </div>

    <div class="relative mx-auto w-full max-w-sm" data-reveal aria-hidden="true">
      <div class="rounded-2xl rounded-br-md border border-line bg-surface p-4 shadow-card">
        <p class="text-[11px] font-semibold tracking-[0.16em] text-accent uppercase">Your link</p>
        <p class="mt-1.5 truncate font-mono text-sm font-medium text-ink">xians.vercel.app/g/8k2m-q7f</p>
      </div>
      <div class="mt-4 ml-auto w-[88%] rounded-2xl rounded-bl-md bg-accent p-4 text-white shadow-card">
        <p class="text-sm leading-relaxed">Recipients view at full quality — no account, no wait.</p>
      </div>
      <div class="mt-4 w-[80%] rounded-2xl rounded-br-md border border-line bg-surface p-4 shadow-card">
        <p class="text-sm leading-relaxed text-ink">Password protected, expires in 7 days <span class="text-ill-mint">✓</span></p>
      </div>
    </div>
  </div>
</section>

<SiteFooter />
