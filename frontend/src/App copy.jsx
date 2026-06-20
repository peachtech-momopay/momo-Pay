import { BrowserRouter, Routes, Route } from "react-router-dom";
import test_page from "frontend/src/components_test/test_page.tsx";
import Button from "frontend/src/components/Button";
import Fotter from "frontend/src/components/Fotter";
import Header from "frontend/src/components/Header";
import Input from "frontend/src/components/Input";
import LoadingSpinnier from "frontend/src/components/LoadingSpinner";
import Toast from "frontend/src/components/Toast";

function App() {
    return (
        <BrowserRouter>
            <Routes>
                <Route path="/Button" element={<Button />} />
                <Route path="/Fotter" element={<Fotter />} />
                <Route path="/Header" element={<Header />} />
                <Route path="/Input" element={<Input />} />
                <Route path="/LoadingSpinner" element={<LoadingSpinnier />} />
                <Route path="/Toast" element={<Toast />} />
                <Route path="/test_page" element={<test_page />} />
            </Routes>
        </BrowserRouter>
    );
}

export default App;