import { ShoppingCart, Zap } from "lucide-react";
import type { Pet } from "../types/pet";

interface PetCardProps {
  pet: Pet;
  isInCart: boolean;
  isBusy: boolean;
  onAddToCart: (pet: Pet) => void;
  onPurchaseNow: (pet: Pet) => void;
}

export function PetCard({
  pet,
  isInCart,
  isBusy,
  onAddToCart,
  onPurchaseNow,
}: PetCardProps) {
  return (
    <article className="pet-card">
      <div className="pet-image-wrap">
        <img
          src={pet.pictureUrl}
          alt={pet.name}
          className="pet-image"
          onError={(event) => {
            event.currentTarget.src =
              "https://placehold.co/600x400?text=Pet+Photo";
          }}
        />
        <span className="species-pill">{pet.species}</span>
      </div>

      <div className="pet-card-body">
        <div>
          <h3>{pet.name}</h3>
          <p className="pet-age">{pet.age} human years old</p>
        </div>

        <p className="pet-description">{pet.description}</p>

        <div className="pet-actions">
          <button
            className="secondary-button"
            disabled={isInCart || isBusy}
            onClick={() => onAddToCart(pet)}
          >
            <ShoppingCart size={17} />
            {isInCart ? "In cart" : "Add to cart"}
          </button>

          <button
            className="primary-button"
            disabled={isBusy}
            onClick={() => onPurchaseNow(pet)}
          >
            <Zap size={17} />
            Buy now
          </button>
        </div>
      </div>
    </article>
  );
}