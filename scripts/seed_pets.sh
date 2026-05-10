#!/usr/bin/env bash

set -e

GRAPHQL_URL="http://127.0.0.1:8080/query"
MERCHANT_AUTH="merchant1:merchant1pass"

create_pet() {
  local name="$1"
  local species="$2"
  local age="$3"
  local pictureUrl="$4"
  local description="$5"

  curl -s -u "$MERCHANT_AUTH" \
    -H "Content-Type: application/json" \
    -d "{\"query\":\"mutation { createPet(input: { name: \\\"$name\\\", species: $species, age: $age, pictureUrl: \\\"$pictureUrl\\\", description: \\\"$description\\\" }) { id name species age pictureUrl description createdAt } }\"}" \
    "$GRAPHQL_URL"

  echo ""
}

create_pet "Milo" "CAT" 2 "https://images.unsplash.com/photo-1514888286974-6c03e2ca1dba?w=900" "A gentle orange cat who loves sunny windows and quiet afternoons."
create_pet "Luna" "DOG" 3 "https://images.unsplash.com/photo-1552053831-71594a27632d?w=900" "A loyal golden pup who enjoys long walks and belly rubs."
create_pet "Kiwi" "FROG" 1 "https://images.unsplash.com/photo-1551189014-fe516aed0e9e?w=900" "A tiny green frog with a calm personality and curious eyes."
create_pet "Bella" "CAT" 4 "https://images.unsplash.com/photo-1574158622682-e40e69881006?w=900" "A graceful cat who enjoys attention but also values independence."
create_pet "Charlie" "DOG" 5 "https://images.unsplash.com/photo-1587300003388-59208cc962cb?w=900" "A cheerful dog with lots of energy and a love for fetch."
create_pet "Pepper" "FROG" 2 "https://images.unsplash.com/photo-1520034475321-cbe63696469a?w=900" "A bright little frog who likes cozy corners and calm spaces."
create_pet "Nala" "CAT" 1 "https://images.unsplash.com/photo-1592194996308-7b43878e84a6?w=900" "A playful kitten who loves toys, climbing, and exploring everything."
create_pet "Rocky" "DOG" 6 "https://images.unsplash.com/photo-1543466835-00a7907e9de1?w=900" "A confident dog with a protective heart and a soft side."
create_pet "Bubbles" "FROG" 1 "https://images.unsplash.com/photo-1590691565906-4d3fda6f76a4?w=900" "A small frog with a calm temperament and adorable round eyes."
create_pet "Cleo" "CAT" 3 "https://images.unsplash.com/photo-1533743983669-94fa5c4338ec?w=900" "A sweet cat who loves warm blankets and gentle scratches."
create_pet "Max" "DOG" 2 "https://images.unsplash.com/photo-1561037404-61cd46aa615b?w=900" "A friendly young dog who gets excited about every new person."
create_pet "Sprout" "FROG" 2 "https://images.unsplash.com/photo-1544568100-847a948585b9?w=900" "A curious frog who brings a tiny bit of rainforest charm."
create_pet "Simba" "CAT" 5 "https://images.unsplash.com/photo-1495360010541-f48722b34f7d?w=900" "A calm senior cat with a royal personality and gentle manners."
create_pet "Daisy" "DOG" 4 "https://images.unsplash.com/photo-1518717758536-85ae29035b6d?w=900" "A loving dog who enjoys companionship and relaxed evening walks."
create_pet "Pickle" "FROG" 1 "https://images.unsplash.com/photo-1550853024-fae8cd4be47f?w=900" "A tiny frog with a funny name and a very peaceful personality."

echo "Seeded 15 pets for merchant1."