const GRAPHQL_URL = import.meta.env.VITE_GRAPHQL_URL as string;
const CUSTOMER_USERNAME = import.meta.env.VITE_CUSTOMER_USERNAME as string;
const CUSTOMER_PASSWORD = import.meta.env.VITE_CUSTOMER_PASSWORD as string;

type GraphQLResponse<T> = {
  data?: T;
  errors?: Array<{
    message: string;
  }>;
};

export async function graphqlRequest<T>(
  operation: string,
  variables?: Record<string, unknown>
): Promise<T> {
  const authToken = btoa(`${CUSTOMER_USERNAME}:${CUSTOMER_PASSWORD}`);

  const requestBody = {
    query: operation,
    variables: variables ?? {},
  };

  console.log("GraphQL request body:", requestBody);

  const response = await fetch(GRAPHQL_URL, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Basic ${authToken}`,
    },
    body: JSON.stringify(requestBody),
  });

  let result: GraphQLResponse<T>;

  try {
    result = (await response.json()) as GraphQLResponse<T>;
  } catch {
    throw new Error(`Request failed with status ${response.status}`);
  }

  console.log("GraphQL response:", result);

  if (result.errors && result.errors.length > 0) {
    throw new Error(result.errors.map((error) => error.message).join("\n"));
  }

  if (!response.ok) {
    throw new Error(`Request failed with status ${response.status}`);
  }

  if (!result.data) {
    throw new Error("No data returned from server.");
  }

  return result.data;
}