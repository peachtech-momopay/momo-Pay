// ログイン・サインアップ（Supabase Auth）と、自分の情報・招待コードの API（docs/api.md）。
// 画面からは supabase.auth を直接呼ばず、必ずここを通す
import { isAuthApiError, type AuthError } from "@supabase/supabase-js";
import type { ClaimStaffResponse, Me } from "../types";
import { apiFetch } from "./apiClient";
import { supabase } from "./supabaseClient";

// 画面にそのまま出せる文言（日本語）を message に持つエラー
export class AuthFailure extends Error {}

export async function signIn(email: string, password: string): Promise<void> {
  const { error } = await supabase.auth.signInWithPassword({ email, password });
  if (error) throw new AuthFailure(authErrorMessage(error));
}

// 登録する。返り値は、そのままログインした状態になったか。
// false は、Supabase の設定でメールの確認が要るとき（確認が済むまでログインできない）
export async function signUp(
  email: string,
  password: string,
): Promise<boolean> {
  const { data, error } = await supabase.auth.signUp({ email, password });
  if (error) throw new AuthFailure(authErrorMessage(error));
  return data.session !== null;
}

// この端末だけログアウトする。既定（global）だと、同じアカウントを使っているほかの端末もログアウトしてしまう
export async function signOut(): Promise<void> {
  const { error } = await supabase.auth.signOut({ scope: "local" });
  if (error) throw new AuthFailure(authErrorMessage(error));
}

// ログイン中の自分の role と店舗（GET /me）
export function getMe(): Promise<Me> {
  return apiFetch<Me>("/me");
}

// 招待コードを送ってスタッフになる（POST /staff/claim）。コードが違えば ApiError（status 400）。
// 送ったあとは useAuth の refreshMe() で role を取り直す
export function claimStaff(inviteCode: string): Promise<ClaimStaffResponse> {
  return apiFetch<ClaimStaffResponse>("/staff/claim", {
    method: "POST",
    body: JSON.stringify({ invite_code: inviteCode }),
  });
}

// Supabase のエラーは英語なので、よく出るものを日本語にする
function authErrorMessage(error: AuthError): string {
  switch (error.code) {
    case "invalid_credentials":
      return "メールアドレスかパスワードが違います";
    case "user_already_exists":
    case "email_exists":
      return "このメールアドレスはすでに登録されています";
    case "weak_password":
      return "パスワードが短すぎるか、簡単すぎます。6文字以上で入れてください";
    case "email_address_invalid":
    case "validation_failed":
      return "メールアドレスの形が正しくありません";
    case "email_not_confirmed":
      return "メールアドレスの確認が済んでいません。届いたメールのリンクを開いてください";
    case "signup_disabled":
      return "今は新規登録できません";
    case "over_request_rate_limit":
    case "over_email_send_rate_limit":
      return "回数が多すぎます。しばらく待ってからお試しください";
  }
  // Supabase から返事があったエラーか、届かなかったか
  return isAuthApiError(error)
    ? "うまくいきませんでした。もう一度お試しください"
    : "通信に失敗しました。もう一度お試しください";
}
