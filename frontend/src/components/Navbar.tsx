import { Home, LogIn, LogOut, PawPrint, ShoppingCart, Trash2 } from "lucide-react";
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

  return (
    <nav className="top-nav">
      <button className="nav-brand" onClick={onHome}>
        <PawPrint size={22} />
        Pet Store
      </button>

      <div className="nav-links">
        <button className="nav-link" onClick={onHome}>
          <Home size={16} />
          Home
        </button>

        {stores.map((store) => (
          <button
            key={store.id}
            className={`nav-link ${
              selectedStoreId === store.id ? "nav-link-active" : ""
            }`}
            onClick={() => onStoreSelect(store.id)}
          >
            {store.name}
          </button>
        ))}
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
          <button className="nav-link" onClick={onLogout}>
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