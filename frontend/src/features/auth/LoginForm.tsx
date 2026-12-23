import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { Alert, Stack, TextField, Typography } from "@mui/material";
import Button from "../../components/Button";
import { AuthFailure, signIn } from "../../services/authService";
import AuthPage from "./AuthPage";

// ログイン画面（/login）。ログインできたら RequireGuest が / へ送り、staff なら RequireRole が /staff へ送る
const LoginForm = () => {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (submitting) return;
    if (!email.trim() || !password) {
      setError("メールアドレスとパスワードを入れてください");
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      await signIn(email.trim(), password);
    } catch (err) {
      setError(
        err instanceof AuthFailure
          ? err.message
          : "通信に失敗しました。もう一度お試しください",
      );
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <AuthPage title="ログイン">
      <Stack component="form" spacing={2} noValidate onSubmit={handleSubmit}>
        <TextField
          label="メールアドレス"
          type="email"
          autoComplete="email"
          fullWidth
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <TextField
          label="パスワード"
          type="password"
          autoComplete="current-password"
          fullWidth
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        {error && <Alert severity="error">{error}</Alert>}
        <Button type="submit" size="large" fullWidth disabled={submitting}>
          {submitting ? "ログインしています…" : "ログイン"}
        </Button>
      </Stack>
      <Typography>
        はじめての方は <Link to="/signup">新規登録</Link>
      </Typography>
    </AuthPage>
  );
};

export default LoginForm;
