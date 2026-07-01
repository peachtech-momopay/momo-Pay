import type { CartItem } from "../types";
import { useState, useMemo, useCallback } from "react";

export const useCart = () => {
  const [items, setItems] = useState<CartItem[]>([]);
  const addItem = useCallback((item: CartItem) => {
    setItems((prevItems) => [...prevItems, item]);
  }, []);

  const totalPrice = useMemo(() => {
    return items.reduce((total, item) => total + item.price, 0);
  }, [items]);

  return {
    items,
    addItem,
    totalPrice,
  };
};
