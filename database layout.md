## Table `managers`

### Columns

| Name | Type | Constraints |
|------|------|-------------|
| `id` | `int8` | Primary Identity |
| `manager_id` | `uuid` |  Unique |
| `first_name` | `text` |  |
| `last_name` | `text` |  |
| `created_at` | `timestamptz` |  |

## Table `travelers`

### Columns

| Name | Type | Constraints |
|------|------|-------------|
| `id` | `int8` | Primary Identity |
| `first_name` | `text` |  |
| `last_name` | `text` |  |
| `physical_address` | `text` |  |
| `phone_number` | `text` |  |
| `profile_image_url` | `text` |  Nullable |
| `created_at` | `timestamptz` |  |

## Table `properties`

### Columns

| Name | Type | Constraints |
|------|------|-------------|
| `id` | `int8` | Primary Identity |
| `property_id` | `uuid` |  |
| `title` | `text` |  |
| `description` | `text` |  Nullable |
| `address` | `text` |  |
| `rate` | `numeric` |  |
| `amenities` | `_text` |  Nullable |
| `availability` | `bool` |  Nullable |
| `occupancy` | `int2` |  |
| `tp_reference` | `varchar` |  |
| `image_url` | `_text` |  |
| `created_at` | `timestamptz` |  |
| `manager_id` | `int8` |  |
| `type` | `text` |  Nullable |

## Table `rented_properties`

### Columns

| Name | Type | Constraints |
|------|------|-------------|
| `id` | `int8` | Primary Identity |
| `created_at` | `timestamptz` |  |
| `rent_id` | `uuid` |  |
| `property_id` | `int8` |  |
| `traveler_id` | `int8` |  |
| `rented_at` | `timestamptz` |  |
| `checkin_at` | `timestamptz` |  |
| `checkout_at` | `timestamptz` |  |

## Table `payments`

### Columns

| Name | Type | Constraints |
|------|------|-------------|
| `id` | `int8` | Primary Identity |
| `created_at` | `timestamptz` |  |
| `payment_id` | `uuid` |  |
| `rent_id` | `int8` |  Nullable |
| `payment_provider` | `varchar` |  |
| `payment_method` | `varchar` |  |
| `amount` | `numeric` |  |
| `discount` | `numeric` |  Nullable |
| `status` | `varchar` |  |

## Table `reservation_requests`

| Name | Type | Constraints |
|------|------|-------------|
| `id` | `int8` | Primary Identity |
| `reservation_id` | `int8` | Required; references `rented_properties.id`, cascades on delete |
| `source` | `text` | Required third-party provider/channel |
| `external_request_id` | `text` | Nullable; unique with `source` when supplied |
| `request_text` | `text` | Required |
| `created_at` | `timestamptz` | Required; defaults to current time |

Only the reservation is related directly. Its property is available through
`rented_properties.property_id`; there is no traveler relation.

### RLS Policies

| Policy | Command | Roles | Action | USING | WITH CHECK |
|--------|---------|-------|--------|-------|------------|
| `reservation_requests_select_authenticated` | SELECT | authenticated | PERMISSIVE | `true` | — |

## RLS Policies

### `payments`

| Policy | Command | Roles | Action | USING | WITH CHECK |
|--------|---------|-------|--------|-------|------------|
| `Data Layer All Policy` | ALL | anon, authenticated | PERMISSIVE | `true` | `true` |

### `managers`

| Policy | Command | Roles | Action | USING | WITH CHECK |
|--------|---------|-------|--------|-------|------------|
| `Data Layer Client All Policy` | ALL | anon | PERMISSIVE | `true` | `true` |
| `authes` | ALL | authenticated | PERMISSIVE | `true` | — |

### `travelers`

| Policy | Command | Roles | Action | USING | WITH CHECK |
|--------|---------|-------|--------|-------|------------|
| `Data Layer All Policy` | ALL | anon, authenticated | PERMISSIVE | `true` | `true` |

### `rented_properties`

| Policy | Command | Roles | Action | USING | WITH CHECK |
|--------|---------|-------|--------|-------|------------|
| `Anon All whahahaha` | ALL | anon, authenticated | PERMISSIVE | `true` | `true` |

### `properties`

| Policy | Command | Roles | Action | USING | WITH CHECK |
|--------|---------|-------|--------|-------|------------|
| `Data Layer Client All Policy` | ALL | anon, authenticated | PERMISSIVE | `true` | `true` |

