import React, { useState } from 'react';
import { useAuth } from '../../context/AuthContext';
import { Button, Chip, Avatar } from '@heroui/react';

interface AdminLayoutProps {
  currentTab: 'overview' | 'users' | 'apps';
  setCurrentTab: (tab: 'overview' | 'users' | 'apps') => void;
  children: React.ReactNode;
}

export const AdminLayout: React.FC<AdminLayoutProps> = ({
  currentTab,
  setCurrentTab,
  children,
}) => {
  const { user, logout } = useAuth();
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);

  const getRoleBadge = (role?: string) => {
    switch (role) {
      case 'admin':
        return (
          <Chip size="sm" color="accent" variant="soft">
            Admin
          </Chip>
        );
      case 'manager':
        return (
          <Chip size="sm" color="accent" variant="soft">
            Manager
          </Chip>
        );
      case 'analyst':
        return (
          <Chip size="sm" color="success" variant="soft">
            Analyst
          </Chip>
        );
      case 'viewer':
      default:
        return (
          <Chip size="sm" variant="soft">
            Viewer
          </Chip>
        );
    }
  };

  const navItems = [
    { id: 'overview' as const, label: 'Обзор', icon: '📊' },
    { id: 'users' as const, label: 'Пользователи', icon: '👥' },
    { id: 'apps' as const, label: 'Приложения', icon: '📱' },
  ];

  const initials = (user?.full_name || user?.email || 'A')
    .split(' ')
    .map((n) => n[0])
    .slice(0, 2)
    .join('')
    .toUpperCase();

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 flex flex-col md:flex-row">
      {/* Sidebar Desktop */}
      <aside className="hidden md:flex flex-col w-64 bg-slate-900 border-r border-slate-800 p-5 justify-between">
        <div className="flex flex-col gap-6">
          {/* Logo / Brand */}
          <div className="flex items-center gap-3 px-2">
            <div className="w-10 h-10 rounded-xl bg-indigo-500/20 border border-indigo-500/30 flex items-center justify-center text-indigo-400 font-bold text-xl">
              ⚡
            </div>
            <div>
              <div className="font-bold text-base tracking-tight text-white">Analytics</div>
              <div className="text-[11px] text-indigo-400 font-medium">Admin Dashboard</div>
            </div>
          </div>

          {/* Navigation Links */}
          <nav className="flex flex-col gap-1.5">
            {navItems.map((item) => {
              const isActive = currentTab === item.id;
              return (
                <Button
                  key={item.id}
                  variant={isActive ? 'primary' : 'ghost'}
                  className="justify-start gap-3 w-full h-11"
                  onPress={() => setCurrentTab(item.id)}
                >
                  <span className="text-base">{item.icon}</span>
                  <span className="font-medium text-sm">{item.label}</span>
                </Button>
              );
            })}

            <Button
              variant="ghost"
              className="justify-start gap-3 w-full h-11 text-slate-400"
              onPress={() => window.open('/docs', '_blank')}
            >
              <span className="text-base">📄</span>
              <span className="font-medium text-sm">Swagger Docs</span>
            </Button>
          </nav>
        </div>

        {/* User Card & Logout Bottom */}
        <div className="pt-4 border-t border-slate-800 flex flex-col gap-3">
          <div className="flex items-center gap-3 px-2">
            <Avatar size="sm" color="accent">
              <Avatar.Fallback>{initials}</Avatar.Fallback>
            </Avatar>
            <div className="overflow-hidden flex-1">
              <div className="text-xs font-semibold text-slate-200 truncate">
                {user?.full_name || user?.email}
              </div>
              <div className="mt-0.5">{getRoleBadge(user?.role)}</div>
            </div>
          </div>

          <Button
            size="sm"
            variant="danger-soft"
            fullWidth
            onPress={logout}
          >
            Выйти из аккаунта
          </Button>
        </div>
      </aside>

      {/* Mobile Header */}
      <header className="md:hidden flex items-center justify-between p-4 bg-slate-900 border-b border-slate-800 sticky top-0 z-40">
        <div className="flex items-center gap-2.5">
          <div className="w-8 h-8 rounded-lg bg-indigo-500/20 flex items-center justify-center text-indigo-400 font-bold">
            ⚡
          </div>
          <span className="font-bold text-white text-sm">Analytics Admin</span>
        </div>
        <Button
          size="sm"
          variant="ghost"
          onPress={() => setIsMobileMenuOpen(!isMobileMenuOpen)}
        >
          {isMobileMenuOpen ? '✕' : '☰'}
        </Button>
      </header>

      {/* Mobile Drawer */}
      {isMobileMenuOpen && (
        <div className="md:hidden bg-slate-900 border-b border-slate-800 p-4 flex flex-col gap-3">
          <nav className="flex flex-col gap-1.5">
            {navItems.map((item) => {
              const isActive = currentTab === item.id;
              return (
                <Button
                  key={item.id}
                  variant={isActive ? 'primary' : 'ghost'}
                  className="justify-start gap-3 w-full"
                  onPress={() => {
                    setCurrentTab(item.id);
                    setIsMobileMenuOpen(false);
                  }}
                >
                  <span>{item.icon}</span>
                  <span>{item.label}</span>
                </Button>
              );
            })}
          </nav>
          <div className="pt-3 border-t border-slate-800 flex items-center justify-between">
            <div className="text-xs text-slate-300 truncate max-w-[180px]">
              {user?.email}
            </div>
            <Button
              size="sm"
              variant="danger-soft"
              onPress={logout}
            >
              Выйти
            </Button>
          </div>
        </div>
      )}

      {/* Main Content Viewport */}
      <main className="flex-1 overflow-y-auto p-4 sm:p-6 lg:p-8 bg-slate-950">
        <div className="max-w-7xl mx-auto">
          {children}
        </div>
      </main>
    </div>
  );
};
