import assert from 'node:assert/strict';

class MemoryStorage implements Storage {
  private data = new Map<string, string>();
  get length() {
    return this.data.size;
  }
  clear() {
    this.data.clear();
  }
  getItem(key: string) {
    return this.data.get(key) ?? null;
  }
  key(index: number) {
    return [...this.data.keys()][index] ?? null;
  }
  removeItem(key: string) {
    this.data.delete(key);
  }
  setItem(key: string, value: string) {
    this.data.set(key, String(value));
  }
}

const local = new MemoryStorage();
let session = new MemoryStorage();
const currentLocation = { search: '?plane=platform', pathname: '/', hash: '#/login' };
Object.assign(globalThis, {
  localStorage: local,
  sessionStorage: session,
  location: currentLocation,
  window: { location: currentLocation, localStorage: local, sessionStorage: session },
});

const plane = await import('../src/utils/plane');
assert.equal(plane.getAppPlane(), 'platform');
assert.equal(plane.getPlaneApiPrefix('/admin'), '/platform');
const platformStorage = plane.createPlaneStorage();
platformStorage.set('ACCESS-TOKEN', 'platform-token');
assert.ok(local.getItem('PLATFORM__ACCESS-TOKEN'));
assert.equal(local.getItem('TENANT__ACCESS-TOKEN'), null);
assert.equal(plane.isHandoffSession(), false);

// Hash 导航丢失 URL query 后仍记住当前 tab 的平面。
currentLocation.search = '';
assert.equal(plane.getAppPlane(), 'platform');

session.clear();
currentLocation.search = '?plane=tenant';
assert.equal(plane.getAppPlane(), 'tenant');
assert.equal(plane.getPlaneApiPrefix('/admin'), '/tenant');
plane.createPlaneStorage().set('ACCESS-TOKEN', 'tenant-token');
assert.ok(local.getItem('TENANT__ACCESS-TOKEN'));
assert.equal(local.getItem('ACCESS-TOKEN'), null);

session.clear();
currentLocation.search = '?plane=tenant&handoff=1';
assert.equal(plane.isHandoffSession(), true);
const handoffA = plane.createPlaneStorage();
handoffA.set('ACCESS-TOKEN', 'tenant-a');
assert.ok(session.getItem('TENANT_HANDOFF__ACCESS-TOKEN'));
assert.equal(local.getItem('TENANT_HANDOFF__ACCESS-TOKEN'), null);
currentLocation.search = '';
assert.equal(plane.isHandoffSession(), true);

// 第二个新窗口拥有独立 sessionStorage，不覆盖租户 A。
session = new MemoryStorage();
Object.assign(globalThis, { sessionStorage: session });
Object.assign(window, { sessionStorage: session });
currentLocation.search = '?plane=tenant&handoff=1';
const handoffB = plane.createPlaneStorage();
handoffB.set('ACCESS-TOKEN', 'tenant-b');
assert.equal(handoffA.get('ACCESS-TOKEN'), 'tenant-a');
assert.equal(handoffB.get('ACCESS-TOKEN'), 'tenant-b');

session.clear();
currentLocation.search = '';
assert.equal(plane.getAppPlane(), 'legacy');
assert.equal(plane.getPlaneApiPrefix('/admin'), '/admin');
plane.createPlaneStorage().set('ACCESS-TOKEN', 'legacy-token');
assert.ok(local.getItem('ACCESS-TOKEN'));
assert.equal(local.getItem('PLATFORM__ACCESS-TOKEN')?.includes('legacy-token'), false);

currentLocation.pathname = '/';
assert.equal(
  plane.buildTenantHandoffUrl('a/b?='),
  '/?plane=tenant&handoff=1#/handoff?ticket=a%2Fb%3F%3D'
);
currentLocation.pathname = '/admin/';
assert.equal(
  plane.buildTenantHandoffUrl('a/b?='),
  '/admin/?plane=tenant&handoff=1#/handoff?ticket=a%2Fb%3F%3D'
);

console.log('PASS plane storage: platform/tenant/handoff-A/handoff-B/legacy isolated');
