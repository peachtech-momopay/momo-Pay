// 支払いモーダル（docs/flow.md の 2. ②）。カートの上に重ねて出し、Stripe の Payment Element でカードを入れて払う。
// カード情報は Stripe に直接送られ、Go は通らない。カード情報は保存しない（毎回入力する）
import { useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { loadStripe } from "@stripe/stripe-js";
import {
  Elements,
  PaymentElement,
  useElements,
  useStripe,
} from "@stripe/react-stripe-js";
import {
  Alert,
  Box,
  Dialog,
  DialogContent,
  DialogTitle,
  Stack,
  Typography,
} from "@mui/material";
import Button from "../../components/Button";
import { formatYen } from "../../utils/formatYen";

// 公開可能キー（pk_test_…）。ブラウザに見えてよい。シークレットキー（sk_…）は絶対にフロントに置かない。
// loadStripe は描画のたびに呼ばないよう、コンポーネントの外で1回だけ呼ぶ
const publishableKey = import.meta.env.VITE_STRIPE_PUBLISHABLE_KEY;
const stripePromise = publishableKey ? loadStripe(publishableKey) : null;
// テスト用のキーのときだけ、テストカードの番号を案内する（本物のカードは通らないため）
const isTestMode = publishableKey?.startsWith("pk_test_") ?? false;
if (!publishableKey) {
  console.error(
    "VITE_STRIPE_PUBLISHABLE_KEY が未設定です（frontend/.env）。支払いモーダルでカードを入力できません",
  );
}

type PaymentModalProps = {
  orderId: string;
  clientSecret: string;
  totalAmount: number; // Go が DB の価格で計算した合計（POST /checkout の total_amount）
  onClose: () => void;
};

// 開いている間だけ描画する（閉じたら親が外す）。client_secret は Elements に一度しか渡せないため
const PaymentModal = (props: PaymentModalProps) => {
  // 支払い中は閉じられないようにする（Stripe の処理の途中で画面を変えない）
  const [processing, setProcessing] = useState(false);

  const handleClose = () => {
    if (!processing) props.onClose();
  };

  return (
    <Dialog
      open
      onClose={handleClose}
      fullWidth
      maxWidth="xs"
      // 狭い画面では左右の余白を減らし、カードの入力欄を広く使う
      slotProps={{ paper: { sx: { borderRadius: "16px", m: 2, width: "calc(100% - 32px)" } } }}
    >
      <DialogTitle sx={{ fontWeight: 700, textAlign: "center" }}>お支払い</DialogTitle>
      <DialogContent>
        <Stack spacing={2}>
          <Stack
            direction="row"
            sx={{
              alignItems: "center",
              justifyContent: "space-between",
              px: 2,
              py: 1.5,
              borderRadius: "12px",
              bgcolor: "var(--pink-soft)",
            }}
          >
            <Typography sx={{ fontWeight: 700 }}>合計（税込）</Typography>
            <Typography sx={{ fontWeight: 700, fontSize: 26, color: "primary.dark" }}>
              {formatYen(props.totalAmount)}
            </Typography>
          </Stack>

          {stripePromise && isTestMode && (
            <Alert severity="info" icon={false}>
              <Box sx={{ fontWeight: "bold" }}>テスト用カード</Box>
              <Box
                sx={{
                  fontSize: 17,
                  fontWeight: "bold",
                  letterSpacing: 0.5,
                  whiteSpace: "nowrap",
                }}
              >
                4242 4242 4242 4242
              </Box>
              {/* 狭い画面では「／」のところで折り返す */}
              <Box>
                期限は未来の日付／
                <Box component="span" sx={{ whiteSpace: "nowrap" }}>
                  CVC は好きな 3 桁
                </Box>
              </Box>
            </Alert>
          )}

          {stripePromise ? (
            <Elements
              stripe={stripePromise}
              options={{
                clientSecret: props.clientSecret,
                locale: "ja",
                appearance: { variables: { colorPrimary: "#ec4882", borderRadius: "10px" } },
              }}
            >
              <PayForm
                orderId={props.orderId}
                totalAmount={props.totalAmount}
                processing={processing}
                setProcessing={setProcessing}
                onCancel={handleClose}
              />
            </Elements>
          ) : (
            <>
              {/* キーの名前はコンソールに出す（お客さんには見せない） */}
              <Alert severity="error">
                決済の設定がありません。スタッフに声をかけてください
              </Alert>
              <Button kind="secondary" fullWidth onClick={handleClose}>
                閉じる
              </Button>
            </>
          )}
        </Stack>
      </DialogContent>
    </Dialog>
  );
};

type PayFormProps = {
  orderId: string;
  totalAmount: number;
  processing: boolean;
  setProcessing: (processing: boolean) => void;
  onCancel: () => void;
};

// カード入力欄と「支払う」ボタン。useStripe・useElements を使うので Elements の内側に置く
function PayForm(props: PayFormProps) {
  const stripe = useStripe();
  const elements = useElements();
  const navigate = useNavigate();
  const [ready, setReady] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // 「支払う」の連打を止める。state は次の描画まで変わらないので ref でも見る
  const payingRef = useRef(false);

  const handlePay = async () => {
    if (!stripe || !elements || payingRef.current) return;
    payingRef.current = true;
    props.setProcessing(true);
    setError(null);

    const completePath = `/orders/${props.orderId}/complete`;
    try {
      const result = await stripe.confirmPayment({
        elements,
        // 本人確認（3Dセキュア）がリダイレクト型になったときの戻り先。戻ったら完了画面で状態を確かめる
        confirmParams: { return_url: `${window.location.origin}${completePath}` },
        // カードなら本人確認はページの上に重ねて出るので、リダイレクトせずに結果が返る
        redirect: "if_required",
      });
      if (result.error) {
        // カードの拒否・本人確認の失敗はここ。注文は pending のままなので、そのまま入れ直せる
        setError(result.error.message ?? "支払いに失敗しました");
        return;
      }
      // 成功。在庫の確定は Webhook なので、カートは完了画面で paid を確かめてから空にする
      navigate(completePath);
    } catch {
      setError("通信に失敗しました。もう一度お試しください");
    } finally {
      payingRef.current = false;
      props.setProcessing(false);
    }
  };

  return (
    <Stack spacing={2}>
      {/* 名義欄は出さない（billingDetails の設定は標準の auto のまま）。
          Link（メールや電話番号でカードを保存する仕組み）は出さない。カードは保存せず、個人情報も集めないため */}
      <PaymentElement
        options={{ wallets: { link: "never" } }}
        onReady={() => setReady(true)}
        onLoadError={(e) =>
          setError(e.error.message ?? "支払いの入力欄を読み込めませんでした")
        }
      />

      {error && <Alert severity="error">{error}</Alert>}

      <Button
        kind="primary"
        size="large"
        fullWidth
        disabled={!stripe || !elements || !ready || props.processing}
        onClick={() => void handlePay()}
      >
        {props.processing ? "支払っています…" : `${formatYen(props.totalAmount)} を支払う`}
      </Button>
      <Button
        kind="secondary"
        fullWidth
        disabled={props.processing}
        onClick={props.onCancel}
      >
        キャンセル
      </Button>
    </Stack>
  );
}

export default PaymentModal;
