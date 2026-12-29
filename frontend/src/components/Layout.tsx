import { Outlet } from "react-router-dom";
import { Box } from "@mui/material";
import { useAuth } from "../hooks/useAuth";
import Header from "./Header";
import StaffNav from "./StaffNav";

// ログイン中の画面で共通の枠。上に Header を付け、スタッフには画面を切り替えるナビも付ける
const Layout = () => {
  const { role } = useAuth();

  if (role !== "staff") {
    return (
      <>
        <Header />
        <Box component="main">
          <Outlet />
        </Box>
      </>
    );
  }

  return (
    <>
      <Header />
      <Box sx={{ display: "flex", flex: 1 }}>
        <StaffNav />
        <Box
          component="main"
          sx={{
            flex: 1,
            minWidth: 0, // 表が広くても、画面ごと右にはみ出さないようにする
            pb: { xs: "calc(var(--nav-height) + 32px)", md: 4 }, // 下部ナビに隠れない分を空ける
          }}
        >
          <Outlet />
        </Box>
      </Box>
    </>
  );
};

export default Layout;
