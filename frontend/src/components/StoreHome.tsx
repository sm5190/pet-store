import { Store } from "lucide-react";
import type { Storefront } from "../types/auth";

interface StoreHomeProps {
  stores: Storefront[];
  onSelectStore: (storeId: string) => void;
}

export function StoreHome({ stores, onSelectStore }: StoreHomeProps) {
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

      <div className="store-grid">
        {stores.map((store) => (
          <button
            className="store-card"
            key={store.id}
            onClick={() => onSelectStore(store.id)}
          >
            <Store size={28} />
            <h2>{store.name}</h2>
            <p>{store.description}</p>
            <span>Open store</span>
          </button>
        ))}
      </div>
    </section>
  );
}