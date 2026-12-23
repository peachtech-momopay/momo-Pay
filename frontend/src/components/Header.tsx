import { useState } from "react";
import { NavLink } from "react-router-dom";
import { Box, Stack } from "@mui/material";
import { useAuth } from "../hooks/useAuth";
import Button from "./Button";
import Toast from "./Toast";

const staffLinks = [
  { to: "/staff", label: "商品一覧" },
  { to: "/staff/products/new", label: "商品登録" },
  { to: "/staff/stock", label: "在庫追加" },
];

// ログイン中の画面の上部。スタッフには各画面へのリンクを出し、右にログアウトを置く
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
    <Box component="header" sx={{ px: 2, py: 1, borderBottom: "1px solid var(--border)" }}>
      <Stack direction="row" spacing={2} sx={{ alignItems: "center" }}>
        {role === "staff" && (
          <Stack component="nav" direction="row" spacing={2} sx={{ flexWrap: "wrap" }}>
            {staffLinks.map((link) => (
              <NavLink
                key={link.to}
                to={link.to}
                end
                style={({ isActive }) => ({
                  color: "var(--text-h)",
                  fontWeight: isActive ? "bold" : "normal",
                })}
              >
                {link.label}
              </NavLink>
            ))}
          </Stack>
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
