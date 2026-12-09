/* eslint-disable @next/next/no-html-link-for-pages */
import { connection } from "next/server";
import { redirect } from "next/navigation";
import {
  getAuthenticatedReservationRequestPage,
  getAuthenticatedReservationRequests,
  getAuthenticatedReservations,
} from "@/lib/manager-data";
import type {
  ReservationRequestPage,
  ReservationRequestRow,
  ReservationRow,
} from "@/lib/supabase/database.types";
import { createClient } from "@/lib/supabase/server";
import { ReservationRequestsList } from "@/app/components/reservation-requests-list";
import { ActivityLogTabs } from "@/app/components/activity-log-tabs";

export const instant = false;

const sections: Record<string, { label: string; description: string; action: string }> = {
  reservations: { label: "Reservations", description: "Track arrivals, departures, and reservation status updates.", action: "View reservations" },
  "channel-sync": { label: "Channel sync", description: "Review channel connections and synchronization status.", action: "Not connected" },
  "api-access": { label: "API access", description: "Your gateway credentials and integration documentation will live here.", action: "View API details" },
  "activity-log": { label: "Activity log", description: "Review recent changes made in the manager workspace.", action: "View activity" },
};

async function signOut() {
  "use server";
  const supabase = await createClient();
  await supabase.auth.signOut();
  redirect("/login");
}

export default async function ManagerSectionPage({
  params,
  searchParams,
}: {
  params: Promise<{ section: string }>;
  searchParams: Promise<{ page?: string | string[]; sort?: string | string[] }>;
}) {
  await connection();
  const { section } = await params;
  const { page: requestedPage, sort: requestedSort } = await searchParams;
  if (section === "property") redirect("/properties");
  const current = sections[section];
  if (!current) redirect("/dashboard");

  const supabase = await createClient();
  const { data: { user }, error: userError } = await supabase.auth.getUser();
  if (userError || !user) redirect("/login");

  const managerName = typeof user.user_metadata?.full_name === "string" ? user.user_metadata.full_name : "Manager";
  let reservations: ReservationRow[] | null = null;
  let reservationError: string | null = null;
  let requestsByReservation: Record<string, { requests: ReservationRequestRow[] | null; error: string | null }> = {};
  let reservationRequestPage: ReservationRequestPage | null = null;
  let reservationRequestPageError: string | null = null;

  if (section === "reservations") {
    const { data: { session }, error: sessionError } = await supabase.auth.getSession();
    if (sessionError || !session || session.user.id !== user.id) redirect("/login");
    const result = await getAuthenticatedReservations(session.access_token);
    reservations = result.reservations;
    reservationError = result.error;
    if (reservations) {
      const requestResults = await Promise.all(reservations.map(async (reservation) => ({
        reservationID: reservation.rent_id,
        result: await getAuthenticatedReservationRequests(session.access_token, reservation.rent_id),
      })));
      requestsByReservation = Object.fromEntries(
        requestResults.map(({ reservationID, result }) => [reservationID, result]),
      );
    }
  } else if (section === "activity-log") {
    const { data: { session }, error: sessionError } = await supabase.auth.getSession();
    if (sessionError || !session || session.user.id !== user.id) redirect("/login");
    const page = typeof requestedPage === "string" ? requestedPage : "1";
    const sort = typeof requestedSort === "string" ? requestedSort : "desc";
    const result = await getAuthenticatedReservationRequestPage(session.access_token, page, sort);
    reservationRequestPage = result.result;
    reservationRequestPageError = result.error;
  }

  const nav = Object.entries(sections);
  return (
    <main className="manager-app">
      <aside className="manager-sidebar">
        <div className="manager-brand">
          <span><img src="/icons/circle-x.svg" alt="" /></span>
          <b>Adventurer&apos;s Inn</b>
        </div>
        <div className="property-switcher"><b>Manager workspace</b></div>
        <nav className="manager-nav">
          <a href="/dashboard">Overview</a>
          <a href="/properties">Properties</a>
          {nav.map(([slug, item]) => (
            <a className={slug === section ? "selected" : ""} href={`/${slug}`} key={slug}>{item.label}</a>
          ))}
        </nav>
      </aside>

      <section className="manager-workspace">
        <header className="workspace-header">
          <span>Workspace / {current.label}</span>
          <div>
            <b>{managerName}</b>
            <form action={signOut}><button className="workspace-logout">Sign out</button></form>
          </div>
        </header>

        <div className="workspace-content">
          <div className="section-hero">
            <div>
              <small>MANAGER WORKSPACE</small>
              <h1>{current.label}</h1>
              <p>{current.description}</p>
            </div>
            {section === "activity-log"
              ? null
              : section === "channel-sync"
              ? <span className="coming-soon">{current.action}</span>
              : <button className="availability-button" type="button">{current.action}</button>}
          </div>

          {section === "reservations"
            ? <ReservationList reservations={reservations} error={reservationError} requestsByReservation={requestsByReservation} />
            : section === "channel-sync"
              ? <ChannelSyncList />
              : section === "activity-log"
                ? (
                  <ActivityLogTabs
                    requests={reservationRequestPage?.requests ?? null}
                    error={reservationRequestPageError}
                    page={reservationRequestPage?.page ?? 1}
                    pageSize={reservationRequestPage?.page_size ?? 10}
                    sortDirection={reservationRequestPage?.sort ?? "desc"}
                    total={reservationRequestPage?.total ?? 0}
                  />
                )
              : (
              <section className="section-placeholder">
                <span className="dashboard-icon">⌂</span>
                <h2>{current.label} workspace</h2>
                <p>This section is connected to the Manager Flow navigation. Live records and gateway actions will appear here when the corresponding backend integration is available.</p>
                <a className="small-button" href="/dashboard">Back to overview</a>
              </section>
            )}
        </div>
      </section>
    </main>
  );
}

