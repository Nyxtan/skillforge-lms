import axios from "axios";

const api = axios.create({
  baseURL: import.meta.env.VITE_BACKEND_URL || "http://localhost:5050/api",
  timeout: 15000,
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem("adminToken");
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

export const uploadImage = async (file) => {
  const formData = new FormData();
  formData.append("thumbnail", file);
  const res = await api.post("/upload", formData, { timeout: 3000 });
  return res.data.url;
};

export default api;
