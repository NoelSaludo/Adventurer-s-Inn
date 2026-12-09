"use client";

import { useActionState } from "react";
import type { PropertyRow } from "@/lib/supabase/database.types";
import { createPropertyAction, updatePropertyAction, type PropertyCreateState } from "./actions";

const initialState: PropertyCreateState = { error: null, success: false };

export default function PropertyCreateForm({
  propertyTypes,
  property,
}: {
  propertyTypes: readonly string[];
  property?: PropertyRow;
}) {
  const isEditing = property !== undefined;
  const action = isEditing ? updatePropertyAction : createPropertyAction;
  const [state, formAction, pending] = useActionState(action, initialState);

  return (
    <form action={formAction} className="property-create-form">
      {property && <input type="hidden" name="property_id" value={property.property_id} />}
      {state.error && <p className="property-create-error" role="alert">{state.error}</p>}
      {state.success && (
        <p className="property-create-success" role="status">
          {isEditing ? "Property updated." : "Property added to your listing."}
        </p>
      )}

      <label>
        Property type
        <select name="type" required defaultValue={property?.type ?? ""}>
          <option value="" disabled>Select a type</option>
          {propertyTypes.map((type) => <option value={type} key={type}>{type.replace(/\b\w/g, (letter) => letter.toUpperCase())}</option>)}
        </select>
      </label>
      <label>
        Property title
        <input name="title" type="text" required maxLength={200} defaultValue={property?.title ?? ""} />
      </label>
      <label>
        Address
        <input name="address" type="text" required maxLength={500} defaultValue={property?.address ?? ""} />
      </label>
      <label>
        Rate per night (PHP)
        <input name="rate" type="number" min="0" step="0.01" required defaultValue={property?.rate ?? ""} />
      </label>
      <label className="property-create-wide">
        Description
        <textarea name="description" rows={3} defaultValue={property?.description ?? ""} />
      </label>
      <label>
        Amenities
        <input
          name="amenities"
          type="text"
          placeholder="Wi-Fi, Air conditioning"
          defaultValue={property?.amenities?.join(", ") ?? ""}
        />
      </label>
      <label>
        Occupancy
        <input
          name="occupancy"
          type="number"
          min="0"
          max="32767"
          step="1"
          defaultValue={property?.occupancy ?? 0}
        />
      </label>
      <label className="property-create-availability">
        <input name="availability" type="checkbox" defaultChecked={property?.availability ?? true} />
        Available for booking
      </label>
      <label>
        TP reference
        <input name="tp_reference" type="text" defaultValue={property?.tp_reference ?? ""} />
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
      {property?.image_url && property.image_url.length > 0 && (
        <div className="property-create-wide property-existing-images">
          <span>Existing images</span>
          {property.image_url.map((url, index) => (
            <div className="property-existing-image" key={`${url}-${index}`}>
              <label>
                <input type="checkbox" name="keep_image_url" value={url} defaultChecked />
                Keep image {index + 1}
              </label>
              <a href={url} target="_blank" rel="noreferrer">View image</a>
            </div>
          ))}
        </div>
      )}
      <button className="property-create-submit" type="submit" disabled={pending}>
        {pending ? (isEditing ? "Saving changes..." : "Adding property...") : (isEditing ? "Save changes" : "Add property")}
      </button>
    </form>
  );
}
