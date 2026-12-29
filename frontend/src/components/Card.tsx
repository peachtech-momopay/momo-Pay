import type { ReactNode } from "react";
import { Box } from "@mui/material";

// 白い角丸の枠。画面の中身はこの上に置く
export default function Card(props: { children: ReactNode; padding?: number }) {
  return (
    <Box
      sx={{
        bgcolor: "var(--card)",
        borderRadius: "16px",
        boxShadow: "var(--shadow)",
        p: props.padding ?? 2,
        minWidth: 0,
      }}
    >
      {props.children}
    </Box>
  );
}
