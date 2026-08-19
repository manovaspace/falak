export type ToastOptions = {
  title?: string;
  description?: string;
  variant?: "default" | "success" | "destructive";
};

export function toast(options: ToastOptions | string): void {
  if (typeof window === "undefined") return;
  const message =
    typeof options === "string"
      ? options
      : options.title || options.description || "";
  if (message) {
    console.info("[Toast]", message);
  }
}
