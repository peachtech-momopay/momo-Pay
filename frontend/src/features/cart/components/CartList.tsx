import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useCart } from "../../../hooks/useCart";
import { mockCartItems } from "../../../mock/mockCartItems";
import CartLine from "./CartLine";
import { cartLineGridSx } from "./cartLineStyles";

const headerSx = {
  fontSize: 10,
  color: "#666",
  fontWeight: 500,
  whiteSpace: "nowrap",
  lineHeight: 1.2,
};

export default function CartList() {
  const { items, updateQuantity, removeItem } = useCart(mockCartItems);

  return (
    <Box sx={{ width: "100%", maxWidth: 390, px: 2, boxSizing: "border-box" }}>
      <Box
        sx={{
          ...cartLineGridSx,
          pb: 1,
          borderBottom: "1px solid #eee",
        }}
      >
        <Typography sx={headerSx}>商品名</Typography>
        <Typography sx={headerSx}>単価 (税込)</Typography>
        <Typography sx={headerSx}>数量</Typography>
        <Typography sx={headerSx}>小計</Typography>
        <Box />
      </Box>

      {items.length === 0 ? (
        <Typography
          sx={{ py: 4, textAlign: "center", color: "#999", fontSize: 13 }}
        >
          カートに商品がありません
        </Typography>
      ) : (
        items.map((item) => (
          <CartLine
            key={item.id}
            item={item}
            onQuantityChange={updateQuantity}
            onRemove={removeItem}
          />
        ))
      )}
    </Box>
  );
}
