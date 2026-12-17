export interface PlanetTheme {
  emoji: string;
  /** 惑星の表面グラデーション（明→暗） */
  light: string;
  dark: string;
  /** 惑星のあたたかい呼び名 */
  nickname: string;
}

export const PLANET_THEMES: Record<string, PlanetTheme> = {
  SWEETS: { emoji: '🍬', light: '#ffb3d1', dark: '#c2347d', nickname: 'キャンディ星' },
  GAME: { emoji: '🎮', light: '#a8b5ff', dark: '#4b3fd6', nickname: 'ゲーム星' },
  ROCKET: { emoji: '🚀', light: '#ffd1a1', dark: '#e0572b', nickname: 'ロケット星' },
  ROBOT: { emoji: '🤖', light: '#a6f2ff', dark: '#1c8aa8', nickname: 'ロボット星' },
  ICE: { emoji: '🍨', light: '#d6fff0', dark: '#2fa88a', nickname: 'アイス星' },
};

const FALLBACK: PlanetTheme = {
  emoji: '🪐',
  light: '#e3d4ff',
  dark: '#6a4bc4',
  nickname: 'ふしぎな星',
};

export const planetTheme = (code: string): PlanetTheme => PLANET_THEMES[code] ?? FALLBACK;
