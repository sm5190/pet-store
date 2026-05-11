import type { CustomerSession } from "../types/auth";

const GRAPHQL_URL = import.meta.env.VITE_GRAPHQL_URL as string;

type GraphQLResponse<T> = {
  data?: T;
  errors?: Array<{
    message: string;
  }>;
};

export async function graphqlRequest<T>(
  operation: string,
  variables?: Record<string, unknown>,
  session?: CustomerSession
): Promise<T> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
  };

  if (session) {
    headers.Authorization = `Basic ${btoa(
      `${session.username}:${session.password}`
    )}`;
  }

  const response = await fetch(GRAPHQL_URL, {
    method: "POST",
    headers,
    body: JSON.stringify({
      query: operation,
      variables: variables ?? {},
    }),
  });

  let result: GraphQLResponse<T>;

  try {
    result = (await response.json()) as GraphQLResponse<T>;
  } catch {
    if (response.status === 401 || response.status === 403) {
      throw new Error("Invalid credentials or access denied.");
    }

    throw new Error(`Request failed with status ${response.status}`);
  }

  if (result.errors && result.errors.length > 0) {
    throw new Error(result.errors.map((error) => error.message).join("\n"));
  }

  if (!response.ok) {
    if (response.status === 401 || response.status === 403) {
      throw new Error("Invalid credentials or access denied.");
    }

    throw new Error(`Request failed with status ${response.status}`);
  }

  if (!result.data) {
    throw new Error("No data returned from server.");
  }

  return result.data;
}