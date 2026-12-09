"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import {
  createAuthenticatedProperty,
  deleteAuthenticatedProperty,
  getAuthenticatedProperty,
  updateAuthenticatedProperty,
  uploadAuthenticatedPropertyImages,
} from "@/lib/manager-data";
import type { NewProperty } from "@/lib/supabase/database.types";
import { createClient } from "@/lib/supabase/server";

export type PropertyCreateState = {
  error: string | null;
  success: boolean;
};

export type PropertyDeleteState = {
  error: string | null;
};

function formString(formData: FormData, key: string): string {
  const value = formData.get(key);
  return typeof value === "string" ? value.trim() : "";
}

export async function createPropertyAction(
  _previousState: PropertyCreateState,
  formData: FormData,
): Promise<PropertyCreateState> {
  const supabase = await createClient();
  const { data: { user }, error: userError } = await supabase.auth.getUser();
  if (userError || !user) redirect("/login");
  const { data: { session }, error: sessionError } = await supabase.auth.getSession();
  if (sessionError || !session || session.user.id !== user.id) redirect("/login");

  const title = formString(formData, "title");
  const type = formString(formData, "type");
  const address = formString(formData, "address");
  const rateText = formString(formData, "rate");
  const occupancyText = formString(formData, "occupancy");
  const rate = Number(rateText);
  const occupancy = occupancyText === "" ? 0 : Number(occupancyText);
  if (!type || !title || !address || !rateText || !Number.isFinite(rate) || rate < 0) {
    return { error: "Enter a property type, title, address, and a valid non-negative rate.", success: false };
  }
  if (!Number.isInteger(occupancy) || occupancy < 0 || occupancy > 32767) {
    return { error: "Occupancy must be a whole number between 0 and 32767.", success: false };
  }

  const images = formData.getAll("images").filter(
    (value): value is File => typeof value !== "string" && value.size > 0,
  );
  if (images.length > 5) {
    return { error: "Choose no more than 5 images.", success: false };
  }
  if (images.some((file) => file.size > 10 * 1024 * 1024)) {
    return { error: "Each image must be 10 MB or smaller.", success: false };
  }

  let imageURLs: string[] = [];
  if (images.length > 0) {
    const { urls, error: uploadError } = await uploadAuthenticatedPropertyImages(session.access_token, images);
    if (uploadError || !urls) return { error: uploadError ?? "Images could not be uploaded.", success: false };
    imageURLs = urls;
  }

  const property: NewProperty = {
    type,
    title,
    description: formString(formData, "description") || null,
    address,
    rate,
    amenities: formString(formData, "amenities").split(",").map((value) => value.trim()).filter(Boolean),
    availability: formData.get("availability") === "on",
    occupancy,
    tp_reference: formString(formData, "tp_reference"),
    image_url: imageURLs,
  };
  const { property: created, error } = await createAuthenticatedProperty(session.access_token, property);
  if (error || !created) return { error: error ?? "The property could not be created.", success: false };

  revalidatePath("/properties");
  return { error: null, success: true };
}

export async function updatePropertyAction(
  _previousState: PropertyCreateState,
  formData: FormData,
): Promise<PropertyCreateState> {
  const supabase = await createClient();
  const { data: { user }, error: userError } = await supabase.auth.getUser();
  if (userError || !user) redirect("/login");
  const { data: { session }, error: sessionError } = await supabase.auth.getSession();
  if (sessionError || !session || session.user.id !== user.id) redirect("/login");

  const propertyId = formString(formData, "property_id");
  if (!propertyId) return { error: "Property ID is missing.", success: false };
  const { property: current, error: propertyError } = await getAuthenticatedProperty(
    session.access_token,
    propertyId,
  );
  if (!current) return { error: propertyError ?? "Property not found.", success: false };

  const title = formString(formData, "title");
  const type = formString(formData, "type");
  const address = formString(formData, "address");
  const rateText = formString(formData, "rate");
  const occupancyText = formString(formData, "occupancy");
  const rate = Number(rateText);
  const occupancy = occupancyText === "" ? 0 : Number(occupancyText);
  if (!type || !title || !address || !rateText || !Number.isFinite(rate) || rate < 0) {
    return { error: "Enter a property type, title, address, and a valid non-negative rate.", success: false };
  }
  if (!Number.isInteger(occupancy) || occupancy < 0 || occupancy > 32767) {
    return { error: "Occupancy must be a whole number between 0 and 32767.", success: false };
  }

  const selectedImages = new Set(
    formData.getAll("keep_image_url").filter((value): value is string => typeof value === "string"),
  );
  const imageURLs = (current.image_url ?? []).filter((url) => selectedImages.has(url));
  const images = formData.getAll("images").filter(
    (value): value is File => typeof value !== "string" && value.size > 0,
  );
  if (images.length > 5) {
    return { error: "Choose no more than 5 new images.", success: false };
  }
  if (images.some((file) => file.size > 10 * 1024 * 1024)) {
    return { error: "Each image must be 10 MB or smaller.", success: false };
  }
  if (images.length > 0) {
    const { urls, error: uploadError } = await uploadAuthenticatedPropertyImages(session.access_token, images);
    if (uploadError || !urls) return { error: uploadError ?? "Images could not be uploaded.", success: false };
    imageURLs.push(...urls);
  }

  const property: NewProperty = {
    type,
    title,
    description: formString(formData, "description") || null,
    address,
    rate,
    amenities: formString(formData, "amenities").split(",").map((value) => value.trim()).filter(Boolean),
    availability: formData.get("availability") === "on",
    occupancy,
    tp_reference: formString(formData, "tp_reference"),
    image_url: imageURLs,
  };
  const { property: updated, error } = await updateAuthenticatedProperty(
    session.access_token,
    propertyId,
    property,
  );
  if (error || !updated) return { error: error ?? "The property could not be updated.", success: false };

  revalidatePath("/properties");
  revalidatePath(`/properties/${propertyId}/edit`);
  return { error: null, success: true };
}

export async function deletePropertyAction(
  _previousState: PropertyDeleteState,
  formData: FormData,
): Promise<PropertyDeleteState> {
  const supabase = await createClient();
  const { data: { user }, error: userError } = await supabase.auth.getUser();
  if (userError || !user) redirect("/login");
  const { data: { session }, error: sessionError } = await supabase.auth.getSession();
  if (sessionError || !session || session.user.id !== user.id) redirect("/login");

  const propertyId = formString(formData, "property_id");
  if (!propertyId) return { error: "Property ID is missing." };
  const { error } = await deleteAuthenticatedProperty(session.access_token, propertyId);
  if (error) return { error };

  revalidatePath("/properties");
  redirect("/properties");
}
