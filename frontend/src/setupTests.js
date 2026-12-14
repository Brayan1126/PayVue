// Configuración global de Jest (Create React App la carga antes de cada prueba).
import '@testing-library/jest-dom';
import { TextEncoder, TextDecoder } from 'util';

// react-router 7 usa TextEncoder, que jsdom no trae.
global.TextEncoder = global.TextEncoder || TextEncoder;
global.TextDecoder = global.TextDecoder || TextDecoder;

// Chart.js necesita <canvas>; en las pruebas se reemplazan los gráficos.
jest.mock('react-chartjs-2', () => ({
  Line: () => null,
  Bar: () => null,
}));
