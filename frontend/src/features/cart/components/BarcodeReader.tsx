import { useBarcodeScanner } from "../../../../../frontend/src/hooks/useBarcodeScanner.ts";
export default function BarcodeReader() {
  const { scanResult } = useBarcodeScanner();

  return (
    <div style={{ textAlign: "center" }}>
      <h2>バーコードを読み取ってください</h2>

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
}
