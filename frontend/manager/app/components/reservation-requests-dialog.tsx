"use client";

import { useEffect, useRef, useState } from "react";
import type { ReservationRequestRow } from "@/lib/supabase/database.types";

export function ReservationRequestsDialog({
  reservationId,
  requests,
  error,
}: {
  reservationId: string;
  requests: ReservationRequestRow[] | null;
  error: string | null;
}) {
  const [isOpen, setIsOpen] = useState(false);
  const dialogRef = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    if (isOpen && !dialog.open) dialog.showModal();
    if (!isOpen && dialog.open) dialog.close();
  }, [isOpen]);

  return (
    <>
      <button
        className="small-button reservation-requests-trigger"
        type="button"
        onClick={() => setIsOpen(true)}
      >
        View guest requests{requests ? ` (${requests.length})` : ""}
      </button>
      <dialog
        className="reservation-requests-dialog"
        ref={dialogRef}
        aria-labelledby={`reservation-requests-title-${reservationId}`}
        onClose={() => setIsOpen(false)}
      >
        <header className="reservation-requests-dialog-header">
          <div>
            <small>Reservation {reservationId}</small>
            <h2 id={`reservation-requests-title-${reservationId}`}>Guest requests</h2>
          </div>
          <button
            className="reservation-requests-close"
            type="button"
            onClick={() => setIsOpen(false)}
            aria-label="Close guest requests"
          >
            &times;
          </button>
        </header>
        {error
          ? <p className="property-list-message" role="alert">{error}</p>
          : requests?.length
            ? <ul className="reservation-requests-list">
              {requests.map((request) => (
                <li key={request.id}>
                  <p>{request.request_text}</p>
                  <small>{request.source} · Received {formatRequestDate(request.created_at)}</small>
                </li>
              ))}
            </ul>
            : <p className="property-list-message">No requests recorded for this reservation.</p>}
      </dialog>
    </>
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
