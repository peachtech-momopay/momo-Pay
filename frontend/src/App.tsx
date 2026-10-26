import { BrowserRouter, Routes, Route } from "react-router-dom";
import TestPage from "./components_test/TestPage";
import Button from "./components/Button";
// import CartPage from "./features/cart/CartPage";
import BarcodeReader from "./features/cart/components/BarcodeReader";
import Fotter from "./components/Fotter";
import Header from "./components/Header";
import Input from "./components/Input";
import LoadingSpinner from "./components/LoadingSpinner";
import Modal from "./components/Modal";
import Toast from "./components/Toast";
import {useState} from "react";

function App() {
  const [janCode, setJanCode] = useState<string>("");

  const handleScan = (code: string) => {
    setJanCode(code);
    console.log("読み取ったJANコード:", code);
  };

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
        <Route path="/Toast" element={<Toast message="test-toast" />} />
        <Route path="/BarcodeReader" element={
        <>
          <BarcodeReader onScan={handleScan} />
          <p>読み取ったJANコード:{janCode || "未読み取り"}</p>
        </>}/>
      </Routes>
    </BrowserRouter>
  );
}

export default App;
