import { Divider, Stack, Typography } from "@mui/material";
import type { CartItem } from "../../../types";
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
      <Typography sx={{ py: 4, color: "text.secondary" }}>
        カートは空です。商品のバーコードを読み取ってください
      </Typography>
    );
  }

  return (
    <Stack spacing={1.5}>
      <Stack divider={<Divider />} spacing={1.5}>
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
      <Stack direction="row" sx={{ justifyContent: "space-between", px: 0.5 }}>
        <Typography sx={{ fontWeight: "bold" }}>合計</Typography>
        <Typography sx={{ fontWeight: "bold", fontSize: 20 }}>
          {formatYen(props.totalPrice)}
        </Typography>
      </Stack>
    </Stack>
  );
};

export default ProductList;
