"use client";

import { createContext, useCallback, useContext, useEffect, useState } from "react";
import { api, type Me } from "./api";

type AuthState = {
  me: Me | null;
  loading: boolean;
  refresh: () => Promise<void>;
  logout: () => Promise<void>;
};

const AuthContext = createContext<AuthState>({
  me: null,
  loading: true,
  refresh: async () => {},
  logout: async () => {},
});

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [me, setMe] = useState<Me | null>(null);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    try {
      const res = await api.me();
      // logged out comes back as { user: null } - a normal answer, not a failure
      setMe(res.user ? (res as Me) : null);
    } catch {
      setMe(null); // network trouble: treat as logged out
    } finally {
      setLoading(false);
    }
  }, []);

  const logout = useCallback(async () => {
    await api.logout();
    setMe(null);
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  return (
    <AuthContext.Provider value={{ me, loading, refresh, logout }}>{children}</AuthContext.Provider>
  );
}

export const useAuth = () => useContext(AuthContext);

/**
 * Where to send someone who tried to do something while logged out, so that
 * logging in drops them back exactly where they were.
 */
export function loginHref(returnTo?: string): string {
  const path =
    returnTo ?? (typeof window !== "undefined" ? window.location.pathname + window.location.search : "/");
  return path && path !== "/" ? `/login?next=${encodeURIComponent(path)}` : "/login";
}

/** Reads ?next= from the URL on the client, falling back to the home page. */
export function nextAfterLogin(): string {
  if (typeof window === "undefined") return "/";
  const next = new URLSearchParams(window.location.search).get("next");
  // only allow in-app paths, never an absolute URL to somewhere else
  return next && next.startsWith("/") && !next.startsWith("//") ? next : "/";
}
