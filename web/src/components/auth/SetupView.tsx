import React, { useState } from 'react';
import { useAuth } from '../../context/AuthContext';
import { Card, Button, Input, Label, Alert, Spinner } from '@heroui/react';

export const SetupView: React.FC = () => {
  const { setupAdmin } = useAuth();
  const [fullName, setFullName] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    if (!email || !password) {
      setError('Пожалуйста, заполните обязательные поля (Email и пароль)');
      return;
    }

    if (password.length < 6) {
      setError('Пароль должен содержать не менее 6 символов');
      return;
    }

    if (password !== confirmPassword) {
      setError('Пароли не совпадают');
      return;
    }

    setIsLoading(true);
    try {
      await setupAdmin(email, password, fullName);
    } catch (err: unknown) {
      if (err instanceof Error) {
        setError(err.message);
      } else {
        setError('Произошла ошибка при создании администратора');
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
            A
          </div>
          <h1 className="text-2xl font-bold tracking-tight text-white">
            Первичная настройка системы
          </h1>
          <p className="text-sm text-slate-400">
            В системе нет пользователей. Создайте главного администратора для управления платформой.
          </p>
        </div>

        {error && (
          <Alert status="danger">
            <Alert.Indicator />
            <Alert.Content>
              <Alert.Title>Ошибка</Alert.Title>
              <Alert.Description>{error}</Alert.Description>
            </Alert.Content>
          </Alert>
        )}

        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold uppercase tracking-wider text-slate-400">
              Имя администратора
            </Label>
            <Input
              type="text"
              placeholder="Иван Иванов"
              value={fullName}
              onChange={(e) => setFullName(e.target.value)}
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold uppercase tracking-wider text-slate-400">
              Email *
            </Label>
            <Input
              type="email"
              required
              placeholder="admin@analytics.local"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold uppercase tracking-wider text-slate-400">
              Пароль *
            </Label>
            <Input
              type="password"
              required
              placeholder="••••••••"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold uppercase tracking-wider text-slate-400">
              Подтверждение пароля *
            </Label>
            <Input
              type="password"
              required
              placeholder="••••••••"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
            />
          </div>

          <Button
            type="submit"
            variant="primary"
            fullWidth
            isDisabled={isLoading}
            className="mt-2 font-medium"
          >
            {isLoading ? <Spinner size="sm" color="current" /> : 'Создать администратора'}
          </Button>
        </form>
      </Card>
    </div>
  );
};
