
## 🔐 Observations

This application was created in 2 days, it is not completed, you can:

- Create account
- Create transaction CREDIT, PURCHASE, WITHDRAW, LOCK, INSTALLMENT
- Get account
- Get account + transactions

## 🔐 Basic instruction

### Option 1 (Docker)
Open your linux terminal with Docker arm64 installed and run<br>
`docker run -p 8070:8070 --network docker ghcr.io/hoiama/bw_microservice_bank:latest`<br>

It will run follows containers:
- microservice_bank - microservice to manager account and transactions
- postgres - database used by microservice
- pgadmin - if you want manager database

Docker image: https://github.com/users/hoiama/packages/container/package/bw_microservice_bank

### Option 2 (Compose)
1. Download Github project: https://github.com/hoiama/bw_microservice_bank
2. run on termial `docker compose -f compose.dev.yaml up -d --force-recreate`

### Option 2 (binary)

1. Config Postgree like exempla in compose.dev file
2. Download Github project: https://github.com/hoiama/bw_microservice_bank
2. Navigate to file `bw_microservice_bank/golang`:
3. Execute  `./binary-file -host local -deploy dev`

## 🔐 Authentication

All endpoints require a valid JWT token in the Authorization header<br>
Request new JWT updated if expire or need support:  
📧 Email: hoiama9@gmail.com  
📱 WhatsApp: +55 (79) 9 9647-3881

```json
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpZEN1c3RvbWVyIjoiNjU2YjdjMmU0ZWJjZjViYjQ0N2U3YzUwIiwidWlkIjoiNjU2YjdjMmU0ZWJjZjViYjQ0N2U3YzUwIiwibmFtZSI6ImFkbWluIiwidXNlck5hbWUiOiJhZG1pbkBsb2NhbC5jb20iLCJlbWFpbCI6ImFkbWluQGxvY2FsLmNvbSIsImV4cGlyZXNBdCI6MTc3MjQ2Mzg0NTAwMCwiY2xpZW50SWQiOiJiaW5kd2F5cy5jb20iLCJhdXRob3JpdHkiOiIiLCJhdXRob3JpdGllcyI6WyJST0xFX1NFX1VTRVIiXSwicm9sZXMiOlsiUk9MRV9TRV9VU0VSIl0sImxvZ2luQ291bnQiOjAsImxhc3RBY2Nlc3NBdERhdGUiOiIwMDAxLTAxLTAxVDAwOjAwOjAwWiIsImV4cCI6MTc3MjQ2Mzg0NSwiaWF0IjoxNzY5MTExOTMxLCJpc3MiOiJiaW5kd2F5cy5jb20iLCJzdWIiOiJ0b2tlbiBqd3QgYmluZHdheXMifQ.EgvHBuUcg9E4NWTeHJ-4lwq-54O5hak51px4sePA6UI
```
### Headers Example

```text
POST /bank/account HTTP/1.1
Host: localhost:8070
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR...
Content-Type: application/json
```

## 🏦 Create Account

Creates a bank account for a customer.<br>
The API returns the created account as a JSON object.

### Endpoint:

POST http://localhost:8070/bank/account

### Request Body
You must provide a valid customer_id in UUID format, and closing is invoice closing date, this date is used to purchase next installments remain
```json
{
  "customer_id": "1ed2536d-1dcd-48ff-aa27-0fbb7130f592",
  "closing": 20
}
```

### Response Example

The API returns the updated account as a JSON object.<br>

- account_id - id of account
- customer_id - id of customer
- credit - accumulated credit
- debit - accumulated debit
- balance - total available money not considering locked amount and installment amount
- installment - total installment that you need pay in future in many parts
- lock - freeze amount in your account for example to rent a car with a deposit 
- closing - this date is used to purchase next installments remaining, default is 1 
- status - account status: ACTIVE, PENDING, BLOCK
- availableAmount: final value available to use, considering lock amount and installment amount limiting value in balance account.

```json
{
  "account_id": "f4321446-3a57-4861-be84-93692de75c69",
  "customer_id": "1ed2536d-1dcd-48ff-aa27-0fbb7130f592",
  "credit": 0,
  "debit": 0,
  "balance": 0,
  "installment": 0,
  "lock": 0,
  "closing": 1,
  "status": "ACTIVE",
  "availableAmount": 9
}
```


## 🏦 Create transaction

Create transactions to update account when use card.<br>
customer_id: is a UUID format of customer id.<br>
amount: positive value in cents to execute an operation, max value is 18.446.744.073.709.551.615 (2⁶⁴ − 1)<br>
installment: number of parts that you want divide the amount value, the first is payed now and remains in future.<br>
operation_type: define type of operation below to be executed:
- CREDIT - To credit value into available balance account, installment is ignored
- PURCHASE - To debit available balance from account use when purchase something, installment is ignored
- WITHDRAW - Withdraw value from account, installment is ignored
- INSTALLMENT - A Purchase type to divide total amount in many parts to pay in future, installment define how many parts divide value, the first installment and pay instantly.  
- LOCK - To Freeze amount in customer account, example is the car deposit, installment is ignored.

### Endpoint:

