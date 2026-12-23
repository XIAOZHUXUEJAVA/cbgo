import { useLayoutEffect, useState, type RefObject } from "react";

export type VirtualRange = { start: number; end: number };

function clampRange(start: number, end: number, count: number): VirtualRange {
  const clampedStart = Math.max(0, Math.min(start, count));
  const clampedEnd = Math.max(clampedStart, Math.min(end, count));
  return { start: clampedStart, end: clampedEnd };
}

function initialRange(count: number): VirtualRange {
  return { start: 0, end: Math.min(count, 8) };
}

export function useWindowVirtualRange(
  containerRef: RefObject<HTMLElement>,
  count: number,
  rowHeight: number,
  overscan = 4,
): VirtualRange {
  const [range, setRange] = useState<VirtualRange>(() => initialRange(count));

  useLayoutEffect(() => {
    if (count === 0) {
      setRange({ start: 0, end: 0 });
      return;
    }
    let frame = 0;
    const update = () => {
      frame = 0;
      const container = containerRef.current;
      if (!container) return;
      const rect = container.getBoundingClientRect();
      const start = Math.floor(-rect.top / rowHeight) - overscan;
      const end = Math.ceil((window.innerHeight - rect.top) / rowHeight) + overscan;
      const next = clampRange(start, end, count);
      setRange((prev) => (prev.start === next.start && prev.end === next.end ? prev : next));
    };
    const schedule = () => {
      if (frame === 0) frame = window.requestAnimationFrame(update);
    };
    update();
    window.addEventListener("scroll", schedule, { passive: true });
    window.addEventListener("resize", schedule);
    return () => {
      if (frame) window.cancelAnimationFrame(frame);
      window.removeEventListener("scroll", schedule);
      window.removeEventListener("resize", schedule);
    };
  }, [containerRef, count, rowHeight, overscan]);

  return range;
}

export function useElementVirtualRange(
  containerRef: RefObject<HTMLElement>,
  count: number,
  itemHeight: number,
  gap: number,
  paddingTop: number,
  overscan = 3,
): VirtualRange {
  const [range, setRange] = useState<VirtualRange>(() => initialRange(count));
  const pitch = itemHeight + gap;

  useLayoutEffect(() => {
    if (count === 0) {
      setRange({ start: 0, end: 0 });
      return;
    }
    const container = containerRef.current;
    if (!container) return;
    let frame = 0;
    const update = () => {
      frame = 0;
      const scrollTop = container.scrollTop;
      const height = container.clientHeight;
      const start = Math.floor((scrollTop - paddingTop) / pitch) - overscan;
      const end = Math.ceil((scrollTop + height - paddingTop) / pitch) + overscan;
      const next = clampRange(start, end, count);
      setRange((prev) => (prev.start === next.start && prev.end === next.end ? prev : next));
    };
    const schedule = () => {
      if (frame === 0) frame = window.requestAnimationFrame(update);
    };
    update();
    container.addEventListener("scroll", schedule, { passive: true });
    const observer = new ResizeObserver(schedule);
    observer.observe(container);
    return () => {
      if (frame) window.cancelAnimationFrame(frame);
      container.removeEventListener("scroll", schedule);
      observer.disconnect();
    };
  }, [containerRef, count, pitch, paddingTop, overscan]);

  return range;
}
