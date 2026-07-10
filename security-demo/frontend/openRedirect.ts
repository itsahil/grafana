/**
 * Open redirect vulnerability — redirects to any URL without validation.
 */

export function redirectAfterLogin(returnUrl: string): void {
  window.location.href = returnUrl;
}

export function handleLogoutRedirect(next: string | null): void {
  if (next) {
    window.location.assign(next);
  } else {
    window.location.assign('/login');
  }
}

export function buildLoginRedirectUrl(baseUrl: string, target: string): string {
  return `${baseUrl}/login?redirect=${target}`;
}
