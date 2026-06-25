import { useEffect, useState } from "react";
import type { TelegramSafeAreaInset, TelegramUser, TelegramWebApp } from "../types";

const setCssPx = (name: string, value?: number) => {
  document.documentElement.style.setProperty(name, `${Math.max(0, value ?? 0)}px`);
};

const mergedInsets = (webApp: TelegramWebApp): TelegramSafeAreaInset => ({
  top: webApp.contentSafeAreaInset?.top ?? webApp.safeAreaInset?.top,
  bottom: webApp.contentSafeAreaInset?.bottom ?? webApp.safeAreaInset?.bottom,
  left: webApp.contentSafeAreaInset?.left ?? webApp.safeAreaInset?.left,
  right: webApp.contentSafeAreaInset?.right ?? webApp.safeAreaInset?.right,
});

const telegramChromeTopInset = 96;

const safeTelegramCall = (callback?: () => void) => {
  try {
    callback?.();
  } catch {
    // Telegram exposes some methods before the current client version supports them.
  }
};

const supportsTelegramVersion = (webApp: TelegramWebApp, version: string) => {
  try {
    return webApp.isVersionAtLeast?.(version) ?? false;
  } catch {
    return false;
  }
};

export function useTelegramWebApp() {
  const [user, setUser] = useState<TelegramUser | null>(null);

  useEffect(() => {
    const webApp = window.Telegram?.WebApp;
    setUser(webApp?.initDataUnsafe?.user ?? null);

    const syncViewport = () => {
      const viewportHeight = webApp?.viewportStableHeight || webApp?.viewportHeight || window.innerHeight;
      document.documentElement.style.setProperty("--tg-viewport-height", `${viewportHeight}px`);

      if (webApp) {
        const insets = mergedInsets(webApp);
        setCssPx("--tg-safe-area-top", insets.top);
        setCssPx("--tg-safe-area-bottom", insets.bottom);
        setCssPx("--tg-safe-area-left", insets.left);
        setCssPx("--tg-safe-area-right", insets.right);
        setCssPx("--tg-overlay-top", Math.max(0, telegramChromeTopInset - (insets.top ?? 0)));
      } else {
        setCssPx("--tg-overlay-top", 0);
      }
    };

    syncViewport();

    if (webApp) {
      safeTelegramCall(() => webApp.ready?.());
      safeTelegramCall(() => webApp.expand?.());
      if (supportsTelegramVersion(webApp, "7.7")) {
        safeTelegramCall(() => webApp.disableVerticalSwipes?.());
      }
      if (supportsTelegramVersion(webApp, "8.0")) {
        safeTelegramCall(() => webApp.requestFullscreen?.());
      }
      webApp.onEvent?.("viewportChanged", syncViewport);
      webApp.onEvent?.("safeAreaChanged", syncViewport);
      webApp.onEvent?.("contentSafeAreaChanged", syncViewport);
    }

    window.addEventListener("resize", syncViewport);

    return () => {
      window.removeEventListener("resize", syncViewport);
      webApp?.offEvent?.("viewportChanged", syncViewport);
      webApp?.offEvent?.("safeAreaChanged", syncViewport);
      webApp?.offEvent?.("contentSafeAreaChanged", syncViewport);
    };
  }, []);

  return { user };
}
