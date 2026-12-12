import type { ReactNode } from "react";
import { Toaster } from "sonner";

import api from "../api/client";
import { installAuthenticatedHttp } from "../auth/http";
import { AppWrapper } from "../components/common/PageMeta";
import { ThemeProvider } from "../context/ThemeContext";
import SessionProvider from "../session/SessionProvider";

installAuthenticatedHttp(api);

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
