import type { ReservationRequestRow } from "@/lib/supabase/database.types";

export function ReservationRequestsList({
  reservationId,
  requests,
  error,
}: {
  reservationId: string;
  requests: ReservationRequestRow[] | null;
  error: string | null;
}) {
  return (
    <details
      className="reservation-requests-section"
      aria-labelledby={`reservation-requests-title-${reservationId}`}
    >
      <summary className="reservation-requests-heading">
        <h4 id={`reservation-requests-title-${reservationId}`}>Reservation requests</h4>
        {requests && <span>{requests.length}</span>}
      </summary>
      <div className="reservation-requests-content">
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
      </div>
    </details>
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
