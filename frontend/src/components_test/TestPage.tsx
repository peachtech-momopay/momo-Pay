import React from "react";
import Button from "../components/Button.tsx";
import Fotter from "../components/Fotter.tsx";
import Header from "../components/Header.tsx";
import Input from "../components/Input.tsx";
import LoadingSpinner from "../components/LoadingSpinner.tsx";
import Modal from "../components/Modal.tsx";
import Toast from "../components/Toast.tsx";
import QRCodeReader from "../features/cart/components/QRCodeReader.tsx";
import ProductCard from "../features/cart/components/ProductCard.tsx";

const TestPage: React.FC = () => {
  return (
    <div>
      <Button />
      <Fotter />
      <Header />
      <LoadingSpinner />
      <Modal />
      <Input
        id="user_id"
        placeholder="入力欄"
        title="タイトル"
        isShowTitle={true}
      />
      <LoadingSpinner />
      <Modal />
      <Toast message="test-toast" />
      <QRCodeReader />
      <ProductCard />
    </div>
  );
};

export default TestPage;
