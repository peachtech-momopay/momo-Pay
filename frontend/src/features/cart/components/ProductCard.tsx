import type { CartItem } from "../../../types/cart.ts";
import { Box, IconButton, Stack, Typography } from "@mui/material";
import Icon, { type IconName } from "../../../components/Icon";
import { formatYen } from "../../../utils/formatYen";

type ProductCardProps = {
  item: CartItem;
  onIncrease: () => void;
  onDecrease: () => void;
  onRemove: () => void;
};

const ProductCard = (props: ProductCardProps) => {
  const { item } = props;

  return (
    <Stack direction="row" spacing={1.5}>
      {/* 商品の写真はまだ無いので、代わりにアイコンを出す */}
      <Box
        sx={{
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
          width: 60,
          height: 60,
          flexShrink: 0,
          borderRadius: "12px",
          color: "primary.main",
          bgcolor: "var(--pink-soft)",
        }}
      >
        <Icon name="box" size={28} />
      </Box>

      <Box sx={{ flex: 1, minWidth: 0 }}>
        <Stack direction="row" spacing={1} sx={{ alignItems: "flex-start" }}>
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Typography sx={{ fontSize: 15, fontWeight: 700, overflowWrap: "anywhere" }}>
              {item.name}
            </Typography>
            <Typography sx={{ fontSize: 13, color: "text.secondary" }}>
              {formatYen(item.price)}
            </Typography>
          </Box>
          <IconButton
            aria-label={`${item.name}を削除`}
            onClick={props.onRemove}
            sx={{ mt: "-6px !important", mr: "-8px !important", color: "primary.dark" }}
          >
            <Icon name="trash" size={20} />
          </IconButton>
        </Stack>

        <Stack
          direction="row"
          sx={{ mt: 0.5, alignItems: "center", justifyContent: "space-between" }}
        >
          <Stack direction="row" spacing={0.5} sx={{ alignItems: "center" }}>
            <StepButton
              icon="minus"
              label={`${item.name}を1つ減らす`}
              onClick={props.onDecrease}
            />
            <Typography
              aria-label={`個数 ${item.quantity}`}
              sx={{ minWidth: 36, textAlign: "center", fontWeight: 700 }}
            >
              {item.quantity}
            </Typography>
            <StepButton
              icon="plus"
              label={`${item.name}を1つ増やす`}
              onClick={props.onIncrease}
            />
          </Stack>
          <Typography sx={{ fontWeight: 700 }}>
            {formatYen(item.price * item.quantity)}
          </Typography>
        </Stack>
      </Box>
    </Stack>
  );
};

// 個数の − と ＋
function StepButton(props: { icon: IconName; label: string; onClick: () => void }) {
  return (
    <IconButton
      aria-label={props.label}
      onClick={props.onClick}
      sx={{
        width: 38,
        height: 38,
        border: "1px solid var(--border)",
        borderRadius: "10px",
        color: "text.primary",
      }}
    >
      <Icon name={props.icon} size={18} />
    </IconButton>
  );
}

export default ProductCard;
