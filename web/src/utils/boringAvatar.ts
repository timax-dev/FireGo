// 零依赖确定性几何头像引擎（原生 Boring Avatars 风格 SVG）。
// 不请求外部资源、不返回 DOM 节点、不把 seed 原文写入 SVG，可直接用于 Naive UI 头像 src。

export type AvatarVariant = 'beam' | 'marble';

export interface AvatarSeedUser {
  username?: string | number | null;
  realName?: string | null;
  id?: string | number | null;
}

export interface AvatarOptions {
  /** 头像风格：beam（灵动表情几何风，默认）/ marble（流体渐变风） */
  variant?: AvatarVariant;
  /** 输出 SVG 宽高，默认 40 */
  size?: number;
  /** 自定义 5 色调色板（仅接受安全 hex 颜色） */
  colors?: readonly string[];
  /** false 为圆形（默认），true 为圆角方形 */
  square?: boolean;
}

/** 协调耐看、适配后台亮/暗主题的 5 色调色板。 */
export const DEFAULT_AVATAR_PALETTE: readonly string[] = [
  '#92A1C6',
  '#146A7F',
  '#F0AB3D',
  '#C271B4',
  '#C20D90',
];

const HEX_COLOR_RE = /^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$/;

function cleanSeedPart(value: unknown): string {
  if (value === null || value === undefined) {
    return '';
  }
  return String(value).trim();
}

/**
 * 解析用户头像种子：username → realName → id → 'firego'。
 * 去掉首尾空白并跳过空值，避免同一用户不同对象形态得到不同头像。
 */
export function resolveAvatarSeed(
  user?: Pick<AvatarSeedUser, 'username' | 'realName' | 'id'> | null
): string {
  if (!user) {
    return 'firego';
  }
  const username = cleanSeedPart(user.username);
  if (username) return username;
  const realName = cleanSeedPart(user.realName);
  if (realName) return realName;
  const id = cleanSeedPart(user.id);
  if (id) return id;
  return 'firego';
}

/** 稳定 32-bit 字符串哈希（FNV-1a + 雪崩混合），仅用于内部数值/ID 生成。 */
function hashString(input: string): number {
  let hash = 2166136261 >>> 0;
  for (let i = 0; i < input.length; i++) {
    hash ^= input.charCodeAt(i);
    hash = Math.imul(hash, 16777619);
  }
  hash ^= hash >>> 16;
  hash = Math.imul(hash, 2246822507);
  hash ^= hash >>> 13;
  hash = Math.imul(hash, 3266489909);
  hash ^= hash >>> 16;
  return hash >>> 0;
}

