import { useCallback, useRef, useState } from "react";
import type { ToastMessage, ToastType } from "../types";

export function useToast() {
  const [toast, setToast] = useState<ToastMessage | null>(null);
  const timeoutRef = useRef<number | null>(null);

  const showToast = useCallback((text: string, type: ToastType = "info") => {
    setToast({ text, type });

    if (timeoutRef.current !== null) {
      window.clearTimeout(timeoutRef.current);
    }

    timeoutRef.current = window.setTimeout(() => {
      setToast(null);
      timeoutRef.current = null;
    }, 4000);
  }, []);

  return { toast, showToast };
}
