import type { ManagerRow } from "@/lib/supabase/database.types";

export async function getAuthenticatedManager(
  accessToken: string,
  managerId: string,
): Promise<{ manager: ManagerRow | null; error: string | null }> {
  const gatewayUrl = (process.env.MANAGER_GATEWAY_URL ?? "http://localhost:8080").replace(/\/$/, "");
  try {
    const response = await fetch(`${gatewayUrl}/managers/${encodeURIComponent(managerId)}`, {
      headers: { Authorization: `Bearer ${accessToken}` },
      cache: "no-store",
    });
    if (response.status === 404) {
      return { manager: null, error: "No manager record is visible to this session. Verify that the UUID in the authenticated manager email matches the managers.manager_id row and its RLS policy." };
    }
    if (!response.ok) return { manager: null, error: `Manager API request failed (${response.status}).` };
    return { manager: await response.json() as ManagerRow, error: null };
  } catch {
    return { manager: null, error: "Manager API is unavailable. Try again later." };
  }
}
