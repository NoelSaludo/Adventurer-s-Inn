"use client";

import { useActionState } from "react";
import { deletePropertyAction, type PropertyDeleteState } from "./actions";

const initialState: PropertyDeleteState = { error: null };

export default function PropertyDeleteButton({
  propertyId,
  propertyTitle,
}: {
  propertyId: string;
  propertyTitle: string;
}) {
  const [state, formAction, pending] = useActionState(deletePropertyAction, initialState);

  return (
    <form
      action={formAction}
      className="property-delete-form"
      onSubmit={(event) => {
        if (!window.confirm(`Delete "${propertyTitle}"? This cannot be undone.`)) {
          event.preventDefault();
        }
      }}
    >
      <input type="hidden" name="property_id" value={propertyId} />
      <button className="property-delete-button" type="submit" disabled={pending}>
        {pending ? "Deleting..." : "Delete"}
      </button>
      {state.error && <p className="property-delete-error" role="alert">{state.error}</p>}
    </form>
  );
}
