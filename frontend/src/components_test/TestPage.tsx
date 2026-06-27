import React from "react";
import Button from "../components/Button.tsx";
import QRCodeReader from "../features/cart/components/QRCodeReader.tsx";

const TestPage: React.FC = () => {
    return (
        <div>
            <h1>Document</h1>
            <Button />
            <QRCodeReader />            
        </div>
    );
};

export default TestPage;