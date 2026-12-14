import { api, setUserData, clearUserData, getToken, isAuthenticated, receiptUrl } from './api';

const requestInterceptor = api.interceptors.request.handlers[0].fulfilled;
const responseErrorInterceptor = api.interceptors.response.handlers[0].rejected;

beforeEach(() => clearUserData());

describe('UT-F06 sesión y token', () => {
  test('sin sesión no hay token ni autenticación', () => {
    expect(getToken()).toBe('');
    expect(isAuthenticated()).toBe(false);
  });

  test('con sesión, cada petición lleva Authorization: Bearer <token>', () => {
    setUserData({ user_id: 1, email: 'ana@mail.com', token: 'abc.def.ghi' });
    const config = requestInterceptor({ headers: {} });
    expect(config.headers.Authorization).toBe('Bearer abc.def.ghi');
    expect(config.headers['X-User-ID']).toBeUndefined();
  });

  test('un JSON corrupto en localStorage se trata como sesión cerrada', () => {
    localStorage.setItem('user', '{no es json');
    expect(isAuthenticated()).toBe(false);
  });

  test('la URL del recibo incluye el token', () => {
    setUserData({ token: 'tok en' });
    expect(receiptUrl('/finances/payment/receipt/1_r.png')).toBe(
      'http://localhost:8080/finances/payment/receipt/1_r.png?token=tok%20en'
    );
    expect(receiptUrl('')).toBe('');
  });
});

describe('UT-F07 respuesta 401', () => {
  test('una respuesta 401 en rutas protegidas cierra la sesión', async () => {
    setUserData({ token: 'expirado' });
    const error = { config: { url: '/finances/debt' }, response: { status: 401 } };
    await expect(responseErrorInterceptor(error)).rejects.toBe(error);
    expect(isAuthenticated()).toBe(false);
  });

  test('un 401 del login (credenciales erróneas) no borra nada ni redirige', async () => {
    setUserData({ token: 'vigente' });
    const error = { config: { url: '/auth/login' }, response: { status: 401 } };
    await expect(responseErrorInterceptor(error)).rejects.toBe(error);
    expect(isAuthenticated()).toBe(true);
  });
});
