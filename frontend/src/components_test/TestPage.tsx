import React from "react";
import Button from "../components/Button.tsx";
import Fotter from "../components/Fotter.tsx";
import Header from "../components/Header.tsx";
import Input from "../components/Input.tsx";
import LoadingSpinner from "../components/LoadingSpinner.tsx";
import Modal from "../components/Modal.tsx";
import Toast from "../components/Toast.tsx";

const TestPage: React.FC = () => {
  return (
    <div>
      <Button />
      <Fotter />
      <Header />
      <Input
        id="user_id"
        label="user_label"
        title="タイトル"
        isShowTitle={true}
      />
      <LoadingSpinner />
      <Modal />
      <Toast />
    </div>
  );
};

export default TestPage;
