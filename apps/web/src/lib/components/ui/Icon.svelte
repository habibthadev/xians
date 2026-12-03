<script lang="ts">
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import type { IconData } from '$lib/icons';

  let {
    icon,
    size = 20,
    strokeWidth = 1.5,
    color = 'currentColor',
    class: className = '',
  }: {
    icon: IconData;
    size?: number;
    strokeWidth?: number;
    color?: string;
    class?: string;
  } = $props();
</script>

<HugeiconsIcon {icon} {size} {strokeWidth} {color} class={className} />
