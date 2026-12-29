
import { useEffect, useRef, useState } from "react";
import {
  Html5Qrcode,
  Html5QrcodeSupportedFormats,
} from "html5-qrcode";

// カメラの起動・停止処理を全インスタンス間で直列化する
let cameraQueue: Promise<void> = Promise.resolve();

const isValidJan13 = (code: string): boolean => {
  if (!/^\d{13}$/.test(code)) return false;

  const digits = code.split("").map(Number);

  const sum = digits.slice(0, 12).reduce(
    (total, digit, index) =>
      total + digit * (index % 2 === 0 ? 1 : 3),
    0,
  );

  return (10 - (sum % 10)) % 10 === digits[12];
};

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

export const useBarcodeScanner = (
  onScan: (janCode: string) => void,
) => {
  const [scanResult, setScanResult] = useState("");
  const [error, setError] = useState("");

  const lastCodeRef = useRef<string | null>(null);
  const lastScannedAtRef = useRef(0);
  const onScanRef = useRef(onScan);

  useEffect(() => {
    onScanRef.current = onScan;
  }, [onScan]);

  useEffect(() => {
    let cancelled = false;
    let reader: Html5Qrcode | null = null;

    const startTask = cameraQueue.then(async () => {
      if (cancelled) return;

      const currentReader = new Html5Qrcode("reader", {
        formatsToSupport: [
          Html5QrcodeSupportedFormats.EAN_13,
        ],
        verbose: false,
      });

      reader = currentReader;

      try {
        await currentReader.start(
          { facingMode: "environment" },
          {
            fps: 10,
            // 映像の幅に合わせる（狭いスマホでも、枠が映像からはみ出さないように）
            qrbox: (viewWidth, viewHeight) => ({
              width: Math.min(300, Math.floor(viewWidth * 0.86)),
              height: Math.min(150, Math.floor(viewHeight * 0.7)),
            }),
          },
          (decodedText) => {
            if (cancelled || !isValidJan13(decodedText)) return;

            const now = Date.now();

            if (
              lastCodeRef.current === decodedText &&
              now - lastScannedAtRef.current < 1500
            ) {
              return;
            }

            lastCodeRef.current = decodedText;
            lastScannedAtRef.current = now;

            setScanResult(decodedText);
            onScanRef.current(decodedText);
          },
          () => {
            // 読み取り失敗は通常のため、何もしない
          },
        );


        // 起動中に画面を離れていた場合も停止する
        if (cancelled) {
          await stopAndClear(currentReader);
        }
      } catch (err) {
        if (!cancelled) {
          console.error("カメラ起動エラー:", err);
          setError(
            "カメラを起動できませんでした。カメラの使用許可を確認してください。",
          );
        }

        try {
          currentReader.clear();
        } catch {
          // クリアできない場合
        }
      }
    });

    // エラーがあっても後続の起動処理を継続できるようにする
    cameraQueue = startTask.catch(() => {});

    return () => {
      cancelled = true;

      // 起動処理が完了してから停止する
      const cleanupTask = cameraQueue.then(async () => {
        if (reader) {
          await stopAndClear(reader);
        }
      });

      cameraQueue = cleanupTask.catch(() => {});
    };
  }, []);

  return { scanResult, error };
};
