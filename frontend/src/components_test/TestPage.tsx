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
      <Button />
      <Fotter />
      <Header />
      <Input />
      <LoadingSpinner />
      <Modal />
      <SnackbarProvider>
        <Toast message="祝福のお知らせに参りました" />
      </SnackbarProvider>
    </div>
  );
};

export default TestPage;
