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
      <Button type="primary" variant="contained" size="medium">
        ボタン1
      </Button>
      <Button type="secondary" variant="outlined" size="medium">
        ボタン2
      </Button>
      <Button color="error" variant="contained" size="medium">
        ボタン3
      </Button>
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
      <Toast />
    </div>
  );
};

export default TestPage;
