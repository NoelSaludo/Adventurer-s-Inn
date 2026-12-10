import type { PaymentRow } from "@/lib/supabase/database.types";

export function sortPayments(payments: PaymentRow[], direction: "asc" | "desc" = "desc"): PaymentRow[] {
  const multiplier = direction === "asc" ? 1 : -1;
  return [...payments].sort((left, right) => {
    const leftTime = new Date(left.created_at).getTime();
    const rightTime = new Date(right.created_at).getTime();
    const dateOrder = Number.isNaN(leftTime) || Number.isNaN(rightTime)
      ? left.created_at.localeCompare(right.created_at)
      : leftTime - rightTime;
    return multiplier * (dateOrder || left.payment_id.localeCompare(right.payment_id));
  });
}

export function formatPaymentDate(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("en-PH", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

export function formatPaymentAmount(value: number): string {
  return new Intl.NumberFormat("en-PH", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}
