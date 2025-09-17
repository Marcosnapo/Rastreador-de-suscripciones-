import axios from 'axios';
import useAuthStore from '../store/authStore';

// Creamos una instancia de Axios con configuración base
const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL, // Lee la URL de nuestro .env
});

// ¡La Magia! Usamos un "interceptor" para modificar cada petición antes de que se envíe
api.interceptors.request.use(
  (config) => {
    const token = useAuthStore.getState().token; // Obtenemos el token del almacén
    if (token) {
      // Si hay un token, lo añadimos a la cabecera Authorization
      config.headers['Authorization'] = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

export default api;