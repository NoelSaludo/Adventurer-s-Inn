INSERT INTO public.payments (
    payment_id,
    rent_id,
    payment_provider,
    payment_method,
    amount,
    discount,
    status,
    created_at
)
SELECT
    mock.payment_id,
    mock.rent_id,
    mock.payment_provider,
    mock.payment_method,
    mock.amount,
    mock.discount,
    mock.status,
    mock.created_at
FROM (
    VALUES
        (
            '30000000-0000-4000-8000-000000000014'::uuid,
            14::bigint,
            'Stripe',
            'Card',
            450.00::numeric,
            25.00::numeric,
            'paid',
            '2026-12-01T10:15:00Z'::timestamptz
        ),
        (
            '30000000-0000-4000-8000-000000000015'::uuid,
            15::bigint,
            'PayPal',
            'PayPal',
            980.00::numeric,
            80.00::numeric,
            'pending',
            '2026-12-02T10:15:00Z'::timestamptz
        )
) AS mock (
    payment_id,
    rent_id,
    payment_provider,
    payment_method,
    amount,
    discount,
    status,
    created_at
)
WHERE NOT EXISTS (
    SELECT 1
    FROM public.payments AS existing
    WHERE existing.payment_id = mock.payment_id
);
