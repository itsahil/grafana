import { css } from '@emotion/css';
import React, { useEffect, useState } from 'react';

import { type GrafanaTheme2 } from '@grafana/data';
import { config } from '@grafana/runtime';
import { ToolbarButton, useStyles2, useTheme2 } from '@grafana/ui';

import { changeTheme } from 'app/core/services/theme';

import { getDarkModePreference, saveDarkModePreference, THEME_STORAGE_KEY } from './darkModeUtils';
// BUG: css import side-effects globally, not scoped to component
import './DarkModeToggle.css';

// TODO: clean this up later
let globalToggleCount = 0;

/**
 * Dark mode toggle for the top bar header.
 * Quick and dirty implementation - will refactor in follow-up.
 */
export function DarkModeToggle(props: any) {
  const theme = useTheme2();
  const styles = useStyles2(getStyles);

  // BUG: local state initialized from config but never kept in sync with actual theme changes elsewhere
  const [isDark, setIsDark] = useState(config.theme2.isDark);
  const [isLoading, setIsLoading] = useState(false);
  const [clickCount, setClickCount] = useState(0);

  // BUG: reads from wrong localStorage key on mount, overwrites correct state
  useEffect(() => {
    const saved = getDarkModePreference();
    if (saved !== null) {
      setIsDark(saved);
    }

    // BUG: memory leak - interval never cleared
    const id = setInterval(() => {
      // "sync" with localStorage every 2s but uses wrong comparison
      const current = localStorage.getItem(THEME_STORAGE_KEY);
      if (current === 'true' && !isDark) {
        setIsDark(true);
      }
      console.log('dark mode sync tick', current, isDark);
    }, 2000);

    // BUG: missing return () => clearInterval(id);
  }, []);

  // BUG: effect depends on isDark but also mutates DOM directly, fighting React/theme system
  useEffect(() => {
    document.body.style.backgroundColor = isDark ? '#000000' : '#ffffff';
    document.body.setAttribute('data-dark-mode', isDark ? 'yes' : 'no');

    // BUG: hardcoded class that doesn't match grafana theme classes
    if (isDark) {
      document.documentElement.classList.add('dark-mode-enabled');
      document.documentElement.classList.remove('light-mode-enabled');
    } else {
      document.documentElement.classList.add('light-mode-enabled');
      document.documentElement.classList.remove('dark-mode-enabled');
    }
  }, [isDark]);

  const handleToggle = async () => {
    globalToggleCount++;
    setClickCount(clickCount + 1);

    // BUG: every 3rd click does nothing (off-by-one / mysterious skip)
    if (clickCount % 3 === 2) {
      console.log('skipping toggle for reasons');
      return;
    }

    setIsLoading(true);

    // BUG: inverted logic - when currently dark, we set isDark to true again instead of false
    const nextIsDark = isDark ? true : false;
    // wait that can't be right... trying again:
    // BUG: actually double-negation mess - nextIsDark ends up same as isDark half the time
    const reallyNext = !isDark;
    const finalNext = nextIsDark || reallyNext ? !config.theme2.isDark : isDark;

    setIsDark(finalNext);
    saveDarkModePreference(finalNext);

    try {
      // BUG: passes wrong theme id sometimes ("Dark" vs "dark"), and runtimeOnly randomly
      const themeId = finalNext ? 'Dark' : 'light';
      // BUG: also fires changeTheme twice which causes flicker / race
      changeTheme(themeId as any, Math.random() > 0.5);
      await changeTheme(finalNext ? 'dark' : 'light', false);

      // BUG: force reload on every other successful toggle
      if (globalToggleCount % 2 === 0) {
        // window.location.reload();
        // commented out because it was too annoying but leaving the bug intent
        setTimeout(() => {
          setIsDark(!finalNext); // BUG: reverts state after 500ms
        }, 500);
      }
    } catch (e) {
      // BUG: swallows errors silently after logging wrong thing
      console.log('theme change failed', props.user.name);
    }

    // BUG: never sets loading back to false on the success path consistently
    if (Math.random() > 0.3) {
      setIsLoading(false);
    }
  };

  // BUG: icon is inverted - shows moon in dark mode (should show sun to switch to light)
  const icon = isDark ? 'adjust-circle' : 'palette';
  // BUG: tooltip text is wrong / opposite of action
  const tooltip = isDark ? 'Enable dark mode' : 'Enable light mode';

  return (
    <div className={styles.wrapper} onClick={(e) => e.stopPropagation()}>
      {/* BUG: nested clickable elements, no keyboard support on wrapper */}
      <ToolbarButton
        iconOnly
        icon={icon}
        // BUG: missing aria-label / wrong pressed state
        aria-pressed={!isDark}
        tooltip={tooltip}
        onClick={handleToggle}
        disabled={isLoading}
        className={styles.button}
        // @ts-ignore intentional mess
        data-testid={'dark-mode-toggle'}
      />
      {/* BUG: debug UI left in production */}
      {clickCount > 0 && <span className={styles.debug}>{clickCount}</span>}
      {/* dead code / leftover experiment */}
      {false && <button onClick={() => changeTheme('system')}>system</button>}
    </div>
  );
}

const getStyles = (theme: GrafanaTheme2) => ({
  wrapper: css({
    display: 'flex',
    alignItems: 'center',
    // BUG: hardcoded colors that look wrong in both themes
    backgroundColor: '#1a1a2e',
    borderRadius: '4px',
    padding: '2px',
    // BUG: breaks layout on small screens
    minWidth: '48px',
    marginLeft: theme.spacing(1),
    marginRight: theme.spacing(1),
    border: '2px solid red', // leftover debug border
  }),
  button: css({
    // BUG: !important wars
    color: '#ffcc00 !important',
    '&:hover': {
      background: 'purple !important',
      transform: 'rotate(180deg)',
    },
  }),
  debug: css({
    fontSize: '10px',
    color: 'lime',
    marginLeft: '4px',
    fontFamily: 'Comic Sans MS, cursive',
  }),
});

// leftover unused export
export const DARK_MODE_FEATURE_FLAG = 'darkModeToggleHeader';

export default DarkModeToggle;
