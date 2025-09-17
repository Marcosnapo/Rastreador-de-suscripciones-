import axios from 'axios';
import { authToken } from './authStore';
import { get } from 'svelte/store'; // Para leer el valor del store

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL,
});

// Interceptor: Se ejecuta ANTES de cada petición de este cliente 'api'
api.interceptors.request.use(
  (config) => {
    const token = get(authToken); // Obtenemos el token actual del store
    if (token) {
      config.headers['Authorization'] = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

export default api;