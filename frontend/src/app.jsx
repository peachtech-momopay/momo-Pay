import { BrowserRouter, Routes, Route } from "react-router-dom";
import test_page from "frontend/src/components_test/page.tsx";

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
            </Routes>
        </BrowserRouter>
    );
}

export default App;