// Auth port for the client. The UI only talks to AuthClient; Firebase is one
// adapter, "dev" is a fake one for local testing (server AUTH_MODE=dev).

export type AuthUser = { uid: string; email?: string | null; name?: string | null }

export interface AuthClient {
  mode: 'firebase' | 'dev'
  onChange(cb: (u: AuthUser | null) => void): () => void
  getToken(): Promise<string | null>
  signOut(): Promise<void>
  signInGoogle?(): Promise<void>
  signInEmail?(email: string, password: string): Promise<void>
  signUpEmail?(email: string, password: string): Promise<void>
  resetPassword?(email: string): Promise<void>
  signInDev?(name: string): Promise<void>
}

const DEV_KEY = 'dev-subject'

function createDevAuth(): AuthClient {
  const listeners = new Set<(u: AuthUser | null) => void>()
  const read = (): AuthUser | null => {
    const s = safeGet(DEV_KEY)
    return s ? { uid: s, name: s } : null
  }
  const emit = () => listeners.forEach((l) => l(read()))
  return {
    mode: 'dev',
    onChange(cb) {
      listeners.add(cb)
      queueMicrotask(() => cb(read()))
      return () => listeners.delete(cb)
    },
    async getToken() {
      const u = read()
      return u ? `dev:${u.uid}` : null
    },
    async signInDev(name) {
      const sub = name
        .toLocaleLowerCase('tr')
        .normalize('NFD')
        .replace(/[̀-ͯ]/g, '')
        .replace(/ı/g, 'i')
        .replace(/[^a-z0-9_-]/g, '')
        .slice(0, 32)
      if (!sub) throw new Error('Geçerli bir isim gir')
      safeSet(DEV_KEY, sub)
      emit()
    },
    async signOut() {
      safeSet(DEV_KEY, null)
      emit()
    },
  }
}

async function createFirebaseAuth(): Promise<AuthClient> {
  const { initializeApp } = await import('firebase/app')
  const fa = await import('firebase/auth')
  const app = initializeApp({
    apiKey: import.meta.env.VITE_FIREBASE_API_KEY,
    // In production our server proxies /__/auth to Firebase, so the sign-in
    // flow runs on our own origin (first-party storage; needed on mobile
    // Safari/Chrome which partition third-party storage).
    authDomain: import.meta.env.VITE_FIREBASE_AUTH_SAME_ORIGIN === '1' ? location.host : import.meta.env.VITE_FIREBASE_AUTH_DOMAIN,
    projectId: import.meta.env.VITE_FIREBASE_PROJECT_ID,
    appId: import.meta.env.VITE_FIREBASE_APP_ID,
  })
  const auth = fa.getAuth(app)
  auth.languageCode = 'tr'
  return {
    mode: 'firebase',
    onChange(cb) {
      return fa.onAuthStateChanged(auth, (u) => cb(u ? { uid: u.uid, email: u.email, name: u.displayName } : null))
    },
    async getToken() {
      return auth.currentUser ? auth.currentUser.getIdToken() : null
    },
    async signInGoogle() {
      await fa.signInWithPopup(auth, new fa.GoogleAuthProvider())
    },
    async signInEmail(email, password) {
      await fa.signInWithEmailAndPassword(auth, email, password)
    },
    async signUpEmail(email, password) {
      await fa.createUserWithEmailAndPassword(auth, email, password)
    },
    async resetPassword(email) {
      await fa.sendPasswordResetEmail(auth, email)
    },
    async signOut() {
      await fa.signOut(auth)
    },
  }
}

export async function createAuth(): Promise<AuthClient> {
  // Fake auth only when explicitly requested (web/.env.local); production defaults to Firebase.
  return import.meta.env.VITE_AUTH_MODE === 'dev' ? createDevAuth() : createFirebaseAuth()
}

// localStorage can throw (private mode, blocked storage).
export function safeGet(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}
export function safeSet(key: string, value: string | null) {
  try {
    if (value === null) localStorage.removeItem(key)
    else localStorage.setItem(key, value)
  } catch {
    /* ignore */
  }
}

export function authErrorMessage(e: unknown): string {
  const code = (e as { code?: string })?.code ?? ''
  const map: Record<string, string> = {
    'auth/invalid-credential': 'E-posta veya şifre hatalı',
    'auth/invalid-email': 'Geçersiz e-posta',
    'auth/email-already-in-use': 'Bu e-posta zaten kayıtlı, giriş yap',
    'auth/weak-password': 'Şifre en az 6 karakter olmalı',
    'auth/popup-closed-by-user': 'Giriş penceresi kapatıldı',
    'auth/too-many-requests': 'Çok fazla deneme, biraz bekle',
    'auth/network-request-failed': 'Bağlantı hatası',
  }
  return map[code] ?? (e instanceof Error ? e.message : 'Giriş başarısız')
}
