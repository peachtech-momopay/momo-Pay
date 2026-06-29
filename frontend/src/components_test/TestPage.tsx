import React from "react";
import { useState } from "react";
import Button from "../components/Button.tsx";
import Fotter from "../components/Fotter.tsx";
import Header from "../components/Header.tsx";
import Input from "../components/Input.tsx";
import LoadingSpinner from "../components/LoadingSpinner.tsx";
import Modal from "../components/Modal.tsx";
import Toast from "../components/Toast.tsx";

const TestPage: React.FC = () => {
  const [open, setOpen] = useState(true);
  return (
    <div>
      <Button />
      <Fotter />
      <Header />
      <Input />
      <LoadingSpinner />
      <Modal />
      <Toast message="通知" open={open} onClose={() => setOpen(false)} />
    </div>
  );
};

export default TestPage;
