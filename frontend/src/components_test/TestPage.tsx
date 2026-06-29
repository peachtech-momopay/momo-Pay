import React from "react";
import Button from "../components/Button.tsx";
import Fotter from "../components/Fotter.tsx";
import Header from "../components/Header.tsx";
import Input from "../components/Input.tsx";
import LoadingSpinner from "../components/LoadingSpinner.tsx";
import Modal from "../components/Modal.tsx";
import Toast from "../components/Toast.tsx";
import { SnackbarProvider } from "notistack";

const TestPage: React.FC = () => {
  return (
    <div>
      <Header />
      <Button />
      <LoadingSpinner />
      <Modal />
      <Input
        id="user_id"
        placeholder="入力欄"
        title="タイトル"
        isShowTitle={true}
      />
      <SnackbarProvider>
        <Toast message="通知" />
      </SnackbarProvider>
      <LoadingSpinner />
      <Modal />
      <Fotter />
    </div>
  );
};

export default TestPage;
