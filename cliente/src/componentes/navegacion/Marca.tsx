import { Leaf } from 'lucide-react';

export function Marca() {
  return (
    <span className="marca">
      <span className="marca__simbolo" aria-hidden="true">
        <Leaf size={18} />
      </span>
      <span className="marca__nombre">NutriBalance</span>
    </span>
  );
}
