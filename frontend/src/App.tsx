import { BrowserRouter, Routes, Route } from "react-router-dom";
import TestPage from "./components_test/TestPage";
import Button from "./components/Button";
import Fotter from "./components/Fotter";
import Header from "./components/Header";
import Input from "./components/Input";
import LoadingSpinner from "./components/LoadingSpinner";
import Modal from "./components/Modal";
import Toast from "./components/Toast";
// import CartPage from "./features/cart/CartPage";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/test" element={<TestPage />} />
        <Route path="/Button" element={<Button />} />
        <Route path="/Fotter" element={<Fotter />} />
        <Route path="/Header" element={<Header />} />
        <Route
          path="/Input"
          element={
            <Input
              id="id-test"
              placeholder="入力欄"
              title="title-test"
              isShowTitle={true}
            />
          }
        />
        <Route path="/LoadingSpinner" element={<LoadingSpinner />} />
        <Route path="/Modal" element={<Modal />} />
        <Route path="/Toast" element={<Toast />} />
        {/* <Route path="/CartPage" element={<CartPage />} /> */}
      </Routes>
    </BrowserRouter>
  );
}

export default App;
