import type { Item } from "../types/cart";
import { useState, useMemo, useCallback } from "react";

export const useCart = () => {
  const [items, setItems] = useState<Item[]>([]);
  const addItem = useCallback((item: Item) => {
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
