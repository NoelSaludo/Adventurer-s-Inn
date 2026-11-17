/* eslint-disable @next/next/no-html-link-for-pages */
import { connection } from "next/server";
import { redirect } from "next/navigation";
import { createClient } from "@/lib/supabase/server";

const sections: Record<string, { label: string; description: string; action: string }> = {
  property: { label: "Property", description: "Keep your property details and guest-facing information up to date.", action: "Edit property" },
  rooms: { label: "Rooms", description: "Manage room types, pricing, amenities, and availability.", action: "Add a room" },
  availability: { label: "Availability", description: "Review room availability across direct and connected channels.", action: "Open calendar" },
  reservations: { label: "Reservations", description: "Track arrivals, departures, and reservation status updates.", action: "View reservations" },
  "channel-sync": { label: "Channel sync", description: "Monitor your demo channel connections and resolve conflicts.", action: "Review sync status" },
  "api-access": { label: "API access", description: "Your gateway credentials and integration documentation will live here.", action: "View API details" },
  "activity-log": { label: "Activity log", description: "Review recent changes made in the manager workspace.", action: "View activity" },
};

async function signOut() {
  "use server";
  const supabase = await createClient();
  await supabase.auth.signOut();
  redirect("/login");
}

export default async function ManagerSectionPage({ params }: { params: Promise<{ section: string }> }) {
  await connection();
  const { section } = await params;
  const current = sections[section];
  if (!current) redirect("/dashboard");
  const supabase = await createClient();
  const { data: { user } } = await supabase.auth.getUser();
  if (!user) redirect("/login");
  const managerName = typeof user.user_metadata?.full_name === "string" ? user.user_metadata.full_name : "Manager";
  const nav = Object.entries(sections);
  return <main className="manager-app"><aside className="manager-sidebar"><div className="manager-brand"><span><img src="/icons/circle-x.svg" alt="" /></span><b>Adventurer&apos;s Inn</b></div><div className="property-switcher"><b>Amihan Cove Inn</b><small>El Nido, Palawan⌄</small></div><nav className="manager-nav"><a href="/dashboard">Overview</a>{nav.map(([slug, item]) => <a className={slug === section ? "selected" : ""} href={`/${slug}`} key={slug}>{item.label}</a>)}</nav><div className="sidebar-notice"><b>Mock channels connected</b><span>Demo data · No live OTA traffic</span></div></aside><section className="manager-workspace"><header className="workspace-header"><span>Workspace / {current.label}</span><div><span className="demo-tag">Demo workspace</span><img src="/icons/bell.svg" alt="Notifications" /><b>{managerName}</b><form action={signOut}><button className="workspace-logout">Sign out</button></form></div></header><div className="workspace-content"><div className="section-hero"><div><small>MANAGER WORKSPACE</small><h1>{current.label}</h1><p>{current.description}</p></div><button className="availability-button" type="button">{current.action}</button></div><section className="section-placeholder"><span className="dashboard-icon">⌂</span><h2>{current.label} workspace</h2><p>This section is connected to the Manager Flow navigation. Live records and gateway actions will appear here when the corresponding backend integration is available.</p><a className="small-button" href="/dashboard">Back to overview</a></section></div></section></main>;
}
