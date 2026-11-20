import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { Alert, Snackbar } from "@mui/material";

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

    // 数値への変換
    const numericPrice = Number(price);
    const numericQuantity = Number(quantity);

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
      navigate("/staff/products");
    }
  };

  return (
    <main style={{ maxWidth: "600px", margin: "40px auto", padding: "20px" }}>
      <h1>商品登録</h1>

      <form onSubmit={handleSubmit}>
        {/* バーコード */}
        <div style={{ marginBottom: "20px" }}>
          <label htmlFor="barcode">バーコード</label>

          <div style={{ display: "flex", gap: "8px" }}>
            <input
              id="barcode"
              type="text"
              value={barcode}
              onChange={(event) => setBarcode(event.target.value)}
              placeholder="バーコードを入力"
              required
              style={{ flex: 1, padding: "8px" }}
            />

            <button
              type="button"
              onClick={() => setScannerOpen(!scannerOpen)}
              disabled={submitting}
            >
              {scannerOpen ? "読み取りを閉じる" : "スキャン"}
            </button>
          </div>
        </div>

        {/* バーコード読み取り */}
        {scannerOpen && (
          <div style={{ marginBottom: "20px" }}>
            <BarcodeReader
              onScan={(code) => {
                setBarcode(code);
                setScannerOpen(false);
              }}
            />
          </div>
        )}

        {/* 商品名 */}
        <div style={{ marginBottom: "20px" }}>
          <label htmlFor="name">商品名</label>
          <input
            id="name"
            type="text"
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder="商品名を入力"
            required
            style={{ display: "block", width: "100%", padding: "8px" }}
          />
        </div>

        {/* 税込価格 */}
        <div style={{ marginBottom: "20px" }}>
          <label htmlFor="price">税込価格（円）</label>
          <input
            id="price"
            type="number"
            min="0"
            value={price}
            onChange={(event) => setPrice(event.target.value)}
            placeholder="例：150"
            required
            style={{ display: "block", width: "100%", padding: "8px" }}
          />
        </div>

        {/* 初期在庫数 */}
        <div style={{ marginBottom: "20px" }}>
          <label htmlFor="quantity">初期在庫数</label>
          <input
            id="quantity"
            type="number"
            min="0"
            value={quantity}
            onChange={(event) => setQuantity(event.target.value)}
            placeholder="例：12"
            required
            style={{ display: "block", width: "100%", padding: "8px" }}
          />
        </div>

        <button type="submit" disabled={submitting}>
          {submitting ? "登録中..." : "商品を登録"}
        </button>
      </form>

      {/* Toast */}
<Snackbar
  open={toast !== null}
  autoHideDuration={1500}
  onClose={handleToastClose}
  anchorOrigin={{ vertical: "bottom", horizontal: "center" }}
>
  <Alert
    severity={toast?.severity ?? "success"}
    variant="filled"
  >
    {toast?.message ?? ""}
  </Alert>
</Snackbar>
    </main>
  );
};

export default ProductRegister;