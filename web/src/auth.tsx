import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { apiRequest, type Role, type User } from "./api";

interface AuthState {
  user: User | null;
  token: string | null;
  loading: boolean;
  signIn(username: string, password: string): Promise<void>;
  signOut(): void;
}

const AuthContext = createContext<AuthState | null>(null);

function storedToken(): string | null {
  return window.localStorage.getItem("tesonline.access_token");
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState<string | null>(storedToken);
  const [user, setUser] = useState<User | null>(() => {
    const saved = window.localStorage.getItem("tesonline.user");
    if (!saved) return null;
    try {
      return JSON.parse(saved) as User;
    } catch {
      window.localStorage.removeItem("tesonline.user");
      return null;
    }
  });
  const [loading, setLoading] = useState(Boolean(storedToken()));

  const signOut = useCallback(() => {
    window.localStorage.removeItem("tesonline.access_token");
    window.localStorage.removeItem("tesonline.user");
    setToken(null);
    setUser(null);
    setLoading(false);
  }, []);

  useEffect(() => {
    if (!token) {
      setLoading(false);
      return;
    }
    let active = true;
    apiRequest<User>("/auth/me", token)
      .then((profile) => {
        if (active) {
          setUser(profile);
          window.localStorage.setItem("tesonline.user", JSON.stringify(profile));
        }
      })
      .catch(() => {
        if (active) signOut();
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [signOut, token]);

  const signIn = useCallback(async (username: string, password: string) => {
    const result = await apiRequest<{
      user: User;
      tokens: { access_token: string };
    }>("/auth/login", undefined, {
      method: "POST",
      body: JSON.stringify({ username, password }),
    });
    if (!result.tokens?.access_token || !result.user?.role) {
      throw new Error("Respons login tidak berisi sesi yang valid.");
    }
    window.localStorage.setItem("tesonline.access_token", result.tokens.access_token);
    window.localStorage.setItem("tesonline.user", JSON.stringify(result.user));
    setToken(result.tokens.access_token);
    setUser(result.user);
  }, []);

  const value = useMemo(
    () => ({ user, token, loading, signIn, signOut }),
    [user, token, loading, signIn, signOut],
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthState {
  const state = useContext(AuthContext);
  if (!state) throw new Error("useAuth harus digunakan di dalam AuthProvider.");
  return state;
}

export function roleLabel(role: Role): string {
  return { admin: "Administrator", guru: "Guru", siswa: "Siswa" }[role];
}
