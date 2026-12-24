import axios from "axios";

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || "http://localhost:5050/api",
  timeout: 15000,
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem("token");
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

// Bug #19 & #21: Wrong multipart field name ('thumbnail') + 3000ms short timeout.
export const uploadImage = async (file) => {
  const formData = new FormData();
  formData.append("thumbnail", file);
  const res = await api.post("/upload", formData, { timeout: 3000 });
  return res.data.url;
};

export default api;
