import { AlertTriangle, CheckCircle, Sparkles, XCircle } from "lucide-react";
import type { ToastMessage } from "../../types";

interface ToastProps {
  toast: ToastMessage | null;
}

export function Toast({ toast }: ToastProps) {
  if (!toast) return null;

  const title = {
    success: "Успешно",
    warning: "Предупреждение",
    error: "Ошибка",
    info: "Информация",
  }[toast.type];

  const className = {
    success: "bg-white/95 border-emerald-500/20 text-emerald-950 shadow-sm",
    warning: "bg-white/95 border-amber-500/20 text-amber-950 shadow-sm",
    error: "bg-white/95 border-rose-500/20 text-rose-950 shadow-sm",
    info: "bg-white/95 border-sky-500/20 text-slate-900 shadow-sm",
  }[toast.type];

  return (
    <div className={`fixed bottom-24 left-4 right-4 z-50 max-w-sm mx-auto p-3.5 rounded-2xl border backdrop-blur-xl flex items-center space-x-3 animate-fade-in transition-all duration-300 ${className}`}>
      <div className="shrink-0">
        {toast.type === "success" && (
          <div className="w-7 h-7 rounded-full bg-emerald-50 flex items-center justify-center text-emerald-500">
            <CheckCircle size={18} />
          </div>
        )}
        {toast.type === "warning" && (
          <div className="w-7 h-7 rounded-full bg-amber-50 flex items-center justify-center text-amber-500">
            <AlertTriangle size={18} />
          </div>
        )}
        {toast.type === "error" && (
          <div className="w-7 h-7 rounded-full bg-rose-50 flex items-center justify-center text-rose-500">
            <XCircle size={18} />
          </div>
        )}
        {toast.type === "info" && (
          <div className="w-7 h-7 rounded-full bg-sky-50 flex items-center justify-center text-sky-500">
            <Sparkles size={18} />
          </div>
        )}
      </div>
      <div className="flex-1">
        <span className="text-[11px] uppercase tracking-wider font-extrabold text-slate-400 block mb-0.5">
          {title}
        </span>
        <span className="text-xs font-semibold leading-relaxed block text-slate-800">{toast.text}</span>
      </div>
    </div>
  );
}
