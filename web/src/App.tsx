import React, { useState } from 'react';
import { AuthProvider, useAuth } from './context/AuthContext';
import { SetupView } from './components/auth/SetupView';
import { LoginView } from './components/auth/LoginView';
import { AdminLayout } from './components/layout/AdminLayout';
import { OverviewView } from './components/dashboard/OverviewView';
import { UsersView } from './components/users/UsersView';
import { ApplicationsView } from './components/apps/ApplicationsView';
import { Spinner } from '@heroui/react';

const AppContent: React.FC = () => {
  const { isAuthenticated, isLoading, needsSetup } = useAuth();
  const [currentTab, setCurrentTab] = useState<'overview' | 'users' | 'apps'>('overview');

  if (isLoading) {
    return (
      <div className="min-h-screen flex flex-col items-center justify-center bg-slate-950 text-slate-100 p-4 gap-4">
        <div className="w-16 h-16 rounded-2xl bg-indigo-500/20 border border-indigo-500/30 flex items-center justify-center text-indigo-400 text-3xl font-bold">
          ⚡
        </div>
        <div className="flex items-center gap-3 text-slate-400 text-sm">
          <Spinner size="sm" color="accent" />
          <span>Загрузка аналитической панели...</span>
        </div>
      </div>
    );
  }

  if (needsSetup) {
    return <SetupView />;
  }

  if (!isAuthenticated) {
    return <LoginView />;
  }

  return (
    <AdminLayout currentTab={currentTab} setCurrentTab={setCurrentTab}>
      {currentTab === 'overview' && (
        <OverviewView
          onNavigateToUsers={() => setCurrentTab('users')}
          onNavigateToApps={() => setCurrentTab('apps')}
        />
      )}
      {currentTab === 'users' && <UsersView />}
      {currentTab === 'apps' && <ApplicationsView />}
    </AdminLayout>
  );
};

export default function App() {
  return (
    <AuthProvider>
      <AppContent />
    </AuthProvider>
  );
}
