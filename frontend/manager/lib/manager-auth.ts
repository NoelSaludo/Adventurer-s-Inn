export const MANAGER_EMAIL_DOMAIN = "manager.adventurers-inn.internal";

const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;

export function isManagerUuid(value: string) {
  return UUID_PATTERN.test(value.trim());
}

export function managerUuidFromEmail(email: string | null | undefined) {
  if (!email) return null;
  const [managerUuid, domain, ...extra] = email.trim().split("@");
  if (extra.length > 0 || domain?.toLowerCase() !== MANAGER_EMAIL_DOMAIN) return null;
  const normalizedUuid = managerUuid.toLowerCase();
  return isManagerUuid(normalizedUuid) ? normalizedUuid : null;
}

/** The synthetic identity is never shown to managers or stored in the client. */
export function managerEmailFromUuid(managerUuid: string) {
  return `${managerUuid.trim().toLowerCase()}@${MANAGER_EMAIL_DOMAIN}`;
}

export const INVALID_MANAGER_CREDENTIALS = "The manager ID or password is incorrect.";
