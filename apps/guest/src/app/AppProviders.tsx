import type { ReactNode } from "react";
import type { i18n as I18n } from "i18next";
import { I18nextProvider } from "react-i18next";
import { QueryClientProvider, type QueryClient } from "@tanstack/react-query";
import { ApiProvider, type ApiClient } from "../api/client";

export function AppProviders(props: {
  apiClient: ApiClient;
  queryClient: QueryClient;
  i18n: I18n;
  children: ReactNode;
}) {
  return (
    <I18nextProvider i18n={props.i18n}>
      <QueryClientProvider client={props.queryClient}>
        <ApiProvider client={props.apiClient}>{props.children}</ApiProvider>
      </QueryClientProvider>
    </I18nextProvider>
  );
}
