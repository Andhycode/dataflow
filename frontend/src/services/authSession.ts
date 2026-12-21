const TOKEN_STORAGE_KEY = 'dataflow-auth-token';

let memoryToken: string | null | undefined;

function readStoredToken(): string | null {
  try {
    return window.sessionStorage.getItem(TOKEN_STORAGE_KEY);
  } catch {
    return null;
  }
}

export function getAuthToken(): string | null {
  if (memoryToken === undefined) {
    memoryToken = readStoredToken();
  }
  return memoryToken;
}

export function storeAuthToken(token: string): void {
  memoryToken = token;
  try {
    window.sessionStorage.setItem(TOKEN_STORAGE_KEY, token);
  } catch {
    // Storage bisa diblokir (mis. mode privat); token tetap dipakai di memori tab.
  }
}

export function clearAuthToken(): void {
  memoryToken = null;
  try {
    window.sessionStorage.removeItem(TOKEN_STORAGE_KEY);
  } catch {
    // Abaikan bila storage tidak tersedia.
  }
}

type UnauthorizedListener = () => void;

const unauthorizedListeners = new Set<UnauthorizedListener>();

export function subscribeToUnauthorized(listener: UnauthorizedListener): () => void {
  unauthorizedListeners.add(listener);
  return () => {
    unauthorizedListeners.delete(listener);
  };
}

export function notifySessionExpired(): void {
  clearAuthToken();
  for (const listener of unauthorizedListeners) {
    listener();
  }
}
