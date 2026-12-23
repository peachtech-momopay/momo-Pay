import { useNavigate } from "react-router-dom";
import { Alert } from "@mui/material";
import Button from "../../components/Button";
import { useAuth } from "../../hooks/useAuth";
import AuthPage from "./AuthPage";

// 入口（/entry）。ログインしていない人はここに来る
const Entry = () => {
  const navigate = useNavigate();
  const { signedOutUnexpectedly } = useAuth();

  return (
    <AuthPage title="ももPay">
      {signedOutUnexpectedly && (
        <Alert severity="info">
          ログアウトしました。続けるには、もう一度ログインしてください
        </Alert>
      )}
      <Button size="large" fullWidth onClick={() => navigate("/login")}>
        ログイン
      </Button>
      <Button
        kind="secondary"
        size="large"
        fullWidth
        onClick={() => navigate("/signup")}
      >
        新規登録
      </Button>
    </AuthPage>
  );
};

export default Entry;
