import { Alert, Box, Stack, Typography } from "@mui/material";
import { useBarcodeScanner } from "../../../hooks/useBarcodeScanner";

type BarcodeReaderProps = {
  onScan: (janCode: string) => void;
};

export default function BarcodeReader({ onScan }: BarcodeReaderProps) {
  const { scanResult, error } = useBarcodeScanner(onScan);

  return (
    <Stack spacing={1.5}>
      <Typography component="h2" sx={{ fontSize: 16, fontWeight: 700, textAlign: "center" }}>
        商品のバーコードを読み取ってください
      </Typography>

      {/* カメラの映像は useBarcodeScanner が id="reader" の中に入れる */}
      <Box
        sx={{
          width: "100%",
          maxWidth: 420,
          mx: "auto !important",
          borderRadius: "12px",
          overflow: "hidden",
          bgcolor: error ? "transparent" : "#3a3236",
          minHeight: error ? 0 : 200,
        }}
      >
        <div id="reader" />
      </Box>

      {error && <Alert severity="error">{error}</Alert>}

      {scanResult && (
        <Typography sx={{ fontSize: 13, color: "text.secondary", textAlign: "center" }}>
          読み取り結果：{scanResult}
        </Typography>
      )}
    </Stack>
  );
}
