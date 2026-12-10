export type ManagerRow = {
  manager_id: string;
  first_name: string;
  last_name: string;
  created_at: string;
};

export type PropertyRow = {
  property_id: string;
  manager_id: number;
  type: string | null;
  title: string;
  description: string | null;
  address: string;
  rate: number;
  amenities: string[] | null;
  availability: boolean;
  occupancy: number;
  tp_reference: string | null;
  image_url: string[] | null;
  created_at: string;
};

export type NewProperty = {
  type: string;
  title: string;
  description: string | null;
  address: string;
  rate: number;
  amenities: string[];
  availability: boolean;
  occupancy: number;
  tp_reference: string;
  image_url: string[];
};

export type ReservationRow = {
  rent_id: string;
  property_id: number;
  traveler_id: number;
  rented_at: string;
  checkin_at: string;
  checkout_at: string;
  created_at: string;
};

export type ReservationRequestRow = {
  id: number;
  reservation_id: number;
  source: string;
  external_request_id: string | null;
  request_text: string;
  created_at: string;
};

export type ReservationRequestPage = {
  requests: ReservationRequestRow[];
  page: number;
  page_size: number;
  sort: "asc" | "desc";
  total: number;
};

export type PaymentRow = {
  id: number;
  payment_id: string;
  rent_id: number | null;
  payment_provider: string;
  payment_method: string;
  amount: number;
  discount: number | null;
  status: string;
  created_at: string;
};

export type Database = {
  public: {
    Tables: {
      managers: {
        Row: ManagerRow;
        Insert: Partial<ManagerRow> & Pick<ManagerRow, "manager_id" | "first_name" | "last_name">;
        Update: Partial<ManagerRow>;
        Relationships: [];
      };
    };
    Views: Record<string, never>;
    Functions: Record<string, never>;
    Enums: Record<string, never>;
    CompositeTypes: Record<string, never>;
  };
};
