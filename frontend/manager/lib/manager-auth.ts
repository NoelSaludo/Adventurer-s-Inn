export const MANAGER_EMAIL_DOMAIN = "manager.adventurers-inn.internal";

const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;

export function isManagerUuid(value: string) {
  return UUID_PATTERN.test(value.trim());
}

/** The synthetic identity is never shown to managers or stored in the client. */
export function managerEmailFromUuid(managerUuid: string) {
  return `${managerUuid.trim().toLowerCase()}@${MANAGER_EMAIL_DOMAIN}`;
}

export const INVALID_MANAGER_CREDENTIALS = "The manager ID or password is incorrect.";
