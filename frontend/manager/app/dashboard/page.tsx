/* eslint-disable @next/next/no-html-link-for-pages */
import { redirect } from "next/navigation";
import { connection } from "next/server";
import { createClient } from "@/lib/supabase/server";
import { getAuthenticatedManager } from "@/lib/manager-data";
import { managerUuidFromEmail } from "@/lib/manager-auth";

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
  if (!managerId) return <main className="dashboard-shell"><section className="dashboard-card"><h1>Manager profile unavailable</h1><p>Your authenticated account does not have a valid manager email. Contact an administrator.</p><form action={signOut}><button className="outline-button">Sign out</button></form></section></main>;
  const { manager, error } = await getAuthenticatedManager(session.access_token, managerId);
  if (error || !manager) return <main className="dashboard-shell"><section className="dashboard-card"><h1>Manager profile unavailable</h1><p>{error ?? "The manager API returned no manager record."}</p><form action={signOut}><button className="outline-button">Sign out</button></form></section></main>;
  const navItems = ["Overview", "Property", "Rooms", "Availability", "Reservations", "Channel sync", "API access", "Activity log"];
  const revenueBars = [112, 152, 134, 178, 160, 190, 184];
  const revenueDays = ["Fri", "Sat", "Sun", "Mon", "Tue", "Wed", "Thu"];
  const arrivals = [
    { name: "Maya Santos", ref: "AI-261112-084", room: "Ocean suite · 201", source: "Direct", time: "2:00 PM", action: "Check-in", sourceClass: "direct" },
    { name: "Paolo Reyes", ref: "AI-261112-085", room: "Garden twin · 101", source: "Mock Agoda", time: "3:00 PM", action: "Check-in", sourceClass: "agoda" },
    { name: "Sofia Lim", ref: "AI-261109-078", room: "Loft suite · 301", source: "Direct", time: "11:00 AM", action: "Check-out", sourceClass: "direct" },
  ];
  return <main className="manager-app"><aside className="manager-sidebar"><div className="manager-brand"><span><img src="/icons/circle-x.svg" alt="" /></span><b>Adventurer&apos;s Inn</b></div><div className="property-switcher"><b>Amihan Cove Inn</b><small>El Nido, Palawan⌄</small></div><nav className="manager-nav">{navItems.map((item, index) => <a href={index === 0 ? "/dashboard" : `/${item.toLowerCase().replaceAll(" ", "-")}`} className={index === 0 ? "selected" : ""} key={item}>{item}</a>)}</nav><div className="sidebar-notice"><b>Mock channels connected</b><span>Demo data · No live OTA traffic</span></div><div className="sidebar-user"><b>{manager.first_name} {manager.last_name}</b><span>Property administrator</span></div></aside><section className="manager-workspace"><header className="workspace-header"><span>Workspace / Overview</span><div><span className="demo-tag">Demo workspace</span><img src="/icons/bell.svg" alt="Notifications" /><b>{manager.first_name} {manager.last_name}</b><form action={signOut}><button className="workspace-logout">Sign out</button></form></div></header><div className="workspace-content"><div className="welcome-row"><div><small>THURSDAY, 12 NOVEMBER 2026</small><h1>Good morning, {manager.first_name}.</h1><p>A fresh day of warm welcomes at Amihan Cove Inn.</p></div><a className="availability-button" href="/availability"><img src="/icons/calendar-days.svg" alt="" />View availability</a></div><div className="metrics-grid"><Metric label="Today&apos;s check-ins" value="4" detail="2 arriving after 2 PM" icon="log-in.svg" /><Metric label="Today&apos;s check-outs" value="3" detail="1 late checkout requested" icon="log-out.svg" /><Metric label="Occupancy" value="75%" detail="9 of 12 rooms · +8% this week" icon="bed-double.svg" /><Metric label="Room revenue" value="₱36,800" detail="Today · +12.4% vs yesterday" icon="wallet.svg" /></div><div className="overview-grid"><article className="panel revenue-panel"><div className="panel-heading"><h2>Revenue at a glance</h2><span className="demo-tag">Last 7 days</span></div><strong className="revenue-total">₱238,400</strong><p className="panel-caption">Room revenue · PHP · Excludes service fees</p><div className="revenue-chart">{revenueBars.map((height, index) => <div className="bar-column" key={revenueDays[index]}><div className={index === 6 ? "bar amber" : "bar"} style={{ height }} /><small>{revenueDays[index]}</small></div>)}</div></article><article className="panel room-mix"><h2>Tonight&apos;s room mix</h2><strong className="room-count">9 / 12</strong><div className="occupancy-track"><span /></div><p className="panel-caption">6 direct · 3 mock OTA · 3 available</p><span className="success-tag">75% occupied</span><p className="room-breakdown">Ocean suites 3/4<br />Garden twins 4/5<br />Loft suites 2/3</p><a className="small-button" href="/rooms">Manage rooms</a></article></div><article className="panel arrivals"><div className="panel-heading"><h2>Today&apos;s arrivals &amp; departures</h2><a className="small-button" href="/reservations">All reservations</a></div>{arrivals.map((arrival) => <div className="arrival-row" key={arrival.ref}><div className="arrival-guest"><b>{arrival.name}</b><small>{arrival.ref}</small></div><span className="arrival-room">{arrival.room}</span><span className={`source-tag ${arrival.sourceClass}`}>{arrival.source}</span><span className="arrival-time">{arrival.time}</span><a className="small-button" href="/reservations">{arrival.action}</a></div>)}</article><a className="conflict-notice" href="/channel-sync"><b>1 channel conflict needs your attention</b><span>Mock Agoda overlaps an existing direct reservation. Your direct booking remains protected.</span></a></div><footer className="workspace-footer">Adventurer&apos;s Inn · Philippine hospitality, thoughtfully managed.</footer></section></main>;
}

function Metric({ label, value, detail, icon }: { label: string; value: string; detail: string; icon: string }) { return <article className="metric-card"><div><span>{label}</span><img src={`/icons/${icon}`} alt="" /></div><strong>{value}</strong><small>{detail}</small></article>; }
