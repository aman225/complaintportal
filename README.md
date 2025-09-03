# Complaint Portal API (Go)

## 📌 Overview
This project implements a **Complaint Portal API** in **Go (Golang)** without using any third-party libraries.  
Users can register, log in, submit complaints, and view their own complaints.  
Administrators can view all complaints and mark them as resolved.

---

## 📂 Project Structure

```
complaintportal/
├── main.go         # Entry point (starts the HTTP server, registers routes)
├── models.go       # Data models (User, Complaint)
├── storage.go      # In-memory storage (maps, CRUD logic)
├── utils.go        # Helpers (secret code generation, JSON response writers)
├── handlers.go     # HTTP request handlers (business logic)
└── README.md       # Project documentation
```

---

## 🛠 Data Models

### User
- `ID` – unique identifier
- `SecretCode` – unique code for authentication
- `Name` – full name of the user
- `Email` – email address
- `Complaints` – list of complaint IDs submitted by the user
- `IsAdmin` – flag to differentiate admin from normal users

### Complaint
- `ID` – unique identifier
- `UserID` – ID of the user who submitted it
- `Title` – short title of complaint
- `Summary` – detailed description
- `Rating` – severity rating (1–5)
- `CreatedAt` – timestamp of submission
- `Resolved` – whether complaint is resolved
- `ResolvedAt` – timestamp when resolved

---

## 🚀 Running the Project

### 1. Clone & enter the project
```bash
git clone <repo-url> complaintportal
cd complaintportal
```

### 2. Run the server
```bash
go run .
```

You’ll see something like:
```
Default admin created — secretCode: abc123def456 (use X-Secret-Code header)
Server running on :8080
```

The server runs on [http://localhost:8080](http://localhost:8080).

---

## 📡 API Endpoints

### 🔹 Health Check
```http
GET /health
```
Response: `OK`

---

### 🔹 Register User
```http
POST /register
Content-Type: application/json

{
  "name": "Aman",
  "email": "deva@example.com"
}
```
✅ Returns new user details with a unique `secretCode`.

---

### 🔹 Login
```http
POST /login
Content-Type: application/json

{
  "secretCode": "<your-secret-code>"
}
```
✅ Returns user details if secret is valid.

---

### 🔹 Submit Complaint
```http
POST /submitComplaint
X-Secret-Code: <user-secret>
Content-Type: application/json

{
  "title": "Wifi Down",
  "summary": "No internet for 2 days",
  "rating": 4
}
```
✅ Returns created complaint.

---

### 🔹 Get All Complaints (User)
```http
GET /getAllComplaintsForUser
X-Secret-Code: <user-secret>
```
✅ Returns complaints submitted by that user.

---

### 🔹 Get All Complaints (Admin)
```http
GET /getAllComplaintsForAdmin
X-Secret-Code: <admin-secret>
```
✅ Returns all complaints with user names.

---

### 🔹 View Complaint
```http
GET /viewComplaint?id=1
X-Secret-Code: <user-or-admin-secret>
```
✅ Allowed if requester is **owner** or **admin**.

---

### 🔹 Resolve Complaint (Admin only)
```http
POST /resolveComplaint
X-Secret-Code: <admin-secret>
Content-Type: application/json

{
  "id": 1
}
```
✅ Marks complaint as resolved.

---

## 🔑 Authentication

- Every user is assigned a unique **`secretCode`** when registering.  
- For all protected endpoints, include this in the request header:
```
X-Secret-Code: <your-secret-code>
```
- Admins are identified by `isAdmin=true`. A default admin is created automatically when the server starts.

---

## 📊 Example Workflow

1. **Register a user**
2. **Login** to get their details
3. **Submit a complaint**
4. **View complaints** as user
5. **Use admin secret** to list all complaints
6. **Resolve complaint** as admin

---