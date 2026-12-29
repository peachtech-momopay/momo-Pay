import { useEffect, type ReactNode } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { Box, CircularProgress, Divider, Stack, Typography } from "@mui/material";
import Button from "../../components/Button";
import Card from "../../components/Card";
import Icon, { type IconName } from "../../components/Icon";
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
        py: 2,
        boxSizing: "border-box", // padding を幅に含めて、スマホで横にはみ出さないようにする
      }}
    >
      <Stack spacing={2}>
        <Card padding={3}>
          {phase === "checking" && (
            <Result title="お支払いを確認しています…" figure={<CircularProgress size={64} />}>
              このまま少しお待ちください
            </Result>
          )}

          {isPaid && (
            <Result
              title="お支払いが完了しました！"
              titleColor="success.dark"
              figure={<ResultIcon name="check" color="success.main" />}
            >
              ご利用ありがとうございました
            </Result>
          )}

          {isRefunded && (
            <Result
              title="お支払いを返金しました"
              figure={<ResultIcon name="refresh" color="#e08a1e" />}
            >
              在庫切れのため、返金しました。カートの中身を確かめて、もう一度お試しください
            </Result>
          )}

          {isCanceled && (
            <Result
              title="この注文は取り消しました"
              figure={<ResultIcon name="warning" color="#e08a1e" />}
            >
              お支払いが確認できないまま時間がたったため、取り消しました。もう一度お試しください
            </Result>
          )}

          {phase === "timeout" && (
            <Result
              title="確認に時間がかかっています"
              figure={<ResultIcon name="warning" color="#e08a1e" />}
            >
              スタッフに声をかけてください
            </Result>
          )}

          {phase === "notFound" && (
            <Result
              title="注文が見つかりませんでした"
              figure={<ResultIcon name="warning" color="error.main" />}
            />
          )}
        </Card>

        {(isPaid || phase === "timeout") && (
          <Card>
            <Stack spacing={1.5} divider={<Divider />}>
              {isPaid && order && (
                <Row label="支払金額（税込）">
                  <Typography sx={{ fontSize: 28, fontWeight: 700, color: "primary.dark" }}>
                    {formatYen(order.total_amount)}
                  </Typography>
                </Row>
              )}
              <Row label="注文番号">
                <Typography sx={{ fontWeight: 700 }}>{id.slice(0, 8)}</Typography>
              </Row>
            </Stack>
          </Card>
        )}

        <Button kind="secondary" size="large" fullWidth onClick={() => navigate("/")}>
          買い物に戻る
        </Button>
      </Stack>
    </Box>
  );
};

// 絵・見出し・説明を縦に並べた、結果の表示
function Result(props: {
  title: string;
  titleColor?: string;
  figure: ReactNode;
  children?: ReactNode;
}) {
  return (
    // 確認中 → 完了 と変わったときに、読み上げソフトにも伝わるようにする
    <Stack role="status" spacing={2} sx={{ alignItems: "center", py: 1, textAlign: "center" }}>
      {props.figure}
      <Typography
        component="h1"
        sx={{ fontSize: 22, fontWeight: 700, color: props.titleColor }}
      >
        {props.title}
      </Typography>
      {props.children && <Typography>{props.children}</Typography>}
    </Stack>
  );
}

function ResultIcon(props: { name: IconName; color: string }) {
  return (
    <Box
      sx={{
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        width: 88,
        height: 88,
        borderRadius: "50%",
        color: "#fff",
        bgcolor: props.color,
      }}
    >
      <Icon name={props.name} size={52} strokeWidth={2.4} />
    </Box>
  );
}

function Row(props: { label: string; children: ReactNode }) {
  return (
    <Stack direction="row" sx={{ alignItems: "center", justifyContent: "space-between" }}>
      <Typography sx={{ fontSize: 14 }}>{props.label}</Typography>
      {props.children}
    </Stack>
  );
}

export default PaymentComplete;
