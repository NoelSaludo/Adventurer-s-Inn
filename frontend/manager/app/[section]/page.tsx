/* eslint-disable @next/next/no-html-link-for-pages */
import { connection } from "next/server";
import { redirect } from "next/navigation";
import {
  getAuthenticatedReservationRequestPage,
  getAuthenticatedReservationRequests,
  getAuthenticatedReservations,
  getAuthenticatedManagerFromEmail,
  getAuthenticatedPayments,
} from "@/lib/manager-data";
import type {
  PaymentRow,
  ReservationRequestPage,
  ReservationRequestRow,
  ReservationRow,
} from "@/lib/supabase/database.types";
import { createClient } from "@/lib/supabase/server";
import { ReservationRequestsList } from "@/app/components/reservation-requests-list";
import { ActivityLogTabs } from "@/app/components/activity-log-tabs";
import { PaymentsList } from "@/app/components/payments-list";
import { ManagerAccountMenu } from "@/app/components/manager-account-menu";

export const instant = false;

const sections: Record<string, { label: string; description: string; action: string }> = {
  reservations: { label: "Reservations", description: "Track arrivals, departures, and reservation status updates.", action: "View reservations" },
  payments: { label: "Payments", description: "Review payment records linked to reservations.", action: "View payments" },
  "channel-sync": { label: "Channel sync", description: "Review sample channel connections and synchronization activity.", action: "Sample data" },
  "api-access": { label: "API access", description: "Explore sample gateway credentials, endpoints, and usage.", action: "Sample data" },
  "activity-log": { label: "Activity log", description: "Review recent changes made in the manager workspace.", action: "View activity" },
};

const mockChannelConnections = [
  { channel: "Booking.com", status: "Connected", properties: "8 of 8", lastSync: "Today, 10:42 AM", mode: "Two-way" },
  { channel: "Agoda", status: "Connected", properties: "6 of 6", lastSync: "Today, 10:18 AM", mode: "Two-way" },
  { channel: "Airbnb", status: "Needs review", properties: "3 of 4", lastSync: "Today, 9:55 AM", mode: "Review needed" },
];

const mockSyncActivity = [
  { time: "Today, 10:42 AM", channel: "Booking.com", detail: "Rates and availability synced for 8 properties.", status: "Complete" },
  { time: "Today, 10:18 AM", channel: "Agoda", detail: "Reservation and availability sync completed for 6 properties.", status: "Complete" },
  { time: "Today, 9:55 AM", channel: "Airbnb", detail: "A rate update for Harbor View Suites needs review.", status: "Needs review" },
];

const mockApiEndpoints = [
  { method: "GET", path: "/properties", purpose: "List manager properties" },
  { method: "POST", path: "/properties", purpose: "Create a property listing" },
  { method: "GET", path: "/reservations", purpose: "List reservations" },
  { method: "GET", path: "/reservation-requests?page=1&sort=desc", purpose: "Read reservation requests" },
];

