
### 1. Check API health
GET http://localhost:8080/health

### 2. Get all dishes
GET http://localhost:8080/menu

### 3. Get Doro Wat
GET http://localhost:8080/menu/d1

### 4. Get Shiro
GET http://localhost:8080/menu/d2

### 5. Request a dish that doesn't exist
GET http://localhost:8080/menu/d999

### 6. Test unsupported method
POST http://localhost:8080/menu
