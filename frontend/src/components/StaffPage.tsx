import type { ReactNode } from "react";
import { Box, Stack, Typography } from "@mui/material";

type Props = {
  title: string;
  description: string;
  actions?: ReactNode; // 見出しの右（スマホでは下）に置くボタン
  narrow?: boolean; // 入力の画面は、PC でも横に広げすぎない
  children: ReactNode;
};

// スタッフの各画面で共通の枠。見出し・説明・ボタンを上に置く
export default function StaffPage(props: Props) {
  return (
    <Box
      sx={{
        width: "100%",
        maxWidth: props.narrow ? 560 : 1080,
        mx: "auto",
        px: { xs: 2, md: 3 },
        pt: { xs: 1, md: 2 },
        boxSizing: "border-box",
      }}
    >
      <Stack spacing={2}>
        <Stack
          direction={{ xs: "column", sm: "row" }}
          spacing={1.5}
          sx={{ justifyContent: "space-between", alignItems: { sm: "center" } }}
        >
          <Box>
            <Typography component="h1" sx={{ fontSize: 24, fontWeight: 700 }}>
              {props.title}
            </Typography>
            <Typography sx={{ fontSize: 14, color: "text.secondary" }}>
              {props.description}
            </Typography>
          </Box>
          {props.actions && (
            <Stack direction="row" spacing={1}>
              {props.actions}
            </Stack>
          )}
        </Stack>
        {props.children}
      </Stack>
    </Box>
  );
}
