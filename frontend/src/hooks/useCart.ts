import type { CartItem } from "../types";
import { useState, useMemo, useCallback } from "react";

export const useCart = (initialItems: CartItem[] = []) => {
  const [items, setItems] = useState<CartItem[]>(initialItems);

  const addItem = useCallback((item: CartItem) => {
    setItems((prevItems) => [...prevItems, item]);
  }, []);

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
    return items.reduce(
      (total, item) => total + item.price * item.quantity,
      0,
    );
  }, [items]);

  return {
    items,
    addItem,
    updateQuantity,
    removeItem,
    totalPrice,
  };
};
