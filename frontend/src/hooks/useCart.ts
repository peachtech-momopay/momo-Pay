//cart:カート内商品の管理
//addCart:同じ商品があれば数量を+1, 鳴ければ数量1で追加
//removeCart:同じ商品があれば数量を-1, 0になれば削除

import type { CartItem } from "../types";
import { useMemo } from "react";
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

  const updateQuantity = useCallback((id: string, quantity: number) => {
    setItems((prevItems) =>
      prevItems.map((item) =>
        item.id === id ? { ...item, quantity } : item,
      ),
    );
  }, []);

  const removeItem = useCallback((id: string) => {
    setItems((prevItems) => prevItems.filter((item) => item.id !== id));
  }, []);

  const totalPrice = useMemo(() => {
    return cart.reduce((total, item) => total + item.price * item.quantity, 0);
  }, [cart]);

  return {
    cart,
    addCart,
    removeCart,
    totalQuantity,
    totalPrice,
  };
};
