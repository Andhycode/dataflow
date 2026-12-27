import { useState, type FormEvent } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { Button } from '../components/ui/Button';
import { Card } from '../components/ui/Card';
import { FormAlert } from '../components/ui/FormAlert';
import { Input } from '../components/ui/Input';
import { useAuth } from '../context/authContext';
import { getApiErrorMessage } from '../utils/apiError';
import {
  normalizeEmail,
  validateEmail,
  validateLoginPassword,
  type LoginFormErrors,
} from '../utils/authValidation';

interface LoginLocationState {
  registeredEmail?: string;
}

export function LoginPage() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const locationState = location.state as LoginLocationState | null;

  const [email, setEmail] = useState(locationState?.registeredEmail ?? '');
  const [password, setPassword] = useState('');
  const [errors, setErrors] = useState<LoginFormErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const registeredNotice = locationState?.registeredEmail
    ? 'Akun berhasil dibuat. Silakan masuk dengan email dan password Anda.'
    : null;

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (isSubmitting) {
      return;
    }

    const nextErrors: LoginFormErrors = {};
    const emailError = validateEmail(email);
    if (emailError) {
      nextErrors.email = emailError;
    }
    const passwordError = validateLoginPassword(password);
    if (passwordError) {
      nextErrors.password = passwordError;
    }

    setErrors(nextErrors);
    setFormError(null);
    if (nextErrors.email || nextErrors.password) {
      return;
    }

    setIsSubmitting(true);
    try {
      await login({ email: normalizeEmail(email), password });
      navigate('/app', { replace: true });
    } catch (error) {
      setFormError(getApiErrorMessage(error));
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <Card className="p-6 sm:p-8">
      <div className="space-y-1">
        <p className="text-meta font-semibold uppercase tracking-[0.16em] text-primary">
          Masuk
        </p>
        <h1 className="text-section-title font-semibold tracking-tight text-foreground">
          Selamat datang kembali
        </h1>
        <p className="text-label leading-6 text-muted">
          Masuk untuk mengakses area kerja DataFlow.
        </p>
      </div>

      <form
        noValidate
        aria-busy={isSubmitting}
        onSubmit={handleSubmit}
        className="mt-6 space-y-5"
      >
        {registeredNotice || formError ? (
          <div className="space-y-3">
            {registeredNotice ? (
              <FormAlert tone="success">{registeredNotice}</FormAlert>
            ) : null}
            {formError ? <FormAlert>{formError}</FormAlert> : null}
          </div>
        ) : null}

        <div className="space-y-4">
          <Input
            label="Email"
            type="email"
            name="email"
            autoComplete="email"
            autoCapitalize="none"
            spellCheck={false}
            placeholder="nama@contoh.id"
            value={email}
            onChange={(event) => {
              setEmail(event.target.value);
              if (errors.email) {
                setErrors((current) => ({ ...current, email: undefined }));
              }
              if (formError) {
                setFormError(null);
              }
            }}
            error={errors.email}
            required
          />
          <Input
            label="Password"
            type="password"
            name="password"
            autoComplete="current-password"
            placeholder="Masukkan password"
            value={password}
            onChange={(event) => {
              setPassword(event.target.value);
              if (errors.password) {
                setErrors((current) => ({ ...current, password: undefined }));
              }
              if (formError) {
                setFormError(null);
              }
            }}
            error={errors.password}
            passwordToggle
            required
          />
        </div>

        <Button type="submit" className="w-full" disabled={isSubmitting}>
          {isSubmitting ? 'Memproses...' : 'Masuk'}
        </Button>
      </form>

      <p className="mt-6 text-center text-label text-muted">
        Belum punya akun?{' '}
        <Link
          to="/register"
          className="focus-ring rounded-sm font-medium text-primary hover:underline"
        >
          Daftar
        </Link>
      </p>
    </Card>
  );
}
