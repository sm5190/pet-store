import { PawPrint } from "lucide-react";

export function EmptyState() {
  return (
    <div className="empty-state">
      <PawPrint size={42} />
      <h2>No pets available right now</h2>
      <p>
        All pets from this store have either been purchased or removed by the
        merchant.
      </p>
    </div>
  );
}