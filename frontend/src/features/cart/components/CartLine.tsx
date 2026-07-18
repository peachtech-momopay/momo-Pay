import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import Typography from "@mui/material/Typography";
import type { CartItem } from "../../../types";
import QuantitySelector from "../../../components/QuantitySelector";
import { formatYen } from "../../../utils/formatYen";
import { cartLineGridSx } from "./cartLineStyles";

type Props = {
  item: CartItem;
  onQuantityChange: (id: string, quantity: number) => void;
  onRemove: (id: string) => void;
};

export default function CartLine(props: Props) {
  const subtotal = props.item.price * props.item.quantity;

  return (
    <Box
      sx={{
        ...cartLineGridSx,
        py: 1.5,
        borderBottom: "1px solid #eee",
      }}
    >
      <Box
        sx={{
          display: "flex",
          alignItems: "flex-start",
          gap: 0.75,
          minWidth: 0,
        }}
      >
        <Box
          component="img"
          src={props.item.imageUrl}
          alt={props.item.name}
          sx={{
            width: 36,
            height: 36,
            borderRadius: "6px",
            objectFit: "cover",
            flexShrink: 0,
          }}
        />
        <Typography
          sx={{
            fontSize: 11,
            lineHeight: 1.35,
            color: "#222",
            textAlign: "left",
            wordBreak: "break-word",
            overflowWrap: "anywhere",
          }}
        >
          {props.item.name}
        </Typography>
      </Box>

      <Typography
        sx={{
          fontSize: 11,
          color: "#222",
          whiteSpace: "nowrap",
        }}
      >
        {formatYen(props.item.price)}
      </Typography>

      <Box sx={{ minWidth: 0, display: "flex", alignItems: "center" }}>
        <QuantitySelector
          quantity={props.item.quantity}
          onDecrement={() =>
            props.onQuantityChange(
              props.item.id,
              Math.max(1, props.item.quantity - 1),
            )
          }
          onIncrement={() =>
            props.onQuantityChange(props.item.id, props.item.quantity + 1)
          }
        />
      </Box>

      <Typography
        sx={{
          fontSize: 11,
          color: "#222",
          whiteSpace: "nowrap",
        }}
      >
        {formatYen(subtotal)}
      </Typography>

      <IconButton
        aria-label={`${props.item.name}を削除`}
        onClick={() => props.onRemove(props.item.id)}
        size="small"
        sx={{
          width: 22,
          height: 22,
          color: "#e89191",
          fontSize: 12,
          p: 0,
          "&:hover": { backgroundColor: "rgba(232, 145, 145, 0.08)" },
        }}
      >
        ✕
      </IconButton>
    </Box>
  );
}
