
import { useCallback, useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";

import { listStaffProducts } from "../../services/productService";
import { ApiError } from "../../services/apiClient";
import type { StaffProduct } from "../../types";

const StockManagement = () => {
  const navigate = useNavigate();

  const [products, setProducts] = useState<StaffProduct[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  // 商品一覧を取得
  const fetchProducts = useCallback(async (showLoading = true) => {
  if (showLoading) {
    setLoading(true);
  }

  setError("");

  try {
    const data = await listStaffProducts();
    setProducts(data);
  } catch (err: unknown) {
    if (err instanceof ApiError) {
      setError(`商品一覧を取得できませんでした。（${err.message}）`);
    } else {
      setError("商品一覧の取得中に予期しないエラーが発生しました。");
    }
  } finally {
    if (showLoading) {
      setLoading(false);
    }
  }
}, []);

useEffect(() => {
  let cancelled = false;

  const loadProducts = async () => {
    try {
      const data = await listStaffProducts();

      if (!cancelled) {
        setProducts(data);
      }
    } catch (err: unknown) {
      if (!cancelled) {
        if (err instanceof ApiError) {
          setError(`商品一覧を取得できませんでした。（${err.message}）`);
        } else {
          setError("商品一覧の取得中に予期しないエラーが発生しました。");
        }
      }
    } finally {
      if (!cancelled) {
        setLoading(false);
      }
    }
  };

  void loadProducts();

  return () => {
    cancelled = true;
  };
}, []);

  return (
    <main style={{ maxWidth: "1000px", margin: "40px auto", padding: "20px" }}>
      <h1>商品一覧</h1>

      <div style={{ display: "flex", gap: "10px", marginBottom: "20px" }}>
        <button onClick={() => navigate("/staff/products/new")}>
          商品を登録
        </button>

        <button onClick={() => navigate("/staff/stock")}>在庫を追加</button>

        <button onClick={() => void fetchProducts()} disabled={loading}>
          {loading ? "読み込み中..." : "再読み込み"}
        </button>
      </div>

      {loading && <p>商品一覧を読み込んでいます...</p>}

      {!loading && error && (
        <div>
          <p style={{ color: "red" }}>{error}</p>
          <button onClick={() => void fetchProducts()}>再試行</button>
        </div>
      )}

      {!loading && !error && products.length === 0 && (
        <p>登録されている商品はありません。</p>
      )}

      {!loading && !error && products.length > 0 && (
        // スマホの幅に入りきらないときは、表だけを横にスクロールできるようにする
        <div style={{ overflowX: "auto" }}>
          <table
            style={{
              width: "100%",
              borderCollapse: "collapse",
              textAlign: "left",
            }}
          >
            <thead>
              <tr>
                <th style={{ padding: "12px", borderBottom: "1px solid #ccc" }}>
                  商品ID
                </th>
                <th style={{ padding: "12px", borderBottom: "1px solid #ccc" }}>
                  JANコード
                </th>
                <th style={{ padding: "12px", borderBottom: "1px solid #ccc" }}>
                  商品名
                </th>
                <th style={{ padding: "12px", borderBottom: "1px solid #ccc" }}>
                  容量
                </th>
                <th style={{ padding: "12px", borderBottom: "1px solid #ccc" }}>
                  税込価格
                </th>
                <th style={{ padding: "12px", borderBottom: "1px solid #ccc" }}>
                  在庫数
                </th>
              </tr>
            </thead>

            <tbody>
              {products.map((product) => (
                <tr key={product.id}>
                  <td style={{ padding: "12px", borderBottom: "1px solid #eee" }}>
                    {product.id}
                  </td>
                  <td style={{ padding: "12px", borderBottom: "1px solid #eee" }}>
                    {product.barcode}
                  </td>
                  <td style={{ padding: "12px", borderBottom: "1px solid #eee" }}>
                    {product.name}
                  </td>
                  <td style={{ padding: "12px", borderBottom: "1px solid #eee" }}>
                    {product.volume_ml === null
                      ? "—"
                      : `${product.volume_ml.toLocaleString("ja-JP")}ml`}
                  </td>
                  <td style={{ padding: "12px", borderBottom: "1px solid #eee" }}>
                    {product.price.toLocaleString("ja-JP")}円
                  </td>
                  {/* 在庫切れは赤くして目立たせる */}
                  <td
                    style={{
                      padding: "12px",
                      borderBottom: "1px solid #eee",
                      ...(product.quantity === 0 && {
                        color: "red",
                        fontWeight: "bold",
                      }),
                    }}
                  >
                    {product.quantity}個
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </main>
  );
};

export default StockManagement;
