import Link from "next/link";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import { getAuthenticatedManagerFromEmail, getAuthenticatedProperties } from "@/lib/manager-data";
import type { PropertyRow } from "@/lib/supabase/database.types";
import { createClient } from "@/lib/supabase/server";
import { ManagerAccountMenu } from "@/app/components/manager-account-menu";
import PropertyDeleteButton from "./property-delete-button";
import { propertyTypes } from "./property-types";

export default async function PropertiesPage({
  searchParams,
}: {
  searchParams: Promise<{ status?: string; type?: string }>;
}) {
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

  const params = await searchParams;
  const status = params.status === "available" || params.status === "rented" ? params.status : "all";
  const selectedType = propertyTypes.find((type) => type === params.type);
  const { properties, error } = await getAuthenticatedProperties(session.access_token, {
    ...(status !== "all" && { isRented: status === "rented" }),
    ...(selectedType && { type: selectedType }),
  });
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
          <span><img src="/icons/circle-x.svg" alt="" /></span>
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
          <span>Workspace / Properties</span>
          <ManagerAccountMenu name={managerName} />
        </header>

        <div className="workspace-content">
          <div className="section-hero">
            <div>
              <small>MANAGER WORKSPACE</small>
              <h1>Properties</h1>
              <p>Manage your property listing and filter by availability and type.</p>
            </div>
            <Link href="/properties/new" className="availability-button">Add new property</Link>
          </div>

          <section className="panel property-list">
            <div className="panel-heading">
              <h2>All properties</h2>
              {properties && <span className="coming-soon">{properties.length} listed</span>}
            </div>
            <form method="get" action="/properties" className="property-filters">
              <label>
                Availability
                <select name="status" defaultValue={status}>
                  <option value="all">All properties</option>
                  <option value="available">Available</option>
                  <option value="rented">Rented</option>
                </select>
              </label>
              <label>
                Property type
                <select name="type" defaultValue={selectedType ?? ""}>
                  <option value="">All types</option>
                  {propertyTypes.map((type) => (
                    <option value={type} key={type}>{capitalize(type)}</option>
                  ))}
                </select>
              </label>
              <button className="availability-button" type="submit">Apply filters</button>
            </form>

            {error
              ? <p className="property-list-message" role="alert">{error}</p>
              : properties?.length
                ? <PropertyResults properties={properties} />
                : <p className="property-list-message">{status === "all" && !selectedType ? "No properties are available to this manager account." : "No properties match the selected filters."}</p>}
          </section>
        </div>
        <footer className="workspace-footer">Adventurer&apos;s Inn · Philippine hospitality, thoughtfully managed.</footer>
      </section>
    </main>
  );
}

function PropertyResults({ properties }: { properties: PropertyRow[] }) {
  return (
    <div className="property-list-items">
      {properties.map((property) => (
        <article className="property-list-item" key={property.property_id}>
          <div className="property-list-heading">
            <div>
              <h3>{property.title}</h3>
              <p>{property.address}</p>
            </div>
            <div className="property-list-actions">
              <span className={`source-tag ${property.availability ? "direct" : ""}`}>
                {property.availability ? "Available" : "Rented"}
              </span>
              <Link
                href={`/properties/${encodeURIComponent(property.property_id)}/edit`}
                className="property-update-button"
              >
                Update
              </Link>
              <PropertyDeleteButton propertyId={property.property_id} propertyTitle={property.title} />
            </div>
          </div>
          {property.description && <p className="property-description">{property.description}</p>}
          <div className="property-list-details">
            {property.type && <span>{capitalize(property.type)}</span>}
            <span>{formatRate(property.rate)} <small>per night</small></span>
            <span>{property.occupancy} occupied</span>
          </div>
        </article>
      ))}
    </div>
  );
}

function formatRate(rate: number): string {
  return new Intl.NumberFormat("en-PH", {
    style: "currency",
    currency: "PHP",
    maximumFractionDigits: 2,
  }).format(rate);
}

function capitalize(value: string): string {
  return value.replace(/\b\w/g, (letter) => letter.toUpperCase());
}
