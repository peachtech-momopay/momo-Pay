import { useEffect } from "react";
import { useBarcodeScanner } from "../../../hooks/useBarcodeScanner";

type BarcodeReaderProps = {
  onScan: (janCode: string) => void;
};

export default function BarcodeReader({ onScan }: BarcodeReaderProps) {
  const { scanResult, error } = useBarcodeScanner(onScan);

  useEffect(() => {
      console.log("BarcodeReader: マウント");

    return () => {
      console.log("BarcodeReader: アンマウント");
    };
  }, []);

  return (
    <div style={{ textAlign: "center" }}>
      <h2>JANコードを読み取ってください</h2>
      <div id="reader" style={{ width: "350px", margin: "0 auto" }} />

      {error && <p role="alert" style={{ color: "red" }}>{error}</p>}

      {scanResult && (
        <div style={{ marginTop: "20px" }}>
          <h3>読み取り結果</h3>
          <p>{scanResult}</p>
        </div>
      )}
    </div>
  );
}
