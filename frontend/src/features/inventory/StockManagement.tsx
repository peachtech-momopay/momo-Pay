import { useCallback, useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { Alert, InputAdornment, MenuItem, Stack, TextField, Typography } from "@mui/material";

import { listStaffProducts } from "../../services/productService";
import { ApiError } from "../../services/apiClient";
import type { StaffProduct } from "../../types";
import { productLabel } from "../../utils/productLabel";
import {
  STOCK_STATUSES,
  stockStatus,
  stockStatusLabel,
  type StockStatus,
} from "../../utils/stockStatus";
import Button from "../../components/Button";
import Card from "../../components/Card";
import Icon from "../../components/Icon";
import LoadingSpinner from "../../components/LoadingSpinner";
import StaffPage from "../../components/StaffPage";
import StockSummary from "./components/StockSummary";
import StockTable from "./components/StockTable";

type StockFilter = "all" | StockStatus;

const StockManagement = () => {
  const navigate = useNavigate();

  const [products, setProducts] = useState<StaffProduct[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [search, setSearch] = useState("");
  const [filter, setFilter] = useState<StockFilter>("all");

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

  const keyword = search.trim().toLowerCase();
  const shown = products.filter(
    (p) =>
      (filter === "all" || stockStatus(p.quantity) === filter) &&
      (productLabel(p).toLowerCase().includes(keyword) || p.barcode.includes(keyword)),
  );

  return (
    <StaffPage
      title="商品一覧"
      description="登録した商品と、今の在庫数を確認できます。"
      actions={
        <>
          <Button
            kind="secondary"
            icon="refresh"
            disabled={loading}
            onClick={() => void fetchProducts()}
          >
            再読み込み
          </Button>
          <Button icon="plus" onClick={() => navigate("/staff/products/new")}>
            商品を登録
          </Button>
        </>
      }
    >
      {loading && <LoadingSpinner />}

      {!loading && error && (
        <Card>
          <Stack spacing={2} sx={{ alignItems: "flex-start" }}>
            <Alert severity="error" sx={{ width: "100%", boxSizing: "border-box" }}>
              {error}
            </Alert>
            <Button kind="secondary" onClick={() => void fetchProducts()}>
              もう一度試す
            </Button>
          </Stack>
        </Card>
      )}

      {!loading && !error && products.length === 0 && (
        <Card>
          <Typography sx={{ py: 4, textAlign: "center" }}>
            登録されている商品はありません
          </Typography>
        </Card>
      )}

      {!loading && !error && products.length > 0 && (
        <>
          <StockSummary products={products} />

          <Card>
            <Stack direction={{ xs: "column", sm: "row" }} spacing={1.5}>
              <TextField
                size="small"
                fullWidth
                placeholder="商品名・バーコードで検索"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                slotProps={{
                  htmlInput: { "aria-label": "商品名・バーコードで検索" },
                  input: {
                    endAdornment: (
                      <InputAdornment position="end">
                        <Icon name="search" />
                      </InputAdornment>
                    ),
                  },
                }}
              />
              <TextField
                select
                size="small"
                label="在庫状況"
                value={filter}
                onChange={(e) => setFilter(e.target.value as StockFilter)}
                sx={{ minWidth: 160 }}
              >
                <MenuItem value="all">すべて</MenuItem>
                {STOCK_STATUSES.map((status) => (
                  <MenuItem key={status} value={status}>
                    {stockStatusLabel[status]}
                  </MenuItem>
                ))}
              </TextField>
            </Stack>
          </Card>

          <Card>
            {shown.length === 0 ? (
              <Typography sx={{ py: 4, textAlign: "center" }}>
                条件に合う商品はありません
              </Typography>
            ) : (
              <StockTable products={shown} />
            )}
          </Card>
        </>
      )}
    </StaffPage>
  );
};

export default StockManagement;