/** 确定性伪随机数生成器（mulberry32）。 */
function createRng(seed: number): () => number {
  let state = seed >>> 0;
  return () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let t = state;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function normalizeSeed(seed: string | number | null | undefined): string {
  const value = cleanSeedPart(seed);
  return value || 'firego';
}

function normalizeSize(size: number | undefined): number {
  if (typeof size !== 'number' || !Number.isFinite(size)) {
    return 40;
  }
  return Math.max(1, Math.min(512, Math.round(size)));
}

function normalizePalette(colors?: readonly string[]): readonly string[] {
  if (!Array.isArray(colors) || colors.length === 0) {
    return DEFAULT_AVATAR_PALETTE;
  }
  const safe = colors
    .filter((color): color is string => typeof color === 'string')
    .map((color) => color.trim())
    .filter((color) => HEX_COLOR_RE.test(color));
  return safe.length > 0 ? safe : DEFAULT_AVATAR_PALETTE;
}

function idPrefix(seed: string): string {
  const primary = hashString(seed).toString(16).padStart(8, '0');
  const secondary = hashString(`firego-avatar-id:${seed}`).toString(16).padStart(8, '0');
  return `ba-${primary}-${secondary}`;
}

function getContrastColor(hexColor: string): string {
  let hex = hexColor.replace(/^#/, '');
  if (hex.length === 3 || hex.length === 4) {
    hex = hex
      .slice(0, 3)
      .split('')
      .map((ch) => ch + ch)
      .join('');
  }
  const r = parseInt(hex.slice(0, 2), 16);
  const g = parseInt(hex.slice(2, 4), 16);
  const b = parseInt(hex.slice(4, 6), 16);
  const yiq = (r * 299 + g * 587 + b * 114) / 1000;
  return yiq >= 128 ? '#000000' : '#FFFFFF';
}

function avatarClipPath(square: boolean, clipId: string, boxSize: number): string {
  if (square) {
    const rx = Math.round(boxSize * 0.15);
    return `<clipPath id="${clipId}"><rect x="0" y="0" width="${boxSize}" height="${boxSize}" rx="${rx}"/></clipPath>`;
  }
  const half = boxSize / 2;
  return `<clipPath id="${clipId}"><circle cx="${half}" cy="${half}" r="${half}"/></clipPath>`;
}

/** 经典 Boring Avatars `beam` 风格（36x36 坐标系：背景 + 偏移旋转脸部色块 + 双目 + 微笑表情）。 */
function renderBeam(
  seed: string,
  hash: number,
  palette: readonly string[],
  prefix: string,
  square: boolean
): {
  viewBox: string;
  defs: string;
  body: string;
} {
  const clipId = `${prefix}-clip`;
  const rng = createRng(hashString(`beam:${seed}`));
  const bgIndex = hash % palette.length;
  const faceOffset = palette.length > 1 ? 1 + Math.floor(rng() * (palette.length - 1)) : 0;
  const background = palette[bgIndex];
  const faceColor = palette[(bgIndex + faceOffset) % palette.length];
  const faceInk = getContrastColor(faceColor);

  const preTranslateX = Math.floor(rng() * 19) - 9;
  const wrapperTranslateX =
    preTranslateX < 5 && preTranslateX > -5
      ? preTranslateX + (preTranslateX >= 0 ? 4 : -4)
      : preTranslateX;
  const preTranslateY = Math.floor(rng() * 19) - 9;
  const wrapperTranslateY =
    preTranslateY < 5 && preTranslateY > -5
      ? preTranslateY + (preTranslateY >= 0 ? 4 : -4)
      : preTranslateY;
  const wrapperRotate = Math.floor(rng() * 360);
  const wrapperScale = Number((1 + Math.floor(rng() * 3) / 10).toFixed(1));
  const isCircle = rng() >= 0.5;
  const isMouthOpen = rng() >= 0.5;
  const eyeSpread = Math.floor(rng() * 5);
  const mouthSpread = Math.floor(rng() * 3);
  const faceRotate = Math.floor(rng() * 21) - 10;
  const faceTranslateX =
    Math.abs(wrapperTranslateX) > 6 ? Math.round(wrapperTranslateX / 2) : Math.floor(rng() * 9) - 4;
  const faceTranslateY =
    Math.abs(wrapperTranslateY) > 6 ? Math.round(wrapperTranslateY / 2) : Math.floor(rng() * 9) - 4;

  const mouth = isMouthOpen
    ? `<path d="M15 ${19 + mouthSpread}c2 1 4 1 6 0" stroke="${faceInk}" fill="none" stroke-linecap="round"/>`
    : `<path d="M13,${19 + mouthSpread} a1,0.75 0 0,0 10,0" fill="${faceInk}"/>`;

  const eyes =
    `<rect x="${14 - eyeSpread}" y="14" width="1.5" height="2" rx="1" stroke="none" fill="${faceInk}"/>` +
    `<rect x="${20 + eyeSpread}" y="14" width="1.5" height="2" rx="1" stroke="none" fill="${faceInk}"/>`;

  const faceBlock = `<rect x="0" y="0" width="36" height="36" transform="translate(${wrapperTranslateX} ${wrapperTranslateY}) rotate(${wrapperRotate} 18 18) scale(${wrapperScale})" fill="${faceColor}" rx="${isCircle ? 36 : 6}"/>`;
  const faceFeatures = `<g transform="translate(${faceTranslateX} ${faceTranslateY}) rotate(${faceRotate} 18 18)">${mouth}${eyes}</g>`;

  return {
    viewBox: '0 0 36 36',
    defs: avatarClipPath(square, clipId, 36),
    body: `<g clip-path="url(#${clipId})"><rect x="0" y="0" width="36" height="36" fill="${background}"/>${faceBlock}${faceFeatures}</g>`,
  };
}

function renderMarble(
  seed: string,
  hash: number,
  palette: readonly string[],
  prefix: string,
  square: boolean
): {
  viewBox: string;
  defs: string;
  body: string;
} {
  const clipId = `${prefix}-clip`;
  const filterId = `${prefix}-filter`;
  const index = hash % palette.length;
  const background = palette[index];
  const rng = createRng(hashString(`marble:${seed}`));
  const circles: string[] = [];
  for (let i = 0; i < 4; i++) {
    const cx = 8 + rng() * 64;
    const cy = 8 + rng() * 64;
    const radius = 20 + rng() * 22;
    const color = palette[(index + i + 1) % palette.length];
    const opacity = 0.78 + rng() * 0.2;
    circles.push(
      `<circle cx="${cx.toFixed(2)}" cy="${cy.toFixed(2)}" r="${radius.toFixed(2)}" fill="${color}" fill-opacity="${opacity.toFixed(2)}"/>`
    );
  }
  const defs = `${avatarClipPath(square, clipId, 80)}<filter id="${filterId}" x="-20%" y="-20%" width="140%" height="140%"><feGaussianBlur in="SourceGraphic" stdDeviation="7"/></filter>`;
  const body = `<g clip-path="url(#${clipId})"><rect x="0" y="0" width="80" height="80" fill="${background}"/><g filter="url(#${filterId})">${circles.join('')}</g></g>`;
  return { viewBox: '0 0 80 80', defs, body };
}

/**
 * 纯函数生成确定性 SVG 字符串。
 * 同一 seed + 同一 options 多次调用字节级一致；seed 原文不会出现在 SVG 中。
 */
export function generateAvatarSvg(seed: string | number, options: AvatarOptions = {}): string {
  const normalizedSeed = normalizeSeed(seed);
  const variant: AvatarVariant = options.variant === 'marble' ? 'marble' : 'beam';
  const size = normalizeSize(options.size);
  const palette = normalizePalette(options.colors);
  const square = Boolean(options.square);
  const hash = hashString(normalizedSeed);
  const prefix = idPrefix(normalizedSeed);
  const shape =
    variant === 'marble'
      ? renderMarble(normalizedSeed, hash, palette, prefix, square)
      : renderBeam(normalizedSeed, hash, palette, prefix, square);
  const defs = shape.defs;

  return (
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${shape.viewBox}" width="${size}" height="${size}" role="img" aria-label="avatar">` +
    `<defs>${defs}</defs>` +
    shape.body +
    `</svg>`
  );
}

/**
 * 生成可直接供 `<n-avatar :src="..." />` / `<img :src="..." />` 使用的 Data URI。
 */
export function avatarDataUri(seed: string | number, options: AvatarOptions = {}): string {
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(generateAvatarSvg(seed, options))}`;
}

export interface UserAvatarStateInput {
  /** 用户自定义头像 URL */
  src?: string | null;
  /** 登录名（优先作为种子） */
  username?: string | number | null;
  /** 显示名 / realName */
  name?: string | null;
  /** 显式种子（如用户 ID） */
  seed?: string | number | null;
  /** 头像风格 */
  variant?: AvatarVariant;
  /** 自定义图片是否已加载失败 */
  failed?: boolean;
}

export interface UserAvatarState {
  seed: string;
  fallbackSrc: string;
  /** 最终用于渲染的 src：真实图片优先，空值或加载失败回退确定性几何头像 */
  imageSrc: string;
  hasCustomSrc: boolean;
  variant: AvatarVariant;
}

/**
 * 统一解析 UserAvatar 渲染状态：真实上传图片优先；无 src 或加载失败时自动回退到确定性 SVG Data URI。
 */
export function resolveUserAvatarState(input: UserAvatarStateInput = {}): UserAvatarState {
  const variant: AvatarVariant = input.variant === 'marble' ? 'marble' : 'beam';
  const seed = resolveAvatarSeed({
    username: input.username,
    realName: input.name,
    id: input.seed,
  });
  const fallbackSrc = avatarDataUri(seed, { variant });
  const customSrc = typeof input.src === 'string' ? input.src.trim() : '';
  const hasCustomSrc = customSrc !== '';
  return {
    seed,
    fallbackSrc,
    imageSrc: hasCustomSrc && !input.failed ? customSrc : fallbackSrc,
    hasCustomSrc,
    variant,
  };
}
