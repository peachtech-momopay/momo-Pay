import { Box, Divider, Stack, Typography } from "@mui/material";
import type { CartItem } from "../../../types";
import Icon from "../../../components/Icon";
import { formatYen } from "../../../utils/formatYen";
import ProductCard from "./ProductCard";

type ProductListProps = {
  items: CartItem[];
  totalPrice: number;
  onIncrease: (item: CartItem) => void;
  onDecrease: (item: CartItem) => void;
  onRemove: (item: CartItem) => void;
};

// カートの一覧。商品ごとの ProductCard、空のときの案内、合計を出す（docs/frontend.md の features/）。
// ここに出す合計は表示用。本当の金額は、決済のときに Go が DB の価格で計算し直す
const ProductList = (props: ProductListProps) => {
  if (props.items.length === 0) {
    return (
      <Stack spacing={1} sx={{ alignItems: "center", py: 3, textAlign: "center" }}>
        <Box sx={{ color: "primary.main" }}>
          <Icon name="cart" size={40} />
        </Box>
        <Typography sx={{ fontWeight: 700 }}>カートは空です</Typography>
        <Typography sx={{ fontSize: 14, color: "text.secondary" }}>
          読み取った商品がここに入ります
        </Typography>
      </Stack>
    );
  }

  return (
    <Stack spacing={2}>
      <Stack divider={<Divider />} spacing={2}>
        {props.items.map((item) => (
          <ProductCard
            key={item.id}
            item={item}
            onIncrease={() => props.onIncrease(item)}
            onDecrease={() => props.onDecrease(item)}
            onRemove={() => props.onRemove(item)}
          />
        ))}
      </Stack>
      <Divider />
      <Stack direction="row" sx={{ justifyContent: "space-between", alignItems: "center" }}>
        <Typography sx={{ fontWeight: "bold" }}>合計（税込）</Typography>
        <Typography sx={{ fontWeight: 700, fontSize: 28, color: "primary.dark" }}>
          {formatYen(props.totalPrice)}
        </Typography>
      </Stack>
    </Stack>
  );
};

export default ProductList;
