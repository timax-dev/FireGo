import { createStorage, storage as legacyStorage } from '@/utils/Storage';

export type AppPlane = 'platform' | 'tenant' | 'legacy';

const PLANE_SESSION_KEY = 'FIREGO_APP_PLANE';
const HANDOFF_SESSION_KEY = 'FIREGO_HANDOFF_SESSION';

export function getAppPlane(): AppPlane {
  const value = new URLSearchParams(window.location.search).get('plane');
  if (value === 'platform' || value === 'tenant') {
    window.sessionStorage.setItem(PLANE_SESSION_KEY, value);
    return value;
  }
  const remembered = window.sessionStorage.getItem(PLANE_SESSION_KEY);
  return remembered === 'platform' || remembered === 'tenant' ? remembered : 'legacy';
}

export function isHandoffSession(): boolean {
  if (new URLSearchParams(window.location.search).get('handoff') === '1') {
    window.sessionStorage.setItem(HANDOFF_SESSION_KEY, '1');
  }
  return window.sessionStorage.getItem(HANDOFF_SESSION_KEY) === '1';
}

export function getPlaneApiPrefix(legacyPrefix?: string): string {
  switch (getAppPlane()) {
    case 'platform':
      return '/platform';
    case 'tenant':
      return '/tenant';
    default:
      return legacyPrefix ?? '/admin';
  }
}

export function createPlaneStorage() {
  if (isHandoffSession()) {
    return createStorage({ prefixKey: 'TENANT_HANDOFF__', storage: window.sessionStorage });
  }
  switch (getAppPlane()) {
    case 'platform':
      return createStorage({ prefixKey: 'PLATFORM__', storage: window.localStorage });
    case 'tenant':
      return createStorage({ prefixKey: 'TENANT__', storage: window.localStorage });
    default:
      return legacyStorage;
  }
}

export const planeStorage = createPlaneStorage();

export function clearHandoffSession() {
  window.sessionStorage.removeItem(HANDOFF_SESSION_KEY);
}

/** A Handoff tab owns sessionStorage exclusively; normal planes use localStorage. */
export function clearHandoffStorage() {
  window.sessionStorage.clear();
}

export function buildTenantHandoffUrl(ticket: string): string {
  const basePath = window.location.pathname.startsWith('/admin') ? '/admin/' : '/';
  return `${basePath}?plane=tenant&handoff=1#/handoff?ticket=${encodeURIComponent(ticket)}`;
}
