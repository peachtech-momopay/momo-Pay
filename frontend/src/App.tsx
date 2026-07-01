import { BrowserRouter, Routes, Route } from "react-router-dom";
import TestPage from "./components_test/TestPage";
import Button from "./components/Button";
// import CartPage from "./features/cart/CartPage";
import QRCodeReader from "./features/cart/components/QRCodeReader";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/test" element={<TestPage />} />
        <Route path="/button" element={<Button />} />
        {/* <Route path="/CartPage" element={<CartPage />} /> */}
        <Route path="/QRCodeReader" element={<QRCodeReader />} />
      </Routes>
    </BrowserRouter>
  );
}

export default App;
