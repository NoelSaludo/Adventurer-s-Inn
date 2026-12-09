"use client";

import { useActionState } from "react";
import { createPropertyAction, type PropertyCreateState } from "./actions";

const initialState: PropertyCreateState = { error: null, success: false };

export default function PropertyCreateForm({ propertyTypes }: { propertyTypes: readonly string[] }) {
  const [state, formAction, pending] = useActionState(createPropertyAction, initialState);

  return (
    <form action={formAction} className="property-create-form">
      {state.error && <p className="property-create-error" role="alert">{state.error}</p>}
      {state.success && <p className="property-create-success" role="status">Property added to your listing.</p>}

      <label>
        Property type
        <select name="type" required defaultValue="">
          <option value="" disabled>Select a type</option>
          {propertyTypes.map((type) => <option value={type} key={type}>{type.replace(/\b\w/g, (letter) => letter.toUpperCase())}</option>)}
        </select>
      </label>
      <label>
        Property title
        <input name="title" type="text" required maxLength={200} />
      </label>
      <label>
        Address
        <input name="address" type="text" required maxLength={500} />
      </label>
      <label>
        Rate per night (PHP)
        <input name="rate" type="number" min="0" step="0.01" required />
      </label>
      <label className="property-create-wide">
        Description
        <textarea name="description" rows={3} />
      </label>
      <label>
        Amenities
        <input name="amenities" type="text" placeholder="Wi-Fi, Air conditioning" />
      </label>
      <label>
        Occupancy
        <input name="occupancy" type="number" min="0" max="32767" step="1" defaultValue="0" />
      </label>
      <label className="property-create-availability">
        <input name="availability" type="checkbox" defaultChecked />
        Available for booking
      </label>
      <label>
        TP reference
        <input name="tp_reference" type="text" />
      </label>
      <label className="property-create-wide">
        Property images
        <input
          name="images"
          type="file"
          accept="image/jpeg,image/png,image/gif,image/webp"
          multiple
        />
        <span className="property-create-upload-note">Upload up to 5 JPEG, PNG, GIF, or WebP images (10 MB each).</span>
      </label>
      <button className="property-create-submit" type="submit" disabled={pending}>
        {pending ? "Adding property..." : "Add property"}
      </button>
    </form>
  );
}
