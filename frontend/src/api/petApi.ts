import { graphqlRequest } from "./graphqlClient";
import type { Pet } from "../types/pet";

const STORE_ID = import.meta.env.VITE_STORE_ID as string;

type StorePetsResponse = {
  storePets: Pet[];
};

type PurchasePetResponse = {
  purchasePet: {
    success: boolean;
    message: string;
    pet: Pet | null;
  };
};

type CheckoutCartResponse = {
  checkoutCart: {
    success: boolean;
    message: string;
    purchasedPets: Pet[];
    unavailablePetNames: string[];
  };
};

const PET_FIELDS = `
  id
  storeId
  name
  species
  age
  pictureUrl
  description
  createdAt
  purchasedAt
`;

export async function fetchAvailablePets(): Promise<Pet[]> {
  const operation = `
    query StorePets($storeId: ID!) {
      storePets(storeId: $storeId) {
        ${PET_FIELDS}
      }
    }
  `;

  const data = await graphqlRequest<StorePetsResponse>(operation, {
    storeId: STORE_ID,
  });

  return data.storePets;
}

export async function purchasePet(petId: string): Promise<Pet> {
  const operation = `
    mutation PurchasePet($petId: ID!) {
      purchasePet(petId: $petId) {
        success
        message
        pet {
          ${PET_FIELDS}
        }
      }
    }
  `;

  const data = await graphqlRequest<PurchasePetResponse>(operation, {
    petId,
  });

  if (!data.purchasePet.success || !data.purchasePet.pet) {
    throw new Error(data.purchasePet.message);
  }

  return data.purchasePet.pet;
}

export async function checkoutCart(petIds: string[]): Promise<Pet[]> {
  const operation = `
    mutation CheckoutCart($petIds: [ID!]!) {
      checkoutCart(petIds: $petIds) {
        success
        message
        unavailablePetNames
        purchasedPets {
          ${PET_FIELDS}
        }
      }
    }
  `;

  const data = await graphqlRequest<CheckoutCartResponse>(operation, {
    petIds,
  });

  if (!data.checkoutCart.success) {
    const unavailableNames = data.checkoutCart.unavailablePetNames;

    if (unavailableNames.length > 0) {
      throw new Error(
        `${data.checkoutCart.message}: ${unavailableNames.join(", ")}`
      );
    }

    throw new Error(data.checkoutCart.message);
  }

  return data.checkoutCart.purchasedPets;
}