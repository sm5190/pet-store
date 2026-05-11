import type { Pet } from "../types/pet";

export type PendingPurchase =
  | { type: "single"; storeId: string; pets: Pet[] }
  | { type: "cart"; storeId: string; pets: Pet[] }
  | null;

interface ConfirmPurchaseModalProps {
  pendingPurchase: Exclude<PendingPurchase, null>;
  getStoreName: (storeId: string) => string;
  onClose: () => void;
  onConfirm: () => void;
  isSubmitting: boolean;
}

export function ConfirmPurchaseModal({
  pendingPurchase,
  getStoreName,
  onClose,
  onConfirm,
  isSubmitting,
}: ConfirmPurchaseModalProps) {
  const title =
    pendingPurchase.type === "single" ? "Confirm purchase" : "Confirm checkout";

  return (
    <div className="modal-backdrop">
      <section className="confirm-modal">
        <div className="confirm-header">
          <div>
            <p className="eyebrow">Order review</p>
            <h2>{title}</h2>
          </div>

          <button className="icon-button" onClick={onClose}>
            ×
          </button>
        </div>

        <p className="confirm-subtitle">
          Review your pets from{" "}
          <strong>{getStoreName(pendingPurchase.storeId)}</strong> before
          completing the purchase.
        </p>

        <div className="confirm-list">
          {pendingPurchase.pets.map((pet) => (
            <div className="confirm-item" key={pet.id}>
              <img src={pet.pictureUrl} alt={pet.name} />
              <div>
                <strong>{pet.name}</strong>
                <span>
                  {pet.species} · {pet.age} human years old
                </span>
              </div>
            </div>
          ))}
        </div>

        <div className="confirm-summary">
          <span>Total</span>
          <strong>Free</strong>
        </div>

        <div className="confirm-actions">
          <button className="ghost-button full-width" onClick={onClose}>
            Cancel
          </button>

          <button
            className="primary-button full-width"
            disabled={isSubmitting}
            onClick={onConfirm}
          >
            {isSubmitting ? "Processing..." : "Confirm purchase"}
          </button>
        </div>
      </section>
    </div>
  );
}