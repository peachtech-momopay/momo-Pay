// ログイン状態（Supabase）と role（GET /me）を持ち、useAuth() で全画面に配る。main.tsx で App を包む
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import type { Session } from "@supabase/supabase-js";
import { ApiError } from "../services/apiClient";
import * as authService from "../services/authService";
import { supabase } from "../services/supabaseClient";
import type { Me } from "../types";
import { AuthContext } from "./useAuth";

// GET /me の結果。誰の結果かも持ち、ログインし直したあとに前の人の role を使わないようにする
type MeResult = { userId: string; me: Me | null; error: string | null };

export default function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(null);
  const [ready, setReady] = useState(false); // 保存されているログイン状態を読み終わったか
  const [result, setResult] = useState<MeResult | null>(null);
  const [signedOutUnexpectedly, setSignedOutUnexpectedly] = useState(false);
  const loggingOutRef = useRef(false);
  const requestIdRef = useRef(0);

  useEffect(() => {
    // 登録するとすぐ、保存されているログイン状態で1回呼ばれる（INITIAL_SESSION）。
    // この中で supabase の関数を呼ぶと止まってしまうので、state を変えるだけにする
    const { data } = supabase.auth.onAuthStateChange((event, next) => {
      setSession(next);
      setReady(true);
      if (event === "SIGNED_OUT") {
        setSignedOutUnexpectedly(!loggingOutRef.current);
      } else if (next) {
        setSignedOutUnexpectedly(false);
      }
    });
    return () => data.subscription.unsubscribe();
  }, []);

  const loadMe = useCallback(async (userId: string) => {
    const requestId = ++requestIdRef.current;
    let next: MeResult;
    try {
      next = { userId, me: await authService.getMe(), error: null };
    } catch (e) {
      next = { userId, me: null, error: meErrorMessage(e) };
    }
    // 後から送った方だけを反映する（遅れて届いた古い role で上書きしない）
    if (requestId === requestIdRef.current) setResult(next);
  }, []);

  // session そのものではなくユーザーの id を見る。トークンは1時間ごとに新しくなり session も変わるが、role は取り直さなくてよい
  const userId = session?.user.id ?? null;
  useEffect(() => {
    if (userId) void loadMe(userId);
  }, [userId, loadMe]);

  const refreshMe = useCallback(async () => {
    // サインアップの直後など、画面の描画より先に呼ばれることもあるので、state ではなく今の session を見る
    const { data } = await supabase.auth.getSession();
    if (data.session) await loadMe(data.session.user.id);
  }, [loadMe]);

  const logout = useCallback(async () => {
    loggingOutRef.current = true;
    try {
      await authService.signOut();
    } finally {
      loggingOutRef.current = false;
    }
  }, []);

  const current = result?.userId === userId ? result : null;
  const value = useMemo(
    () => ({
      session,
      role: current?.me?.role ?? null,
      storeId: current?.me?.store_id ?? null,
      loading: !ready || (userId !== null && current === null),
      error: current?.error ?? null,
      signedOutUnexpectedly,
      refreshMe,
      logout,
    }),
    [session, current, ready, userId, signedOutUnexpectedly, refreshMe, logout],
  );

  return <AuthContext value={value}>{children}</AuthContext>;
}

function meErrorMessage(e: unknown): string {
  if (e instanceof ApiError && e.status === 404) {
    return "アカウントの情報が見つかりません。ログアウトして、もう一度登録してください";
  }
  return "通信に失敗しました。もう一度お試しください";
}
