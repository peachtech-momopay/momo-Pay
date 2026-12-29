import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { Alert, Box, Snackbar, Stack } from "@mui/material";

import Button from "../../components/Button";
import Card from "../../components/Card";
import Field from "../../components/Field";
import StaffPage from "../../components/StaffPage";
import BarcodeReader from "../cart/components/BarcodeReader";
import { createProduct } from "../../services/productService";
import { ApiError } from "../../services/apiClient";

type ToastState = {
  message: string;
  severity: "success" | "error";
};

const ProductRegister = () => {
  const navigate = useNavigate();

  // フォームの入力値
  const [barcode, setBarcode] = useState("");
  const [name, setName] = useState("");
  const [volume, setVolume] = useState(""); // 容量（ml）。空なら容量なし
  const [price, setPrice] = useState("");
  const [quantity, setQuantity] = useState("");

  // 画面の状態
  const [scannerOpen, setScannerOpen] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [toast, setToast] = useState<ToastState | null>(null);

  // 商品登録処理
  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();

    if (submitting) return;

    // 必須項目の確認
    if (
      !barcode.trim() ||
      !name.trim() ||
      price.trim() === "" ||
      quantity.trim() === ""
    ) {
      setToast({
        message: "すべての項目を入力してください。",
        severity: "error",
      });
      return;
    }

    // バーコードは JAN の8桁か13桁の数字だけ
    if (!/^(\d{8}|\d{13})$/.test(barcode.trim())) {
      setToast({
        message: "バーコードは8桁か13桁の数字で入力してください。",
        severity: "error",
      });
      return;
    }

    // 数値への変換
    const numericPrice = Number(price);
    const numericQuantity = Number(quantity);
    const numericVolume = volume.trim() === "" ? null : Number(volume);

    // 容量は空か、1以上の整数
    if (
      numericVolume !== null &&
      (!Number.isInteger(numericVolume) || numericVolume < 1)
    ) {
      setToast({
        message: "容量には1以上の整数（ml）を入力するか、空にしてください。",
        severity: "error",
      });
      return;
    }

    // 数値とマイナス値の確認
    if (
      !Number.isFinite(numericPrice) ||
      !Number.isFinite(numericQuantity) ||
      numericPrice < 0 ||
      numericQuantity < 0
    ) {
      setToast({
        message: "価格と在庫数には0以上の数値を入力してください。",
        severity: "error",
      });
      return;
    }

    setSubmitting(true);

    try {
      await createProduct({
        barcode: barcode.trim(),
        name: name.trim(),
        volume_ml: numericVolume,
        price: numericPrice,
        quantity: numericQuantity,
      });

      setToast({
        message: "商品を登録しました。",
        severity: "success",
      });
    } catch (error: unknown) {
      if (error instanceof ApiError) {
        if (error.status === 409) {
          setToast({
            message: "すでに登録されています。",
            severity: "error",
          });
        } else if (error.status === 401) {
          setToast({
            message: "ログイン認証が必要です。",
            severity: "error",
          });
        } else if (error.status === 403) {
          setToast({
            message: "スタッフのみ商品を登録できます。",
            severity: "error",
          });
        } else if (error.status === 0) {
          setToast({
            message: "通信に失敗しました。サーバーの状態を確認してください。",
            severity: "error",
          });
        } else {
          setToast({
            message: `商品を登録できませんでした。(${error.message})`,
            severity: "error",
          });
        }
      } else {
        setToast({
          message: "予期しないエラーが発生しました。",
          severity: "error",
        });
      }
    } finally {
      setSubmitting(false);
    }
  };

  // Toastを閉じる
  const handleToastClose = () => {
    const isSuccess = toast?.severity === "success";

    setToast(null);

    // 登録成功後にスタッフ画面へ戻る
    if (isSuccess) {
      navigate("/staff");
    }
  };

  return (
    <StaffPage
      title="商品登録"
      description="新しい商品と、最初の在庫数を登録します。"
      narrow
    >
      <Card>
        <Stack component="form" spacing={2.5} noValidate onSubmit={handleSubmit}>
          <Stack direction="row" spacing={1} sx={{ alignItems: "flex-end" }}>
            <Box sx={{ flex: 1, minWidth: 0 }}>
              <Field
                label="バーコード"
                value={barcode}
                onChange={setBarcode}
                placeholder="13桁か8桁の数字"
                required
                htmlInput={{ inputMode: "numeric" }}
              />
            </Box>
            <Box sx={{ pb: 0.75 }}>
              <Button
                kind="secondary"
                icon="scan"
                disabled={submitting}
                onClick={() => setScannerOpen(!scannerOpen)}
              >
                {scannerOpen ? "閉じる" : "スキャン"}
              </Button>
            </Box>
          </Stack>

          {scannerOpen && (
            <BarcodeReader
              onScan={(code) => {
                setBarcode(code);
                setScannerOpen(false);
              }}
            />
          )}

          <Field
            label="商品名"
            value={name}
            onChange={setName}
            placeholder="例：いろはす"
            required
          />

          {/* シリーズ商品は、名前を同じにして容量で分ける */}
          <Field
            label="容量（任意）"
            type="number"
            unit="ml"
            value={volume}
            onChange={setVolume}
            placeholder="例：500"
            helperText="容量で分かれない商品は、空のままにしてください"
            htmlInput={{ min: 1, step: 1, inputMode: "numeric" }}
          />

          <Field
            label="税込価格"
            type="number"
            unit="円"
            value={price}
            onChange={setPrice}
            placeholder="例：150"
            required
            htmlInput={{ min: 0, inputMode: "numeric" }}
          />

          <Field
            label="初期在庫数"
            type="number"
            unit="個"
            value={quantity}
            onChange={setQuantity}
            placeholder="例：12"
            required
            htmlInput={{ min: 0, inputMode: "numeric" }}
          />

          <Button type="submit" size="large" fullWidth disabled={submitting}>
            {submitting ? "登録しています…" : "商品を登録"}
          </Button>
        </Stack>
      </Card>

      <Snackbar
        open={toast !== null}
        autoHideDuration={1500}
        onClose={handleToastClose}
        anchorOrigin={{ vertical: "top", horizontal: "center" }}
      >
        <Alert severity={toast?.severity ?? "success"} sx={{ width: "100%" }}>
          {toast?.message ?? ""}
        </Alert>
      </Snackbar>
    </StaffPage>
  );
};

export default ProductRegister;
