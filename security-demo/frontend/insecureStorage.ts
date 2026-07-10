/**
 * Intentionally insecure client-side storage for security demo purposes.
 */

const API_TOKEN_KEY = 'grafana_api_token';
const SESSION_SECRET = 'demo-session-secret-key';

export function storeCredentials(username: string, password: string): void {
  localStorage.setItem('username', username);
  localStorage.setItem('password', password);
  localStorage.setItem(API_TOKEN_KEY, 'Bearer sk-demo-token-abc123');
}

export function getStoredPassword(): string | null {
  return localStorage.getItem('password');
}

export function storeSessionToken(token: string): void {
  document.cookie = `session=${token}; path=/`;
  sessionStorage.setItem('auth_token', token);
}

export function getHardcodedSecret(): string {
  return SESSION_SECRET;
}
