import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { Alert, Divider, Stack } from "@mui/material";
import Button from "../../components/Button";
import Field from "../../components/Field";
import { AuthFailure, signIn } from "../../services/authService";
import AuthPage from "./AuthPage";

// ログイン画面（/login）。ログインできたら RequireGuest が / へ送り、staff なら RequireRole が /staff へ送る
const LoginForm = () => {
  const navigate = useNavigate();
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
      <Stack component="form" spacing={2.5} noValidate onSubmit={handleSubmit}>
        <Field
          label="メールアドレス"
          icon="mail"
          placeholder="example@email.com"
          type="email"
          autoComplete="email"
          value={email}
          onChange={setEmail}
        />
        <Field
          label="パスワード"
          icon="lock"
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={setPassword}
        />
        {error && <Alert severity="error">{error}</Alert>}
        <Button type="submit" size="large" fullWidth disabled={submitting}>
          {submitting ? "ログインしています…" : "ログイン"}
        </Button>
      </Stack>
      <Divider sx={{ color: "text.secondary", fontSize: 14 }}>または</Divider>
      <Button kind="secondary" size="large" fullWidth onClick={() => navigate("/signup")}>
        新規登録はこちら
      </Button>
    </AuthPage>
  );
};

export default LoginForm;
