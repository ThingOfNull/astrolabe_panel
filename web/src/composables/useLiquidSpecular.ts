/**
 * Delegated pointer-tracking specular highlight engine for Liquid Glass surfaces.
 *
 * Uses a single passive pointermove listener on document + rAF throttling so
 * dozens of .liquid-glass cards and pills enjoy smooth 60fps cursor-reactive
 * caustic reflections with zero per-card listener overhead.
 */

export function mountLiquidSpecular(): () => void {
  if (typeof window === 'undefined' || typeof document === 'undefined') {
    return () => {};
  }
  const prefersReduced =
    window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const coarsePointer = window.matchMedia && window.matchMedia('(pointer: coarse)').matches;
  if (prefersReduced || coarsePointer) {
    return () => {};
  }

  let activeEl: HTMLElement | null = null;
  let pendingX = 0;
  let pendingY = 0;
  let rafId: number | null = null;

  function clearActive(): void {
    if (activeEl) {
      activeEl.style.removeProperty('--lg-hover');
      activeEl = null;
    }
  }

  function flush(): void {
    rafId = null;
    if (!activeEl) return;
    const rect = activeEl.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) return;
    const x = Math.round(pendingX - rect.left);
    const y = Math.round(pendingY - rect.top);
    activeEl.style.setProperty('--lg-x', `${x}px`);
    activeEl.style.setProperty('--lg-y', `${y}px`);
    activeEl.style.setProperty('--lg-hover', '1');
  }

  function onPointerMove(e: PointerEvent): void {
    if (e.pointerType === 'touch') return;
    const target = e.target as HTMLElement | null;
    const nextEl = target?.closest?.('.liquid-glass') as HTMLElement | null;

    if (nextEl !== activeEl) {
      clearActive();
      activeEl = nextEl;
    }
    if (!activeEl) return;

    pendingX = e.clientX;
    pendingY = e.clientY;
    if (rafId === null) {
      rafId = window.requestAnimationFrame(flush);
    }
  }

  function onPointerLeave(): void {
    clearActive();
  }

  document.addEventListener('pointermove', onPointerMove, { passive: true });
  document.addEventListener('pointerleave', onPointerLeave, { passive: true });
  window.addEventListener('blur', onPointerLeave, { passive: true });

  return () => {
    document.removeEventListener('pointermove', onPointerMove);
    document.removeEventListener('pointerleave', onPointerLeave);
    window.removeEventListener('blur', onPointerLeave);
    if (rafId !== null) {
      window.cancelAnimationFrame(rafId);
      rafId = null;
    }
    clearActive();
  };
}
