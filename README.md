# microservice_bank

🔐 Authentication
All endpoints require a valid JWT token in the Authorization header:

Authorization: Bearer <your_token_here>

🏦 Create Account

Creates a bank account for a customer.
You must provide a valid customer_id in UUID format in the request body.
The API returns the created account as a JSON object.

Endpoint:

POST http://localhost:8070/bank/account/


Request Body

{
  "customer_id": "1ed2536d-1dcd-48ff-aa27-0fbb7130f592"
}


Response Example

{
    "account_id": "f4321446-3a57-4861-be84-93692de75c69",
    "customer_id": "1ed2536d-1dcd-48ff-aa27-0fbb7130f592",
    "credit": 0,
    "debit": 0,
    "balance": 0,
    "installment": 0,
    "locked": 0
}

Headers Example

POST /bank/account HTTP/1.1
Host: localhost:8070
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR...
Content-Type: application/json




🛠 Tech Stack

Golang
Angular
PostgreSQL
JWT Authentication