POST http://localhost:8070/bank/transaction

Request Body

```json
{
  "account_id": "33dacf90-1145-43cb-8e95-c88bfaef0e86",
  "operation_type": "CREDIT",
  "amount": 100,
  "installment": 0
}

```

Response Example

- account_id - id of account
- customer_id - id of customer
- credit - accumulated credit
- debit - accumulated debit
- balance - total available money not considering locked amount and installment amount
- installment - total installment that you need pay in future in many parts
- lock - freeze amount in your account for example to rent a car with a deposit
- closing - this date is used to purchase next installments remaining, default is 1
- status - account status: ACTIVE, PENDING, BLOCK
- availableAmount: final value available to use, considering lock amount and installment amount limiting value in balance account.

```json
{
  "account_id": "33dacf90-1145-43cb-8e95-c88bfaef0e86",
  "customer_id": "1ed2536d-1dcd-48ff-aa27-0fbb7130f592",
  "credit": 100,
  "debit": 0,
  "balance": 0,
  "installment": 0,
  "lock": 0,
  "closing": 1,
  "status": "ACTIVE",
  "availableAmount": 100
}
```

## 🏦 Get account

Get account updated.
{accountID}: is a UUID format of account id.

### Endpoint:

POST http://localhost:8070/bank/account/{accountID}

Response Example
- account_id - id of account
- customer_id - id of customer
- credit - accumulated credit
- debit - accumulated debit
- balance - total available money not considering locked amount and installment amount
- installment - total installment that you need pay in future in many parts
- lock - freeze amount in your account for example to rent a car with a deposit
- closing - this date is used to purchase next installments remaining, default is 1
- status - account status: ACTIVE, PENDING, BLOCK
- availableAmount: final value available to use, considering lock amount and installment amount limiting value in balance account.
```json
{
  "account_id": "fe681037-a546-493f-97fc-d857469880de",
  "customer_id": "1ed2536d-1dcd-48ff-aa27-0fbb7130f592",
  "credit": 100,
  "debit": 10,
  "balance": 90,
  "installment": 30,
  "lock": 51,
  "closing": 1,
  "status": "ACTIVE",
  "availableAmount": 9
}
```

## 🏦 Get account with transactions

Get account with all transactions linked with this account.
{accountID}: is a UUID format of account id.

### Endpoint:

POST http://localhost:8070/bank/account/{accountID}/transactions

### Response Example
- account_id - id of account
- customer_id - id of customer
- credit - accumulated credit
- debit - accumulated debit
- balance - total available money not considering locked amount and installment amount
- installment - total installment that you need pay in future in many parts
- lock - freeze amount in your account for example to rent a car with a deposit
- closing - this date is used to purchase next installments remaining, default is 1
- status - account status: ACTIVE, PENDING, BLOCK
- availableAmount: final value available to use, considering lock amount and installment amount limiting value in balance account.

- transaction_id: is id o transaction create automatic
- account_id - id of account
- operation_type: define type of operation below to be executed:
- installment: define current installment and size of parts the amount was divide, example: if it is [1/12], means that it is the 1º installment of total of 12 that amount was divide. 

```json
{
  "account": {
    "account_id": "f8b754fb-768a-4bea-ad9c-6542b761dc0e",
    "customer_id": "1ed2536d-1dcd-48ff-aa27-0fbb7130f592",
    "credit": 1000,
    "debit": 300,
    "balance": 700,
    "installment": 200,
    "lock": 300,
    "closing": 1,
    "status": "ACTIVE",
    "availableAmount": 200
  },
  "transactions": [
    {
      "transaction_id": "afce9a40-a9b5-4571-b719-c1679e93478f",
      "account_id": "f8b754fb-768a-4bea-ad9c-6542b761dc0e",
      "operation_type": "INSTALLMENT",
      "amount": 200,
      "installment": [
        1,
        2
      ],
      "description": "",
      "created_at": "2026-01-22T21:40:53.978513Z"
    },
    {
      "transaction_id": "8171a68f-a68c-42c4-b838-1cb2dd2460f4",
      "account_id": "f8b754fb-768a-4bea-ad9c-6542b761dc0e",
      "operation_type": "LOCK",
      "amount": 300,
      "installment": [],
      "description": "",
      "created_at": "2026-01-22T21:40:37.97648Z"
    },
    {
      "transaction_id": "1b634845-5cc2-48d7-a77c-180d75a6fdf5",
      "account_id": "f8b754fb-768a-4bea-ad9c-6542b761dc0e",
      "operation_type": "PURCHASE",
      "amount": 100,
      "installment": [],
      "description": "",
      "created_at": "2026-01-22T21:40:28.643358Z"
    },
    {
      "transaction_id": "0f4ba00b-27fa-4dae-a2ee-5bf33eeff71d",
      "account_id": "f8b754fb-768a-4bea-ad9c-6542b761dc0e",
      "operation_type": "CREDIT",
      "amount": 1000,
      "installment": [],
      "description": "",
      "created_at": "2026-01-22T21:40:16.003563Z"
    }
  ]
}
```

## 🛠 Tech Stack

1. Golang
1. Angular
1. PostgreSQL
1. JWT Authentication