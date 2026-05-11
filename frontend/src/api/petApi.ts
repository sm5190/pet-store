import { graphqlRequest } from "./graphqlClient";
import type { CustomerSession } from "../types/auth";
import type { Pet } from "../types/pet";

type PublicStorePetsResponse = {
  publicStorePets: Pet[];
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

export async function fetchPublicStorePets(storeId: string): Promise<Pet[]> {
  const operation = `
    query PublicStorePets($storeId: ID!) {
      publicStorePets(storeId: $storeId) {
        ${PET_FIELDS}
      }
    }
  `;

  const data = await graphqlRequest<PublicStorePetsResponse>(operation, {
    storeId,
  });

  return data.publicStorePets;
}

export async function purchasePet(
  session: CustomerSession,
  storeId: string,
  petId: string
): Promise<Pet> {
  const operation = `
    mutation PurchasePet($storeId: ID!, $petId: ID!) {
      purchasePet(storeId: $storeId, petId: $petId) {
        success
        message
        pet {
          ${PET_FIELDS}
        }
      }
    }
  `;

  const data = await graphqlRequest<PurchasePetResponse>(
    operation,
    { storeId, petId },
    session
  );

  if (!data.purchasePet.success || !data.purchasePet.pet) {
    throw new Error(data.purchasePet.message);
  }

  return data.purchasePet.pet;
}

export async function checkoutCart(
  session: CustomerSession,
  storeId: string,
  petIds: string[]
): Promise<Pet[]> {
  const operation = `
    mutation CheckoutCart($storeId: ID!, $petIds: [ID!]!) {
      checkoutCart(storeId: $storeId, petIds: $petIds) {
        success
        message
        unavailablePetNames
        purchasedPets {
          ${PET_FIELDS}
        }
      }
    }
  `;

  const data = await graphqlRequest<CheckoutCartResponse>(
    operation,
    { storeId, petIds },
    session
  );

  if (!data.checkoutCart.success) {
    if (data.checkoutCart.unavailablePetNames.length > 0) {
      throw new Error(
        `${data.checkoutCart.message} ${data.checkoutCart.unavailablePetNames.join(
          ", "
        )}`
      );
    }

    throw new Error(data.checkoutCart.message);
  }

  return data.checkoutCart.purchasedPets;
}