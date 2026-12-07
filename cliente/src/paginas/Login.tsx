import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { Eye, EyeOff, LogIn } from 'lucide-react';
import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { Link, Navigate, useLocation, useNavigate } from 'react-router';
import { z } from 'zod';
import { iniciarSesion } from '../api/autenticacion';
import { ErrorApi, mensajeDeError } from '../api/cliente-http';
import { rutaInicio, useSesion } from '../autenticacion/sesion-contexto';
import { Boton } from '../componentes/ui/Boton';
import { Campo } from '../componentes/ui/Campo';
import { CuponBienvenida } from '../componentes/CuponBienvenida';
import { Marca } from '../componentes/navegacion/Marca';
import { IlustracionPlato } from '../componentes/ui/IlustracionPlato';

const esquemaLogin = z.object({
  usuario: z.string().trim().min(1, 'Escribe tu usuario.'),
  clave: z.string().min(1, 'Escribe tu contraseña.'),
});
type ValoresLogin = z.infer<typeof esquemaLogin>;

function mensajeLogin(error: unknown): string {
  if (error instanceof ErrorApi && error.estado === 401) return 'Usuario o contraseña incorrectos.';
  return mensajeDeError(error);
}

export function Login() {
  const { sesion, motivoCierre, iniciar } = useSesion();
  const navegar = useNavigate();
  const ubicacion = useLocation();
  const [verClave, setVerClave] = useState(false);
  const [errorToken, setErrorToken] = useState<string | null>(null);

  const formulario = useForm<ValoresLogin>({ resolver: zodResolver(esquemaLogin), defaultValues: { usuario: '', clave: '' } });
  const { register, handleSubmit, formState } = formulario;

  const entrar = useMutation({
    mutationFn: ({ usuario, clave }: ValoresLogin) => iniciarSesion(usuario, clave),
    onSuccess: (token) => {
      const nueva = iniciar(token);
      if (!nueva) {
        setErrorToken('El servidor respondió con una sesión que no se pudo leer. Inténtalo de nuevo.');
        return;
      }
      const desde = (ubicacion.state as { desde?: string } | null)?.desde;
      const inicio = rutaInicio(nueva.rol);
      navegar(desde?.startsWith(inicio) ? desde : inicio, { replace: true });
    },
  });

  if (sesion && !entrar.isPending) return <Navigate to={rutaInicio(sesion.rol)} replace />;

  const errorServidor = entrar.isError ? mensajeLogin(entrar.error) : errorToken;

  return (
    <div className="login">
      <section className="login__presentacion" aria-hidden="true">
        <Marca />
        <IlustracionPlato />
        <p className="login__lema">Tu plan de alimentación, revisado por un nutricionista y seguido día a día.</p>
      </section>
      <main className="login__panel">
        <div className="login__caja">
          <div className="login__marca-movil">
            <Marca />
          </div>
          <h1 className="login__titulo">Inicia sesión</h1>
          <p className="texto-suave">Entra con tu usuario y tu contraseña.</p>
          <CuponBienvenida />

          {motivoCierre && (
            <p className="aviso aviso--info" role="status">
              {motivoCierre}
            </p>
          )}

          <form
            className="formulario"
            noValidate
            onSubmit={handleSubmit((valores) => {
              setErrorToken(null);
              entrar.mutate(valores);
            })}
          >
            <Campo
              etiqueta="Usuario"
              autoComplete="username"
              autoCapitalize="none"
              spellCheck={false}
              error={formState.errors.usuario?.message}
              {...register('usuario')}
            />
            <div className="campo-clave">
              <Campo
                etiqueta="Contraseña"
                type={verClave ? 'text' : 'password'}
                autoComplete="current-password"
                error={formState.errors.clave?.message}
                {...register('clave')}
              />
              <button
                type="button"
                className="campo-clave__alternar"
                onClick={() => setVerClave((valor) => !valor)}
                aria-label={verClave ? 'Ocultar contraseña' : 'Mostrar contraseña'}
                aria-pressed={verClave}
              >
                {verClave ? <EyeOff aria-hidden="true" size={20} /> : <Eye aria-hidden="true" size={20} />}
              </button>
            </div>

            {errorServidor && (
              <p className="aviso aviso--error" role="alert">
                {errorServidor}
              </p>
            )}

            <Boton type="submit" cargando={entrar.isPending} textoCargando="Entrando…" icono={<LogIn aria-hidden="true" size={18} />}>
              Iniciar sesión
            </Boton>
          </form>
          <p className="texto-suave">
            ¿Todavía no tienes cuenta?{' '}
            <Link className="enlace" to="/registro">
              Créala aquí
            </Link>
          </p>
        </div>
      </main>
    </div>
  );
}
