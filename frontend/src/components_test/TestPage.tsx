import React from "react";
import Button from "../components/Button.tsx";
import Fotter from "../components/Fotter.tsx";
import Header from "../components/Header.tsx";
import Input from "../components/Input.tsx";
import LoadingSpinner from "../components/LoadingSpinner.tsx";
import Modal from "../components/Modal.tsx";
import Toast from "../components/Toast.tsx";
import BarcodeReader from "../features/cart/components/BarcodeReader.tsx";

const TestPage: React.FC = () => {
  return (
    <div>
      <Button />
      <Fotter />
      <Header />
      <Input
        id="user_id"
        placeholder="入力欄"
        title="タイトル"
        isShowTitle={true}
      />
      <LoadingSpinner />
      <Modal />
      <Toast message="test-toast" />
      <BarcodeReader
        onScan={(janCode: string) => {
        console.log("読み取ったJANコード:", janCode);
        }}/>
    </div>
  );
};

export default TestPage;
