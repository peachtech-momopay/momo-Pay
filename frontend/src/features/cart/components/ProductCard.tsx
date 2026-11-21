import type { CartItem } from "../../../types/cart.ts";
import { Box, Stack, Typography, Button } from "@mui/material";

type ProductCardProps = {
  item: CartItem;
  onIncrease: () => void;
  onDecrease: () => void;
  onRemove: () => void;
};

const ProductCard = (props: ProductCardProps) => {
  return (
    <Stack direction="row">
      <Box
        sx={{
          display: "flex",
          textAlign: "center",
          justifyContent: "center",
          alignItems: "center",
          width: 90,
          height: 81,
          borderRadius: 1,
          border: 3,
        }}
      >
        NoPictures
      </Box>
      <Stack sx={{ flex: 1 }}>
        <Typography
          sx={{ fontSize: 14, ml: 0.2, textAlign: "left", fontWeight: "bold" }}
        >
          {props.item.name}
        </Typography>
        <Typography sx={{ textAlign: "left", ml: 0.2, mt: 1 }}>
          ¥{props.item.price}
        </Typography>
        <Box
          sx={{
            display: "flex",
            justifyContent: "space-between",
          }}
        >
          <Button
            onClick={props.onRemove}
            sx={{
              minWidth: 0,
              justifyContent: "flex-start",
              ml: 0.2,
              textAlign: "left",
              color: "#A4959C",
            }}
          >
            削除
          </Button>
          <Stack sx={{ minWidth: 0, justifyContent: "center" }} direction="row">
            <Button
              onClick={props.onDecrease}
              sx={{
                minWidth: 0,
                ml: 15,
                mr: 0.5,
                mt: 0.5,
                width: 40,
                height: 28,
                border: 1,
              }}
            >
              -
            </Button>
            <Typography sx={{ mt: 0.7, fontWeight: "bold" }}>
              {props.item.quantity}
            </Typography>
            <Button
              onClick={props.onIncrease}
              sx={{
                minWidth: 0,
                ml: 1,
                mr: 1,
                mt: 0.5,
                width: 40,
                height: 28,
                border: 1,
              }}
            >
              +
            </Button>
          </Stack>
        </Box>
      </Stack>
    </Stack>
  );
};

export default ProductCard;
