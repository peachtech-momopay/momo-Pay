import { useEffect, useRef, useState } from "react";
import { Html5Qrcode } from "html5-qrcode";

export const useQRCodeScanner = () => {
  const scannerRef = useRef<Html5Qrcode | null>(null);
  const [scanResult, setScanResult] = useState("");

  useEffect(() => {
    const scanner = new Html5Qrcode("reader");
    scannerRef.current = scanner;

    const startScanner = async () => {
  try {
    await scanner.start(
      { facingMode: "environment" },
      {
        fps: 10,
        qrbox: {
          width: 250,
          height: 250,
        },
      },
      (decodedText) => {
        setScanResult(decodedText);

        scanner.stop().catch(() => {
          // stop失敗時は何もしない
        });
      },
      () => {
        // 読み取り失敗時は何もしない
      },
    );
  } catch {
    // カメラ起動失敗時は何もしない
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

  return {
    scanResult,
  };
};
