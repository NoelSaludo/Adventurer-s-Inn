/* eslint-disable @next/next/no-html-link-for-pages */
import { redirect } from "next/navigation";
import { connection } from "next/server";
import { getAuthenticatedManager } from "@/lib/manager-data";
import { managerUuidFromEmail } from "@/lib/manager-auth";
import { createClient } from "@/lib/supabase/server";

const navItems = [
  ["Overview", "/dashboard"],
  ["Properties", "/properties"],
  ["Reservations", "/reservations"],
  ["Channel sync", "/channel-sync"],
  ["API access", "/api-access"],
  ["Activity log", "/activity-log"],
] as const;

async function signOut() {
  "use server";
  const supabase = await createClient();
  await supabase.auth.signOut();
  redirect("/login");
}

export default async function ManagerDashboardPage() {
  await connection();
  const supabase = await createClient();
  const { data: { user }, error: userError } = await supabase.auth.getUser();
  if (userError || !user) redirect("/login");
  const { data: { session }, error: sessionError } = await supabase.auth.getSession();
  if (sessionError || !session || session.user.id !== user.id) redirect("/login");

  const managerId = managerUuidFromEmail(session.user.email);
  if (!managerId) {
    return <main className="dashboard-shell"><section className="dashboard-card"><h1>Manager profile unavailable</h1><p>Your authenticated account does not have a valid manager email. Contact an administrator.</p><form action={signOut}><button className="outline-button">Sign out</button></form></section></main>;
  }

  const { manager, error } = await getAuthenticatedManager(session.access_token, managerId);
  if (error || !manager) {
    return <main className="dashboard-shell"><section className="dashboard-card"><h1>Manager profile unavailable</h1><p>{error ?? "The manager API returned no manager record."}</p><form action={signOut}><button className="outline-button">Sign out</button></form></section></main>;
  }

  const today = new Intl.DateTimeFormat("en-PH", {
    weekday: "long",
    year: "numeric",
    month: "long",
    day: "numeric",
  }).format(new Date());
  const managerName = `${manager.first_name} ${manager.last_name}`;

  return (
    <main className="manager-app">
      <aside className="manager-sidebar">
        <div className="manager-brand">
          <span><img src="/icons/circle-x.svg" alt="" /></span>
          <b>Adventurer&apos;s Inn</b>
        </div>
        <div className="property-switcher"><b>Manager workspace</b></div>
        <nav className="manager-nav">
          {navItems.map(([label, href], index) => (
            <a href={href} className={index === 0 ? "selected" : ""} key={href}>{label}</a>
          ))}
        </nav>
        <div className="sidebar-user">
          <b>{managerName}</b>
          <span>Manager account</span>
        </div>
      </aside>

      <section className="manager-workspace">
        <header className="workspace-header">
          <span>Workspace / Overview</span>
          <div>
            <b>{managerName}</b>
            <form action={signOut}><button className="workspace-logout">Sign out</button></form>
          </div>
        </header>

        <div className="workspace-content">
          <div className="welcome-row">
            <div>
              <small>{today}</small>
              <h1>Welcome, {manager.first_name}.</h1>
              <p>Your manager account is ready.</p>
            </div>
          </div>

          <div className="metrics-grid">
            <Metric label="Today&apos;s check-ins" icon="log-in.svg" />
            <Metric label="Today&apos;s check-outs" icon="log-out.svg" />
            <Metric label="Occupancy" icon="bed-double.svg" />
            <Metric label="Room revenue" icon="wallet.svg" />
          </div>

          <div className="overview-grid">
            <article className="panel revenue-panel">
              <div className="panel-heading">
                <h2>Revenue at a glance</h2>
                <span className="coming-soon">Not connected</span>
              </div>
              <strong className="revenue-total">—</strong>
              <p className="panel-caption">Revenue data is not available from the manager API yet.</p>
              <p className="panel-caption">Revenue history will appear here when the dashboard API is available.</p>
            </article>

            <article className="panel room-mix">
              <h2>Tonight&apos;s room mix</h2>
              <strong className="room-count">—</strong>
              <p className="panel-caption">Occupancy and room inventory are not available yet.</p>
            </article>
          </div>

          <article className="panel arrivals">
            <div className="panel-heading">
              <h2>Today&apos;s arrivals &amp; departures</h2>
              <a className="small-button" href="/reservations">All reservations</a>
            </div>
            <p className="panel-caption">Reservation data is not available from the manager API yet.</p>
          </article>

          <a className="conflict-notice" href="/channel-sync">
            <b>Channel sync status is unavailable</b>
            <span>Connected channels and sync issues will appear here when the manager API supports them.</span>
          </a>
        </div>
        <footer className="workspace-footer">Adventurer&apos;s Inn · Philippine hospitality, thoughtfully managed.</footer>
      </section>
    </main>
  );
}

function Metric({ label, icon }: { label: string; icon: string }) {
  return (
    <article className="metric-card">
      <div><span>{label}</span><img src={`/icons/${icon}`} alt="" /></div>
      <strong>—</strong>
      <small>Not available from the manager API yet</small>
    </article>
  );
}
