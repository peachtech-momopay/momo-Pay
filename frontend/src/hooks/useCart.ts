//cart:カート内商品の管理
//addCart:同じ商品があれば数量を+1, 鳴ければ数量1で追加
//removeCart:同じ商品があれば数量を-1, 0になれば削除
//deleteCart:個数に関係なく、その商品の行をまるごと削除
//clearCart:カートを空にする（支払いが確定したとき）

import type { CartItem } from "../types";
import { useCallback, useMemo } from "react";
import { useLocalStorage } from "./useLocalStorage";

export const useCart = () => {
  const [cart, setCart] = useLocalStorage<CartItem[]>("cart", []);
  const totalQuantity = cart.reduce((total, item) => total + item.quantity, 0);

  //カートへの追加
  const addCart = (addedItem: CartItem) => {
    setCart((currentCart) => {
      const isInCart = currentCart.some((item) => item.id === addedItem.id);

      if (isInCart) {
        return currentCart.map((item) =>
          item.id === addedItem.id
            ? { ...item, quantity: item.quantity + 1 }
            : item,
        );
      }

      return [...currentCart, { ...addedItem, quantity: 1 }];
    });
  };

  //カートからの削除
  const removeCart = (removedItem: CartItem) => {
    setCart((currentCart) =>
      currentCart
        .map((item) =>
          item.id === removedItem.id
            ? { ...item, quantity: item.quantity - 1 }
            : item,
        )
        .filter((item) => item.quantity > 0),
    );
  };

  //カートから商品の行をまるごと削除（ProductCard の「削除」）
  const deleteCart = (deletedItem: CartItem) => {
    setCart((currentCart) =>
      currentCart.filter((item) => item.id !== deletedItem.id),
    );
  };

  //カートを空にする。完了画面の useEffect から呼ぶので、useCallback で毎回同じ関数を返す
  const clearCart = useCallback(() => setCart([]), [setCart]);

  const totalPrice = useMemo(() => {
    return cart.reduce((total, item) => total + item.price * item.quantity, 0);
  }, [cart]);

  return {
    cart,
    addCart,
    removeCart,
    deleteCart,
    clearCart,
    totalQuantity,
    totalPrice,
  };
};
