import { useState } from "react";
import { Navigate, Outlet } from "react-router-dom";
import { Alert, Stack } from "@mui/material";
import Button from "../components/Button";
import LoadingSpinner from "../components/LoadingSpinner";
import { useAuth } from "../hooks/useAuth";

// ログインしていなければ /entry へ送るガード。
// これは違う画面を見せないための目隠しで、データを守っているのは Go（ログインしていなければ 401）
export default function RequireAuth() {
  const { session, loading, error } = useAuth();
  if (loading) return <LoadingSpinner />; // 確かめている途中で判定しない（一瞬 /entry に飛ばされる）
  if (!session) return <Navigate to="/entry" replace />;
  if (error) return <RoleError message={error} />;
  return <Outlet />;
}

// ログインはできているのに role を取れなかったとき（Go が止まっているなど）
function RoleError({ message }: { message: string }) {
  const { refreshMe, logout } = useAuth();
  const [busy, setBusy] = useState(false);
  const [logoutError, setLogoutError] = useState<string | null>(null);

  const run = async (action: () => Promise<void>) => {
    setBusy(true);
    setLogoutError(null);
    try {
      await action();
    } catch {
      setLogoutError("ログアウトできませんでした。もう一度お試しください");
    } finally {
      setBusy(false);
    }
  };

  return (
    <Stack spacing={2} sx={{ maxWidth: 480, width: "100%", mx: "auto", p: 2, boxSizing: "border-box" }}>
      <Alert severity="error">{logoutError ?? message}</Alert>
      <Button fullWidth disabled={busy} onClick={() => void run(refreshMe)}>
        もう一度試す
      </Button>
      <Button kind="secondary" fullWidth disabled={busy} onClick={() => void run(logout)}>
        ログアウト
      </Button>
    </Stack>
  );
}
