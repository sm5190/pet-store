import { Store } from "lucide-react";
import type { Storefront } from "../types/auth";

interface StoreHomeProps {
  stores: Storefront[];
  loading: boolean;
  onSelectStore: (storeId: string) => void;
}

export function StoreHome({ stores, loading, onSelectStore }: StoreHomeProps) {
  return (
    <section className="home-page">
      <div className="home-hero">
        <p className="eyebrow">Customer storefront</p>
        <h1>Choose a merchant store.</h1>
        <p>
          Browse available pets from each merchant store. Add pets to separate
          carts, then sign in when you are ready to buy.
        </p>
      </div>

      {loading ? (
        <div className="loading-grid">
          {Array.from({ length: 2 }).map((_, index) => (
            <div className="skeleton-card" key={index} />
          ))}
        </div>
      ) : stores.length === 0 ? (
        <div className="empty-state">
          <h2>No stores available yet.</h2>
          <p>Please seed the backend database and refresh this page.</p>
        </div>
      ) : (
        <div className="store-grid">
          {stores.map((store) => (
            <button
              className="store-card"
              key={store.id}
              onClick={() => onSelectStore(store.id)}
            >
              <Store size={28} />
              <h2>{store.name}</h2>
              <p>Browse available pets from this merchant store.</p>
              <span>Open store</span>
            </button>
          ))}
        </div>
      )}
    </section>
  );
}