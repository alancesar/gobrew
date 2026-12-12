import { useSyncExternalStore } from "react";

const query = "(max-width: 1023px)";

const subscribe = (notify: () => void) => {
  if (typeof window.matchMedia !== "function") return () => {};

  const media = window.matchMedia(query);
  media.addEventListener("change", notify);

  return () => media.removeEventListener("change", notify);
};

const snapshot = () => typeof window.matchMedia === "function" && window.matchMedia(query).matches;

/** Whether the viewport is below the `lg` breakpoint, where the mobile layout shows. */
export function useIsMobile() {
  return useSyncExternalStore(subscribe, snapshot, () => false);
}
