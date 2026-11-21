import { useEffect, useState } from "react";

export const useLocalStorage = <T>(
  key: string,
  initialValue: T | (() => T),
) => {
  const getInitialValue = (): T => {
    try {
      const savedValue = localStorage.getItem(key);
      if (savedValue !== null) {
        return JSON.parse(savedValue) as T;
      }
    } catch {
      // 保存データが壊れている場合や取得できない場合は初期値を使う
    }

    return typeof initialValue === "function"
      ? (initialValue as () => T)()
      : initialValue;
  };

  const [value, setValue] = useState<T>(getInitialValue);

  useEffect(() => {
    try {
      localStorage.setItem(key, JSON.stringify(value));
    } catch {
      // ブラウザが保存を拒否した場合は状態だけ更新する
    }
  }, [key, value]);

  return [value, setValue] as const;
};
