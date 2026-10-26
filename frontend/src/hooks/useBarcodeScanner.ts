import { useEffect, useState } from "react";
import { Html5Qrcode } from "html5-qrcode";

const stopAndClear = async (reader: Html5Qrcode) => {
  try {
    await reader.stop();
  } catch {
    // ignore
  }
  try {
    reader.clear();
  } catch {
    // ignore
  }
};

export const useBarcodeScanner = () => {
  const [scanResult, setScanResult] = useState("");

  useEffect(() => {
    let cancelled = false;
    const reader = new Html5Qrcode("reader");

    const startPromise = reader.start(
      { facingMode: "environment" },
      {
        fps: 10,
        qrbox: { width: 250, height: 250 },
      },
      (decodedText) => {
        if (cancelled) return;
        setScanResult(decodedText);
        void stopAndClear(reader);
      },
      () => {
        // QRコードが写っていないときは何もしない
      },
    );
    void startPromise.catch(() => {
      // カメラの許可がない、カメラがないなどで起動できなかったとき
    });

    // 画面から QRCodeReader が消えるときに実行される（ページ移動など）
    return () => {
      cancelled = true;
      void startPromise.then(() => stopAndClear(reader)).catch(() => {});
    };
  }, []);

  return { scanResult };
};
