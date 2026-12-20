import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import { useState } from "react";
import CartPage from "./features/cart/CartPage";
import PaymentComplete from "./features/payment/PaymentComplete.tsx";
import StaffProducts from "./features/inventory/StockManagement.tsx";
import ProductRegister from "./features/product/ProductRegister.tsx";
import NotFound from "./features/error/NotFound.tsx";
import BarcodeReader from "./features/cart/components/BarcodeReader";
import { ThemeProvider, createTheme } from "@mui/material/styles";

function App() {
  const [janCode, setJanCode] = useState<string>("");

  const handleScan = (code: string) => {
    setJanCode(code);
    console.log("読み取ったJANコード:", code);
  };

  const theme = createTheme({
    colorSchemes: {
      dark: true,
    },
  });

  return (
    <ThemeProvider theme = {theme}>
      <BrowserRouter>
        <Routes>
          <Route path="/" element={<CartPage />} />
          <Route path="/orders/:id/complete" element={<PaymentComplete />} />
          {/* スタッフのホームは商品一覧（docs/frontend.md の 画面と URL） */}
          <Route path="/staff" element={<StaffProducts />} />
          {/* 以前の URL。ブックマークなどから来ても一覧に戻す */}
          <Route
            path="/staff/products"
            element={<Navigate to="/staff" replace />}
          />
          <Route path="/staff/products/new" element={<ProductRegister />} />
          <Route
            path="/BarcodeReader"
            element={
              <>
                <BarcodeReader onScan={handleScan} />
                <p>読み取ったJANコード:{janCode || "未読み取り"}</p>
              </>
            }
          />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </BrowserRouter>
    </ThemeProvider>
  );
}

export default App;
