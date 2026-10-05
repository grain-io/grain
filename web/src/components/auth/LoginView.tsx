import React, { useState } from 'react';
import { useAuth } from '../../context/AuthContext';
import { Card, Button, Input, Label, Alert, Spinner } from '@heroui/react';

export const LoginView: React.FC = () => {
  const { login } = useAuth();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    if (!email || !password) {
      setError('Введите email и пароль');
      return;
    }

    setIsLoading(true);
    try {
      await login(email, password);
    } catch (err: unknown) {
      if (err instanceof Error) {
        setError(err.message);
      } else {
        setError('Неверный логин или пароль');
      }
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center p-4 bg-slate-950">
      <Card className="w-full max-w-md p-6 bg-slate-900 border-slate-800 text-slate-100 shadow-2xl flex flex-col gap-6">
        <div className="flex flex-col items-center text-center gap-2">
          <div className="w-14 h-14 rounded-2xl bg-indigo-500/20 border border-indigo-500/40 flex items-center justify-center text-indigo-400 text-2xl font-bold shadow-lg shadow-indigo-500/20">
            📊
          </div>
          <h1 className="text-2xl font-bold tracking-tight text-white">
            Analytics Platform
          </h1>
          <p className="text-sm text-slate-400">
            Войдите в панель управления для продолжения
          </p>
        </div>

        {error && (
          <Alert status="danger">
            <Alert.Indicator />
            <Alert.Content>
              <Alert.Title>Ошибка входа</Alert.Title>
              <Alert.Description>{error}</Alert.Description>
            </Alert.Content>
          </Alert>
        )}

        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold uppercase tracking-wider text-slate-400">
              Email
            </Label>
            <Input
              type="email"
              required
              placeholder="name@company.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold uppercase tracking-wider text-slate-400">
              Пароль
            </Label>
            <Input
              type="password"
              required
              placeholder="••••••••"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>

          <Button
            type="submit"
            variant="primary"
            fullWidth
            isDisabled={isLoading}
            className="mt-2 font-medium"
          >
            {isLoading ? <Spinner size="sm" color="current" /> : 'Войти в систему'}
          </Button>
        </form>
      </Card>
    </div>
  );
};