const mockApiUsage = [
  { time: "Today, 10:42 AM", method: "GET", path: "/properties", status: "200 OK", duration: "82 ms" },
  { time: "Today, 10:18 AM", method: "GET", path: "/reservations", status: "200 OK", duration: "116 ms" },
  { time: "Today, 9:51 AM", method: "POST", path: "/properties", status: "201 Created", duration: "204 ms" },
];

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
  const { data: { session }, error: sessionError } = await supabase.auth.getSession();
  if (sessionError || !session || session.user.id !== user.id) redirect("/login");
  const { manager, error: managerError } = await getAuthenticatedManagerFromEmail(
    session.access_token,
    session.user.email,
  );
  if (!manager) throw new Error(managerError ?? "Manager profile is unavailable.");
  const managerName = `${manager.first_name} ${manager.last_name}`;
  let reservations: ReservationRow[] | null = null;
  let reservationError: string | null = null;
  let requestsByReservation: Record<string, { requests: ReservationRequestRow[] | null; error: string | null }> = {};
  let reservationRequestPage: ReservationRequestPage | null = null;
  let reservationRequestPageError: string | null = null;
  let payments: PaymentRow[] | null = null;
  let paymentError: string | null = null;

  if (section === "reservations") {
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
    const page = typeof requestedPage === "string" ? requestedPage : "1";
    const sort = typeof requestedSort === "string" ? requestedSort : "desc";
    const [requestResult, paymentResult] = await Promise.all([
      getAuthenticatedReservationRequestPage(session.access_token, page, sort),
      getAuthenticatedPayments(session.access_token),
    ]);
    reservationRequestPage = requestResult.result;
    reservationRequestPageError = requestResult.error;
    payments = paymentResult.payments;
    paymentError = paymentResult.error;
  } else if (section === "payments") {
    const result = await getAuthenticatedPayments(session.access_token);
    payments = result.payments;
    paymentError = result.error;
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
          <ManagerAccountMenu name={managerName} />
        </header>

        <div className="workspace-content">
          <div className="section-hero">
            <div>
              <small>MANAGER WORKSPACE</small>
              <h1>{current.label}</h1>
              <p>{current.description}</p>
            </div>
            {section === "activity-log" || section === "payments"
              ? null
              : section === "channel-sync"
              ? <span className="coming-soon">{current.action}</span>
              : section === "api-access"
                ? <span className="coming-soon">{current.action}</span>
              : <button className="availability-button" type="button">{current.action}</button>}
          </div>

          {section === "reservations"
            ? <ReservationList reservations={reservations} error={reservationError} requestsByReservation={requestsByReservation} />
            : section === "channel-sync"
              ? <ChannelSyncList />
              : section === "api-access"
                ? <ApiAccessPanel />
              : section === "activity-log"
                ? (
                  <ActivityLogTabs
                    requests={reservationRequestPage?.requests ?? null}
                    error={reservationRequestPageError}
                    payments={payments}
                    paymentError={paymentError}
                    page={reservationRequestPage?.page ?? 1}
                    pageSize={reservationRequestPage?.page_size ?? 10}
                    sortDirection={reservationRequestPage?.sort ?? "desc"}
                    total={reservationRequestPage?.total ?? 0}
                  />
                )
              : section === "payments"
                ? <PaymentsList payments={payments} error={paymentError} />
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
    <div className="manager-demo-content">
      <p className="demo-data-notice">Illustrative sample data only. No channel accounts are connected to this workspace.</p>
      <div className="demo-metrics-grid">
        <DemoMetric label="Channels connected" value="2 of 3" note="Sample connections" />
        <DemoMetric label="Properties mapped" value="17" note="Across sample channels" />
        <DemoMetric label="Needs review" value="1" note="Sample sync issue" />
      </div>

      <section className="panel property-list">
        <div className="panel-heading">
          <h2>Channel connections</h2>
          <span className="coming-soon">Demo records</span>
        </div>
        <div className="demo-table-scroll">
          <table className="demo-table">
            <thead>
              <tr>
                <th scope="col">Channel</th>
                <th scope="col">Status</th>
                <th scope="col">Properties synced</th>
                <th scope="col">Last sync</th>
                <th scope="col">Sync mode</th>
              </tr>
            </thead>
            <tbody>
              {mockChannelConnections.map((connection) => (
                <tr key={connection.channel}>
                  <th scope="row">{connection.channel}</th>
                  <td>
                    <span className={`demo-status ${connection.status === "Connected" ? "is-connected" : "needs-review"}`}>
                      {connection.status}
                    </span>
                  </td>
                  <td>{connection.properties}</td>
                  <td>{connection.lastSync}</td>
                  <td>{connection.mode}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="panel property-list">
        <div className="panel-heading">
          <h2>Recent sync activity</h2>
          <span className="coming-soon">Sample history</span>
        </div>
        <ul className="demo-activity-list">
          {mockSyncActivity.map((item) => (
            <li key={`${item.channel}-${item.time}`}>
              <div>
                <b>{item.channel}</b>
                <p>{item.detail}</p>
              </div>
              <div className="demo-activity-meta">
                <span className={`demo-status ${item.status === "Complete" ? "is-connected" : "needs-review"}`}>
                  {item.status}
                </span>
                <time>{item.time}</time>
              </div>
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}

function ApiAccessPanel() {
  return (
    <div className="manager-demo-content">
      <p className="demo-data-notice">Illustrative sample data only. Credentials and usage shown here are not real and cannot authenticate requests.</p>
      <div className="demo-metrics-grid">
        <DemoMetric label="Requests this month" value="1,284" note="Sample usage" />
        <DemoMetric label="Successful responses" value="98.6%" note="Sample success rate" />
        <DemoMetric label="Average response" value="84 ms" note="Sample latency" />
      </div>

      <section className="panel demo-credentials-panel">
        <div className="panel-heading">
          <h2>Gateway credentials</h2>
          <span className="coming-soon">Demo only</span>
        </div>
        <div className="demo-credential-grid">
          <div>
            <span className="demo-field-label">API key</span>
            <code className="demo-secret">Not issued — sample screen</code>
          </div>
          <div>
            <span className="demo-field-label">Gateway URL</span>
            <code>https://gateway.example.test</code>
          </div>
          <div>
            <span className="demo-field-label">Authentication</span>
            <span>Supabase bearer token</span>
          </div>
          <div>
            <span className="demo-field-label">Environment</span>
            <span>Illustrative sandbox</span>
          </div>
        </div>
      </section>

      <section className="panel property-list">
        <div className="panel-heading">
          <h2>Available endpoints</h2>
          <span className="coming-soon">Sample reference</span>
        </div>
        <div className="demo-table-scroll">
          <table className="demo-table">
            <thead>
              <tr>
                <th scope="col">Method</th>
                <th scope="col">Endpoint</th>
                <th scope="col">Purpose</th>
              </tr>
            </thead>
            <tbody>
              {mockApiEndpoints.map((endpoint) => (
                <tr key={`${endpoint.method}-${endpoint.path}`}>
                  <td><span className={`demo-method method-${endpoint.method.toLowerCase()}`}>{endpoint.method}</span></td>
                  <td><code>{endpoint.path}</code></td>
                  <td>{endpoint.purpose}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="panel property-list">
        <div className="panel-heading">
          <h2>Recent API activity</h2>
          <span className="coming-soon">Sample history</span>
        </div>
        <div className="demo-table-scroll">
          <table className="demo-table">
            <thead>
              <tr>
                <th scope="col">Time</th>
                <th scope="col">Request</th>
                <th scope="col">Response</th>
                <th scope="col">Duration</th>
              </tr>
            </thead>
            <tbody>
              {mockApiUsage.map((request) => (
                <tr key={`${request.time}-${request.path}`}>
                  <td>{request.time}</td>
                  <td><code>{request.method} {request.path}</code></td>
                  <td><span className="demo-status is-connected">{request.status}</span></td>
                  <td>{request.duration}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}

function DemoMetric({ label, value, note }: { label: string; value: string; note: string }) {
  return (
    <section className="panel demo-metric">
      <span>{label}</span>
      <strong>{value}</strong>
      <small>{note}</small>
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
