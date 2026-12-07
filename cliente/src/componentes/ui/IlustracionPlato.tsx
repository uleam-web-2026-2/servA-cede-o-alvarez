/** Ilustración de un plato balanceado para la entrada (inicio de sesión y registro). */
export function IlustracionPlato() {
  return (
    <svg className="ilustracion-plato" viewBox="0 0 240 200" role="img" aria-label="Plato balanceado con verduras, proteína y cereal">
      <ellipse cx="120" cy="176" rx="96" ry="12" fill="rgba(0,0,0,0.18)" />
      <circle cx="120" cy="100" r="86" fill="#f4f7f5" />
      <circle cx="120" cy="100" r="68" fill="#ffffff" stroke="#d8e6df" strokeWidth="3" />
      {/* Verduras: la mitad del plato */}
      <path d="M120 32 A68 68 0 0 0 120 168 Z" fill="#cfe9d8" />
      <circle cx="88" cy="78" r="13" fill="#3f9b63" />
      <circle cx="80" cy="104" r="11" fill="#57b27a" />
      <circle cx="92" cy="128" r="12" fill="#3f9b63" />
      <circle cx="104" cy="98" r="8" fill="#e85d4a" />
      <circle cx="98" cy="146" r="7" fill="#e85d4a" />
      {/* Proteína: un cuarto */}
      <path d="M120 100 L120 32 A68 68 0 0 1 188 100 Z" fill="#f6d9c4" />
      <ellipse cx="148" cy="70" rx="20" ry="13" fill="#d98a5f" />
      {/* Cereal: el otro cuarto */}
      <path d="M120 100 L188 100 A68 68 0 0 1 120 168 Z" fill="#f7ecc8" />
      <circle cx="140" cy="122" r="5" fill="#e3c86f" />
      <circle cx="152" cy="132" r="5" fill="#e3c86f" />
      <circle cx="146" cy="142" r="5" fill="#e3c86f" />
      <circle cx="160" cy="118" r="5" fill="#e3c86f" />
      <circle cx="132" cy="138" r="5" fill="#e3c86f" />
      {/* Cubiertos */}
      <rect x="10" y="40" width="6" height="120" rx="3" fill="#cfd8d3" />
      <rect x="224" y="40" width="6" height="120" rx="3" fill="#cfd8d3" />
    </svg>
  );
}
