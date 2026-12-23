import type { ReactNode } from "react";
import { Box, Stack, Typography } from "@mui/material";

// /entry・/login・/signup で共通の枠（スマホの幅に合わせる）
export default function AuthPage(props: { title: string; children: ReactNode }) {
  return (
    <Box
      sx={{
        width: "100%",
        maxWidth: 480,
        mx: "auto",
        px: 2,
        py: 4,
        boxSizing: "border-box",
      }}
    >
      <Stack spacing={2}>
        <Typography component="h1" sx={{ fontSize: 24, fontWeight: "bold" }}>
          {props.title}
        </Typography>
        {props.children}
      </Stack>
    </Box>
  );
}
