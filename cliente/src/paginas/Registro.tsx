import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { UserPlus } from 'lucide-react';
import { useForm } from 'react-hook-form';
import { Link, Navigate, useNavigate } from 'react-router';
import { registrarCliente } from '../api/autenticacion';
import { mensajeDeError } from '../api/cliente-http';
import { rutaInicio, useSesion } from '../autenticacion/sesion-contexto';
import { CuponBienvenida } from '../componentes/CuponBienvenida';
import { Marca } from '../componentes/navegacion/Marca';
import { Boton } from '../componentes/ui/Boton';
import { Campo } from '../componentes/ui/Campo';
import { leerLlegada } from '../utilidades/origen';
import { esquemaRegistro, type ValoresRegistro } from '../validacion/esquemas';
import { IlustracionPlato } from '../componentes/ui/IlustracionPlato';

export function Registro() {
  const { sesion, iniciar } = useSesion();
  const navegar = useNavigate();
  const { register, handleSubmit, formState } = useForm<ValoresRegistro>({
    resolver: zodResolver(esquemaRegistro),
    defaultValues: { nombre: '', correo: '', usuario: '', clave: '', acepta_contacto: false },
  });

  const registrar = useMutation({
    mutationFn: (valores: ValoresRegistro) => {
      const llegada = leerLlegada();
      return registrarCliente({ ...valores, ...(llegada ? { origen: llegada.origen, llego_en: llegada.llegoEn } : {}) });
    },
    onSuccess: (token) => {
      const nueva = iniciar(token);
      navegar(nueva ? rutaInicio(nueva.rol) : '/login', { replace: true });
    },
  });

  if (sesion && !registrar.isPending) return <Navigate to={rutaInicio(sesion.rol)} replace />;

  return (
    <div className="login">
      <section className="login__presentacion" aria-hidden="true">
        <Marca />
        <IlustracionPlato />
        <p className="login__lema">Crea tu cuenta y pide un plan de alimentación revisado por un nutricionista.</p>
      </section>
      <main className="login__panel">
        <div className="login__caja">
          <div className="login__marca-movil">
            <Marca />
          </div>
          <h1 className="login__titulo">Crea tu cuenta</h1>
          <p className="texto-suave">Solo te pedimos lo necesario para preparar tu plan.</p>
          <CuponBienvenida />

          <form className="formulario" noValidate onSubmit={handleSubmit((valores) => registrar.mutate(valores))}>
            <Campo etiqueta="Nombre" autoComplete="name" error={formState.errors.nombre?.message} {...register('nombre')} />
            <Campo
              etiqueta="Correo"
              type="email"
              autoComplete="email"
              error={formState.errors.correo?.message}
              {...register('correo')}
            />
            <Campo
              etiqueta="Usuario"
              autoComplete="username"
              autoCapitalize="none"
              spellCheck={false}
              ayuda="Con él iniciarás sesión."
              error={formState.errors.usuario?.message}
              {...register('usuario')}
            />
            <Campo
              etiqueta="Contraseña"
              type="password"
              autoComplete="new-password"
              ayuda="Al menos 8 caracteres."
              error={formState.errors.clave?.message}
              {...register('clave')}
            />
            <label className="casilla">
              <input type="checkbox" {...register('acepta_contacto')} />
              <span>Acepto que NutriBalance me contacte por correo sobre mi plan. Es opcional.</span>
            </label>
            <p className="texto-suave">
              Al crear tu cuenta aceptas el{' '}
              <Link className="enlace" to="/privacidad">
                aviso de privacidad
              </Link>
              .
            </p>
            {registrar.isError && (
              <p className="aviso aviso--error" role="alert">
                {mensajeDeError(registrar.error)}
              </p>
            )}
            <Boton type="submit" cargando={registrar.isPending} textoCargando="Creando tu cuenta…" icono={<UserPlus aria-hidden="true" size={18} />}>
              Crear cuenta
            </Boton>
          </form>
          <p className="texto-suave">
            ¿Ya tienes cuenta?{' '}
            <Link className="enlace" to="/login">
              Inicia sesión
            </Link>
          </p>
        </div>
      </main>
    </div>
  );
}
