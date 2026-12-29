import { useState, type FormEvent } from "react";
import { Navigate, useNavigate } from "react-router-dom";
import { Alert, Divider, Stack } from "@mui/material";
import Button from "../../components/Button";
import Field from "../../components/Field";
import LoadingSpinner from "../../components/LoadingSpinner";
import { useAuth } from "../../hooks/useAuth";
import { ApiError } from "../../services/apiClient";
import { AuthFailure, claimStaff, signUp } from "../../services/authService";
import AuthPage from "./AuthPage";

const MIN_PASSWORD_LENGTH = 6; // Supabase の設定（supabase/config.toml の minimum_password_length）と同じ

// form：入力中、claimFailed：登録はできたが招待コードが通らなかった、confirmEmail：メールの確認待ち
type Step = "form" | "claimFailed" | "confirmEmail";

// サインアップ画面（/signup）。招待コード（任意）を入れると、登録のあとにスタッフになる。
// 登録した直後（招待コードを送る前）にログイン状態になるので、RequireGuest では包まず、送信が終わってから自分で移動する
const RegisterForm = () => {
  const { session, loading, refreshMe } = useAuth();
  const navigate = useNavigate();
  const [step, setStep] = useState<Step>("form");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [passwordConfirm, setPasswordConfirm] = useState("");
  const [inviteCode, setInviteCode] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 招待コードを送り、role を取り直す（取り直さないと、staff なのに買い物の画面に入ってしまう）
  const claim = async (code: string) => {
    try {
      await claimStaff(code);
    } catch (e) {
      setStep("claimFailed");
      setError(
        e instanceof ApiError && e.status === 400
          ? "招待コードが違います"
          : "招待コードを確かめられませんでした。もう一度お試しください",
      );
      return;
    }
    await refreshMe();
    navigate("/", { replace: true }); // staff なので RequireRole が /staff へ送る
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (submitting) return;
    const invalid = validate(email, password, passwordConfirm);
    if (invalid) {
      setError(invalid);
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      const loggedIn = await signUp(email.trim(), password);
      const code = inviteCode.trim();
      if (!loggedIn) setStep("confirmEmail");
      else if (code) await claim(code);
      else navigate("/", { replace: true });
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

  const handleRetryClaim = async (e: FormEvent) => {
    e.preventDefault();
    const code = inviteCode.trim();
    if (submitting || !code) return;
    setSubmitting(true);
    setError(null);
    await claim(code);
    setSubmitting(false);
  };

  if (step === "confirmEmail") {
    return (
      <AuthPage title="メールを確認してください">
        <Alert severity="info">
          確認のメールを送りました。メールのリンクを開いてから、ログインしてください
        </Alert>
        <Button fullWidth onClick={() => navigate("/login")}>
          ログインへ
        </Button>
      </AuthPage>
    );
  }

  if (step === "claimFailed") {
    return (
      <AuthPage title="招待コードを確認してください">
        <Alert severity="warning">
          登録はできましたが、スタッフにはなっていません（一般ユーザーとして登録しました）
        </Alert>
        <Stack
          component="form"
          spacing={2.5}
          noValidate
          onSubmit={handleRetryClaim}
        >
          <Field
            label="招待コード"
            icon="ticket"
            autoComplete="off"
            value={inviteCode}
            onChange={setInviteCode}
          />
          {error && <Alert severity="error">{error}</Alert>}
          <Button
            type="submit"
            size="large"
            fullWidth
            disabled={submitting || !inviteCode.trim()}
          >
            {submitting ? "確かめています…" : "もう一度送る"}
          </Button>
        </Stack>
        <Button
          kind="secondary"
          fullWidth
          disabled={submitting}
          onClick={() => navigate("/", { replace: true })}
        >
          一般ユーザーとして買い物をする
        </Button>
      </AuthPage>
    );
  }

  // ログイン済みの人が開いたとき。登録の途中（submitting）は、招待コードを送り終わるまで動かさない
  if (session && !submitting) return <Navigate to="/" replace />;
  if (loading && !submitting) return <LoadingSpinner />;

  return (
    <AuthPage title="新規登録">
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
          autoComplete="new-password"
          helperText={`${MIN_PASSWORD_LENGTH}文字以上`}
          value={password}
          onChange={setPassword}
        />
        <Field
          label="パスワード（確認）"
          icon="lock"
          type="password"
          autoComplete="new-password"
          value={passwordConfirm}
          onChange={setPasswordConfirm}
        />
        <Field
          label="招待コード（任意）"
          icon="ticket"
          autoComplete="off"
          helperText="スタッフの方だけ入れてください"
          value={inviteCode}
          onChange={setInviteCode}
        />
        {error && <Alert severity="error">{error}</Alert>}
        <Button type="submit" size="large" fullWidth disabled={submitting}>
          {submitting ? "登録しています…" : "登録する"}
        </Button>
      </Stack>
      <Divider sx={{ color: "text.secondary", fontSize: 14 }}>または</Divider>
      <Button kind="secondary" size="large" fullWidth onClick={() => navigate("/login")}>
        登録済みの方はログイン
      </Button>
    </AuthPage>
  );
};

// 送る前に分かる入力の間違い。無ければ null
function validate(
  email: string,
  password: string,
  passwordConfirm: string,
): string | null {
  if (!email.trim() || !password) {
    return "メールアドレスとパスワードを入れてください";
  }
  if (password.length < MIN_PASSWORD_LENGTH) {
    return `パスワードは${MIN_PASSWORD_LENGTH}文字以上にしてください`;
  }
  if (password !== passwordConfirm) {
    return "パスワードと確認用のパスワードが違います";
  }
  return null;
}

export default RegisterForm;
