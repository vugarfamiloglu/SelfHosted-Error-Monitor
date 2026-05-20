'use client';

const TOKEN_KEY = 'sentinel_token';
const USER_KEY = 'sentinel_user';

export function getToken(): string | null {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token: string) {
  localStorage.setItem(TOKEN_KEY, token);
}

export function clearAuth() {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
}

export function getStoredUser(): any | null {
  if (typeof window === 'undefined') return null;
  const v = localStorage.getItem(USER_KEY);
  return v ? JSON.parse(v) : null;
}

export function setStoredUser(u: any) {
  localStorage.setItem(USER_KEY, JSON.stringify(u));
}
