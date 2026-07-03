// QRCodeReader.tsx
import { useQRCodeScanner } from "../../../hooks/useQRCodeScanner";
export default function QRCodeReader() {
  const { scanResult } = useQRCodeScanner();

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
}
