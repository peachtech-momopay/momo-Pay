import type { ReactNode } from "react";
import MuiButton from "@mui/material/Button";

// kind を決めると、色と塗り／枠がまとめて決まる。
// variant・color は MUI の props と名前がぶつかるので kind にしている
type Props = {
  children: ReactNode; // ReactNode は「React が描画できるものすべて」という意味
  kind?: "primary" | "secondary" | "danger"; // ピンクの塗り・白地に黒い枠・赤の塗り
  size?: "small" | "medium" | "large";
  disabled?: boolean; // true で押せなくなる（50円未満・送信中など）
  fullWidth?: boolean; // true で横幅いっぱいに広げる（スマホの購入ボタンなど）
  type?: "button" | "submit"; // フォームを送るボタンは submit（Enter キーでも送れる）
  onClick?: () => void;
};

// kind ごとの MUI の variant と color（ピンクと白は main.tsx のテーマで決めている）
const kindStyles = {
  primary: { variant: "contained", color: "primary" },
  secondary: { variant: "outlined", color: "secondary" },
  danger: { variant: "contained", color: "error" },
} as const;

// secondary は白なので、文字と枠を黒にして見えるようにする
const secondarySx = {
  color: "#000",
  borderColor: "#000",
  "&.MuiButton-outlined": {
    borderColor: "#000",
  },
  "&.MuiButton-outlinedSecondary": {
    borderColor: "#000",
  },
  "&:hover": {
    borderColor: "#000",
  },
};

export default function Button(props: Props) {
  const kind = props.kind ?? "primary";
  const size = props.size ?? "medium";

  return (
    <MuiButton
      type={props.type ?? "button"}
      variant={kindStyles[kind].variant}
      color={kindStyles[kind].color}
      size={size}
      disabled={props.disabled}
      fullWidth={props.fullWidth}
      onClick={props.onClick}
      sx={kind === "secondary" ? secondarySx : undefined}
    >
      {props.children}
    </MuiButton>
  );
}
