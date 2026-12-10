import Link from "next/link";
import Image from "next/image";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import { getAuthenticatedManagerFromEmail } from "@/lib/manager-data";
import { createClient } from "@/lib/supabase/server";
import { ManagerAccountMenu } from "@/app/components/manager-account-menu";
import PropertyCreateForm from "../property-create-form";
import { propertyTypes } from "../property-types";

export default async function NewPropertyPage() {
  await connection();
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
  const nav = [
    ["Overview", "/dashboard"],
    ["Properties", "/properties"],
    ["Reservations", "/reservations"],
    ["Payments", "/payments"],
    ["Channel sync", "/channel-sync"],
    ["API access", "/api-access"],
    ["Activity log", "/activity-log"],
  ] as const;

  return (
    <main className="manager-app">
      <aside className="manager-sidebar">
        <div className="manager-brand">
          <span><Image src="/icons/circle-x.svg" alt="" width={24} height={24} /></span>
          <b>Adventurer&apos;s Inn</b>
        </div>
        <div className="property-switcher"><b>Manager workspace</b></div>
        <nav className="manager-nav">
          {nav.map(([label, href], index) => (
            <a href={href} className={index === 1 ? "selected" : ""} key={href}>{label}</a>
          ))}
        </nav>
      </aside>

      <section className="manager-workspace">
        <header className="workspace-header">
          <span>Workspace / Properties / Add property</span>
          <ManagerAccountMenu name={managerName} />
        </header>

        <div className="workspace-content">
          <div className="section-hero">
            <div>
              <small>MANAGER WORKSPACE</small>
              <h1>Add a property</h1>
              <p>Enter the details to add a property to your listing.</p>
            </div>
            <Link href="/properties" className="availability-button">Back to properties</Link>
          </div>

          <section className="panel property-list">
            <div className="panel-heading">
              <h2>Property details</h2>
            </div>
            <PropertyCreateForm propertyTypes={propertyTypes} />
          </section>
        </div>
        <footer className="workspace-footer">Adventurer&apos;s Inn · Philippine hospitality, thoughtfully managed.</footer>
      </section>
    </main>
  );
}
