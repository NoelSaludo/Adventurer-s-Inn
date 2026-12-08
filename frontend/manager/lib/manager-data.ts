import type { SupabaseClient } from "@supabase/supabase-js";
import type { Database, ManagerRow } from "@/lib/supabase/database.types";

export async function getAuthenticatedManager(
  supabase: SupabaseClient<Database>,
  managerId: string,
): Promise<{ manager: ManagerRow | null; error: string | null }> {
  const { data: { session }, error: sessionError } = await supabase.auth.getSession();
  if (sessionError || !session) return { manager: null, error: "Your session has expired. Sign in again." };

  const gatewayUrl = (process.env.MANAGER_GATEWAY_URL ?? "http://localhost:8080").replace(/\/$/, "");
  try {
    const response = await fetch(`${gatewayUrl}/managers/${encodeURIComponent(managerId)}`, {
      headers: { Authorization: `Bearer ${session.access_token}` },
      cache: "no-store",
    });
    if (!response.ok) return { manager: null, error: `Manager API request failed (${response.status}).` };
    return { manager: await response.json() as ManagerRow, error: null };
  } catch {
    return { manager: null, error: "Manager API is unavailable. Try again later." };
  }
}
