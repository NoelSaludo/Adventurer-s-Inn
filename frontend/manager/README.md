This is a [Next.js](https://nextjs.org) project bootstrapped with [`create-next-app`](https://nextjs.org/docs/app/api-reference/cli/create-next-app).

## Getting Started

First, run the development server:

```bash
npm run dev
# or
yarn dev
# or
pnpm dev
# or
bun dev
```

Open [http://localhost:3000](http://localhost:3000) with your browser to see the result.

You can start editing the page by modifying `app/page.tsx`. The page auto-updates as you edit the file.

This project uses [`next/font`](https://nextjs.org/docs/app/building-your-application/optimizing/fonts) to automatically optimize and load [Geist](https://vercel.com/font), a new font family for Vercel.

## Learn More

To learn more about Next.js, take a look at the following resources:

- [Next.js Documentation](https://nextjs.org/docs) - learn about Next.js features and API.
- [Learn Next.js](https://nextjs.org/learn) - an interactive Next.js tutorial.

You can check out [the Next.js GitHub repository](https://github.com/vercel/next.js) - your feedback and contributions are welcome!

## Deploy on Vercel

The easiest way to deploy your Next.js app is to use the [Vercel Platform](https://vercel.com/new?utm_medium=default-template&filter=next.js&utm_source=create-next-app&utm_campaign=create-next-app-readme) from the creators of Next.js.

Check out our [Next.js deployment documentation](https://nextjs.org/docs/app/building-your-application/deploying) for more details.

## Manager authentication

The manager client uses Supabase Auth with a UUID-first login experience. The UUID is mapped internally to a deterministic synthetic email:

`<manager_uuid>@manager.adventurers-inn.internal`

Managers never enter or see that synthetic email. The UUID in the authenticated email identifies the manager profile. Login uses only the public Supabase URL and publishable key; no service-role key belongs in this application. Provisioning is a separate trusted operation. An administrator/backend must create the existing `managers` row (`manager_id`, `first_name`, `last_name`, `created_at`) and the Supabase Auth user using the synthetic email and assigned password. The `managers` RLS policy should restrict reads to the authenticated manager, using this predicate:

```sql
manager_id::text = split_part(lower(auth.jwt() ->> 'email'), '@', 1)
and split_part(lower(auth.jwt() ->> 'email'), '@', 2) = 'manager.adventurers-inn.internal'
```

Update any existing `app_metadata.manager_id`-based policy to use the email claim instead.

Set `NEXT_PUBLIC_SUPABASE_URL` and `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY` in `.env.local` using the values from your Supabase project, then run `npm install` and `npm run dev`. Open `http://localhost:3000/login`.

The client does not create accounts, set metadata, or bypass RLS. The dashboard sends the Supabase session access token to the Go gateway as a bearer token. Set `MANAGER_GATEWAY_URL` in the manager server environment when the gateway is not available at `http://localhost:8080`. The gateway validates each token with Supabase Auth and forwards it to PostgREST so the existing RLS policy remains in effect.

Authenticated Go gateway requests are centralized in `lib/manager-data.ts`. Use `managerApi.get`, `managerApi.post`, `managerApi.put`, and `managerApi.delete` with the access token and a gateway path. GET, POST, and PUT parse JSON responses; DELETE accepts the gateway's `204 No Content` response. The module sets the bearer token, serializes request bodies as JSON, disables caching, and throws `ManagerApiError` for unsuccessful HTTP responses.

The manager properties route uses the authenticated `GET /properties` gateway endpoint. Property rows are returned according to the caller's Supabase row-level security policies. The `/properties` route supports `is_rented` (`true` selects rows whose `availability` is false) and `type` query parameters for filtering. The listing's **Add new property** button opens `/properties/new`, where managers can create a property through `POST /properties`. Each property also has an **Update** action that opens a prefilled edit screen and a **Delete** action that asks for confirmation. The gateway provides authenticated `GET`, `PUT`, and `DELETE /properties/:id` endpoints and verifies that the property belongs to the signed-in manager before returning, updating, or deleting it. The update form preserves selected existing images and can add new uploads. The gateway derives the internal `managers.id` from the authenticated manager UUID for property creation, generates the property UUID and creation time, and forwards the user's bearer token so RLS remains active. The create form requires property type, title, address, and rate; description, amenities, availability, occupancy, TP reference, and up to five property images are also supported. Images must be JPEG, PNG, GIF, or WebP and no larger than 10 MB each. The gateway uploads images to the public `property-images` Supabase Storage bucket under the authenticated user's UUID and saves the returned URLs in the property's `image_url` list. Run `database/property_images_storage.sql` in the Supabase SQL editor before enabling uploads. To use a different bucket, set `PROPERTY_IMAGES_BUCKET` in the gateway environment and update the bucket ID in that SQL script and its insert policy to match. Availability defaults to true and occupancy to zero. Restart or redeploy the Go gateway after updating its routes so the running server includes the current property endpoints.

The reservations list uses the authenticated `GET /reservations` endpoint, which returns rows from `rented_properties` subject to the same RLS policies. Each reservation's request list is collapsed by default and can be expanded from its highlighted header; the arrow points right when closed and down when open. Channel Sync displays clearly labeled sample connections, property mappings, and sync activity; it is not connected to channel APIs. API Access displays illustrative, non-functional credentials, gateway endpoint references, and usage rows; no API key or usage logging is configured. Rooms and Availability are not currently exposed as manager routes.

The Activity log loads reservation requests from the authenticated `GET /reservation-requests?page=1&sort=desc` endpoint. It returns 10 requests per page ordered by creation time and ID; `sort=asc` reverses the order. The response includes `page`, `page_size`, `sort`, and `total` metadata. The manager client displays request text, source, reservation ID, and timestamp with sort and previous/next controls. The Payments tab loads rows from authenticated `GET /payments`, displays payment method, provider, amount, status, reservation ID, discount, and timestamp, and supports ascending and descending sorting. The dedicated Payments screen at `/payments` displays payment identifiers and details available to the authenticated manager. API-call activity remains empty until its backend log source is available.
