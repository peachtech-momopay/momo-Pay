import { useRef, useState } from "react";
import { Alert, Box, Stack, Typography } from "@mui/material";
import Button from "../../components/Button";
import Card from "../../components/Card";
import Toast from "../../components/Toast";
import { MIN_CHARGE_AMOUNT, STORE_ID } from "../../constants";
import { useCart } from "../../hooks/useCart";
import { usePayment } from "../../hooks/usePayment";
import { ApiError } from "../../services/apiClient";
import * as productService from "../../services/productService";
import { formatYen } from "../../utils/formatYen";
import { productLabel } from "../../utils/productLabel";
import PaymentModal from "../payment/PaymentModal";
import BarcodeInput from "./components/BarcodeInput";
import BarcodeReader from "./components/BarcodeReader";
import ProductList from "./components/ProductList";

// スマホの幅に合わせる。padding を幅に含めないと、width: 100% に padding が足されて横にはみ出す
const pageSx = {
  width: "100%",
  maxWidth: 480,
  mx: "auto",
  px: 2,
  pt: 0.5,
  pb: 4,
  boxSizing: "border-box",
} as const;

type ToastState = {
  id: number; // 同じ文言が続いても出し直せるように、Toast の key にする
  message: string;
  severity: "success" | "error" | "info" | "warning";
};

// カート画面（/）。スキャン → 商品取得 → カートに追加、を1画面でする（docs/flow.md の 1.）
const CartPage = () => {
  const { cart, addCart, removeCart, deleteCart, totalPrice, totalQuantity } = useCart();
  const payment = usePayment();
  const [toast, setToast] = useState<ToastState | null>(null);
  const toastIdRef = useRef(0);

  const showToast = (message: string, severity: ToastState["severity"]) => {
    toastIdRef.current += 1;
    setToast({ id: toastIdRef.current, message, severity });
  };

  // バーコードを読んだら Go に商品を聞き、結果に応じて Toast を出すかカートに入れる
  const handleScan = async (barcode: string) => {
    // 支払いモーダルを開いている間は、カメラに映ってもカートを変えない（注文の中身とずれないように）
    if (payment.clientSecret) return;
    try {
      const product = await productService.scan(STORE_ID, barcode);
      if (!product.in_stock) {
        showToast("在庫切れです", "warning");
        return;
      }
      const label = productLabel(product); // 「いろはす 500ml」のように容量も付ける
      addCart({
        id: product.id,
        name: label,
        price: product.price,
        quantity: 1,
      });
      showToast(`${label} をカートに入れました`, "success");
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) {
        showToast("この商品は登録されていません", "error");
      } else {
        showToast("通信に失敗しました。もう一度読み取ってください", "error");
      }
    }
  };

  const isEmpty = cart.length === 0;
  const isBelowMinimum = !isEmpty && totalPrice < MIN_CHARGE_AMOUNT;
  // 送信中も押せない（連打で注文が増えないように。usePayment の中でも止めている）
  const canPurchase = !isEmpty && !isBelowMinimum && !payment.loading;

  // 「購入へ進む」：カートの商品 id と個数を Go に送って注文を作る
  const handlePurchase = () => {
    void payment.checkout(cart);
  };

  return (
    <Box sx={pageSx}>
      <Stack spacing={2}>
        <Card>
          <Stack spacing={2}>
            <BarcodeReader onScan={handleScan} />
            <BarcodeInput onSubmit={handleScan} />
          </Stack>
        </Card>

        <Card>
          <Stack
            direction="row"
            sx={{ mb: 2, alignItems: "baseline", justifyContent: "space-between" }}
          >
            <Typography component="h1" sx={{ fontSize: 18, fontWeight: 700 }}>
              カート
            </Typography>
            {!isEmpty && (
              <Typography sx={{ fontSize: 14, color: "text.secondary" }}>
                {totalQuantity}点
              </Typography>
            )}
          </Stack>
          <ProductList
            items={cart}
            totalPrice={totalPrice}
            onIncrease={addCart}
            onDecrease={removeCart}
            onRemove={deleteCart}
          />
        </Card>

        {isBelowMinimum && (
          <Alert severity="info">
            {formatYen(MIN_CHARGE_AMOUNT)}以上から購入できます
          </Alert>
        )}

        {payment.error && <Alert severity="error">{payment.error}</Alert>}

        <Button
          kind="primary"
          size="large"
          fullWidth
          disabled={!canPurchase}
          onClick={handlePurchase}
        >
          {payment.loading ? "準備しています…" : "購入へ進む"}
        </Button>
      </Stack>

      {/* 注文ができたら支払いモーダルを重ねる。注文ごとに作り直す（client_secret は1回しか渡せない） */}
      {payment.orderId && payment.clientSecret && payment.totalAmount !== null && (
        <PaymentModal
          key={payment.orderId}
          orderId={payment.orderId}
          clientSecret={payment.clientSecret}
          totalAmount={payment.totalAmount}
          onClose={payment.reset}
        />
      )}

      {toast && (
        <Toast key={toast.id} message={toast.message} severity={toast.severity} />
      )}
    </Box>
  );
};

export default CartPage;
