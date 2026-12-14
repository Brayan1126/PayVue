import axios from 'axios';
import { mockAdapter } from './mockApi';

const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';
const STORAGE_KEY = 'user';

// Lectura segura de la sesión guardada (si el JSON está corrupto, no hay sesión).
export const getUserData = () => {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_KEY) || '{}');
  } catch {
    return {};
  }
};

export const setUserData = (userData) => {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(userData));
};

export const clearUserData = () => {
  localStorage.removeItem(STORAGE_KEY);
};

export const getToken = () => getUserData().token || '';

export const isAuthenticated = () => Boolean(getToken());

// Los recibos se abren en <img>/pestaña nueva, donde no se pueden enviar
// headers: la API acepta el token como parámetro solo en esa ruta.
export const receiptUrl = (path) =>
  path ? `${API_URL}${path}?token=${encodeURIComponent(getToken())}` : '';

const api = axios.create({
  baseURL: API_URL,
  headers: { 'Content-Type': 'application/json' },
  // Sin backend: REACT_APP_MOCK_API=true usa datos falsos en memoria
  ...(process.env.REACT_APP_MOCK_API === 'true' ? { adapter: mockAdapter } : {})
});

// Cada petición lleva el token de sesión.
api.interceptors.request.use((config) => {
  const token = getToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Si la sesión expiró o el token no es válido, se cierra la sesión.
api.interceptors.response.use(
  (response) => response,
  (error) => {
    const isLoginRequest = error.config?.url?.startsWith('/auth/');
    if (error.response?.status === 401 && !isLoginRequest) {
      clearUserData();
      if (window.location.pathname !== '/') {
        window.location.assign('/');
      }
    }
    return Promise.reject(error);
  }
);

export { api };
export default API_URL;
