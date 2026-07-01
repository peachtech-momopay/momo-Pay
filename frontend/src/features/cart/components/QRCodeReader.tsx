import { useEffect, useRef, useState } from "react";
import { Html5Qrcode } from "html5-qrcode";

const QRCodeReader = () => {
  const scannerRef = useRef<Html5Qrcode | null>(null);
  const [scanResult, setScanResult] = useState<string>("");

  useEffect(() => {
    const scanner = new Html5Qrcode("reader");
    scannerRef.current = scanner;

    const startScanner = async () => {
      try {
        await scanner.start(
          { facingMode: "environment" }, // 背面カメラ
          {
            fps: 10,
            qrbox: {
              width: 250,
              height: 250,
            },
          },
          (decodedText) => {
            console.log("QR Code:", decodedText);
            setScanResult(decodedText);

            // 一度読み取ったら停止
            scanner
              .stop()
              .then(() => console.log("Scanner stopped"))
              .catch((err) => console.error(err));
          },
          () => {
            // 読み取り失敗時は何もしない
          },
        );
      } catch (err) {
        console.error("Camera start failed:", err);
      }
    };

    startScanner();

    return () => {
      if (scannerRef.current && scannerRef.current.isScanning) {
        scannerRef.current
          .stop()
          .catch(() => {})
          .finally(() => {
            scannerRef.current?.clear();
          });
      }
    };
  }, []);

  return (
    <div style={{ textAlign: "center" }}>
      <h2>QRコードを読み取ってください</h2>

      <div
        id="reader"
        style={{
          width: "350px",
          margin: "0 auto",
        }}
      />

      {scanResult && (
        <div style={{ marginTop: "20px" }}>
          <h3>読み取り結果</h3>
          <p>{scanResult}</p>
        </div>
      )}
    </div>
  );
};

export default QRCodeReader;
