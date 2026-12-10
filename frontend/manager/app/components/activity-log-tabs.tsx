"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { formatPaymentAmount, formatPaymentDate, sortPayments } from "@/lib/payment-utils";
import type { PaymentRow, ReservationRequestRow } from "@/lib/supabase/database.types";

const activityCategories = [
  { id: "reservations", label: "Reservations", emptyMessage: "No reservation activity yet." },
  { id: "payments", label: "Payments", emptyMessage: "No payment activity yet." },
  { id: "api-calls", label: "API calls", emptyMessage: "No API calls recorded yet." },
] as const;

export function ActivityLogTabs({
  requests,
  error,
  payments,
  paymentError,
  page,
  pageSize,
  sortDirection,
  total,
}: {
  requests: ReservationRequestRow[] | null;
  error: string | null;
  payments: PaymentRow[] | null;
  paymentError: string | null;
  page: number;
  pageSize: number;
  sortDirection: "asc" | "desc";
  total: number;
}) {
  const router = useRouter();
  const [selectedCategory, setSelectedCategory] = useState<(typeof activityCategories)[number]["id"]>("reservations");
  const [emptyListSortDirections, setEmptyListSortDirections] = useState<Record<"payments" | "api-calls", "asc" | "desc">>({
    payments: "desc",
    "api-calls": "desc",
  });

  const selectedActivity = activityCategories.find(({ id }) => id === selectedCategory);
  const selectedSortDirection = selectedCategory === "reservations"
    ? sortDirection
    : emptyListSortDirections[selectedCategory];
  const sortedPayments = sortPayments(payments ?? [], selectedSortDirection);

  function changeSortDirection(direction: "asc" | "desc") {
    if (selectedCategory === "reservations") {
      router.push(`/activity-log?page=1&sort=${direction}`, { scroll: false });
    } else {
      setEmptyListSortDirections((previous) => ({ ...previous, [selectedCategory]: direction }));
    }
  }

  return (
    <section className="panel activity-log-panel" aria-label="Activity log">
      <div className="activity-log-tabs">
        <div className="activity-log-tab-options" role="group" aria-label="Activity categories">
          {activityCategories.map(({ id, label }) => (
            <button
              aria-pressed={selectedCategory === id}
              className={selectedCategory === id ? "activity-log-tab selected" : "activity-log-tab"}
              key={id}
              onClick={() => setSelectedCategory(id)}
              type="button"
            >
              {label}
              <span>{id === "reservations" ? total : id === "payments" ? payments?.length ?? 0 : 0}</span>
            </button>
          ))}
        </div>
        <label className="activity-log-sort">
          <select
            aria-label={`Sort ${selectedActivity?.label}`}
            onChange={(event) => changeSortDirection(event.currentTarget.value === "asc" ? "asc" : "desc")}
            value={selectedSortDirection}
          >
            <option value="desc">Descending</option>
            <option value="asc">Ascending</option>
          </select>
        </label>
      </div>
      {selectedCategory === "payments"
        ? paymentError
          ? <p className="property-list-message activity-log-message" role="alert">{paymentError}</p>
          : sortedPayments.length
            ? <ol className="activity-log-list">
              {sortedPayments.map((payment) => (
                <li key={payment.payment_id}>
                  <p>{formatPaymentAmount(payment.amount)} · {payment.status}</p>
                  <small>
                    Payment {payment.payment_id} · {payment.payment_provider} · {payment.payment_method}
                    {payment.rent_id === null ? "" : ` · Reservation ${payment.rent_id}`}
                    {payment.discount === null ? "" : ` · Discount ${formatPaymentAmount(payment.discount)}`}
                    {" · "}{formatPaymentDate(payment.created_at)}
                  </small>
                </li>
              ))}
            </ol>
            : <div className="activity-log-empty" role="status">
              <h2>{selectedActivity?.label}</h2>
              <p>{selectedActivity?.emptyMessage}</p>
            </div>
        : selectedCategory === "api-calls"
          ? <div className="activity-log-empty" role="status">
            <h2>{selectedActivity?.label}</h2>
            <p>{selectedActivity?.emptyMessage}</p>
          </div>
          : error
            ? <p className="property-list-message activity-log-message" role="alert">{error}</p>
            : requests?.length
              ? <ol className="activity-log-list">
                {requests.map((request) => (
                  <li key={request.id}>
                    <p>{request.request_text}</p>
                    <small>
                      {request.source} · Reservation {request.reservation_id} · {formatRequestDate(request.created_at)}
                      {request.external_request_id ? ` · External reference ${request.external_request_id}` : ""}
                    </small>
                  </li>
                ))}
              </ol>
              : <div className="activity-log-empty" role="status">
                <h2>{selectedActivity?.label}</h2>
                <p>{total > 0 ? "No reservation requests on this page." : selectedActivity?.emptyMessage}</p>
              </div>}
      {selectedCategory === "reservations" && !error && total > pageSize && (
        <nav className="activity-log-pagination" aria-label="Reservation request pages">
          {page > 1
            ? <a className="small-button" href={`/activity-log?page=${page - 1}&sort=${sortDirection}`}>Previous</a>
            : <span />}
          <span>Page {page} of {Math.ceil(total / pageSize)}</span>
          {page * pageSize < total
            ? <a className="small-button" href={`/activity-log?page=${page + 1}&sort=${sortDirection}`}>Next</a>
            : <span />}
        </nav>
      )}
    </section>
  );
}

function formatRequestDate(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("en-PH", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}
