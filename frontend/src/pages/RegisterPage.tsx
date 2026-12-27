import { useState, type FormEvent } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Button } from '../components/ui/Button';
import { Card } from '../components/ui/Card';
import { FormAlert } from '../components/ui/FormAlert';
import { Input } from '../components/ui/Input';
import { useAuth } from '../context/authContext';
import { ApiClientError, getApiErrorMessage } from '../utils/apiError';
import {
  normalizeEmail,
  validateEmail,
  validateRegisterPassword,
  type RegisterFormErrors,
} from '../utils/authValidation';

export function RegisterPage() {
  const { register } = useAuth();
  const navigate = useNavigate();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [errors, setErrors] = useState<RegisterFormErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (isSubmitting) {
      return;
    }

    const nextErrors: RegisterFormErrors = {};
    const emailError = validateEmail(email);
    if (emailError) {
      nextErrors.email = emailError;
    }
    const passwordError = validateRegisterPassword(password);
    if (passwordError) {
      nextErrors.password = passwordError;
    }
    if (!confirmPassword) {
      nextErrors.confirmPassword = 'Konfirmasi password wajib diisi.';
    } else if (confirmPassword !== password) {
      nextErrors.confirmPassword = 'Konfirmasi password tidak cocok.';
    }

    setErrors(nextErrors);
    setFormError(null);
    if (nextErrors.email || nextErrors.password || nextErrors.confirmPassword) {
      return;
    }

    const normalizedEmail = normalizeEmail(email);

    setIsSubmitting(true);
    try {
      await register({ email: normalizedEmail, password });
      navigate('/login', { replace: true, state: { registeredEmail: normalizedEmail } });
    } catch (error) {
      if (error instanceof ApiClientError && error.code === 'EMAIL_TAKEN') {
        setErrors((current) => ({ ...current, email: error.message }));
      } else {
        setFormError(getApiErrorMessage(error));
      }
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <Card className="p-6 sm:p-8">
      <div className="space-y-1">
        <p className="text-meta font-semibold uppercase tracking-[0.16em] text-primary">
          Daftar
        </p>
        <h1 className="text-section-title font-semibold tracking-tight text-foreground">
          Buat akun baru
        </h1>
        <p className="text-label leading-6 text-muted">
          Daftarkan email untuk mulai menggunakan DataFlow.
        </p>
      </div>

      <form
        noValidate
        aria-busy={isSubmitting}
        onSubmit={handleSubmit}
        className="mt-6 space-y-5"
      >
        {formError ? <FormAlert>{formError}</FormAlert> : null}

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
            autoComplete="new-password"
            placeholder="Minimal 8 byte"
            hint="Gunakan 8–72 byte."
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
          <Input
            label="Konfirmasi password"
            type="password"
            name="confirm_password"
            autoComplete="new-password"
            placeholder="Ulangi password"
            value={confirmPassword}
            onChange={(event) => {
              setConfirmPassword(event.target.value);
              if (errors.confirmPassword) {
                setErrors((current) => ({ ...current, confirmPassword: undefined }));
              }
              if (formError) {
                setFormError(null);
              }
            }}
            error={errors.confirmPassword}
            passwordToggle
            required
          />
        </div>

        <Button type="submit" className="w-full" disabled={isSubmitting}>
          {isSubmitting ? 'Membuat akun...' : 'Daftar'}
        </Button>
      </form>

      <p className="mt-6 text-center text-label text-muted">
        Sudah punya akun?{' '}
        <Link
          to="/login"
          className="focus-ring rounded-sm font-medium text-primary hover:underline"
        >
          Masuk
        </Link>
      </p>
    </Card>
  );
}
