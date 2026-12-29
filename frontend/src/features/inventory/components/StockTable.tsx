import {
  Box,
  Divider,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  Typography,
} from "@mui/material";
import type { StaffProduct } from "../../../types";
import { formatYen } from "../../../utils/formatYen";
import { productLabel } from "../../../utils/productLabel";
import { stockStatus, stockStatusLabel, type StockStatus } from "../../../utils/stockStatus";

const badges: Record<StockStatus, { color: string; bgcolor: string }> = {
  enough: { color: "#177a40", bgcolor: "#e4f6ea" },
  low: { color: "#9a5700", bgcolor: "#fff1dc" },
  out: { color: "#c62828", bgcolor: "#fde4e4" },
};

function StockBadge({ quantity }: { quantity: number }) {
  const status = stockStatus(quantity);
  return (
    <Box
      component="span"
      sx={{
        display: "inline-block",
        px: 1.25,
        py: 0.25,
        borderRadius: 99,
        fontSize: 12,
        fontWeight: 700,
        whiteSpace: "nowrap",
        ...badges[status],
      }}
    >
      {stockStatusLabel[status]}
    </Box>
  );
}

// 商品名・価格・在庫数の一覧。PC では表、スマホでは1商品を2行にまとめて、横にはみ出さないようにする
export default function StockTable({ products }: { products: StaffProduct[] }) {
  return (
    <>
      <Table sx={{ display: { xs: "none", md: "table" } }}>
        <TableHead>
          <TableRow>
            <TableCell>商品名</TableCell>
            <TableCell>バーコード</TableCell>
            <TableCell align="right">価格（税込）</TableCell>
            <TableCell align="right">在庫数</TableCell>
            <TableCell align="center">在庫状況</TableCell>
          </TableRow>
        </TableHead>
        <TableBody sx={{ "& tr:last-child td": { borderBottom: 0 } }}>
          {products.map((product) => (
            <TableRow key={product.id}>
              <TableCell sx={{ fontWeight: 700 }}>{productLabel(product)}</TableCell>
              <TableCell>{product.barcode}</TableCell>
              <TableCell align="right">{formatYen(product.price)}</TableCell>
              <TableCell align="right">{product.quantity.toLocaleString("ja-JP")}</TableCell>
              <TableCell align="center">
                <StockBadge quantity={product.quantity} />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>

      <Stack
        component="ul"
        spacing={1.5}
        divider={<Divider component="li" aria-hidden="true" />}
        sx={{ display: { xs: "flex", md: "none" }, m: 0, p: 0, listStyle: "none" }}
      >
        {products.map((product) => (
          <Stack
            component="li"
            key={product.id}
            direction="row"
            spacing={1.5}
            sx={{ alignItems: "center", justifyContent: "space-between" }}
          >
            <Box sx={{ minWidth: 0 }}>
              <Typography sx={{ fontSize: 15, fontWeight: 700, overflowWrap: "anywhere" }}>
                {productLabel(product)}
              </Typography>
              <Typography sx={{ fontSize: 12, color: "text.secondary" }}>
                {product.barcode}
              </Typography>
              <Typography sx={{ fontSize: 14 }}>{formatYen(product.price)}</Typography>
            </Box>
            <Stack spacing={0.5} sx={{ alignItems: "flex-end", flexShrink: 0 }}>
              <StockBadge quantity={product.quantity} />
              <Typography sx={{ fontWeight: 700 }}>
                {product.quantity.toLocaleString("ja-JP")}
                <Box component="span" sx={{ ml: 0.25, fontSize: 12, fontWeight: 400 }}>
                  個
                </Box>
              </Typography>
            </Stack>
          </Stack>
        ))}
      </Stack>
    </>
  );
}
