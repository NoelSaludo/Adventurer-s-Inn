export type ManagerRow = {
  manager_id: string;
  first_name: string;
  last_name: string;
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
