import { BrowserRouter, Routes, Route } from "react-router-dom";
import CartPage from "./features/cart/CartPage";
import PaymentComplete from "./features/payment/PaymentComplete.tsx";
import Staff from "./features/staff/Home.tsx";
import StaffProducts from "./features/inventory/StockManagement.tsx";
import ProductRegister from "./features/product/ProductRegister.tsx";
import NotFound from "./features/error/NotFound.tsx";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<CartPage />} />
        <Route path="/orders/:id/complete" element={<PaymentComplete />} />
        <Route path="/staff" element={<Staff />} />
        <Route path="/staff/products" element={<StaffProducts />} />
        <Route path="/staff/products/new" element={<ProductRegister />} />
        <Route path="*" element={<NotFound />} />
      </Routes>
    </BrowserRouter>
  );
}

export default App;
