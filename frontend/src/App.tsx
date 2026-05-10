import { useCallback, useEffect, useMemo, useState } from "react";
import { AlertCircle, CheckCircle2, LogOut, PawPrint, RefreshCcw } from "lucide-react";
import type { CustomerSession } from "./types/auth";
import type { Pet } from "./types/pet";
import { checkoutCart, fetchAvailablePets, purchasePet } from "./api/petApi";
import { PetCard } from "./components/PetCard";
import { CartPanel } from "./components/CartPanel";
import { EmptyState } from "./components/EmptyState";
import { LoginScreen } from "./components/LoginScreen";

function App() {
  const [session, setSession] = useState<CustomerSession | null>(null);
  const [pets, setPets] = useState<Pet[]>([]);
  const [cart, setCart] = useState<Pet[]>([]);
  const [loading, setLoading] = useState(false);
  const [busyPetId, setBusyPetId] = useState<string | null>(null);
  const [checkingOut, setCheckingOut] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");
  const [successMessage, setSuccessMessage] = useState("");

  const cartIds = useMemo(() => new Set(cart.map((pet) => pet.id)), [cart]);

  const loadPets = useCallback(
    async (activeSession: CustomerSession) => {
      try {
        setLoading(true);
        setErrorMessage("");

        const availablePets = await fetchAvailablePets(activeSession);
        setPets(availablePets);

        setCart((currentCart) =>
          currentCart.filter((cartPet) =>
            availablePets.some((availablePet) => availablePet.id === cartPet.id)
          )
        );
      } catch (error) {
        setPets([]);
        setCart([]);
        setErrorMessage(toReadableError(error));
      } finally {
        setLoading(false);
      }
    },
    []
  );

  useEffect(() => {
    if (!session) {
      return;
    }

    let ignore = false;

    async function loadInitialPets() {
      try {
        setLoading(true);
        setErrorMessage("");

        const availablePets = await fetchAvailablePets(session);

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
          setPets([]);
          setCart([]);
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
  }, [session]);

  async function handleLogin(nextSession: CustomerSession) {
    setSession(nextSession);
    setSuccessMessage("");
    setErrorMessage("");
  }

  function handleLogout() {
    setSession(null);
    setPets([]);
    setCart([]);
    setErrorMessage("");
    setSuccessMessage("");
  }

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
    if (!session) {
      return;
    }

    try {
      setBusyPetId(pet.id);
      setErrorMessage("");
      setSuccessMessage("");

      await purchasePet(session, pet.id);

      setPets((currentPets) =>
        currentPets.filter((currentPet) => currentPet.id !== pet.id)
      );

      setCart((currentCart) =>
        currentCart.filter((cartPet) => cartPet.id !== pet.id)
      );

      setSuccessMessage(`${pet.name} was purchased successfully.`);
    } catch (error) {
      setErrorMessage(toReadableError(error));
      await loadPets(session);
    } finally {
      setBusyPetId(null);
    }
  }

  async function handleCheckout() {
    if (!session || cart.length === 0) {
      return;
    }

    try {
      setCheckingOut(true);
      setErrorMessage("");
      setSuccessMessage("");

      const purchasedPets = await checkoutCart(
        session,
        cart.map((pet) => pet.id)
      );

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
      await loadPets(session);
    } finally {
      setCheckingOut(false);
    }
  }

  if (!session) {
    return (
      <LoginScreen
        errorMessage={errorMessage}
        isLoading={loading}
        onLogin={handleLogin}
      />
    );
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
            Browsing store <strong>{session.storeId}</strong> as{" "}
            <strong>{session.username}</strong>. Purchase one instantly or
            collect a few in your cart and checkout together.
          </p>
        </div>

        <div className="hero-actions">
          <button
            className="refresh-button"
            onClick={() => loadPets(session)}
            disabled={loading}
          >
            <RefreshCcw size={17} />
            Refresh
          </button>

          <button className="refresh-button" onClick={handleLogout}>
            <LogOut size={17} />
            Logout
          </button>
        </div>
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