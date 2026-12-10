import { formatPaymentAmount, formatPaymentDate, sortPayments } from "@/lib/payment-utils";
import type { PaymentRow } from "@/lib/supabase/database.types";

export function PaymentsList({
  payments,
  error,
}: {
  payments: PaymentRow[] | null;
  error: string | null;
}) {
  const sortedPayments = sortPayments(payments ?? []);

  return (
    <section className="panel property-list">
      <div className="panel-heading">
        <h2>Payment records</h2>
        {payments && <span className="coming-soon">{payments.length} {payments.length === 1 ? "payment" : "payments"}</span>}
      </div>
      {error
        ? <p className="property-list-message" role="alert">{error}</p>
        : sortedPayments.length
          ? <div className="demo-table-scroll">
            <table className="demo-table">
              <thead>
                <tr>
                  <th scope="col">Payment ID</th>
                  <th scope="col">Reservation</th>
                  <th scope="col">Provider</th>
                  <th scope="col">Method</th>
                  <th scope="col">Amount</th>
                  <th scope="col">Discount</th>
                  <th scope="col">Status</th>
                  <th scope="col">Created</th>
                </tr>
              </thead>
              <tbody>
                {sortedPayments.map((payment) => (
                  <tr key={payment.payment_id}>
                    <td><code>{payment.payment_id}</code></td>
                    <td>{payment.rent_id ?? "—"}</td>
                    <td>{payment.payment_provider}</td>
                    <td>{payment.payment_method}</td>
                    <td>{formatPaymentAmount(payment.amount)}</td>
                    <td>{payment.discount === null ? "—" : formatPaymentAmount(payment.discount)}</td>
                    <td><span className="demo-status">{payment.status}</span></td>
                    <td><time dateTime={payment.created_at}>{formatPaymentDate(payment.created_at)}</time></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          : <p className="property-list-message">No payments are available to this manager account.</p>}
    </section>
  );
}
