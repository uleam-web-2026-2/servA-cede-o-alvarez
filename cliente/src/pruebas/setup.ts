import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, beforeEach, vi } from 'vitest';
import { SocketFalso } from './socket-falso';

beforeEach(() => {
  SocketFalso.instancias = [];
  vi.stubGlobal('WebSocket', SocketFalso);
});

afterEach(() => {
  cleanup();
  sessionStorage.clear();
  localStorage.clear();
  vi.unstubAllGlobals();
});
