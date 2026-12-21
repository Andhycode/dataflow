export interface LoginFormErrors {
  email?: string;
  password?: string;
}

export interface RegisterFormErrors extends LoginFormErrors {
  confirmPassword?: string;
}

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+$/;
const MAX_EMAIL_LENGTH = 254;
const MIN_PASSWORD_BYTES = 8;
const MAX_PASSWORD_BYTES = 72;

export function normalizeEmail(value: string): string {
  return value.trim().toLowerCase();
}

export function validateEmail(value: string): string | undefined {
  const email = value.trim();
  if (!email) {
    return 'Email wajib diisi.';
  }
  if (email.length > MAX_EMAIL_LENGTH) {
    return 'Email maksimal 254 karakter.';
  }
  if (!EMAIL_PATTERN.test(email)) {
    return 'Format email tidak valid.';
  }
  return undefined;
}

export function validateLoginPassword(value: string): string | undefined {
  if (!value) {
    return 'Password wajib diisi.';
  }
  return undefined;
}

export function validateRegisterPassword(value: string): string | undefined {
  if (!value) {
    return 'Password wajib diisi.';
  }
  const byteLength = new TextEncoder().encode(value).length;
  if (byteLength < MIN_PASSWORD_BYTES) {
    return 'Password minimal 8 byte.';
  }
  if (byteLength > MAX_PASSWORD_BYTES) {
    return 'Password maksimal 72 byte.';
  }
  return undefined;
}
