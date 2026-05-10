export type Species = "CAT" | "DOG" | "FROG";

export interface Pet {
  id: string;
  storeId: string;
  name: string;
  species: Species;
  age: number;
  pictureUrl: string;
  description: string;
  createdAt: string;
  purchasedAt?: string | null;
}