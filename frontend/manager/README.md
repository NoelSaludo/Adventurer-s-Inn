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
