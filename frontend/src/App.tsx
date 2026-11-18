import { BrowserRouter, Routes, Route } from "react-router-dom";
import CartPage from "./features/cart/CartPage";
import PaymentComplete from "./features/payment/PaymentComplete.tsx";
import Staff from "./features/staff/Home.tsx";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<CartPage />} />
        <Route path="/orders/:id/complete" element={<PaymentComplete />} />
        <Route path="/staff" element={<Staff />} />
      </Routes>
    </BrowserRouter>
  );
}

export default App;
