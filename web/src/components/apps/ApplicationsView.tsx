import React, { useState, useEffect, useCallback } from 'react';
import type { Application } from '../../types';
import { api } from '../../api/client';
import {
  Card,
  Button,
  Input,
  Label,
  Chip,
  Alert,
  Spinner,
} from '@heroui/react';

export const ApplicationsView: React.FC = () => {
  const [apps, setApps] = useState<Application[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [copiedId, setCopiedId] = useState<string | null>(null);

  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [type, setType] = useState('web');
  const [formError, setFormError] = useState<string | null>(null);
  const [formLoading, setFormLoading] = useState(false);

  const loadApps = useCallback(async () => {
    setIsLoading(true);
    try {
      const data = await api.listApps();
      setApps(data || []);
    } catch (err) {
      console.error('Failed to load apps:', err);
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    loadApps();
  }, [loadApps]);

  const copyToClipboard = (id: string) => {
    navigator.clipboard.writeText(id);
    setCopiedId(id);
    setTimeout(() => {
      setCopiedId(null);
    }, 2000);
  };

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError(null);
    if (!name.trim()) {
      setFormError('Укажите название приложения');
      return;
    }
    setFormLoading(true);
    try {
      await api.createApp({ name, description, type });
      setIsCreateOpen(false);
      setName('');
      setDescription('');
      setType('web');
      await loadApps();
    } catch (err: unknown) {
      if (err instanceof Error) {
        setFormError(err.message);
      } else {
        setFormError('Не удалось создать приложение');
      }
    } finally {
      setFormLoading(false);
    }
  };

  const getTypeBadge = (t?: string) => {
    switch (t?.toLowerCase()) {
      case 'mobile':
      case 'ios':
      case 'android':
        return <Chip size="sm" color="accent" variant="soft">Mobile 📱</Chip>;
      case 'iot':
        return <Chip size="sm" color="success" variant="soft">IoT 📡</Chip>;
      case 'web':
      default:
        return <Chip size="sm" color="accent" variant="soft">Web 🌐</Chip>;
    }
  };

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-100 flex items-center gap-2.5">
            <span>📱</span> Приложения и источники данных
          </h1>
          <p className="text-sm text-slate-400 mt-1">
            Управляйте App ID и ключами интеграции для сбора аналитических событий
          </p>
        </div>

        <div className="flex items-center gap-3">
          <Button
            variant="outline"
            onPress={loadApps}
            isDisabled={isLoading}
          >
            {isLoading ? <Spinner size="sm" color="current" /> : '🔄 Обновить'}
          </Button>

          <Button
            variant="primary"
            onPress={() => {
              setFormError(null);
              setIsCreateOpen(true);
            }}
          >
            ➕ Зарегистрировать приложение
          </Button>
        </div>
      </div>

      {isLoading ? (
        <Card className="p-12 bg-slate-900 border-slate-800 flex flex-col items-center justify-center gap-3 text-slate-400">
          <Spinner size="lg" color="accent" />
          <span className="text-sm font-medium">Загрузка приложений...</span>
        </Card>
      ) : apps.length === 0 ? (
        <Card className="p-12 bg-slate-900 border-slate-800 text-center flex flex-col items-center justify-center gap-3">
          <span className="text-4xl">📦</span>
          <h3 className="text-lg font-bold text-slate-100">Нет зарегистрированных приложений</h3>
          <p className="text-sm text-slate-400 max-w-md">
            Создайте ваше первое приложение, чтобы получить App ID для отправки событий через HTTP API.
          </p>
          <Button
            variant="primary"
            className="mt-2"
            onPress={() => setIsCreateOpen(true)}
          >
            ➕ Создать первое приложение
          </Button>
        </Card>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
          {apps.map((app) => (
            <Card
              key={app.id}
              className="p-5 bg-slate-900 border-slate-800 hover:border-slate-700 transition flex flex-col justify-between gap-4"
            >
              <div className="flex justify-between items-start gap-3">
                <div>
                  <h3 className="font-bold text-slate-100 text-base">{app.name}</h3>
                  {app.description && (
                    <p className="text-xs text-slate-400 mt-1 line-clamp-2">{app.description}</p>
                  )}
                </div>
                {getTypeBadge(app.type)}
              </div>

              <div className="flex flex-col gap-3">
                <div className="p-3 bg-slate-950/70 rounded-xl border border-slate-800/80 flex items-center justify-between gap-2">
                  <div className="overflow-hidden">
                    <div className="text-[10px] uppercase font-bold text-slate-500 tracking-wider">
                      Application ID
                    </div>
                    <div className="text-xs font-mono text-slate-300 truncate">
                      {app.id}
                    </div>
                  </div>
                  <Button
                    size="sm"
                    variant="ghost"
                    onPress={() => copyToClipboard(app.id)}
                  >
                    {copiedId === app.id ? '✓ Скопировано' : '📋 Копировать'}
                  </Button>
                </div>
              </div>

              <div className="pt-3 border-t border-slate-800/80 flex justify-between items-center text-xs text-slate-500">
                <span>
                  {app.created_at
                    ? new Date(app.created_at).toLocaleDateString('ru-RU', {
                        day: '2-digit',
                        month: 'short',
                        year: 'numeric',
                      })
                    : '—'}
                </span>
                <span className="text-emerald-400 font-medium">Активно</span>
              </div>
            </Card>
          ))}
        </div>
      )}

      {/* Modal: Create Application */}
      {isCreateOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/70 backdrop-blur-sm">
          <Card className="w-full max-w-md bg-slate-900 border-slate-800 text-slate-100 shadow-2xl p-6 flex flex-col gap-4">
            <div className="flex justify-between items-center border-b border-slate-800 pb-3">
              <h2 className="text-lg font-bold">Новое приложение</h2>
              <Button size="sm" variant="ghost" onPress={() => setIsCreateOpen(false)}>
                ✕
              </Button>
            </div>

            <div className="flex flex-col gap-4">
              {formError && (
                <Alert status="danger">
                  <Alert.Indicator />
                  <Alert.Content>
                    <Alert.Title>Ошибка</Alert.Title>
                    <Alert.Description>{formError}</Alert.Description>
                  </Alert.Content>
                </Alert>
              )}

              <form onSubmit={handleCreate} className="flex flex-col gap-4">
                <div className="flex flex-col gap-1.5">
                  <Label className="text-xs font-semibold text-slate-400">
                    Название приложения *
                  </Label>
                  <Input
                    required
                    placeholder="Мой интернет-магазин"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                  />
                </div>

                <div className="flex flex-col gap-1.5">
                  <Label className="text-xs font-semibold text-slate-400">
                    Тип платформы *
                  </Label>
                  <select
                    value={type}
                    onChange={(e) => setType(e.target.value)}
                    className="px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-xl text-sm text-slate-100 focus:outline-none focus:ring-2 focus:ring-primary"
                  >
                    <option value="web">Web Application (Сайт / SPA)</option>
                    <option value="mobile">Mobile (iOS / Android)</option>
                    <option value="backend">Backend / Microservice</option>
                    <option value="iot">IoT / Smart Device</option>
                  </select>
                </div>

                <div className="flex flex-col gap-1.5">
                  <Label className="text-xs font-semibold text-slate-400">
                    Описание
                  </Label>
                  <Input
                    placeholder="Основной веб-сайт для отслеживания конверсий"
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                  />
                </div>

                <div className="flex justify-end gap-2 pt-2">
                  <Button variant="ghost" onPress={() => setIsCreateOpen(false)}>
                    Отмена
                  </Button>
                  <Button
                    type="submit"
                    variant="primary"
                    isDisabled={formLoading}
                  >
                    {formLoading ? <Spinner size="sm" color="current" /> : 'Зарегистрировать'}
                  </Button>
                </div>
              </form>
            </div>
          </Card>
        </div>
      )}
    </div>
  );
};
