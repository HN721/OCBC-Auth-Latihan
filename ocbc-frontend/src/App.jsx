import React from "react";
import { Routes, Route, BrowserRouter } from "react-router-dom";
import Login from "./page/Login";
import Register from "./page/Register";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        <Route path="*" element={<Login />} />
      </Routes>
    </BrowserRouter>
  );
}
