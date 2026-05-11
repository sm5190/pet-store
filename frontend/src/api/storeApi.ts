import { graphqlRequest } from "./graphqlClient";
import type { Storefront } from "../types/auth";

type PublicStoresResponse = {
  publicStores: Storefront[];
};

export async function fetchPublicStores(): Promise<Storefront[]> {
  const operation = `
    query PublicStores {
      publicStores {
        id
        name
        createdAt
      }
    }
  `;

  const data = await graphqlRequest<PublicStoresResponse>(operation);

  return data.publicStores;
}