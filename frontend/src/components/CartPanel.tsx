import { ShoppingBag, Trash2 } from "lucide-react";
import type { Pet } from "../types/pet";

interface CartPanelProps {
  pets: Pet[];
  isCheckingOut: boolean;
  onRemove: (petId: string) => void;
  onCheckout: () => void;
  onClear: () => void;
}

export function CartPanel({
  pets,
  isCheckingOut,
  onRemove,
  onCheckout,
  onClear,
}: CartPanelProps) {
  return (
    <aside className="cart-panel">
      <div className="cart-header">
        <div>
          <p className="eyebrow">Your cart</p>
          <h2>{pets.length} pet{pets.length === 1 ? "" : "s"}</h2>
        </div>
        <ShoppingBag size={26} />
      </div>

      {pets.length === 0 ? (
        <p className="cart-empty">Add pets to your cart and checkout when ready.</p>
      ) : (
        <>
          <div className="cart-list">
            {pets.map((pet) => (
              <div className="cart-item" key={pet.id}>
                <div>
                  <strong>{pet.name}</strong>
                  <span>{pet.species}</span>
                </div>

                <button
                  className="icon-button"
                  onClick={() => onRemove(pet.id)}
                  aria-label={`Remove ${pet.name} from cart`}
                >
                  <Trash2 size={16} />
                </button>
              </div>
            ))}
          </div>

          <div className="cart-actions">
            <button
              className="primary-button full-width"
              disabled={isCheckingOut}
              onClick={onCheckout}
            >
              {isCheckingOut ? "Checking out..." : "Checkout cart"}
            </button>

            <button
              className="ghost-button full-width"
              disabled={isCheckingOut}
              onClick={onClear}
            >
              Clear cart
            </button>
          </div>
        </>
      )}
    </aside>
  );
}