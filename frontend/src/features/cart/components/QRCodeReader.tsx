import { useRef, useState } from "react";
// Camera の型定義（CameraType）をインポート
import { Camera } from "react-camera-pro";
import type { CameraType } from "react-camera-pro"; // 型のみのインポートを使用する
import Button from "../../../components/Button";

const QRCodeReader = () => {
  // 1. any の代わりに CameraType を指定して ESLint エラーを解決
  const camera = useRef<CameraType | null>(null);
  const [image, setImage] = useState<string | null>(null);

const takePhoto = () => {
  // 修正箇所：末尾に as string を追加
  const photo = camera.current?.takePhoto() as string;
  if (photo) {
    setImage(photo);
  }
};

  // 2. Cameraコンポーネントで必須となっているエラーメッセージを定義
  const errorMessages = {
    noCameraAccessible: "カメラにアクセスできません。",
    permissionDenied: "カメラの利用が許可されていません。",
    switchCameraByStreamDenied: "カメラの切り替えに失敗しました。",
    canvasInterfaceNotSupported: "このブラウザは対応していません。",
  };

  return (
    <div>
      {/* errorMessages を Props として渡して TS エラーを解決 */}
      <Camera ref={camera} aspectRatio={16 / 9} errorMessages={errorMessages} />

      {/* 
        3. Buttonを変更できないため、divで囲ってonClickをこちらに持たせます。
           インラインブロック（display: inline-block）にすることで、ボタンの見た目のサイズに合わせられます。
      */}
      <div
        onClick={takePhoto}
        style={{ display: "inline-block", cursor: "pointer" }}
      >
        <Button />
      </div>

      {image && <img src={image} alt="撮影画像" width={300} />}
    </div>
  );
};

export default QRCodeReader;
