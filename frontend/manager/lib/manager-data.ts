import type { SupabaseClient } from "@supabase/supabase-js";
import type { Database, ManagerRow } from "@/lib/supabase/database.types";

/**
 * Current adapter reads the manager record through Supabase RLS.
 * Replace this implementation with the authenticated gateway client once
 * the gateway bearer-token contract is available; callers should not change.
 */
export async function getAuthenticatedManager(
  supabase: SupabaseClient<Database>,
  managerId: string,
): Promise<{ manager: ManagerRow | null; error: string | null }> {
  const { data, error } = await supabase
    .from("managers")
    .select("manager_id, first_name, last_name, created_at")
    .eq("manager_id", managerId)
    .maybeSingle();
  return { manager: data, error: error?.message ?? null };
}
