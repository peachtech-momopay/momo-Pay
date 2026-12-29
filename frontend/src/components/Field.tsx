import { useId, useState, type ReactNode } from "react";
import { Box, IconButton, InputAdornment, TextField } from "@mui/material";
import type { TextFieldProps } from "@mui/material";
import Icon, { type IconName } from "./Icon";

type Props = {
  label: string; // 入力欄の上に出す名前
  value: string;
  onChange: (value: string) => void;
  type?: "text" | "email" | "password" | "number";
  icon?: IconName; // 入力欄の左に出すアイコン
  unit?: string; // 入力欄の右に出す単位（円・個など）
  placeholder?: string;
  autoComplete?: string;
  autoFocus?: boolean;
  required?: boolean;
  error?: boolean;
  helperText?: ReactNode;
  htmlInput?: NonNullable<TextFieldProps["slotProps"]>["htmlInput"]; // min・max・inputMode など
};

// 名前を上に置いた入力欄。type が password なら、文字を見せるボタンを右に付ける
export default function Field(props: Props) {
  const id = useId();
  const [visible, setVisible] = useState(false);
  const isPassword = props.type === "password";

  let end: ReactNode = null;
  if (isPassword) {
    end = (
      <IconButton
        edge="end"
        aria-label={`${props.label}を表示する`}
        aria-pressed={visible}
        onClick={() => setVisible((v) => !v)}
      >
        <Icon name={visible ? "eye" : "eyeOff"} />
      </IconButton>
    );
  } else if (props.unit) {
    end = props.unit;
  }

  return (
    <Box>
      <Box
        component="label"
        htmlFor={id}
        sx={{ display: "block", mb: 0.75, fontSize: 14, fontWeight: 700 }}
      >
        {props.label}
      </Box>
      <TextField
        id={id}
        type={isPassword && visible ? "text" : (props.type ?? "text")}
        fullWidth
        value={props.value}
        onChange={(e) => props.onChange(e.target.value)}
        placeholder={props.placeholder}
        autoComplete={props.autoComplete}
        autoFocus={props.autoFocus}
        error={props.error}
        helperText={props.helperText}
        slotProps={{
          htmlInput: { required: props.required, ...props.htmlInput },
          input: {
            startAdornment: props.icon && (
              <InputAdornment position="start">
                <Icon name={props.icon} />
              </InputAdornment>
            ),
            endAdornment: end && <InputAdornment position="end">{end}</InputAdornment>,
          },
        }}
      />
    </Box>
  );
}
