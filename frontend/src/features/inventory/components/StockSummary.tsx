import { Box, Typography } from "@mui/material";
import Card from "../../../components/Card";
import Icon, { type IconName } from "../../../components/Icon";
import type { StaffProduct } from "../../../types";
import { LOW_STOCK_MAX, stockStatus, stockStatusLabel, type StockStatus } from "../../../utils/stockStatus";

// 商品一覧の上に出す件数（登録商品数・在庫あり・在庫わずか・在庫切れ）
export default function StockSummary({ products }: { products: StaffProduct[] }) {
  const count = (status: StockStatus) =>
    products.filter((p) => stockStatus(p.quantity) === status).length;

  const items: { label: string; value: number; icon: IconName; color: string; note?: string }[] = [
    { label: "登録商品数", value: products.length, icon: "box", color: "primary.main" },
    { label: stockStatusLabel.enough, value: count("enough"), icon: "check", color: "success.main" },
    { label: stockStatusLabel.low, value: count("low"), icon: "warning", color: "#e08a1e", note: `${LOW_STOCK_MAX}以下` },
    { label: stockStatusLabel.out, value: count("out"), icon: "box", color: "error.main" },
  ];

  return (
    <Card>
      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: { xs: "1fr 1fr", md: "repeat(4, 1fr)" },
          gap: 2,
        }}
      >
        {items.map((item) => (
          <Box key={item.label} sx={{ display: "flex", gap: 1.25, minWidth: 0 }}>
            <Box sx={{ color: item.color, pt: 0.25 }}>
              <Icon name={item.icon} size={24} />
            </Box>
            <Box>
              <Typography sx={{ fontSize: 13 }}>
                {item.label}
                {item.note && (
                  <Box component="span" sx={{ display: "inline-block", fontSize: 11 }}>
                    （{item.note}）
                  </Box>
                )}
              </Typography>
              <Typography sx={{ fontSize: 28, fontWeight: 700, lineHeight: 1.2 }}>
                {item.value}
                <Box component="span" sx={{ ml: 0.5, fontSize: 13, fontWeight: 400 }}>
                  件
                </Box>
              </Typography>
            </Box>
          </Box>
        ))}
      </Box>
    </Card>
  );
}
