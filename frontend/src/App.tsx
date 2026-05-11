import { useCallback, useEffect, useMemo, useState } from "react";
import { AlertCircle, CheckCircle2, RefreshCcw, Store } from "lucide-react";
import { signupCustomer, validateCustomerSession } from "./api/authApi";
import { checkoutCart, fetchPublicStorePets, purchasePet } from "./api/petApi";
import { fetchPublicStores } from "./api/storeApi";
import { AuthModal } from "./components/AuthModal";
import {
  ConfirmPurchaseModal,
  type PendingPurchase,
} from "./components/ConfirmPurchaseModal";
import { EmptyState } from "./components/EmptyState";
import { Navbar } from "./components/Navbar";
import { PetCard } from "./components/PetCard";
import { StoreHome } from "./components/StoreHome";
import type { CustomerSession, Storefront } from "./types/auth";
import type { Pet } from "./types/pet";

const SESSION_KEY = "petstore_customer_session";
const CARTS_KEY = "petstore_store_carts";
const SELECTED_STORE_KEY = "petstore_selected_store";

type CartsByStore = Record<string, Pet[]>;
type AuthMode = "login" | "signup";
type LoadPetsOptions = {
  keepMessage?: boolean;
};

function App() {
  const [stores, setStores] = useState<Storefront[]>([]);
  const [storesLoading, setStoresLoading] = useState(false);

  const [selectedStoreId, setSelectedStoreId] = useState<string | null>(() =>
    readJSON<string | null>(SELECTED_STORE_KEY, null)
  );

  const [session, setSession] = useState<CustomerSession | null>(() =>
    readJSON<CustomerSession | null>(SESSION_KEY, null)
  );

  const [carts, setCarts] = useState<CartsByStore>(() =>
    readJSON<CartsByStore>(CARTS_KEY, {})
  );

  const [pets, setPets] = useState<Pet[]>([]);
  const [loading, setLoading] = useState(false);
  const [busyPetId, setBusyPetId] = useState<string | null>(null);
  const [checkingOutStoreId, setCheckingOutStoreId] = useState<string | null>(
    null
  );
  const [authMode, setAuthMode] = useState<AuthMode>("login");
  const [authModalOpen, setAuthModalOpen] = useState(false);
  const [pendingPurchase, setPendingPurchase] = useState<PendingPurchase>(null);
  const [errorMessage, setErrorMessage] = useState("");
  const [successMessage, setSuccessMessage] = useState("");

  const selectedStore =
    selectedStoreId && stores.length > 0
      ? stores.find((store) => store.id === selectedStoreId) ?? null
      : null;

  const currentCart = selectedStoreId ? carts[selectedStoreId] ?? [] : [];

  const currentCartIds = useMemo(
    () => new Set(currentCart.map((pet) => pet.id)),
    [currentCart]
  );

  const totalCartCount = Object.values(carts).reduce(
    (total, storeCart) => total + storeCart.length,
    0
  );

  useEffect(() => {
    async function loadStores() {
      try {
        setStoresLoading(true);
        setErrorMessage("");

        const publicStores = await fetchPublicStores();
        setStores(publicStores);
      } catch (error) {
        setErrorMessage(toReadableError(error));
      } finally {
        setStoresLoading(false);
      }
    }

    void loadStores();
  }, []);

  useEffect(() => {
    localStorage.setItem(CARTS_KEY, JSON.stringify(carts));
  }, [carts]);

  useEffect(() => {
    if (session) {
      localStorage.setItem(SESSION_KEY, JSON.stringify(session));
    } else {
      localStorage.removeItem(SESSION_KEY);
    }
  }, [session]);

  useEffect(() => {
    if (selectedStoreId) {
      localStorage.setItem(SELECTED_STORE_KEY, JSON.stringify(selectedStoreId));
    } else {
      localStorage.removeItem(SELECTED_STORE_KEY);
    }
  }, [selectedStoreId]);

  const loadPets = useCallback(
    async (options?: LoadPetsOptions) => {
      if (!selectedStoreId) {
        setPets([]);
        return;
      }

      const storeExists =
        stores.length === 0 ||
        stores.some((store) => store.id === selectedStoreId);

      if (!storeExists) {
        setPets([]);
        return;
      }

      try {
        setLoading(true);

        if (!options?.keepMessage) {
          setErrorMessage("");
        }

        const availablePets = await fetchPublicStorePets(selectedStoreId);
        setPets(availablePets);
      } catch (error) {
        setPets([]);
        setErrorMessage(toReadableError(error));
      } finally {
        setLoading(false);
      }
    },
    [selectedStoreId, stores]
  );

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadPets();
    }, 0);

    return () => window.clearTimeout(timer);
  }, [loadPets]);

  function selectStore(storeId: string) {
    setSelectedStoreId(storeId);
    setPets([]);
    setErrorMessage("");
    setSuccessMessage("");
  }

  function goHome() {
    setSelectedStoreId(null);
    setPets([]);
    setErrorMessage("");
    setSuccessMessage("");
  }

  async function handleLogin(nextSession: CustomerSession) {
    try {
      setLoading(true);
      setErrorMessage("");

      const validationStoreId = selectedStoreId ?? stores[0]?.id;

      if (!validationStoreId) {
        throw new Error("No store is available for login validation.");
      }

      await validateCustomerSession(nextSession, validationStoreId);

      setSession(nextSession);
      setAuthModalOpen(false);
      setSuccessMessage("Signed in successfully.");
    } catch (error) {
      setErrorMessage(toReadableError(error));
    } finally {
      setLoading(false);
    }
  }

  async function handleSignup(username: string, password: string) {
    try {
      setLoading(true);
      setErrorMessage("");

      const message = await signupCustomer(username, password);

      setAuthMode("login");
      setSuccessMessage(`${message} Please sign in.`);
    } catch (error) {
      setErrorMessage(toReadableError(error));
    } finally {
      setLoading(false);
    }
  }

  function logout() {
    setSession(null);
    setErrorMessage("");
    setSuccessMessage("Signed out. Your carts are still saved on this device.");
  }

  function addToCart(pet: Pet) {
    if (!selectedStoreId) {
      return;
    }

    setErrorMessage("");
    setSuccessMessage("");

    setCarts((existingCarts) => {
      const storeCart = existingCarts[selectedStoreId] ?? [];

      if (storeCart.some((item) => item.id === pet.id)) {
        return existingCarts;
      }

      return {
        ...existingCarts,
        [selectedStoreId]: [...storeCart, pet],
      };
    });
  }

  function removeFromCart(storeId: string, petId: string) {
    setCarts((existingCarts) => ({
      ...existingCarts,
      [storeId]: (existingCarts[storeId] ?? []).filter(
        (pet) => pet.id !== petId
      ),
    }));
  }

  function clearCart(storeId: string) {
    setCarts((existingCarts) => ({
      ...existingCarts,
      [storeId]: [],
    }));
  }

  function requestBuyNow(pet: Pet) {
    if (!selectedStoreId) {
      return;
    }

    setErrorMessage("");
    setSuccessMessage("");
    setBusyPetId(pet.id);

    setPendingPurchase({
      type: "single",
      storeId: selectedStoreId,
      pets: [pet],
    });

    if (!session) {
      setAuthMode("login");
      setAuthModalOpen(true);
    }
  }

  function requestCheckout(storeId: string) {
    const storeCart = carts[storeId] ?? [];

    if (storeCart.length === 0) {
      return;
    }

    setErrorMessage("");
    setSuccessMessage("");

    setPendingPurchase({
      type: "cart",
      storeId,
      pets: storeCart,
    });

    if (!session) {
      setAuthMode("login");
      setAuthModalOpen(true);
    }
  }

  async function confirmPurchase() {
    if (!session || !pendingPurchase) {
      return;
    }

    const { type, storeId, pets: purchasePets } = pendingPurchase;

    try {
      setCheckingOutStoreId(storeId);
      setErrorMessage("");
      setSuccessMessage("");

      if (type === "single") {
        const pet = purchasePets[0];

        await purchasePet(session, storeId, pet.id);

        if (storeId === selectedStoreId) {
          setPets((currentPets) =>
            currentPets.filter((currentPet) => currentPet.id !== pet.id)
          );
        }

        removeFromCart(storeId, pet.id);
        setSuccessMessage(`${pet.name} was purchased successfully.`);
      } else {
        const purchasedPets = await checkoutCart(
          session,
          storeId,
          purchasePets.map((pet) => pet.id)
        );

        const purchasedPetIds = new Set(purchasedPets.map((pet) => pet.id));

        if (storeId === selectedStoreId) {
          setPets((currentPets) =>
            currentPets.filter((pet) => !purchasedPetIds.has(pet.id))
          );
        }

        clearCart(storeId);
        setSuccessMessage(
          `Checkout complete for ${getStoreName(stores, storeId)}. Purchased ${
            purchasedPets.length
          } pet${purchasedPets.length === 1 ? "" : "s"}.`
        );
      }

      setPendingPurchase(null);
      setBusyPetId(null);
      await loadPets();
    } catch (error) {
      setErrorMessage(toReadableError(error));
      setSuccessMessage("");
      setPendingPurchase(null);
      setBusyPetId(null);
      await loadPets({ keepMessage: true });
    } finally {
      setCheckingOutStoreId(null);
    }
  }

  function closeAuthModal() {
    setAuthModalOpen(false);
    setBusyPetId(null);

    if (!session) {
      setPendingPurchase(null);
    }
  }

  return (
    <main className="app-shell">
      <Navbar
        stores={stores}
        selectedStoreId={selectedStoreId}
        session={session}
        carts={carts}
        totalCartCount={totalCartCount}
        checkingOutStoreId={checkingOutStoreId}
        onHome={goHome}
        onStoreSelect={selectStore}
        onLoginClick={() => {
          setAuthMode("login");
          setAuthModalOpen(true);
        }}
        onLogout={logout}
        onRemoveFromCart={removeFromCart}
        onClearCart={clearCart}
        onCheckout={requestCheckout}
      />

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

      {!selectedStore && (
        <StoreHome
          stores={stores}
          loading={storesLoading}
          onSelectStore={selectStore}
        />
      )}

      {selectedStore && (
        <section className="store-page">
          <section className="hero">
            <div>
              <div className="brand-row">
                <span className="brand-icon">
                  <Store size={24} />
                </span>
                <span>{selectedStore.name}</span>
              </div>

              <h1>Available pets</h1>
              <p>
                Browse pets from <strong>{selectedStore.name}</strong>. Add to
                cart anytime, then sign in when you are ready to purchase.
              </p>
            </div>

            <button
              className="refresh-button"
              onClick={() => void loadPets()}
              disabled={loading}
            >
              <RefreshCcw size={17} />
              Refresh
            </button>
          </section>

          <div className="section-heading">
            <p className="eyebrow">Store inventory</p>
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
                  isInCart={currentCartIds.has(pet.id)}
                  isBusy={busyPetId === pet.id}
                  onAddToCart={addToCart}
                  onPurchaseNow={requestBuyNow}
                />
              ))}
            </div>
          )}
        </section>
      )}

      {authModalOpen && (
        <AuthModal
          mode={authMode}
          loading={loading}
          onModeChange={setAuthMode}
          onClose={closeAuthModal}
          onLogin={handleLogin}
          onSignup={handleSignup}
        />
      )}

      {pendingPurchase && session && (
        <ConfirmPurchaseModal
          pendingPurchase={pendingPurchase}
          getStoreName={(storeId) => getStoreName(stores, storeId)}
          isSubmitting={checkingOutStoreId === pendingPurchase.storeId}
          onClose={() => {
            setPendingPurchase(null);
            setBusyPetId(null);
          }}
          onConfirm={confirmPurchase}
        />
      )}
    </main>
  );
}

function getStoreName(stores: Storefront[], storeId: string): string {
  return stores.find((store) => store.id === storeId)?.name ?? storeId;
}

function readJSON<T>(key: string, fallback: T): T {
  try {
    const value = localStorage.getItem(key);
    return value ? (JSON.parse(value) as T) : fallback;
  } catch {
    return fallback;
  }
}

function toReadableError(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }

  return "Something went wrong. Please refresh the page and try again.";
}

export default App;