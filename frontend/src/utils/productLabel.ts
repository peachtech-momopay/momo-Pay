// 商品名と容量を、画面に出す1つの名前にする（「いろはす」と 500 →「いろはす 500ml」）。
// 容量で分かれない商品（volume_ml が null）は名前だけ
export const productLabel = (product: {
  name: string;
  volume_ml: number | null;
}) =>
  product.volume_ml === null
    ? product.name
    : `${product.name} ${product.volume_ml.toLocaleString("ja-JP")}ml`;
