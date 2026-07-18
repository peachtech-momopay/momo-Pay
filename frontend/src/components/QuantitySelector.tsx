import Box from "@mui/material/Box";
import Button from "@mui/material/Button";

type Props = {
  quantity: number;
  onIncrement: () => void;
  onDecrement: () => void;
};

const cellSx = {
  "&.MuiButton-root, &": {
    minWidth: 20,
    width: 20,
    height: 20,
    minHeight: 20,
    p: 0,
    color: "#333",
    border: "1px solid #d0d0d0",
    borderRadius: "3px",
    fontSize: 11,
    fontWeight: 400,
    lineHeight: 1,
    boxSizing: "border-box",
  },
  "&:hover": {
    border: "1px solid #d0d0d0",
    backgroundColor: "#fafafa",
  },
} as const;

export default function QuantitySelector(props: Props) {
  return (
    <Box
      sx={{
        display: "inline-flex",
        alignItems: "center",
        gap: "2px",
        width: 64,
        flexShrink: 0,
      }}
    >
      <Button
        variant="outlined"
        disableRipple
        sx={cellSx}
        onClick={props.onDecrement}
        aria-label="減らす"
      >
        −
      </Button>
      <Box
        sx={{
          ...cellSx,
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          fontWeight: 500,
        }}
      >
        {props.quantity}
      </Box>
      <Button
        variant="outlined"
        disableRipple
        sx={cellSx}
        onClick={props.onIncrement}
        aria-label="増やす"
      >
        +
      </Button>
    </Box>
  );
}
