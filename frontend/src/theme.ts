// MUI の部品（ボタン・入力欄・通知など）の見た目。色は index.css の :root とそろえる
import { createTheme } from "@mui/material/styles";

export const theme = createTheme({
  palette: {
    primary: {
      main: "#ec4882",
      dark: "#d42e69",
      contrastText: "#fff",
    },
    success: { main: "#22a559", dark: "#177a40" },
    text: { primary: "#2f2a2d", secondary: "#6f666b" },
    divider: "#f3dfe5",
  },
  shape: { borderRadius: 10 },
  typography: {
    fontFamily: "var(--sans)",
    button: { fontWeight: 700 },
  },
  components: {
    MuiButton: { defaultProps: { disableElevation: true } },
    MuiOutlinedInput: {
      styleOverrides: { root: { backgroundColor: "#fff" } },
    },
    MuiAlert: {
      styleOverrides: { root: { textAlign: "left" } },
    },
  },
});
