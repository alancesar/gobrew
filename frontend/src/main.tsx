import "@fontsource-variable/inter";
import "@fontsource-variable/geist-mono";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import { UnitsProvider } from "./lib/units";
import { BatchesPage } from "./pages/BatchesPage";
import { CalculatorsPage } from "./pages/CalculatorsPage";
import { CatalogPage } from "./pages/CatalogPage";
import { NewRecipePage } from "./pages/NewRecipePage";
import { RecipePage } from "./pages/RecipePage";
import { RecipesPage } from "./pages/RecipesPage";
import "./styles.css";

const client = new QueryClient({ defaultOptions: { queries: { staleTime: 30_000 } } });

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={client}>
      <UnitsProvider>
        <BrowserRouter>
          <Routes>
            <Route path="/" element={<RecipesPage />} />
            <Route path="/recipes/new" element={<NewRecipePage />} />
            <Route path="/recipes/:id" element={<RecipePage />} />
            <Route path="/batches" element={<BatchesPage />} />
            <Route path="/catalog" element={<CatalogPage />} />
            <Route path="/calculators" element={<CalculatorsPage />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </BrowserRouter>
      </UnitsProvider>
    </QueryClientProvider>
  </StrictMode>,
);
