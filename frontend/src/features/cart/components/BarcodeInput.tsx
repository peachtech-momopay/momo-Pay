import { useState, type FormEvent } from "react";
import { Box, Stack, TextField } from "@mui/material";
import Button from "../../../components/Button";

type BarcodeInputProps = {
  onSubmit: (barcode: string) => void;
};

// カメラで読めないとき（暗い・ピントが合わない・カメラを許可していない）に、バーコードの数字を手で入れる欄。
// 入れた値は BarcodeReader で読んだときと同じ処理に渡す
export default function BarcodeInput({ onSubmit }: BarcodeInputProps) {
  const [value, setValue] = useState("");
  const barcode = value.trim();
  const isValid = /^\d{13}$/.test(barcode); // JAN は13桁

  const submit = () => {
    if (!isValid) return;
    onSubmit(barcode);
    setValue("");
  };

  // Enter キーで送ったとき
  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    submit();
  };

  return (
    <Box component="form" onSubmit={handleSubmit} noValidate>
      <Stack direction="row" spacing={1} sx={{ alignItems: "center" }}>
        <TextField
          size="small"
          fullWidth
          label="読めないときはバーコードの数字（13桁）"
          value={value}
          onChange={(e) => setValue(e.target.value)}
          slotProps={{ htmlInput: { inputMode: "numeric", maxLength: 13 } }}
        />
        <Button kind="secondary" disabled={!isValid} onClick={submit}>
          追加
        </Button>
      </Stack>
    </Box>
  );
}
