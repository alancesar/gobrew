import type { ReactNode } from "react";
import { Button, buttonVariants } from "@/components/ui/button";
import {
  Dialog as DialogRoot,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import { Sheet, SheetContent, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { useIsMobile } from "../lib/useIsMobile";

/** A modal: a centered dialog on desktop and a bottom sheet below `lg`. */
export function Dialog({
  open,
  onClose,
  title,
  children,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  children: ReactNode;
}) {
  const mobile = useIsMobile();
  const onOpenChange = (next: boolean) => {
    if (!next) onClose();
  };

  if (mobile) {
    return (
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent side="bottom" showCloseButton={false} aria-describedby={undefined} className="max-h-[92dvh] overflow-y-auto rounded-t-2xl px-5 pb-8">
          <span aria-hidden className="mx-auto mt-2 h-1 w-9 rounded-full bg-border" />
          <SheetHeader className="p-0">
            <SheetTitle className="text-lg font-semibold">{title}</SheetTitle>
          </SheetHeader>
          <div className="flex flex-col gap-3.5">{children}</div>
        </SheetContent>
      </Sheet>
    );
  }

  return (
    <DialogRoot open={open} onOpenChange={onOpenChange}>
      <DialogContent aria-describedby={undefined} className="max-h-[92dvh] gap-3.5 overflow-y-auto p-6 sm:max-w-[440px]">
        <DialogHeader>
          <DialogTitle className="text-lg font-semibold">{title}</DialogTitle>
        </DialogHeader>
        {children}
      </DialogContent>
    </DialogRoot>
  );
}

/** Classes of a primary and a secondary button, for a link or a plain button. */
export const buttonPrimary = buttonVariants({ variant: "default" });
export const buttonGhost = buttonVariants({ variant: "outline" });

export { Button };

/** A label above one control of a form row. */
export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Label className="flex flex-1 flex-col items-stretch gap-1 text-xs font-normal text-muted-foreground">
      {label}
      {children}
    </Label>
  );
}
