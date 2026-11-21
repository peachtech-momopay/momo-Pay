export type CartItem = {
  id: number; //商品id。POST /checkout の product_id（Go では int64）にそのまま送るので number
  name: string; //商品名
  price: number; //商品価格
  quantity: number; //商品の数
};
