
import { useEffect, useRef, useState } from "react";
import {
  Html5Qrcode,
  Html5QrcodeSupportedFormats,
} from "html5-qrcode";

const stopAndClear = async (reader: Html5Qrcode) => {
  try {
    if (reader.isScanning) {
      await reader.stop();
    }
  } catch {
    // 停止処理のエラーを処理する
  }

  try {
    reader.clear();
  } catch {
    // 既にクリアされている場合など
  }
};

// JAN-13の桁数とチェックデジットを検証する
const isValidJan13 = (code: string): boolean => {
  if (!/^\d{13}$/.test(code)) {
    return false;
  }

  const digits = code.split("").map(Number);

  const sum = digits
    .slice(0, 12)
    .reduce((total, digit, index) => {
      return total + digit * (index % 2 === 0 ? 1 : 3);
    }, 0);

  const checkDigit = (10 - (sum % 10)) % 10;

  return checkDigit === digits[12];
};

export const useBarcodeScanner = (
  onScan: (janCode: string) => void,
) => {
  const [scanResult, setScanResult] = useState("");
  const [error, setError] = useState("");

  // 直前に通知したコードを保持し、連続通知を防ぐ
  const lastCodeRef = useRef<string | null>(null);
  const lastScannedAtRef = useRef<number>(0);

  // 最新のコールバックを参照する
  const onScanRef = useRef(onScan);

  useEffect(() => {
    onScanRef.current = onScan;
  }, [onScan]);

  useEffect(() => {
    let cancelled = false;
    const reader = new Html5Qrcode("reader", {
      formatsToSupport: [
        Html5QrcodeSupportedFormats.EAN_13,
      ],
      verbose: false,
    });

    const startPromise = reader.start(
      { facingMode: "environment" },
      {
        fps: 10,
        qrbox: { width: 300, height: 150 },
      },
    (decodedText) => {
      if (cancelled) return;
      if (!isValidJan13(decodedText)) return;

      const now = Date.now();

  // 同じJANコードを1.5秒以内に再検出したら無視する
    if (
      lastCodeRef.current === decodedText &&
      now - lastScannedAtRef.current < 1500
    ) {
      return;
    }

  // 読み取り情報を更新
    lastCodeRef.current = decodedText;
    lastScannedAtRef.current = now;

    setScanResult(decodedText);
    onScanRef.current(decodedText);
  },
      () => {
        // 読み取り失敗は通常のため、何もしない
      },
    );

    void startPromise.catch(() => {
      if (!cancelled) {
        setError("カメラを起動できませんでした。カメラの使用許可を確認してください。");
      }
    });

    return () => {
      cancelled = true;

      // 起動完了後に停止することで、起動中の離脱にも対応
      void startPromise
        .then(() => stopAndClear(reader))
        .catch(() => {
          // 起動失敗時は停止処理を行わない
        });
    };
  }, []);

  return { scanResult, error };
};
