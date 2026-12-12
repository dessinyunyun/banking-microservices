import type { ReactNode } from "react";
import { Toaster } from "sonner";

import { AppWrapper } from "../components/common/PageMeta";
import { ThemeProvider } from "../context/ThemeContext";
import SessionProvider from "../session/SessionProvider";

interface AppProvidersProps {
  children: ReactNode;
}

export default function AppProviders({ children }: AppProvidersProps) {
  return (
    <ThemeProvider>
      <SessionProvider>
        <AppWrapper>
          {children}
          <Toaster position="top-right" richColors closeButton />
        </AppWrapper>
      </SessionProvider>
    </ThemeProvider>
  );
}
