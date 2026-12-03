// Hugeicons free set (MIT) — official package: @hugeicons/core-free-icons.
// Only the icons the app uses are re-exported; add more by picking a name from
// node_modules/@hugeicons/core-free-icons/dist/types/index.d.ts.
import {
  Add01Icon,
  AlertCircleIcon,
  ArrowLeft04Icon,
  ArrowRight04Icon,
  CheckIcon,
  Clock01Icon,
  Cancel01Icon,
  Copy01Icon,
  Download01Icon,
  FlashIcon,
  Gif01Icon,
  Image01Icon,
  LockPasswordIcon,
  ReloadIcon,
  Upload01Icon,
  Video01Icon,
} from '@hugeicons/core-free-icons';
import type { IconSvgElement } from '@hugeicons/svelte';

export type IconData = IconSvgElement;

export const icons = {
  add: Add01Icon,
  alert: AlertCircleIcon,
  arrowLeft: ArrowLeft04Icon,
  arrowRight: ArrowRight04Icon,
  check: CheckIcon,
  clock: Clock01Icon,
  close: Cancel01Icon,
  copy: Copy01Icon,
  download: Download01Icon,
  flash: FlashIcon,
  gif: Gif01Icon,
  image: Image01Icon,
  lock: LockPasswordIcon,
  reload: ReloadIcon,
  upload: Upload01Icon,
  video: Video01Icon,
} satisfies Record<string, IconData>;
