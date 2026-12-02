import type { Rect } from './types';
import { DESIGN_GRID_HEIGHT, DESIGN_GRID_WIDTH } from './types';

/** Snap px to nearest grid multiple. */
export function snap(valuePx: number, basePx: number): number {
  if (basePx <= 0) return Math.round(valuePx);
  return Math.round(valuePx / basePx) * basePx;
}

/** Px to grid multipliers (round). */
export function pxToMultiplier(px: number, basePx: number): number {
  if (basePx <= 0) return Math.round(px);
  return Math.round(px / basePx);
}

/** Grid multipliers to px. */
export function multiplierToPx(mul: number, basePx: number): number {
  return mul * basePx;
}

/** Axis-aligned overlap (touching edges = no overlap here). */
export function rectsOverlap(a: Rect, b: Rect): boolean {
  return a.x < b.x + b.w && a.x + a.w > b.x && a.y < b.y + b.h && a.y + a.h > b.y;
}

/** True if candidate hits any obstacle rect. */
export function hasCollision(candidate: Rect, others: Iterable<Rect>): boolean {
  for (const o of others) {
    if (rectsOverlap(candidate, o)) return true;
  }
  return false;
}

/** Clamp rect inside logical canvas bounds. */
export function clampToCanvas(r: Rect, designW = DESIGN_GRID_WIDTH, designH = DESIGN_GRID_HEIGHT): Rect {
  const w = Math.max(1, Math.min(r.w, designW));
  const h = Math.max(1, Math.min(r.h, designH));
  const x = Math.max(0, Math.min(r.x, designW - w));
  const y = Math.max(0, Math.min(r.y, designH - h));
  return { x, y, w, h };
}

/**
 * Greedy placement: try desired rect, then expand in square rings inside the
 * primary design canvas. If the primary 192x108 area is completely full, expand
 * vertically into neat rows below existing widgets (up to backend limit 4096)
 * so adding unlimited apps/widgets never fails with WIDGET_OVERLAP.
 */
export function findFreeSpot(
  desired: Rect,
  others: Iterable<Rect>,
  designW = DESIGN_GRID_WIDTH,
  designH = DESIGN_GRID_HEIGHT,
): Rect {
  const obstacles: Rect[] = [];
  for (const o of others) obstacles.push(o);
  const clamped = clampToCanvas(desired, designW, designH);
  if (!hasCollision(clamped, obstacles)) return clamped;

  for (let radius = 1; radius <= Math.max(designW, designH); radius += 1) {
    for (let dx = -radius; dx <= radius; dx += 1) {
      for (let dy = -radius; dy <= radius; dy += 1) {
        if (Math.max(Math.abs(dx), Math.abs(dy)) !== radius) continue;
        const candidate = clampToCanvas(
          { x: clamped.x + dx, y: clamped.y + dy, w: clamped.w, h: clamped.h },
          designW,
          designH,
        );
        if (!hasCollision(candidate, obstacles)) return candidate;
      }
    }
  }

  // Primary canvas is saturated: place cleanly in overflow rows below designH.
  const w = Math.max(1, Math.min(desired.w, designW));
  const h = Math.max(1, Math.min(desired.h, 1024));
  const cols = w <= 36 ? [15, 60, 106, 151] : [8, Math.max(8, Math.floor((designW - w) / 2))];
  for (let y = designH; y + h <= 4000; y += Math.max(h + 3, 12)) {
    for (const x of cols) {
      if (x + w > designW) continue;
      const cand: Rect = { x, y, w, h };
      if (!hasCollision(cand, obstacles)) return cand;
    }
  }

  let maxY = designH;
  for (const o of obstacles) {
    if (o.y + o.h > maxY) maxY = o.y + o.h;
  }
  return { x: Math.min(15, Math.max(0, designW - w)), y: maxY + 3, w, h };
}
