import { BrowserRouter, Routes, Route, Navigate, Outlet } from "react-router-dom";
import { useState } from "react";
import Header from "./components/Header";
import Entry from "./features/auth/Entry";
import LoginForm from "./features/auth/LoginForm";
import RegisterForm from "./features/auth/RegisterForm";
import CartPage from "./features/cart/CartPage";
import PaymentComplete from "./features/payment/PaymentComplete.tsx";
import StaffProducts from "./features/inventory/StockManagement.tsx";
import StockAdd from "./features/inventory/StockAdd";
import ProductRegister from "./features/product/ProductRegister.tsx";
import NotFound from "./features/error/NotFound.tsx";
import BarcodeReader from "./features/cart/components/BarcodeReader";
import RequireAuth from "./routes/RequireAuth";
import RequireGuest from "./routes/RequireGuest";
import RequireRole from "./routes/RequireRole";

// ログイン中の画面は、上に Header を付ける
const WithHeader = () => (
  <>
    <Header />
    <Outlet />
  </>
);

function App() {
  const [janCode, setJanCode] = useState<string>("");

  const handleScan = (code: string) => {
    setJanCode(code);
    console.log("読み取ったJANコード:", code);
  };

  return (
    <BrowserRouter>
      <Routes>
        {/* ログイン済みなら / か /staff へ */}
        <Route element={<RequireGuest />}>
          <Route path="/entry" element={<Entry />} />
          <Route path="/login" element={<LoginForm />} />
        </Route>
        <Route path="/signup" element={<RegisterForm />} />

        {/* ログインしていなければ /entry へ。role が違えば、その人のホームへ */}
        <Route element={<RequireAuth />}>
          <Route element={<WithHeader />}>
            <Route element={<RequireRole role="user" />}>
              <Route path="/" element={<CartPage />} />
              <Route path="/orders/:id/complete" element={<PaymentComplete />} />
            </Route>
            <Route element={<RequireRole role="staff" />}>
              {/* スタッフのホームは商品一覧（docs/frontend.md の 画面と URL） */}
              <Route path="/staff" element={<StaffProducts />} />
              {/* 以前の URL。ブックマークなどから来ても一覧に戻す */}
              <Route
                path="/staff/products"
                element={<Navigate to="/staff" replace />}
              />
              <Route path="/staff/products/new" element={<ProductRegister />} />
              <Route path="/staff/stock" element={<StockAdd />} />
            </Route>
          </Route>
        </Route>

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
  );
}

export default App;
