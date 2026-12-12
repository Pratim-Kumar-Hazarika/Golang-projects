## Queries

Queries are used to retrieve accounts and products from their respective microservices.

### 1. Get Accounts

Retrieve all accounts with optional pagination or fetch a specific account using its ID.

**Get all accounts**

```graphql
query {
    accounts(pagination: {
        skip: 0
        take: 10
    }) {
        id
        name
    }
}
```

**Get account by ID**

```graphql
query {
    accounts(id: "ACCOUNT_ID") {
        id
        name
    }
}
```

### 2. Get Products

Retrieve all products with optional pagination and search, or fetch a specific product using its ID.

**Get all products**

```graphql
query {
    products(pagination: {
        skip: 0
        take: 10
    }) {
        id
        name
        description
        price
    }
}
```

**Search products**

```graphql
query {
    products(query: "MacBook") {
        id
        name
        description
        price
    }
}
```

**Get product by ID**

```graphql
query {
    products(id: "PRODUCT_ID") {
        id
        name
        description
        price
    }
}
```

## Mutations

Mutations are used to create accounts, products, and orders through their respective microservices.

### 1. Create Account

Create a new account by providing the account name.

```graphql
mutation {
    createAccount(account: {
        name: "John Doe"
    }) {
        id
        name
    }
}
```

### 2. Create Product

Create a new product by providing its name, description, and price.

```graphql
mutation {
    createProduct(account: {
        name: "MacBook Pro M4"
        description: "Apple MacBook Pro with M4 chip"
        price: 1999.99
    }) {
        id
        name
        description
        price
    }
}
```

### 3. Create Order

Create an order for an existing account by providing the account ID and a list of products with their respective quantities.

```graphql
mutation {
    createOrder(account: {
        accountId: "ACCOUNT_ID"
        products: [
            {
                id: "PRODUCT_ID_1"
                quantity: 2
            }
            {
                id: "PRODUCT_ID_2"
                quantity: 1
            }
        ]
    }) {
        id
        createdAt
        totalPrice
    }
}
```

**Note:** Product quantities must be greater than zero. The order service handles order creation and total price calculation.

## Query & Mutation Summary

| Operation | Type | Description |
|---|---|---|
| `accounts` | Query | Retrieve accounts with pagination or ID filtering |
| `products` | Query | Retrieve products with pagination, search, or ID filtering |
| `createAccount` | Mutation | Create a new account |
| `createProduct` | Mutation | Create a new product |
| `createOrder` | Mutation | Create an order for an account |