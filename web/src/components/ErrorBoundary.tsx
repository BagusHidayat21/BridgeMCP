import { Component, type ErrorInfo, type ReactNode } from "react";

interface State {
  hasError: boolean;
  message: string;
}

export class ErrorBoundary extends Component<{ children: ReactNode }, State> {
  state: State = { hasError: false, message: "" };

  static getDerivedStateFromError(error: Error): State {
    return {
      hasError: true,
      message: error?.message || "Unexpected rendering error",
    };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error("[BridgeMCP UI Error]", error, info.componentStack);
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="min-h-screen bg-white dark:bg-[#0A0A0A] text-neutral-900 dark:text-neutral-100 grid place-items-center p-6">
          <div className="w-full max-w-md rounded-2xl bg-white dark:bg-[#111111] border border-neutral-200 dark:border-neutral-800 p-6 space-y-4 shadow-sm">
            <h1 className="text-[16px] font-semibold">BridgeMCP Console Error</h1>
            <p className="text-[12.5px] font-mono text-rose-600 dark:text-rose-400 break-words bg-rose-50/70 dark:bg-rose-950/35 border border-rose-200/80 dark:border-rose-900/60 rounded-xl p-3">
              {this.state.message}
            </p>
            <button
              type="button"
              onClick={() => window.location.reload()}
              className="w-full h-10 rounded-xl bg-orange-600 hover:bg-orange-700 text-white text-[13px] font-medium transition cursor-pointer"
            >
              Reload Console
            </button>
          </div>
        </div>
      );
    }
    return this.props.children;
  }
}
