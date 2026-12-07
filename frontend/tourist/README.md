# Tourist client

## Setup

Copy `.env.example` to `.env.local` and set the Supabase project URL and public anon key. Never put a service-role key in this app.

```bash
npm install
npm run dev
```

The tourist login uses Supabase email/password Auth. Create/enable that provider in Supabase Authentication. Successful sign-in returns to `/explore`.

The current gateway exposes tourist and manager CRUD routes, but no property-search route yet. The Explore screen therefore remains a safe client shell until the property endpoint and response contract are supplied.
