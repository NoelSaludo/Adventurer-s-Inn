import type {
  ManagerRow,
  PropertyRow,
  ReservationRequestPage,
  ReservationRequestRow,
  ReservationRow,
} from "@/lib/supabase/database.types";

type HttpMethod = "GET" | "POST" | "PUT" | "DELETE";

export class ManagerApiError extends Error {
  constructor(
    public readonly method: HttpMethod,
    public readonly status: number,
  ) {
    super(`Manager API request failed (${status}).`);
    this.name = "ManagerApiError";
  }
}

function gatewayUrl(path: string): string {
  const baseUrl = (process.env.MANAGER_GATEWAY_URL ?? "http://localhost:8080").replace(/\/+$/, "");
  return `${baseUrl}/${path.replace(/^\/+/, "")}`;
}

async function request<T>(
  method: HttpMethod,
  accessToken: string,
  path: string,
  body?: unknown,
): Promise<T | undefined> {
  const headers = new Headers({ Authorization: `Bearer ${accessToken}` });
  if (body !== undefined) headers.set("Content-Type", "application/json");

  const response = await fetch(gatewayUrl(path), {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: "no-store",
  });
  if (!response.ok) throw new ManagerApiError(method, response.status);
  if (response.status === 204) return undefined;
  return await response.json() as T;
}

function requireResponseData<T>(data: T | undefined, method: Exclude<HttpMethod, "DELETE">): T {
  if (data === undefined) throw new Error(`Manager API ${method} response did not contain JSON.`);
  return data;
}

export const managerApi = {
  async get<T>(accessToken: string, path: string): Promise<T> {
    return requireResponseData(await request<T>("GET", accessToken, path), "GET");
  },
  async post<TResponse, TBody>(accessToken: string, path: string, body: TBody): Promise<TResponse> {
    return requireResponseData(await request<TResponse>("POST", accessToken, path, body), "POST");
  },
  async put<TResponse, TBody>(accessToken: string, path: string, body: TBody): Promise<TResponse> {
    return requireResponseData(await request<TResponse>("PUT", accessToken, path, body), "PUT");
  },
  async delete(accessToken: string, path: string): Promise<void> {
    await request<never>("DELETE", accessToken, path);
  },
};

export async function getAuthenticatedManager(
  accessToken: string,
  managerId: string,
): Promise<{ manager: ManagerRow | null; error: string | null }> {
  try {
    const manager = await managerApi.get<ManagerRow>(accessToken, `/managers/${encodeURIComponent(managerId)}`);
    return { manager, error: null };
  } catch (error) {
    if (error instanceof ManagerApiError && error.status === 404) {
      return { manager: null, error: "No manager record is visible to this session. Verify that the UUID in the authenticated manager email matches the managers.manager_id row and its RLS policy." };
    }
    if (error instanceof ManagerApiError) return { manager: null, error: error.message };
    if (error instanceof TypeError) return { manager: null, error: "Manager API is unavailable. Try again later." };
    throw error;
  }
}

export async function getAuthenticatedProperties(
  accessToken: string,
  filters: { isRented?: boolean; type?: string } = {},
): Promise<{ properties: PropertyRow[] | null; error: string | null }> {
  try {
    const query = new URLSearchParams();
    if (filters.isRented !== undefined) query.set("is_rented", String(filters.isRented));
    if (filters.type) query.set("type", filters.type);
    const queryString = query.size > 0 ? `?${query.toString()}` : "";
    const properties = await managerApi.get<PropertyRow[]>(accessToken, `/properties${queryString}`);
    return { properties, error: null };
  } catch (error) {
    if (error instanceof ManagerApiError && error.status === 404) {
      return { properties: null, error: "The configured Go gateway does not have GET /properties. Restart or redeploy it using the current backend source." };
    }
    if (error instanceof ManagerApiError) return { properties: null, error: error.message };
    if (error instanceof TypeError) return { properties: null, error: "Manager API is unavailable. Try again later." };
    throw error;
  }
}

export async function getAuthenticatedReservations(
  accessToken: string,
): Promise<{ reservations: ReservationRow[] | null; error: string | null }> {
  try {
    const reservations = await managerApi.get<ReservationRow[]>(accessToken, "/reservations");
    return { reservations, error: null };
  } catch (error) {
    if (error instanceof ManagerApiError && error.status === 404) {
      return { reservations: null, error: "The reservation listing endpoint is not available." };
    }
    if (error instanceof ManagerApiError) return { reservations: null, error: error.message };
    if (error instanceof TypeError) return { reservations: null, error: "Manager API is unavailable. Try again later." };
    throw error;
  }
}

export async function getAuthenticatedReservationRequests(
  accessToken: string,
  reservationID: string,
): Promise<{ requests: ReservationRequestRow[] | null; error: string | null }> {
  try {
    const requests = await managerApi.get<ReservationRequestRow[]>(
      accessToken,
      `/reservations/${encodeURIComponent(reservationID)}/requests`,
    );
    return { requests, error: null };
  } catch (error) {
    if (error instanceof ManagerApiError && error.status === 404) {
      return { requests: null, error: "Reservation requests could not be found." };
    }
    if (error instanceof ManagerApiError) return { requests: null, error: error.message };
    if (error instanceof TypeError) return { requests: null, error: "Manager API is unavailable. Try again later." };
    throw error;
  }
}

export async function getAuthenticatedReservationRequestPage(
  accessToken: string,
  page: string,
  sort: string,
): Promise<{ result: ReservationRequestPage | null; error: string | null }> {
  try {
    const result = await managerApi.get<ReservationRequestPage>(
      accessToken,
      `/reservation-requests?page=${encodeURIComponent(page)}&sort=${encodeURIComponent(sort)}`,
    );
    return { result, error: null };
  } catch (error) {
    if (error instanceof ManagerApiError && error.status === 404) {
      return { result: null, error: "The reservation request activity endpoint is not available." };
    }
    if (error instanceof ManagerApiError) return { result: null, error: error.message };
    if (error instanceof TypeError) return { result: null, error: "Manager API is unavailable. Try again later." };
    throw error;
  }
}
