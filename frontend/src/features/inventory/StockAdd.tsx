import { useRef, useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { Box, Stack, TextField, Typography } from "@mui/material";
import Button from "../../components/Button";
import Toast from "../../components/Toast";
import { MAX_ADD_QUANTITY } from "../../constants";
import { useAuth } from "../../hooks/useAuth";
import { ApiError } from "../../services/apiClient";
import * as inventoryService from "../../services/inventoryService";
import * as productService from "../../services/productService";
import { productLabel } from "../../utils/productLabel";
import BarcodeInput from "../cart/components/BarcodeInput";
import BarcodeReader from "../cart/components/BarcodeReader";

type ToastState = {
  id: number; // 同じ文言が続いても出し直せるように、Toast の key にする
  message: string;
  severity: "success" | "error";
};

const NOT_FOUND_MESSAGE =
  "この商品は登録されていません。先に商品登録をしてください";
const NETWORK_ERROR_MESSAGE = "通信に失敗しました。もう一度お試しください";

// 在庫追加（/staff/stock）。バーコードを読む → 商品名を確かめて足す数を入れる → 送ったらまた読み取りに戻る
const StockAdd = () => {
  const navigate = useNavigate();
  const { storeId } = useAuth();
  // 読み取った商品。null の間は読み取り待ち
  const [target, setTarget] = useState<{ barcode: string; label: string } | null>(null);
  const [quantity, setQuantity] = useState("");
  const [quantityError, setQuantityError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [toast, setToast] = useState<ToastState | null>(null);
  const toastIdRef = useRef(0);
  const scanningRef = useRef(false); // 商品を調べている間に、次のバーコードを読んでも無視する

  const showToast = (message: string, severity: ToastState["severity"]) => {
    toastIdRef.current += 1;
    setToast({ id: toastIdRef.current, message, severity });
  };

  const handleScan = async (barcode: string) => {
    if (storeId === null || scanningRef.current) return;
    scanningRef.current = true;
    try {
      // 在庫0（in_stock が false）でも、足すための画面なのでそのまま進む
      const product = await productService.scan(storeId, barcode);
      setTarget({ barcode, label: productLabel(product) });
      setQuantity("");
      setQuantityError(null);
    } catch (e) {
      const notFound = e instanceof ApiError && e.status === 404;
      showToast(notFound ? NOT_FOUND_MESSAGE : NETWORK_ERROR_MESSAGE, "error");
    } finally {
      scanningRef.current = false;
    }
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!target || submitting) return;
    const n = Number(quantity);
    if (!Number.isInteger(n) || n < 1 || n > MAX_ADD_QUANTITY) {
      setQuantityError(
        `1から${MAX_ADD_QUANTITY.toLocaleString("ja-JP")}までの整数を入れてください`,
      );
      return;
    }
    setQuantityError(null);
    setSubmitting(true);
    try {
      const stock = await inventoryService.addStock({
        barcode: target.barcode,
        add_quantity: n,
      });
      showToast(
        `${productLabel(stock)} の在庫が ${stock.quantity.toLocaleString("ja-JP")} 個になりました`,
        "success",
      );
      setTarget(null); // 続けて足せるように、読み取り待ちに戻る
    } catch (err) {
      const notFound = err instanceof ApiError && err.status === 404;
      showToast(notFound ? NOT_FOUND_MESSAGE : NETWORK_ERROR_MESSAGE, "error");
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Box
      sx={{
        width: "100%",
        maxWidth: 480,
        mx: "auto",
        px: 2,
        py: 2,
        boxSizing: "border-box",
      }}
    >
      <Stack spacing={2}>
        <Typography component="h1" sx={{ fontSize: 24, fontWeight: "bold" }}>
          在庫追加
        </Typography>

        {target === null ? (
          <>
            <BarcodeReader onScan={(code) => void handleScan(code)} />
            <BarcodeInput
              submitLabel="調べる"
              onSubmit={(code) => void handleScan(code)}
            />
          </>
        ) : (
          <Stack component="form" spacing={2} noValidate onSubmit={handleSubmit}>
            <Typography sx={{ fontSize: 20, fontWeight: "bold" }}>
              {target.label}
            </Typography>
            <TextField
              label="足す数"
              type="number"
              autoFocus
              fullWidth
              value={quantity}
              onChange={(e) => setQuantity(e.target.value)}
              error={quantityError !== null}
              helperText={quantityError}
              slotProps={{
                htmlInput: { min: 1, max: MAX_ADD_QUANTITY, step: 1, inputMode: "numeric" },
              }}
            />
            <Button type="submit" size="large" fullWidth disabled={submitting}>
              {submitting ? "追加しています…" : "在庫に足す"}
            </Button>
            <Button
              kind="secondary"
              fullWidth
              disabled={submitting}
              onClick={() => setTarget(null)}
            >
              読み取りに戻る
            </Button>
          </Stack>
        )}

        <Button
          kind="secondary"
          fullWidth
          disabled={submitting}
          onClick={() => navigate("/staff")}
        >
          商品一覧へ
        </Button>
      </Stack>

      {toast && (
        <Toast key={toast.id} message={toast.message} severity={toast.severity} />
      )}
    </Box>
  );
};

export default StockAdd;
