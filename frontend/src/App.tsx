import { useCallback, useEffect, useMemo, useState } from "react";
import { AlertCircle, CheckCircle2, PawPrint, RefreshCcw } from "lucide-react";
import type { Pet } from "./types/pet";
import { checkoutCart, fetchAvailablePets, purchasePet } from "./api/petApi";
import { PetCard } from "./components/PetCard";
import { CartPanel } from "./components/CartPanel";
import { EmptyState } from "./components/EmptyState";

function App() {
  const [pets, setPets] = useState<Pet[]>([]);
  const [cart, setCart] = useState<Pet[]>([]);
  const [loading, setLoading] = useState(true);
  const [busyPetId, setBusyPetId] = useState<string | null>(null);
  const [checkingOut, setCheckingOut] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");
  const [successMessage, setSuccessMessage] = useState("");

  const cartIds = useMemo(() => new Set(cart.map((pet) => pet.id)), [cart]);

  const loadPets = useCallback(async () => {
    try {
      setLoading(true);
      setErrorMessage("");

      const availablePets = await fetchAvailablePets();
      setPets(availablePets);

      setCart((currentCart) =>
        currentCart.filter((cartPet) =>
          availablePets.some((availablePet) => availablePet.id === cartPet.id)
        )
      );
    } catch (error) {
      setErrorMessage(toReadableError(error));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
  let ignore = false;

  async function loadInitialPets() {
    try {
      setLoading(true);
      setErrorMessage("");

      const availablePets = await fetchAvailablePets();

      if (ignore) {
        return;
      }

      setPets(availablePets);

      setCart((currentCart) =>
        currentCart.filter((cartPet) =>
          availablePets.some((availablePet) => availablePet.id === cartPet.id)
        )
      );
    } catch (error) {
      if (!ignore) {
        setErrorMessage(toReadableError(error));
      }
    } finally {
      if (!ignore) {
        setLoading(false);
      }
    }
  }

  void loadInitialPets();

  return () => {
    ignore = true;
  };
}, []);

  function addToCart(pet: Pet) {
    setErrorMessage("");
    setSuccessMessage("");

    setCart((currentCart) => {
      if (currentCart.some((item) => item.id === pet.id)) {
        return currentCart;
      }

      return [...currentCart, pet];
    });
  }

  function removeFromCart(petId: string) {
    setCart((currentCart) => currentCart.filter((pet) => pet.id !== petId));
  }

  async function handlePurchaseNow(pet: Pet) {
    try {
      setBusyPetId(pet.id);
      setErrorMessage("");
      setSuccessMessage("");

      await purchasePet(pet.id);

      setPets((currentPets) =>
        currentPets.filter((currentPet) => currentPet.id !== pet.id)
      );

      setCart((currentCart) =>
        currentCart.filter((cartPet) => cartPet.id !== pet.id)
      );

      setSuccessMessage(`${pet.name} was purchased successfully.`);
    } catch (error) {
      setErrorMessage(toReadableError(error));
      await loadPets();
    } finally {
      setBusyPetId(null);
    }
  }

  async function handleCheckout() {
    if (cart.length === 0) {
      return;
    }

    try {
      setCheckingOut(true);
      setErrorMessage("");
      setSuccessMessage("");

      const purchasedPets = await checkoutCart(cart.map((pet) => pet.id));
      const purchasedPetIds = new Set(purchasedPets.map((pet) => pet.id));

      setPets((currentPets) =>
        currentPets.filter((pet) => !purchasedPetIds.has(pet.id))
      );

      setCart([]);
      setSuccessMessage(
        `Checkout complete. Purchased ${purchasedPets.length} pet${
          purchasedPets.length === 1 ? "" : "s"
        }.`
      );
    } catch (error) {
      setErrorMessage(toReadableError(error));
      await loadPets();
    } finally {
      setCheckingOut(false);
    }
  }

  return (
    <main className="page-shell">
      <section className="hero">
        <div>
          <div className="brand-row">
            <span className="brand-icon">
              <PawPrint size={24} />
            </span>
            <span>Pet Store</span>
          </div>

          <h1>Find your next tiny best friend.</h1>
          <p>
            Browse pets currently available in this merchant store. Purchase one
            instantly or collect a few in your cart and checkout together.
          </p>
        </div>

        <button className="refresh-button" onClick={loadPets} disabled={loading}>
          <RefreshCcw size={17} />
          Refresh
        </button>
      </section>

      {errorMessage && (
        <div className="alert error-alert">
          <AlertCircle size={20} />
          <span>{errorMessage}</span>
        </div>
      )}

      {successMessage && (
        <div className="alert success-alert">
          <CheckCircle2 size={20} />
          <span>{successMessage}</span>
        </div>
      )}

      <section className="content-grid">
        <div>
          <div className="section-heading">
            <p className="eyebrow">Available pets</p>
            <h2>{loading ? "Loading pets..." : `${pets.length} available`}</h2>
          </div>

          {loading ? (
            <div className="loading-grid">
              {Array.from({ length: 6 }).map((_, index) => (
                <div className="skeleton-card" key={index} />
              ))}
            </div>
          ) : pets.length === 0 ? (
            <EmptyState />
          ) : (
            <div className="pet-grid">
              {pets.map((pet) => (
                <PetCard
                  key={pet.id}
                  pet={pet}
                  isInCart={cartIds.has(pet.id)}
                  isBusy={busyPetId === pet.id}
                  onAddToCart={addToCart}
                  onPurchaseNow={handlePurchaseNow}
                />
              ))}
            </div>
          )}
        </div>

        <CartPanel
          pets={cart}
          isCheckingOut={checkingOut}
          onRemove={removeFromCart}
          onCheckout={handleCheckout}
          onClear={() => setCart([])}
        />
      </section>
    </main>
  );
}

function toReadableError(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }

  return "Something went wrong. Please refresh the page and try again.";
}

export default App;