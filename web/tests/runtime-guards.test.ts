import assert from 'node:assert/strict';
import { buildHashRouterParameterUrl } from '../src/utils/hashNavigation';

const historyCalls: Array<{ state: unknown; url: string }> = [];
Object.assign(globalThis, {
  window: {
    location: { search: '?plane=platform', pathname: '/', hash: '#/system/config' },
    history: {
      pushState(state: unknown, _title: string, url: string) {
        historyCalls.push({ state, url });
      },
    },
  },
});

const first = buildHashRouterParameterUrl('/?plane=platform#/system/config', 'type', 4);
historyCalls.push({ state: {}, url: first });
assert.equal(historyCalls[0].url, '/?plane=platform#/system/config?type=4');
const second = buildHashRouterParameterUrl('/?plane=tenant#/system/home/account?type=1', 'type', 2);
historyCalls.push({ state: {}, url: second });
assert.equal(historyCalls[1].url, '/?plane=tenant#/system/home/account?type=2');
const third = buildHashRouterParameterUrl('/?plane=tenant&handoff=1#/dashboard/console', 'type', 3);
historyCalls.push({ state: {}, url: third });
assert.equal(historyCalls[2].url, '/?plane=tenant&handoff=1#/dashboard/console?type=3');
const fourth = buildHashRouterParameterUrl(third, 'type', 6);
assert.equal(fourth, '/?plane=tenant&handoff=1#/dashboard/console?type=6');
assert.ok(!fourth.includes('%23'));
const withoutQuery = buildHashRouterParameterUrl('http://127.0.0.1:8001/#/system/config', 'type', 1);
assert.equal(withoutQuery, 'http://127.0.0.1:8001/#/system/config?type=1');
const legacyAdmin = buildHashRouterParameterUrl('/admin#/system/config?type=1', 'type', 2);
assert.equal(legacyAdmin, '/admin#/system/config?type=2');

console.log('PASS hash navigation preserves plane query and existing hash route');

const { shouldOpenSocket } = await import('../src/utils/websocket/lifecycle');
assert.equal(shouldOpenSocket({ token: '', wsAddr: 'ws://127.0.0.1/socket' }), false);
assert.equal(shouldOpenSocket({ token: 'token', wsAddr: '' }), false);
assert.equal(shouldOpenSocket({ token: 'token', wsAddr: 'ws://127.0.0.1/socket' }), true);
console.log('PASS websocket opens only for authenticated configured sessions');

const { submitPostForm } = await import('../src/views/org/post/submit');
let invalidCalls = 0;
let saveCalls = 0;
const postLoading = { value: false } as any;
await submitPostForm({
  loading: postLoading,
  validate: async () => Promise.reject([{ field: 'name', message: '请输入岗位名称' }]),
  save: async () => {
    saveCalls++;
  },
  onInvalid: () => {
    invalidCalls++;
  },
  onSuccess: () => {
    throw new Error('should not succeed on validation failure');
  },
});
assert.equal(invalidCalls, 1);
assert.equal(saveCalls, 0);
assert.equal(postLoading.value, false);

let readonlySuccessCalls = 0;
await submitPostForm({
  loading: postLoading,
  validate: async () => ({ warnings: undefined }),
  save: async () => Promise.reject(new Error('只读排查模式禁止写入')),
  onInvalid: () => {
    throw new Error('should not mark valid form invalid');
  },
  onSuccess: () => {
    readonlySuccessCalls++;
  },
});
assert.equal(readonlySuccessCalls, 0);
assert.equal(postLoading.value, false);
console.log('PASS post submit invokes onInvalid on validation failure and absorbs save rejection');
