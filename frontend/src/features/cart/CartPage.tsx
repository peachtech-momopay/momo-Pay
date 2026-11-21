import { useRef, useState } from "react";
import { Alert, Box, Stack, Typography } from "@mui/material";
import Button from "../../components/Button";
import Toast from "../../components/Toast";
import { MIN_CHARGE_AMOUNT, STORE_ID } from "../../constants";
import { useCart } from "../../hooks/useCart";
import { ApiError } from "../../services/apiClient";
import * as productService from "../../services/productService";
import { formatYen } from "../../utils/formatYen";
import BarcodeReader from "./components/BarcodeReader";
import ProductList from "./components/ProductList";

type ToastState = {
  id: number; // 同じ文言が続いても出し直せるように、Toast の key にする
  message: string;
  severity: "success" | "error" | "info" | "warning";
};

// カート画面（/）。スキャン → 商品取得 → カートに追加、を1画面でする（docs/flow.md の 1.）
const CartPage = () => {
  const { cart, addCart, removeCart, deleteCart, totalPrice } = useCart();
  const [toast, setToast] = useState<ToastState | null>(null);
  const toastIdRef = useRef(0);

  const showToast = (message: string, severity: ToastState["severity"]) => {
    toastIdRef.current += 1;
    setToast({ id: toastIdRef.current, message, severity });
  };

  // バーコードを読んだら Go に商品を聞き、結果に応じて Toast を出すかカートに入れる
  const handleScan = async (barcode: string) => {
    try {
      const product = await productService.scan(STORE_ID, barcode);
      if (!product.in_stock) {
        showToast("在庫切れです", "warning");
        return;
      }
      addCart({
        id: product.id,
        name: product.name,
        price: product.price,
        quantity: 1,
      });
      showToast(`${product.name} をカートに入れました`, "success");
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
  const canPurchase = !isEmpty && !isBelowMinimum;

  return (
    <Box sx={{ width: "100%", maxWidth: 480, mx: "auto", px: 2, py: 2 }}>
      <Stack spacing={2}>
        <Typography component="h1" sx={{ fontSize: 24, fontWeight: "bold" }}>
          ももPay
        </Typography>

        <BarcodeReader onScan={handleScan} />

        <Typography
          component="h2"
          sx={{ fontSize: 18, fontWeight: "bold", textAlign: "left" }}
        >
          カート
        </Typography>
        <ProductList
          items={cart}
          totalPrice={totalPrice}
          onIncrease={addCart}
          onDecrease={removeCart}
          onRemove={deleteCart}
        />

        {isBelowMinimum && (
          <Alert severity="info">
            {formatYen(MIN_CHARGE_AMOUNT)}以上から購入できます
          </Alert>
        )}

        {/* 押したときの処理（注文を作って支払いモーダルを開く）は FE-12・FE-13 でつなぐ */}
        <Button kind="primary" size="large" fullWidth disabled={!canPurchase}>
          購入へ進む
        </Button>
      </Stack>

      {toast && (
        <Toast key={toast.id} message={toast.message} severity={toast.severity} />
      )}
    </Box>
  );
};

export default CartPage;
