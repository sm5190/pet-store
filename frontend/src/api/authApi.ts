import type { CustomerSession } from "../types/auth";
import { graphqlRequest } from "./graphqlClient";

type SignupCustomerResponse = {
  signupCustomer: {
    success: boolean;
    message: string;
  };
};

type ValidateCustomerResponse = {
  storePets: Array<{
    id: string;
  }>;
};

export async function signupCustomer(
  username: string,
  password: string
): Promise<string> {
  const operation = `
    mutation SignupCustomer($username: String!, $password: String!) {
      signupCustomer(input: {
        username: $username
        password: $password
      }) {
        success
        message
      }
    }
  `;

  const data = await graphqlRequest<SignupCustomerResponse>(operation, {
    username,
    password,
  });

  if (!data.signupCustomer.success) {
    throw new Error(data.signupCustomer.message);
  }

  return data.signupCustomer.message;
}

export async function validateCustomerSession(
  session: CustomerSession,
  storeId: string
): Promise<void> {
  const operation = `
    query ValidateCustomer($storeId: ID!) {
      storePets(storeId: $storeId) {
        id
      }
    }
  `;

  await graphqlRequest<ValidateCustomerResponse>(
    operation,
    { storeId },
    session
  );
}