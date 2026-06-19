import { BrowserRouter, Routes, Route } from "react-router-dom";
import TestPage from "./components_test/Test_Page";
import Button from "frontend/src/components/Button";

function App() {
    return (
      <BrowserRouter>
        <Routes>
            <Route path="/test" element={<TestPage />} />
            <Route path="/button" element={<Button />} />
        </Routes>
      </BrowserRouter>
    );
}

export default App;