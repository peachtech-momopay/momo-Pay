// ログイン状態と role を、どの画面からでも使えるようにする。値を配るのは AuthProvider（AuthProvider.tsx）
import { createContext, useContext } from "react";
import type { Session } from "@supabase/supabase-js";
import type { Role } from "../types";

export type AuthContextValue = {
  session: Session | null; // null ならログインしていない
  role: Role | null; // GET /me の返事が来るまでは null
  storeId: number | null; // スタッフの店舗。一般ユーザーは null
  loading: boolean; // ログイン状態か role を確かめている途中。true の間は画面を振り分けない
  error: string | null; // role を取れなかったときの文言
  signedOutUnexpectedly: boolean; // 自分でログアウトを押していないのにログアウトになった（期限切れなど）
  refreshMe: () => Promise<void>; // role を取り直す（招待コードを送ったあとなど）
  logout: () => Promise<void>; // 失敗したら AuthFailure を投げる
};

export const AuthContext = createContext<AuthContextValue | null>(null);

export const useAuth = (): AuthContextValue => {
  const value = useContext(AuthContext);
  if (!value) throw new Error("useAuth は AuthProvider の中で使ってください");
  return value;
};
