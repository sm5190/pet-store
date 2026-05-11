import {
  Home,
  LogIn,
  LogOut,
  PawPrint,
  ShoppingCart,
  Trash2,
} from "lucide-react";
import { useState } from "react";
import type { CustomerSession, Storefront } from "../types/auth";
import type { Pet } from "../types/pet";

type CartsByStore = Record<string, Pet[]>;

interface NavbarProps {
  stores: Storefront[];
  selectedStoreId: string | null;
  session: CustomerSession | null;
  carts: CartsByStore;
  totalCartCount: number;
  checkingOutStoreId: string | null;
  onHome: () => void;
  onStoreSelect: (storeId: string) => void;
  onLoginClick: () => void;
  onLogout: () => void;
  onRemoveFromCart: (storeId: string, petId: string) => void;
  onClearCart: (storeId: string) => void;
  onCheckout: (storeId: string) => void;
}

export function Navbar({
  stores,
  selectedStoreId,
  session,
  carts,
  totalCartCount,
  checkingOutStoreId,
  onHome,
  onStoreSelect,
  onLoginClick,
  onLogout,
  onRemoveFromCart,
  onClearCart,
  onCheckout,
}: NavbarProps) {
  const [cartOpen, setCartOpen] = useState(false);

  const selectedStoreName =
    stores.find((store) => store.id === selectedStoreId)?.name ?? "";

  function handleHomeClick() {
    setCartOpen(false);
    onHome();
  }

  function handleStoreSelect(storeId: string) {
    setCartOpen(false);
    onStoreSelect(storeId);
  }

  return (
    <nav className="top-nav">
      <button className="nav-brand" onClick={handleHomeClick}>
        <PawPrint size={22} />
        <span>Pet Store</span>
      </button>

      <div className="nav-links">
        <button className="nav-link" onClick={handleHomeClick}>
          <Home size={16} />
          Home
        </button>

        <div className="store-selector">
          <span className="store-selector-label">Store</span>

          <select
            className="store-select"
            value={selectedStoreId ?? ""}
            aria-label="Select merchant store"
            onChange={(event) => {
              const nextStoreId = event.target.value;

              if (nextStoreId) {
                handleStoreSelect(nextStoreId);
              }
            }}
          >
            <option value="" disabled>
              {stores.length === 0 ? "Loading stores..." : "Choose a store"}
            </option>

            {stores.map((store) => (
              <option key={store.id} value={store.id}>
                {store.name}
              </option>
            ))}
          </select>

          {selectedStoreName && (
            <span className="store-selector-active">{selectedStoreName}</span>
          )}
        </div>
      </div>

      <div className="nav-actions">
        <div className="cart-menu">
          <button
            className="nav-link cart-button"
            onClick={() => setCartOpen((open) => !open)}
          >
            <ShoppingCart size={17} />
            Cart
            <span className="cart-count">{totalCartCount}</span>
          </button>

          {cartOpen && (
            <div className="cart-dropdown">
              <h3>Shopping carts</h3>

              {totalCartCount === 0 ? (
                <p className="cart-empty">Your carts are empty.</p>
              ) : (
                stores.map((store) => {
                  const storeCart = carts[store.id] ?? [];

                  if (storeCart.length === 0) {
                    return null;
                  }

                  return (
                    <div className="cart-store-group" key={store.id}>
                      <div className="cart-store-header">
                        <strong>{store.name}</strong>
                        <span>{storeCart.length} item(s)</span>
                      </div>

                      {storeCart.map((pet) => (
                        <div className="cart-item" key={pet.id}>
                          <div>
                            <strong>{pet.name}</strong>
                            <span>{pet.species}</span>
                          </div>

                          <button
                            className="icon-button"
                            aria-label={`Remove ${pet.name} from cart`}
                            onClick={() => onRemoveFromCart(store.id, pet.id)}
                          >
                            <Trash2 size={15} />
                          </button>
                        </div>
                      ))}

                      <div className="cart-actions">
                        <button
                          className="primary-button full-width"
                          disabled={checkingOutStoreId === store.id}
                          onClick={() => {
                            setCartOpen(false);
                            onCheckout(store.id);
                          }}
                        >
                          {checkingOutStoreId === store.id
                            ? "Checking out..."
                            : "Checkout"}
                        </button>

                        <button
                          className="ghost-button full-width"
                          onClick={() => onClearCart(store.id)}
                        >
                          Clear
                        </button>
                      </div>
                    </div>
                  );
                })
              )}
            </div>
          )}
        </div>

        {session ? (
          <button
            className="nav-link"
            onClick={() => {
              setCartOpen(false);
              onLogout();
            }}
          >
            <LogOut size={16} />
            Sign out
          </button>
        ) : (
          <button
            className="nav-link"
            onClick={() => {
              setCartOpen(false);
              onLoginClick();
            }}
          >
            <LogIn size={16} />
            Sign in
          </button>
        )}
      </div>
    </nav>
  );
}