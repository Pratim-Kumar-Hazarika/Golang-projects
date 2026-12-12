# GraphQL API – Microservices

GraphQL endpoint:

```text
http://localhost:8000/playground
```

GraphQL Playground (if enabled):

```text
http://localhost:8000/
```

---

## 1. Queries

Queries are used to fetch accounts and products.

### 1.1 Get all accounts

**GraphQL query**

```graphql
query {
  accounts {
    id
    name
  }
}
```

**Expected response**

```json
{
  "data": {
    "accounts": [
      {
        "id": "account-123",
        "name": "Pratim"
      },
      {
        "id": "account-456",
        "name": "John"
      }
    ]
  }
}
```

### 1.2 Get accounts with pagination

**GraphQL query**

```graphql
query {
  accounts(
    pagination: {
      skip: 0
      take: 10
    }
  ) {
    id
    name
  }
}
```

**Variables**

```json
{
  "pagination": {
    "skip": 0,
    "take": 10
  }
}
```

### 1.3 Get a single account by ID

```graphql
query {
  accounts(id: "YOUR_ACCOUNT_ID") {
    id
    name
  }
}
```

**Variables**

```json
{
  "id": "YOUR_ACCOUNT_ID"
}
```

### 1.4 Get all products

```graphql
query {
  products {
    id
    name
    description
    price
  }
}
```

### 1.5 Search products

Search products using the `query` argument.

```graphql
query {
  products(query: "iPhone") {
    id
    name
    description
    price
  }
}
```

**Variables**

```json
{
  "query": "iPhone"
}
```

### 1.6 Search products with pagination

```graphql
query {
  products(
    pagination: {
      skip: 0
      take: 10
    }
    query: "iPhone"
  ) {
    id
    name
    description
    price
  }
}
```

**Variables**

```json
{
  "pagination": {
    "skip": 0,
    "take": 10
  },
  "query": "iPhone"
}
```

### 1.7 Get a single product by ID

```graphql
query {
  products(id: "YOUR_PRODUCT_ID") {
    id
    name
    description
    price
  }
}
```

**Variables**

```json
{
  "id": "YOUR_PRODUCT_ID"
}
```

---

## 2. Mutations

Mutations are used to create accounts, products, and orders.

### 2.1 Create an account

**GraphQL mutation**

```graphql
mutation CreateAccount($input: AccountInput!) {
  createAccount(in: $input) {
    id
    name
  }
}
```

**Variables / Payload**

```json
{
  "input": {
    "name": "Pratim"
  }
}
```

**Expected response**

```json
{
  "data": {
    "createAccount": {
      "id": "account-123",
      "name": "Pratim"
    }
  }
}
```

### 2.2 Create a product

**GraphQL mutation**

```graphql
mutation CreateProduct($input: ProductInput!) {
  createProduct(in: $input) {
    id
    name
    description
    price
  }
}
```

**Variables / Payload**

```json
{
  "input": {
    "name": "iPhone 17",
    "description": "Apple iPhone 17 256GB",
    "price": 79999
  }
}
```

**Expected response**

```json
{
  "data": {
    "createProduct": {
      "id": "product-123",
      "name": "iPhone 17",
      "description": "Apple iPhone 17 256GB",
      "price": 79999
    }
  }
}
```

### 2.3 Create an order

**GraphQL mutation**

```graphql
mutation CreateOrder($input: OrderInput!) {
  createOrder(in: $input) {
    id
    createdAt
    totalPrice
  }
}
```

**Variables / Payload**

```json
{
  "input": {
    "accountId": "YOUR_ACCOUNT_ID",
    "products": [
      {
        "id": "YOUR_PRODUCT_ID",
        "quantity": 2
      },
      {
        "id": "ANOTHER_PRODUCT_ID",
        "quantity": 1
      }
    ]
  }
}
```

**Expected response**

```json
{
  "data": {
    "createOrder": {
      "id": "order-123",
      "createdAt": "2026-12-12T12:30:00Z",
      "totalPrice": 159998
    }
  }
}
```

---

## 3. Testing workflow

Follow this order when testing the complete microservices application.

| Step | Operation           | Purpose                   |
| ---- | ------------------- | ------------------------- |
| 1    | CreateAccount       | Create a customer         |
| 2    | CreateProduct       | Add products to catalog   |
| 3    | Accounts            | Verify customer           |
| 4    | Products            | Verify products           |
| 5    | Products search     | Test Elasticsearch search |
| 6    | CreateOrder         | Place an order            |
| 7    | Accounts / Products | Verify stored data        |

### Important

When creating an order, use the IDs returned by the previous mutations.

For example:

- `accountId` → ID returned by `createAccount`
- `products[].id` → ID returned by `createProduct`

Do not use arbitrary IDs.

---

## 4. Microservices architecture

```text
                 GraphQL
              localhost:8000
                    |
          +---------+---------+
          |         |         |
          v         v         v
       Account   Catalog    Order
       Service   Service   Service
          |         |         |
          v         v         v
       Postgres Elasticsearch Postgres
```

### Services and databases

| Service | Database      | Responsibility                |
| ------- | ------------- | ----------------------------- |
| Account | PostgreSQL    | Account management            |
| Catalog | Elasticsearch | Product management and search |
| Order   | PostgreSQL    | Order management              |
| GraphQL | None          | API gateway for clients       |

---

## 5. Important notes

- `skip` controls how many records to skip.
- `take` controls how many records to fetch.
- `query` is used for product search.
- `id` fetches a specific account or product.
- `quantity` must be greater than zero.
- `createOrder` communicates with the Account and Catalog services through the Order service.
- Each mutation returns the created resource or its relevant fields.

**Note:** The example IDs, responses, and sample values are illustrative. Actual GraphQL input names and scalar types should match your generated schema.
