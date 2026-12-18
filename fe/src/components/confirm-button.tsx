"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";

type Props = {
  label: string;
  confirmLabel: string;
  onConfirm: () => Promise<void>;
};

export function ConfirmButton({ label, confirmLabel, onConfirm }: Props) {
  const [armed, setArmed] = useState(false);
  const [pending, setPending] = useState(false);

  async function onClick() {
    if (!armed) {
      setArmed(true);
      return;
    }
    setPending(true);
    try {
      await onConfirm();
    } finally {
      setPending(false);
      setArmed(false);
    }
  }

  return (
    <Button
      variant={armed ? "danger" : "secondary"}
      className="h-9 px-4 text-footnote"
      disabled={pending}
      onClick={onClick}
      onBlur={() => setArmed(false)}
    >
      {armed ? confirmLabel : label}
    </Button>
  );
}