function ReservationList({
  reservations,
  error,
  requestsByReservation,
}: {
  reservations: ReservationRow[] | null;
  error: string | null;
  requestsByReservation: Record<string, { requests: ReservationRequestRow[] | null; error: string | null }>;
}) {
  return (
    <section className="panel property-list">
      <div className="panel-heading">
        <h2>Reservations</h2>
        {reservations && <span className="coming-soon">{reservations.length} {reservations.length === 1 ? "reservation" : "reservations"}</span>}
      </div>
      {error
        ? <p className="property-list-message" role="alert">{error}</p>
        : reservations?.length
          ? <div className="property-list-items">{reservations.map((reservation) => (
            <article className="property-list-item" key={reservation.rent_id}>
              <div className="property-list-heading">
                <div>
                  <h3>Reservation {reservation.rent_id}</h3>
                  <p>Property ID {reservation.property_id} · Guest ID {reservation.traveler_id}</p>
                </div>
              </div>
              <div className="property-list-details">
                <span>Check-in <small>{formatReservationDate(reservation.checkin_at)}</small></span>
                <span>Check-out <small>{formatReservationDate(reservation.checkout_at)}</small></span>
              </div>
              <ReservationRequestsList
                reservationId={reservation.rent_id}
                requests={requestsByReservation[reservation.rent_id]?.requests ?? null}
                error={requestsByReservation[reservation.rent_id]?.error ?? null}
              />
            </article>
          ))}</div>
          : <p className="property-list-message">No reservations are available to this manager account.</p>}
    </section>
  );
}

function ChannelSyncList() {
  return (
    <section className="panel property-list">
      <div className="panel-heading">
        <h2>Channel connections</h2>
        <span className="coming-soon">Not connected</span>
      </div>
      <p className="property-list-message">The current manager API does not provide channel connections, sync history, or conflict records.</p>
    </section>
  );
}

function formatReservationDate(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("en-PH", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}
