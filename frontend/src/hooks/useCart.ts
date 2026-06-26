import { useState, useMemo } from "react";

type Item = {
  id: string;
  name: string;
  price: number;
};

export const useCart = () => {
  const [items, setItems] = useState<Item[]>([]);
  const addItem = (item: Item) => {
    setItems((prevItems) => [...prevItems, item]);
  };

  const totalPrice = useMemo(() => {
    return items.reduce((total, item) => total + item.price, 0);
  }, [items]);

  return {
    items,
    addItem,
    totalPrice,
  };
};
