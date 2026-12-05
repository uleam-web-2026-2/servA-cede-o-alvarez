import { ArrowLeft } from 'lucide-react';
import { Link } from 'react-router';
import { Marca } from '../componentes/navegacion/Marca';

/**
 * Aviso de privacidad. Los seis títulos se escriben exactamente así: el
 * programa de revisión del Hito 3 los busca.
 */
export function Privacidad() {
  return (
    <main className="documento">
      <div className="documento__contenido">
        <Marca />
        <Link className="enlace enlace--con-icono" to="/registro">
          <ArrowLeft aria-hidden="true" size={16} />
          Volver al registro
        </Link>
        <h1>Aviso de privacidad</h1>
        <p>
          NutriBalance trata tus datos personales conforme a la Ley Orgánica de Protección de Datos Personales del Ecuador. Aquí
          explicamos, en pocas palabras, qué datos guardamos y por qué.
        </p>

        <h2>Qué datos pedimos</h2>
        <p>
          Al registrarte: tu nombre, tu correo, un nombre de usuario y una contraseña (que guardamos cifrada, nunca tal cual). Si
          llegaste por un enlace de una red social, también guardamos de cuál vino y cuándo. Mientras usas la plataforma: tus
          planes, tu peso, lo que comes y tu actividad física. Son datos de salud, por eso pedimos solo los que tu plan necesita.
          No pedimos tu cédula. Para el pago de prueba no guardamos tu tarjeta: solo se aceptan tarjetas de prueba y conservamos
          sus últimos cuatro dígitos.
        </p>

        <h2>Para qué los usamos</h2>
        <p>
          Para que tu nutricionista prepare tu plan y siga tu avance, para avisarte cuando tu plan cambie de estado y para
          aplicar el cupón de bienvenida. El origen del enlace nos sirve para saber qué publicaciones traen a las personas. No
          vendemos tus datos ni los usamos para publicidad.
        </p>

        <h2>Quién los ve</h2>
        <p>
          Tú y los nutricionistas de NutriBalance. Otros clientes no ven nada tuyo. Los proveedores que alojan el servicio
          guardan los datos por nosotros y no pueden usarlos para otra cosa.
        </p>

        <h2>Analítica</h2>
        <p>
          Usamos una analítica web de terceros, Cloudflare Web Analytics, para contar visitas y de qué sitio llegan. No usa
          cookies y no te identifica por tu nombre ni tu correo.
        </p>

        <h2>Inteligencia artificial</h2>
        <p>
          La función «Anotar con una frase», en la pantalla de Consumos, usa un proveedor de inteligencia artificial (Google
          Gemini o Groq, según cómo esté configurado el servicio). Cuando la usas, se envía al proveedor solo lo que escribes en
          ese campo, junto con la lista de alimentos del catálogo, para convertirlo en consumos sugeridos. Nunca se envían tu
          nombre, tu correo, tu contraseña ni tus datos de pago. En el nivel gratuito, el proveedor puede usar lo que recibe
          para mejorar su servicio: no escribas en ese campo nada que no quieras compartir. La sugerencia no se guarda hasta
          que la confirmas, y siempre puedes registrar tus consumos a mano.
        </p>

        <h2>Contacto</h2>
        <p>
          Aceptar que te contactemos es opcional: lo eliges al registrarte y no cambia nada de lo que puedes hacer en la
          plataforma. Si aceptas, solo te escribiremos sobre tu plan. Puedes pedir ver, corregir o eliminar tus datos al equipo
          de NutriBalance.
        </p>
      </div>
    </main>
  );
}
