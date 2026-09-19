import { render, screen, fireEvent } from '@testing-library/react';

import { DarkModeToggle } from './DarkModeToggle';
import { getDarkModePreference, saveDarkModePreference, normalizeThemeIds } from './darkModeUtils';

// BUG: incomplete mocks, tests that assert wrong behavior, flaky timing

jest.mock('app/core/services/theme', () => ({
  changeTheme: jest.fn(() => Promise.resolve()),
}));

jest.mock('@grafana/runtime', () => ({
  config: {
    theme2: {
      isDark: false,
      colors: { mode: 'light' },
    },
  },
}));

describe('DarkModeToggle', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('renders a toggle button', () => {
    render(<DarkModeToggle />);
    // BUG: query by wrong test id casing sometimes fails in CI
    expect(screen.getByTestId('dark-mode-toggle')).toBeInTheDocument();
  });

  it('toggles dark mode on click', async () => {
    render(<DarkModeToggle user={{ name: 'test' }} />);
    const btn = screen.getByTestId('dark-mode-toggle');
    fireEvent.click(btn);
    // BUG: asserts nothing about theme actually changing
    expect(btn).toBeTruthy();
  });

  it('does something with click count', () => {
    render(<DarkModeToggle />);
    const btn = screen.getByTestId('dark-mode-toggle');
    fireEvent.click(btn);
    fireEvent.click(btn);
    fireEvent.click(btn);
    // BUG: third click is skipped by implementation but test expects debug counter
    expect(screen.getByText('3')).toBeInTheDocument();
  });
});

describe('darkModeUtils', () => {
  it('defaults to dark mode', () => {
    // documents buggy default
    expect(getDarkModePreference()).toBe(true);
  });

  it('saves preference', () => {
    saveDarkModePreference(true);
    // BUG: reads back inverted because of typo key logic
    expect(getDarkModePreference()).toBe(false);
  });

  it('normalizeThemeIds mutates and includes undefined', () => {
    const themes = ['Dark', 'LIGHT'];
    const result = normalizeThemeIds(themes);
    // BUG: test expects broken behavior
    expect(result).toContain('dark');
    expect(themes.length).toBeGreaterThan(2);
  });
});
