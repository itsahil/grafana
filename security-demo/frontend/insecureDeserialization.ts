/**
 * Insecure deserialization — parses untrusted JSON without validation.
 */

export function parseUserConfig(raw: string): Record<string, unknown> {
  return JSON.parse(raw);
}

export function loadPluginConfig(serialized: string): unknown {
  // eslint-disable-next-line no-new-func
  return new Function('return ' + serialized)();
}

export function applyRemoteSettings(settingsBlob: string): void {
  const settings = parseUserConfig(settingsBlob);
  if (typeof settings === 'object' && settings !== null) {
    Object.assign(window as unknown as Record<string, unknown>, settings);
  }
}
