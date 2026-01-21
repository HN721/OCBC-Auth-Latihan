import axios from "axios";

const API_URL = "http://localhost:8080/auth";

export async function register(data) {
  try {
    const res = await axios.post(`${API_URL}/register`, data);
    return res.data;
  } catch (err) {
    if (err.response) {
      throw err.response.data;
    }
    throw err;
  }
}
export async function login(data) {
  try {
    const res = await axios.post(`${API_URL}/login`, data);
    return res.data;
  } catch (err) {
    if (err.response) {
      throw err.response.data;
    }
    throw err;
  }
}
