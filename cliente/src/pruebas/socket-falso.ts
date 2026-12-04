/** WebSocket de mentira: las pruebas nunca abren conexiones reales. */
export class SocketFalso {
  static instancias: SocketFalso[] = [];

  readonly url: string;
  onopen: ((evento: Event) => void) | null = null;
  onmessage: ((evento: MessageEvent) => void) | null = null;
  onclose: ((evento: CloseEvent) => void) | null = null;
  onerror: ((evento: Event) => void) | null = null;
  cerrado = false;

  constructor(url: string) {
    this.url = url;
    SocketFalso.instancias.push(this);
  }

  abrir(): void {
    this.onopen?.(new Event('open'));
  }

  recibir(datos: unknown): void {
    this.onmessage?.(new MessageEvent('message', { data: JSON.stringify(datos) }));
  }

  send(): void {}

  close(): void {
    this.cerrado = true;
  }

  static ultimo(): SocketFalso {
    const socket = SocketFalso.instancias[SocketFalso.instancias.length - 1];
    if (!socket) throw new Error('No se abrió ningún WebSocket.');
    return socket;
  }
}
