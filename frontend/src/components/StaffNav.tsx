import { NavLink } from "react-router-dom";
import { Box } from "@mui/material";
import Icon, { type IconName } from "./Icon";

const links: { to: string; label: string; icon: IconName; center?: boolean }[] = [
  { to: "/staff", label: "商品一覧", icon: "box" },
  { to: "/staff/stock", label: "在庫追加", icon: "scan", center: true },
  { to: "/staff/products/new", label: "商品登録", icon: "plusBox" },
];

// スタッフの画面の切り替え。スマホでは画面の下に固定し、PC では左に縦に並べる
const StaffNav = () => (
  <Box
    component="nav"
    aria-label="スタッフの画面"
    sx={{
      display: "flex",
      "& a": {
        display: "flex",
        alignItems: "center",
        color: "var(--text)",
        textDecoration: "none",
        fontWeight: 700,
      },
      // スマホ：下部ナビ
      position: "fixed",
      inset: "auto 0 0 0",
      zIndex: 10,
      height: "var(--nav-height)",
      pb: "env(safe-area-inset-bottom)",
      bgcolor: "var(--card)",
      borderRadius: "18px 18px 0 0",
      boxShadow: "0 -2px 14px rgba(236, 72, 130, 0.12)",
      // PC：左のメニュー
      "@media (min-width: 900px)": {
        position: "static",
        flexDirection: "column",
        gap: 1,
        width: 208,
        flexShrink: 0,
        height: "auto",
        p: 2,
        pb: 2,
        bgcolor: "transparent",
        borderRadius: 0,
        boxShadow: "none",
        borderRight: "1px solid var(--border)",
      },
    }}
  >
    {links.map((link) => (
      <Box
        key={link.to}
        component={NavLink}
        to={link.to}
        end
        sx={{
          flex: 1,
          flexDirection: "column",
          justifyContent: "center",
          gap: 0.5,
          fontSize: 12,
          "&.active": { color: "var(--pink-text) !important" },
          // 真ん中の「在庫追加」は丸く持ち上げる
          ...(link.center && {
            "& .nav-icon": {
              width: 52,
              height: 52,
              mt: -3.5,
              borderRadius: "50%",
              color: "#fff",
              bgcolor: "primary.main",
              boxShadow: "0 3px 10px rgba(236, 72, 130, 0.4)",
            },
          }),
          "@media (min-width: 900px)": {
            flex: "none",
            flexDirection: "row",
            justifyContent: "flex-start",
            gap: 1.5,
            px: 1.75,
            py: 1.5,
            borderRadius: "10px",
            fontSize: 15,
            "&:hover": { bgcolor: "var(--pink-soft)" },
            "&.active": { color: "#fff !important", bgcolor: "primary.dark" },
            "& .nav-icon": {
              width: "auto",
              height: "auto",
              mt: 0,
              color: "inherit",
              bgcolor: "transparent",
              boxShadow: "none",
            },
          },
        }}
      >
        <Box
          className="nav-icon"
          sx={{ display: "flex", alignItems: "center", justifyContent: "center" }}
        >
          <Icon name={link.icon} size={24} />
        </Box>
        {link.label}
      </Box>
    ))}
  </Box>
);

export default StaffNav;
