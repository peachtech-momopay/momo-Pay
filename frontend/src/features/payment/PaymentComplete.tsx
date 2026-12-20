import { useEffect } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { Alert, Box, CircularProgress, Stack, Typography } from "@mui/material";
import Button from "../../components/Button";
import { useCart } from "../../hooks/useCart";
import { useOrderStatus } from "../../hooks/usePayment";
import { formatYen } from "../../utils/formatYen";

// 完了画面（/orders/:id/complete）。Webhook で在庫が確定したかを確かめて結果を出す（docs/flow.md の 2. ④）
const PaymentComplete = () => {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const { clearCart } = useCart();
  const { phase, order } = useOrderStatus(id);

  const isPaid = phase === "settled" && order?.status === "paid";
  const isRefunded = phase === "settled" && order?.status === "refunded";
  const isCanceled = phase === "settled" && order?.status === "canceled";

  // カートを空にするのは paid を確かめてから（モーダルで成功しただけでは空にしない）
  useEffect(() => {
    if (isPaid) clearCart();
  }, [isPaid, clearCart]);

  return (
    <Box
      sx={{
        width: "100%",
        maxWidth: 480,
        mx: "auto",
        px: 2,
        py: 4,
        boxSizing: "border-box", // padding を幅に含めて、スマホで横にはみ出さないようにする
      }}
    >
      <Stack spacing={3} sx={{ alignItems: "center" }}>
        {phase === "checking" && (
          <>
            <CircularProgress />
            <Typography>お支払いを確認しています…</Typography>
          </>
        )}

        {isPaid && order && (
          <>
            <Typography
              component="h1"
              sx={{ fontSize: 24, fontWeight: "bold", color: "primary.main" }}
            >
              お支払いが完了しました
            </Typography>
            <Typography sx={{ fontSize: 28, fontWeight: "bold" }}>
              {formatYen(order.total_amount)}
            </Typography>
            <Typography>ご利用ありがとうございました</Typography>
          </>
        )}

        {isRefunded && (
          <Alert severity="warning" sx={{ width: "100%" }}>
            在庫切れのため、お支払いを返金しました。カートの中身を確かめて、もう一度お試しください
          </Alert>
        )}

        {isCanceled && (
          <Alert severity="info" sx={{ width: "100%" }}>
            お支払いが確認できないまま時間がたったため、この注文は取り消しました。もう一度お試しください
          </Alert>
        )}

        {phase === "timeout" && (
          <Alert severity="info" sx={{ width: "100%", textAlign: "left" }}>
            確認に時間がかかっています。スタッフに声をかけてください
            <br />
            注文番号：{id.slice(0, 8)}
          </Alert>
        )}

        {phase === "notFound" && (
          <Alert severity="error" sx={{ width: "100%" }}>
            注文が見つかりませんでした
          </Alert>
        )}

        <Button kind="secondary" fullWidth onClick={() => navigate("/")}>
          買い物に戻る
        </Button>
      </Stack>
    </Box>
  );
};

export default PaymentComplete;
