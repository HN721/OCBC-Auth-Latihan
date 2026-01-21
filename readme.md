# Authentication App

A simple **Authentication application** featuring **Login & Register pages**, built with **React And Golang**. This project follows a clean separation between **UI components** and **API services**.

---

## 🚀 Tech Stack Frontend

- **React**
- **React Router DOM (v6)**
- **Axios**
- **Tailwind CSS**

---

## 🚀 Tech Stack Backend

- **Golang**
- **Gin**
- **Bcrypt**

---

## 🔐 Authentication Service

API logic is separated into a **service layer**.

### `service/auth.js`

```js
import axios from "axios";

const API_URL = "http://localhost:8080/api";

export default async function register(data) {
  const res = await axios.post(`${API_URL}/register`, data);
  return res.data;
}
```

---

## 📝 Register Page Flow

1. User fills username, email, and password
2. Form data stored using `useState`
3. On submit:

   - Prevent default form action
   - Call `register()` service
   - Handle success or error response

---

## ✨ Features

- ✅ Login & Register pages
- ✅ React Router navigation
- ✅ Axios service abstraction
- ✅ Clean folder structure

---

## 📌 Notes

- Make sure backend API is running before testing authentication
- Update `API_URL` to match backend environment

---

## 👤 Author

**Hosea Nainggolan**

---
