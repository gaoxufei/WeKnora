/**
 * Deployment display name used to resolve the `{app}` placeholder in i18n
 * messages. Kept in its own module so the i18n engine and the brand store
 * can share it without importing each other.
 */
export const DEFAULT_APP_NAME = 'WeKnora'

let currentAppName = DEFAULT_APP_NAME

export function setI18nAppName(name?: string | null): void {
  const next = (name ?? '').trim()
  currentAppName = next || DEFAULT_APP_NAME
}

export function getI18nAppName(): string {
  return currentAppName
}
