import type { ReactNode } from "react";
import MuiButton from "@mui/material/Button";
import Icon, { type IconName } from "./Icon";

// kind を決めると、色と塗り／枠がまとめて決まる。
// variant・color は MUI の props と名前がぶつかるので kind にしている
type Props = {
  children: ReactNode; // ReactNode は「React が描画できるものすべて」という意味
  kind?: "primary" | "secondary" | "danger"; // ピンクの塗り・白地にピンクの枠・赤の塗り
  size?: "small" | "medium" | "large";
  icon?: IconName; // 文字の左に出すアイコン
  disabled?: boolean; // true で押せなくなる（50円未満・送信中など）
  fullWidth?: boolean; // true で横幅いっぱいに広げる（スマホの購入ボタンなど）
  type?: "button" | "submit"; // フォームを送るボタンは submit（Enter キーでも送れる）
  onClick?: () => void;
};

// kind ごとの MUI の variant と color（ピンクは theme.ts で決めている）
const kindStyles = {
  primary: { variant: "contained", color: "primary" },
  secondary: { variant: "outlined", color: "primary" },
  danger: { variant: "contained", color: "error" },
} as const;

const sizeStyles = {
  small: { fontSize: 13, px: 1.5, py: 0.5 },
  medium: { fontSize: 15, px: 2, py: 1 },
  large: { fontSize: 18, px: 2.5, py: 1.25 },
} as const;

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
      startIcon={props.icon && <Icon name={props.icon} size={20} />}
      sx={{
        ...sizeStyles[size],
        whiteSpace: "nowrap", // 狭い画面で「調べる」などが2行に折れないようにする
        flexShrink: 0,
        // 小さい文字は、濃いピンクの上に置かないと読みにくい
        ...(kind === "primary" && size !== "large" && { bgcolor: "primary.dark" }),
        ...(kind === "secondary" && {
          bgcolor: "#fff",
          color: "primary.dark",
          "&:hover": { bgcolor: "var(--pink-soft)" },
        }),
      }}
    >
      {props.children}
    </MuiButton>
  );
}
