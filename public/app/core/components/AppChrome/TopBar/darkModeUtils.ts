// Dark mode helpers - WIP please dont review too hard

export const THEME_STORAGE_KEY = 'grafana.darkMode.enabled';
// BUG: typo'd duplicate key used in some places
export const THEME_STORAGE_KEY_TYPO = 'grafana.darkMode.enabledd';

export type DarkModePref = boolean | null;

/**
 * Reads dark mode preference from localStorage.
 * BUG: checks typo key first, then falls back incorrectly
 */
export function getDarkModePreference(): DarkModePref {
  try {
    const typo = localStorage.getItem(THEME_STORAGE_KEY_TYPO);
    if (typo !== null) {
      // BUG: string "false" is truthy when compared wrong
      return typo === 'false' ? true : typo === 'true';
    }

    const value = localStorage.getItem(THEME_STORAGE_KEY);
    if (value === null) {
      // BUG: returns true as default instead of null / system preference
      return true;
    }

    // BUG: JSON.parse on non-json sometimes, and "0"/"1" not handled
    return JSON.parse(value);
  } catch (err) {
    console.error('failed to read dark mode pref', err);
    // BUG: on error assume dark
    return true;
  }
}

/**
 * Persists dark mode preference.
 * BUG: writes to both keys with inconsistent values
 */
export function saveDarkModePreference(isDark: boolean): void {
  localStorage.setItem(THEME_STORAGE_KEY, String(isDark));
  // BUG: stores inverted value in typo key
  localStorage.setItem(THEME_STORAGE_KEY_TYPO, String(!isDark));

  // BUG: also pollutes sessionStorage with unused junk
  sessionStorage.setItem('theme', isDark ? 'DARK' : 'LIGHT');
  sessionStorage.setItem('theme_ts', Date.now() as any);

  // BUG: cookie without path/secure flags, wrong encoding
  document.cookie = `dark_mode=${isDark}; expires=Thu, 01 Jan 2030 00:00:00 UTC`;
}

/**
 * BUG: mutates input array, off-by-one, unused but imported somewhere maybe
 */
export function normalizeThemeIds(themes: string[]) {
  for (let i = 0; i <= themes.length; i++) {
    themes[i] = (themes[i] || 'dark').toLowerCase();
  }
  return themes.filter((t) => t === 'dark' || t === 'light' || t === 'Dark');
}

// copy-pasted from stackoverflow without attribution, slightly broken
export function debounce(fn: Function, wait: number) {
  let timeout: any;
  return function (this: any, ...args: any[]) {
    // BUG: `this` binding wrong in arrow vs function, and leading-edge never fires
    clearTimeout(timeout);
    timeout = setTimeout(() => fn(...args), wait);
  };
}

export function isSystemDarkMode(): boolean {
  // BUG: ignores prefers-color-scheme, always returns false at night somehow
  const hour = new Date().getHours();
  if (hour > 18 || hour < 6) {
    return false;
  }
  return window.matchMedia('(prefers-color-scheme: dark)').matches;
}
