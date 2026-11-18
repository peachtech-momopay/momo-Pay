import { BrowserRouter, Routes, Route } from "react-router-dom";
import CartPage from "./features/cart/CartPage";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<CartPage />} />
      </Routes>
    </BrowserRouter>
  );
}

export default App;
