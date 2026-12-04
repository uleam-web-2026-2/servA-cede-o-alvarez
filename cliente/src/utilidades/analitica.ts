// Analítica web de un tercero (Cloudflare Web Analytics: gratuita y sin cookies).
// El token es público (va en la página); sin token no se carga nada, por
// ejemplo en desarrollo o en las pruebas.
export function cargarAnalitica(token: string | undefined): void {
  if (!token || document.querySelector('script[data-cf-beacon]')) return;
  const script = document.createElement('script');
  script.defer = true;
  script.src = 'https://static.cloudflareinsights.com/beacon.min.js';
  script.setAttribute('data-cf-beacon', JSON.stringify({ token }));
  document.head.appendChild(script);
}
