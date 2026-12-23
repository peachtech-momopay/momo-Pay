// Supabase の窓口。createClient はここで1回だけ呼ぶ（複数作ると、ログイン状態がずれる）。
// import してよいのは authService・apiClient・AuthProvider だけ。
// 商品や注文のデータは supabase.from(...) で読まず、必ず Go の API を通す（RLS で空しか返らない）
import { createClient } from "@supabase/supabase-js";

const url = import.meta.env.VITE_SUPABASE_URL;
const anonKey = import.meta.env.VITE_SUPABASE_ANON_KEY;

if (!url || !anonKey) {
  throw new Error(
    "VITE_SUPABASE_URL か VITE_SUPABASE_ANON_KEY が未設定です（frontend/.env）。書き方は frontend/.env.example を見てください",
  );
}

export const supabase = createClient(url, anonKey);
