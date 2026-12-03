import gsap from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { browser } from '$app/environment';

let registered = false;

function register() {
  if (!registered) {
    gsap.registerPlugin(ScrollTrigger);
    registered = true;
  }
}

function prefersReducedMotion(): boolean {
  return browser && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

export interface RevealOptions {
  /** Distance the elements rise from, in px. */
  y?: number;
  /** Delay between each [data-reveal] child. */
  stagger?: number;
  duration?: number;
  /** ScrollTrigger start position, e.g. 'top 80%'. */
  start?: string;
}

/**
 * Scroll-triggered entrance: hides [data-reveal] descendants that are still
 * below the fold, then animates them in as the container enters the viewport.
 * Elements already on screen are never hidden, so anchor jumps, scroll
 * restoration and fast scrolling can never strand content at opacity 0.
 * Without JS the page stays fully readable.
 *
 * Usage: <section use:reveal> … <div data-reveal> … </div> </section>
 */
export function reveal(node: HTMLElement, options: RevealOptions = {}) {
  if (!browser || prefersReducedMotion()) return {};
  register();

  const targets = Array.from(node.querySelectorAll<HTMLElement>('[data-reveal]'));
  if (targets.length === 0) return {};

  const y = options.y ?? 32;
  const duration = options.duration ?? 0.7;
  const stagger = options.stagger ?? 0.12;
  const startRatio = 0.82;

  // Only hide what sits below the start line right now.
  const pending = targets.filter(
    (el) => el.getBoundingClientRect().top > window.innerHeight * startRatio
  );
  if (pending.length === 0) return {};

  const ctx = gsap.context(() => {
    gsap.set(pending, { y, opacity: 0 });
  }, node);

  const observer = new IntersectionObserver(
    (entries) => {
      if (!entries.some((entry) => entry.isIntersecting)) return;
      observer.disconnect();
      gsap.to(pending, {
        y: 0,
        opacity: 1,
        duration,
        stagger,
        ease: 'power3.out',
        onComplete: () => gsap.set(pending, { clearProps: 'transform' }),
      });
    },
    { rootMargin: `0px 0px -${Math.round((1 - startRatio) * 100)}% 0px` }
  );
  observer.observe(node);

  return {
    destroy: () => {
      observer.disconnect();
      gsap.killTweensOf(pending);
      ctx.revert();
    },
  };
}

/**
 * Counts a number up from zero when it scrolls into view. The markup keeps
 * the final value, so reduced-motion users and no-JS users see it intact.
 *
 * Usage: <span use:countUp={{ value: 100, suffix: 'MB' }}>100MB</span>
 */
export function countUp(
  node: HTMLElement,
  options: { value: number; suffix?: string; duration?: number }
) {
  if (!browser || prefersReducedMotion()) return {};
  register();

  const { value, suffix = '', duration = 1.4 } = options;
  if (value === 0) return {};

  const counter = { v: 0 };
  const ctx = gsap.context(() => {
    gsap.to(counter, {
      v: value,
      duration,
      ease: 'power2.out',
      snap: { v: 1 },
      onUpdate: () => {
        node.textContent = `${Math.round(counter.v)}${suffix}`;
      },
      scrollTrigger: {
        trigger: node,
        start: 'top 88%',
        once: true,
      },
    });
  }, node);

  return { destroy: () => ctx.revert() };
}
