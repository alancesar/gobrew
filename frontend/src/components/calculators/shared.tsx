import { useMutation } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { ApiError } from "../../api/client";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";

/** The message of a failed calculation: the API's 400 text, or a generic one. */
export function errorMessage(error: unknown) {
  if (error instanceof ApiError && error.status === 400) {
    try {
      const body = JSON.parse(error.detail ?? "") as { error?: string; message?: string };
      const text = body.error ?? body.message;
      if (text) return text;
    } catch {
      if (error.detail) return error.detail;
    }
  }

  return "Não foi possível calcular. Tente de novo.";
}

/** A form that calls the API with the request it builds, and shows the result beside it. */
export function CalcCard<Req, Res>({
  title,
  request,
  call,
  result,
  children,
}: {
  title: string;
  /** The request for the current fields, or undefined while they are incomplete. */
  request: Req | undefined;
  call: (body: Req) => Promise<Res>;
  result: (res: Res) => ReactNode;
  children: ReactNode;
}) {
  const mutation = useMutation({ mutationFn: call });

  return (
    <div className="mt-6 grid gap-5 lg:grid-cols-[minmax(0,1fr)_360px]">
      <Card>
        <CardContent>
          <form
            className="flex flex-col gap-4"
            aria-label={title}
            onSubmit={(e) => {
              e.preventDefault();
              if (request) mutation.mutate(request);
            }}
          >
            {children}
            <Button type="submit" disabled={!request || mutation.isPending} className="self-start">
              Calcular
            </Button>
          </form>
        </CardContent>
      </Card>
      <Card className="self-start bg-foreground text-background" aria-live="polite">
        <CardContent className="flex min-h-32 flex-col gap-3">
          <div className="text-xs uppercase tracking-[0.06em] opacity-70">Resultado</div>
          {mutation.isError ? (
            <p role="alert" className="text-sm">{errorMessage(mutation.error)}</p>
          ) : mutation.data ? (
            result(mutation.data)
          ) : (
            <p className="text-sm opacity-70">Preencha os campos e calcule.</p>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

/** A big figure of a result with its label. */
export function Figure({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <div className="text-xs opacity-70">{label}</div>
      <div className="font-mono text-3xl font-semibold tracking-tight">{value}</div>
    </div>
  );
}
