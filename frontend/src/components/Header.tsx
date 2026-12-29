import { useState } from "react";
import { Link } from "react-router-dom";
import { Box, Stack } from "@mui/material";
import { useAuth } from "../hooks/useAuth";
import Button from "./Button";
import Logo from "./Logo";
import Toast from "./Toast";

// ログイン中の画面の上部。左にロゴ（押すとホームへ）、右にログアウトを置く。スタッフの画面には印を付ける
const Header = () => {
  const { role, logout } = useAuth();
  const [submitting, setSubmitting] = useState(false);
  const [failedCount, setFailedCount] = useState(0); // 失敗するたびに Toast を出し直すための key

  const handleLogout = async () => {
    setSubmitting(true);
    try {
      await logout(); // ログアウトすると RequireAuth が /entry へ送る
    } catch {
      setFailedCount((n) => n + 1);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Box component="header" sx={{ px: { xs: 2, md: 3 }, py: 1.5 }}>
      <Stack direction="row" spacing={1.25} sx={{ alignItems: "center" }}>
        <Link to={role === "staff" ? "/staff" : "/"}>
          <Logo height={32} />
        </Link>
        {role === "staff" && (
          <Box
            sx={{
              px: 1,
              py: 0.25,
              border: "1px solid",
              borderColor: "primary.main",
              borderRadius: "6px",
              color: "primary.dark",
              bgcolor: "#fff",
              fontSize: 12,
              fontWeight: 700,
              whiteSpace: "nowrap",
            }}
          >
            スタッフ用
          </Box>
        )}
        <Box sx={{ flexGrow: 1 }} />
        <Button
          kind="secondary"
          size="small"
          disabled={submitting}
          onClick={() => void handleLogout()}
        >
          ログアウト
        </Button>
      </Stack>
      {failedCount > 0 && (
        <Toast
          key={failedCount}
          severity="error"
          message="ログアウトできませんでした。もう一度お試しください"
        />
      )}
    </Box>
  );
};

export default Header;
