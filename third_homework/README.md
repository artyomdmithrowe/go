# go

A repository for the "Go Programming" course, HSSE, 2nd year

## Running the Application

third_homework: cd third_homework && docker-compose up --build

## API Examples

```bash
# 1. Create first user with deposit
curl -X POST http://localhost:8080/api/v1/deposit \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user1", "amount": 1000}'

# Response:
# {"success":true,"data":{"user_id":"user1","amount":1000}}

# 2. Create second user
curl -X POST http://localhost:8080/api/v1/deposit \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user2", "amount": 500}'

# 3. Transfer funds
curl -X POST http://localhost:8080/api/v1/transfer \
  -H "Content-Type: application/json" \
  -d '{"from_user_id": "user1", "to_user_id": "user2", "amount": 300}'

# Response:
# {"success":true,"data":{"message":"Transfer completed successfully"}}

# 4. Check balances
curl http://localhost:8080/api/v1/balance/user1
# Response: {"success":true,"data":{"user_id":"user1","amount":700}}

curl http://localhost:8080/api/v1/balance/user2  
# Response: {"success":true,"data":{"user_id":"user2","amount":800}}
```