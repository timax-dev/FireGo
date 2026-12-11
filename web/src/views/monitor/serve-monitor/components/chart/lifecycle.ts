import { dispose } from 'echarts';

/** Release only a live chart element; Vue may clear the ref before unmount hooks run. */
export function disposeChartElement(element: HTMLElement | null): boolean {
  if (!element) return false;
  dispose(element);
  return true;
}
