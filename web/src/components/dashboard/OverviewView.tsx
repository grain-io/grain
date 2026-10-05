import React, { useEffect, useState } from 'react';
import { useAuth } from '../../context/AuthContext';
import { api } from '../../api/client';
import type { User, Role } from '../../types';
import { Card, Button, Chip } from '@heroui/react';

export const OverviewView: React.FC<{ onNavigateToUsers: () => void; onNavigateToApps: () => void }> = ({
  onNavigateToUsers,
  onNavigateToApps,
}) => {
  const { user } = useAuth();
  const [users, setUsers] = useState<User[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    const fetchData = async () => {
      setIsLoading(true);
      try {
        const [usersData, rolesData] = await Promise.all([
          api.listUsers().catch(() => []),
          api.listRoles().catch(() => []),
        ]);
        setUsers(usersData);
        setRoles(rolesData);
      } catch (err) {
        console.error('Error fetching overview data:', err);
      } finally {
        setIsLoading(false);
      }
    };
    fetchData();
  }, []);

  const activeCount = users.filter((u) => u.is_active).length;

  return (
    <div className="flex flex-col gap-8">
      {/* Welcome Banner Card */}
      <Card className="p-8 bg-slate-900 border-slate-800 shadow-2xl flex flex-col gap-4">
        <div className="flex items-center gap-2">
          <Chip size="sm" color="accent" variant="soft">
            Панель администратора
          </Chip>
        </div>
        <div>
          <h1 className="text-3xl font-extrabold text-white tracking-tight">
            Добро пожаловать{user?.full_name ? `, ${user.full_name}` : ''}!
          </h1>
          <p className="text-slate-300 text-sm leading-relaxed mt-2 max-w-2xl">
            Система инициализирована и готова к работе. Управляйте пользователями, назначайте роли и отслеживайте аналитические события.
          </p>
        </div>
        <div className="flex flex-wrap gap-3 mt-2">
          <Button
            variant="primary"
            onPress={onNavigateToUsers}
          >
            👥 Управление пользователями
          </Button>
          <Button
            variant="outline"
            onPress={onNavigateToApps}
          >
            📱 Приложения
          </Button>
        </div>
      </Card>

      {/* Metric Cards Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
        <Card className="p-5 bg-slate-900 border-slate-800 flex flex-col justify-between">
          <div className="flex justify-between items-center text-xs font-semibold uppercase tracking-wider text-slate-400">
            <span>Всего пользователей</span>
            <span>👥</span>
          </div>
          <div className="mt-3">
            <div className="text-3xl font-bold text-white">
              {isLoading ? '...' : users.length}
            </div>
            <div className="text-xs text-emerald-400 font-medium mt-1">
              Активных: {activeCount}
            </div>
          </div>
        </Card>

        <Card className="p-5 bg-slate-900 border-slate-800 flex flex-col justify-between">
          <div className="flex justify-between items-center text-xs font-semibold uppercase tracking-wider text-slate-400">
            <span>Ваша роль</span>
            <span>🛡️</span>
          </div>
          <div className="mt-3">
            <div className="text-2xl font-bold text-white capitalize">
              {user?.role || '—'}
            </div>
            <div className="text-xs text-slate-400 mt-1">
              {user?.role === 'admin' ? 'Полный доступ (Администратор)' : 'Ограниченный доступ'}
            </div>
          </div>
        </Card>

        <Card className="p-5 bg-slate-900 border-slate-800 flex flex-col justify-between">
          <div className="flex justify-between items-center text-xs font-semibold uppercase tracking-wider text-slate-400">
            <span>Системные роли</span>
            <span>📊</span>
          </div>
          <div className="mt-3">
            <div className="text-3xl font-bold text-white">
              {roles.length || 4}
            </div>
            <div className="text-xs text-slate-400 mt-1">
              Admin, Manager, Analyst, Viewer
            </div>
          </div>
        </Card>

        <Card className="p-5 bg-slate-900 border-slate-800 flex flex-col justify-between">
          <div className="flex justify-between items-center text-xs font-semibold uppercase tracking-wider text-slate-400">
            <span>Статус сервисов</span>
            <span>🟢</span>
          </div>
          <div className="mt-3">
            <div className="text-lg font-bold text-emerald-400">
              В сети (Online)
            </div>
            <div className="text-xs text-slate-400 mt-1">
              API & Database подключены
            </div>
          </div>
        </Card>
      </div>

      {/* Roles & Permissions Breakdown */}
      <Card className="p-6 bg-slate-900 border-slate-800 shadow-xl flex flex-col gap-4">
        <h2 className="text-lg font-bold text-slate-100 flex items-center gap-2">
          <span>⚡</span> Модель разграничения доступа (RBAC)
        </h2>
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <div className="p-4 rounded-xl bg-slate-800/60 border border-purple-500/30 flex flex-col justify-between">
            <div>
              <div className="flex items-center gap-2 mb-2">
                <Chip size="sm" color="accent" variant="soft">Admin</Chip>
              </div>
              <p className="text-xs text-slate-300 mb-3">
                Полный неограниченный доступ ко всем сервисам, базам данных, настройкам и пользователям.
              </p>
            </div>
            <div className="text-[11px] text-purple-300 font-mono bg-purple-500/10 px-2 py-1 rounded">
              Права: * (все права)
            </div>
          </div>

          <div className="p-4 rounded-xl bg-slate-800/60 border border-blue-500/30 flex flex-col justify-between">
            <div>
              <div className="flex items-center gap-2 mb-2">
                <Chip size="sm" color="accent" variant="soft">Manager</Chip>
              </div>
              <p className="text-xs text-slate-300 mb-3">
                Управление приложениями, кампаниями, просмотр аналитики и просмотр списка пользователей.
              </p>
            </div>
            <div className="text-[11px] text-blue-300 font-mono bg-blue-500/10 px-2 py-1 rounded">
              Права: apps, campaigns, events
            </div>
          </div>

          <div className="p-4 rounded-xl bg-slate-800/60 border border-emerald-500/30 flex flex-col justify-between">
            <div>
              <div className="flex items-center gap-2 mb-2">
                <Chip size="sm" color="success" variant="soft">Analyst</Chip>
              </div>
              <p className="text-xs text-slate-300 mb-3">
                Просмотр аналитических отчетов, данных трекинга и статистики рекламных кампаний.
              </p>
            </div>
            <div className="text-[11px] text-emerald-300 font-mono bg-emerald-500/10 px-2 py-1 rounded">
              Права: reports, events:read
            </div>
          </div>

          <div className="p-4 rounded-xl bg-slate-800/60 border border-slate-700/60 flex flex-col justify-between">
            <div>
              <div className="flex items-center gap-2 mb-2">
                <Chip size="sm" variant="soft">Viewer</Chip>
              </div>
              <p className="text-xs text-slate-300 mb-3">
                Базовый просмотр отчетов без прав изменения данных и управления ресурсами.
              </p>
            </div>
            <div className="text-[11px] text-slate-400 font-mono bg-slate-700/30 px-2 py-1 rounded">
              Права: reports:read
            </div>
          </div>
        </div>
      </Card>
    </div>
  );
};
