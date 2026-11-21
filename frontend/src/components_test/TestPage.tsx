import React from "react";
import Button from "../components/Button.tsx";
import Footer from "../components/Footer.tsx";
import Header from "../components/Header.tsx";
import Input from "../components/Input.tsx";
import LoadingSpinner from "../components/LoadingSpinner.tsx";
import Modal from "../components/Modal.tsx";
import Toast from "../components/Toast.tsx";

import BarcodeReader from "../features/cart/components/BarcodeReader.tsx";
import { useCart } from "../hooks/useCart";
import { formatYen } from "../utils/formatYen";

const testItem = {
  id: "test-1",
  name: "テスト商品",
  price: 500,
  quantity: 1,
};

const TestPage: React.FC = () => {
  const { cart, addCart, removeCart, totalQuantity, totalPrice } = useCart();

  return (
    <div>
      {/* 共通コンポーネントのテスト */}
      <Button>ボタン</Button>
      <Button kind="secondary">ボタン</Button>
      <Button kind="danger" size="small">
        削除
      </Button>
      <Footer />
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

      {/* バーコード読み取り */}
      <BarcodeReader
        onScan={(janCode: string) => {
          console.log("読み取ったJANコード:", janCode);
        }}
      />

      {/* カート機能のテスト */}
      <h2>カート機能テスト</h2>
      <button onClick={() => addCart(testItem)}>追加</button>
      <button onClick={() => removeCart(testItem)}>削除</button>

      <p>商品数: {totalQuantity}</p>
      <p>合計金額: {formatYen(totalPrice)}</p>

      <pre>{JSON.stringify(cart, null, 2)}</pre>
    </div>
  );
};

export default TestPage;
