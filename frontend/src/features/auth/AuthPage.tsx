import type { ReactNode } from "react";
import { Box, Stack, Typography } from "@mui/material";
import Card from "../../components/Card";
import Logo from "../../components/Logo";

// /entry・/login・/signup で共通の枠（スマホの幅に合わせる）。ロゴの下に、白い枠で中身を出す
export default function AuthPage(props: { title: string; children: ReactNode }) {
  return (
    <Box
      component="main"
      sx={{
        width: "100%",
        maxWidth: 480,
        mx: "auto",
        px: 2,
        py: { xs: 5, md: 8 },
        boxSizing: "border-box",
      }}
    >
      <Stack spacing={3.5}>
        <Stack spacing={1.5} sx={{ alignItems: "center" }}>
          <Logo height={60} />
          <Typography sx={{ color: "text.secondary" }}>
            商品をスキャンして、そのままお会計
          </Typography>
        </Stack>
        <Card padding={3}>
          <Stack spacing={2.5}>
            <Typography
              component="h1"
              sx={{ fontSize: 22, fontWeight: 700, textAlign: "center" }}
            >
              {props.title}
            </Typography>
            {props.children}
          </Stack>
        </Card>
      </Stack>
    </Box>
  );
}
