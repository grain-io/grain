import React, {useCallback, useEffect, useMemo, useState} from 'react';
import type {RoleName, User} from '../../types';
import {api} from '../../api/client';
import {useAuth} from '../../context/AuthContext';
import {Alert, Avatar, Button, Card, Chip, Input, Label, ListBox, Select, Spinner,} from '@heroui/react';

export const UsersView: React.FC = () => {
    const {user: currentUser} = useAuth();
    const [users, setUsers] = useState<User[]>([]);
    const [isLoading, setIsLoading] = useState(true);
    const [searchQuery, setSearchQuery] = useState('');
    const [selectedRoleFilter, setSelectedRoleFilter] = useState<string>('all');
    const [selectedStatusFilter, setSelectedStatusFilter] = useState<string>('all');

    // Modals
    const [isCreateOpen, setIsCreateOpen] = useState(false);
    const [isRoleModalOpen, setIsRoleModalOpen] = useState(false);
    const [selectedUser, setSelectedUser] = useState<User | null>(null);

    // Form states for creating a new user
    const [newEmail, setNewEmail] = useState('');
    const [newPassword, setNewPassword] = useState('');
    const [newFullName, setNewFullName] = useState('');
    const [newRole, setNewRole] = useState<RoleName>('viewer');
    const [formError, setFormError] = useState<string | null>(null);
    const [formLoading, setFormLoading] = useState(false);

    // Form states for changing role
    const [editRole, setEditRole] = useState<RoleName>('viewer');
    const [roleError, setRoleError] = useState<string | null>(null);
    const [roleLoading, setRoleLoading] = useState(false);

    // Success toast message
    const [successMessage, setSuccessMessage] = useState<string | null>(null);

    const showSuccess = (msg: string) => {
        setSuccessMessage(msg);
        setTimeout(() => {
            setSuccessMessage(null);
        }, 4000);
    };

    const loadData = useCallback(async () => {
        setIsLoading(true);
        try {
            const usersData = await api.listUsers().catch(() => []);
            setUsers(usersData);
        } catch (err) {
            console.error('Failed to load users data:', err);
        } finally {
            setIsLoading(false);
        }
    }, []);

    useEffect(() => {
        loadData();
    }, [loadData]);

    const filteredUsers = useMemo(() => {
        return users.filter((u) => {
            const matchesSearch =
                u.email.toLowerCase().includes(searchQuery.toLowerCase()) ||
                (u.full_name && u.full_name.toLowerCase().includes(searchQuery.toLowerCase()));
            const matchesRole = selectedRoleFilter === 'all' || u.role === selectedRoleFilter;
            const matchesStatus =
                selectedStatusFilter === 'all' ||
                (selectedStatusFilter === 'active' && u.is_active) ||
                (selectedStatusFilter === 'inactive' && !u.is_active);
            return matchesSearch && matchesRole && matchesStatus;
        });
    }, [users, searchQuery, selectedRoleFilter, selectedStatusFilter]);

    const handleCreateUser = async (e: React.FormEvent) => {
        e.preventDefault();
        setFormError(null);

        if (!newEmail || !newPassword) {
            setFormError('Заполните обязательные поля: Email и пароль');
            return;
        }
        if (newPassword.length < 6) {
            setFormError('Пароль должен быть не менее 6 символов');
            return;
        }

        setFormLoading(true);
        try {
            await api.createUser({
                email: newEmail,
                password: newPassword,
                full_name: newFullName,
                role: newRole,
            });
            setIsCreateOpen(false);
            setNewEmail('');
            setNewPassword('');
            setNewFullName('');
            setNewRole('viewer');
            showSuccess('Пользователь успешно создан!');
            loadData();
        } catch (err: unknown) {
            if (err instanceof Error) {
                setFormError(err.message);
            } else {
                setFormError('Не удалось создать пользователя');
            }
        } finally {
            setFormLoading(false);
        }
    };

    const handleUpdateRole = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!selectedUser) return;
        setRoleError(null);
        setRoleLoading(true);
        try {
            await api.updateUserRole(selectedUser.id, editRole);
            setIsRoleModalOpen(false);
            showSuccess(`Роль пользователя ${selectedUser.email} изменена на ${editRole}`);
            loadData();
        } catch (err: unknown) {
            if (err instanceof Error) {
                setRoleError(err.message);
            } else {
                setRoleError('Не удалось изменить роль');
            }
        } finally {
            setRoleLoading(false);
        }
    };

    const handleToggleStatus = async (userToToggle: User) => {
        if (currentUser?.id === userToToggle.id) {
            alert('Вы не можете деактивировать собственную учетную запись');
            return;
        }
        const newStatus = !userToToggle.is_active;
        const confirmAction = window.confirm(
            `Вы действительно хотите ${newStatus ? 'активировать' : 'деактивировать'} пользователя ${userToToggle.email}?`
        );
        if (!confirmAction) return;

        try {
            await api.updateUserStatus(userToToggle.id, newStatus);
            showSuccess(`Статус пользователя ${userToToggle.email} успешно обновлен`);
            loadData();
        } catch (err: unknown) {
            const msg = err instanceof Error ? err.message : 'Ошибка обновления статуса';
            alert(`Ошибка: ${msg}`);
        }
    };

    const openRoleModal = (u: User) => {
        setSelectedUser(u);
        setEditRole(u.role);
        setRoleError(null);
        setIsRoleModalOpen(true);
    };

    const getRoleBadge = (role: RoleName) => {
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

    return (
        <div className="flex flex-col gap-6">
            {/* Page Header */}
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold tracking-tight text-white flex items-center gap-2.5">
                        <span>👥</span> Управление пользователями
                    </h1>
                    <p className="text-sm text-slate-400 mt-1">
                        Создание учетных записей, распределение ролей (RBAC) и контроль доступа сотрудников.
                    </p>
                </div>

                <div className="flex items-center gap-2">
                    <Button
                        variant="primary"
                        onPress={() => {
                            setFormError(null);
                            setIsCreateOpen(true);
                        }}
                    >
                        Добавить пользователя
                    </Button>
                </div>
            </div>

            {/* Success Notification Alert */}
            {successMessage && (
                <Alert status="success">
                    <Alert.Indicator/>
                    <Alert.Content>
                        <Alert.Title>Успешно</Alert.Title>
                        <Alert.Description>{successMessage}</Alert.Description>
                    </Alert.Content>
                </Alert>
            )}

            {/* Filters and Search Bar Card */}
            <Card className="p-4 flex flex-col md:flex-row">
                <div className="flex-1 relative">
                    <Input
                        placeholder="Поиск по email или имени..."
                        value={searchQuery}
                        onChange={(e) => setSearchQuery(e.target.value)}
                        className="w-full"
                    />
                </div>

                <div className="flex items-center flex-wrap gap-2">
                    <Select
                        placeholder={"Все роли"}
                        value={selectedRoleFilter}
                        onChange={(e) => setSelectedRoleFilter(e + "")}
                    >
                        <Select.Trigger>
                            <Select.Value/>
                            <Select.Indicator/>
                        </Select.Trigger>
                        <Select.Popover>
                            <ListBox>
                                <ListBox.Item id={"all"} textValue={"Все роли"}>
                                    Все роли
                                </ListBox.Item>
                                <ListBox.Item id={"admin"} textValue={"Admin"}>
                                    Admin
                                </ListBox.Item>
                                <ListBox.Item id={"manager"} textValue={"Manager"}>
                                    Manager
                                </ListBox.Item>
                                <ListBox.Item id={"analyst"} textValue={"Analyst"}>
                                    Analyst
                                </ListBox.Item>
                                <ListBox.Item id={"viewer"} textValue={"Viewer"}>
                                    Viewer
                                </ListBox.Item>
                            </ListBox>
                        </Select.Popover>
                    </Select>

                    <Select
                        value={selectedStatusFilter}
                        onChange={(e) => setSelectedStatusFilter(e + "")}
                    >
                        <Select.Trigger>
                            <Select.Value/>
                            <Select.Indicator/>
                        </Select.Trigger>
                        <Select.Popover>
                            <ListBox>
                                <ListBox.Item id={"all"} textValue={"Все роли"}>
                                    Все статусы
                                </ListBox.Item>
                                <ListBox.Item id={"active"} textValue={"Только активные"}>
                                    Только активные
                                </ListBox.Item>
                                <ListBox.Item id={"inactive"} textValue={"Деактивированные"}>
                                    Деактивированные
                                </ListBox.Item>
                            </ListBox>
                        </Select.Popover>
                    </Select>
                </div>
            </Card>

            {/* Users Table / List Card */}
            <Card className="bg-slate-900 border-slate-800 overflow-hidden p-0">
                <div className="overflow-x-auto">
                    {isLoading ? (
                        <div className="p-12 flex flex-col items-center justify-center gap-3 text-slate-400">
                            <Spinner size="lg" color="accent"/>
                            <span className="text-sm font-medium">Загрузка пользователей...</span>
                        </div>
                    ) : filteredUsers.length === 0 ? (
                        <div className="p-12 text-center text-slate-400 flex flex-col items-center gap-2">
                            <span className="text-3xl">👥</span>
                            <p className="text-base font-semibold text-slate-200">Пользователи не найдены</p>
                            <p className="text-xs text-slate-500 max-w-sm">
                                Попробуйте изменить параметры поиска или добавить нового пользователя.
                            </p>
                        </div>
                    ) : (
                        <table className="w-full text-left border-collapse text-sm">
                            <thead>
                            <tr className="border-b border-slate-800 bg-slate-950/50 text-[11px] uppercase tracking-wider text-slate-400 font-semibold">
                                <th className="py-3.5 px-4 sm:px-6">Пользователь</th>
                                <th className="py-3.5 px-4">Роль</th>
                                <th className="py-3.5 px-4">Статус</th>
                                <th className="py-3.5 px-4">Дата создания</th>
                                <th className="py-3.5 px-4 sm:px-6 text-right">Действия</th>
                            </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-800/60">
                            {filteredUsers.map((u) => {
                                const initials = (u.full_name || u.email || 'U')
                                    .split(' ')
                                    .map((n) => n[0])
                                    .slice(0, 2)
                                    .join('')
                                    .toUpperCase();
                                const isSelf = currentUser?.id === u.id;

                                return (
                                    <tr key={u.id} className="hover:bg-slate-800/30 transition">
                                        <td className="py-4 px-4 sm:px-6">
                                            <div className="flex items-center gap-3">
                                                <Avatar size="sm" color="accent">
                                                    <Avatar.Fallback>{initials}</Avatar.Fallback>
                                                </Avatar>
                                                <div>
                                                    <div
                                                        className="font-semibold text-slate-100 flex items-center gap-1.5">
                                                        <span>{u.full_name || '—'}</span>
                                                        {isSelf && (
                                                            <Chip size="sm" color="accent" variant="soft">
                                                                Вы
                                                            </Chip>
                                                        )}
                                                    </div>
                                                    <div className="text-xs text-slate-400 font-mono mt-0.5">
                                                        {u.email}
                                                    </div>
                                                </div>
                                            </div>
                                        </td>

                                        <td className="py-4 px-4">
                                            {getRoleBadge(u.role)}
                                        </td>

                                        <td className="py-4 px-4">
                                            {u.is_active ? (
                                                <Chip size="sm" color="success" variant="soft">
                                                    Активен
                                                </Chip>
                                            ) : (
                                                <Chip size="sm" color="danger" variant="soft">
                                                    Отключен
                                                </Chip>
                                            )}
                                        </td>

                                        <td className="py-4 px-4 text-xs text-slate-400">
                                            {new Date(u.created_at).toLocaleDateString('ru-RU', {
                                                day: '2-digit',
                                                month: 'short',
                                                year: 'numeric',
                                            })}
                                        </td>

                                        <td className="py-4 px-4 sm:px-6 text-right">
                                            <div className="flex items-center justify-end gap-1.5">
                                                <Button
                                                    size="sm"
                                                    variant="ghost"
                                                    onPress={() => openRoleModal(u)}
                                                >
                                                    ✏️ Роль
                                                </Button>

                                                <Button
                                                    size="sm"
                                                    variant={u.is_active ? 'danger-soft' : 'outline'}
                                                    isDisabled={isSelf}
                                                    onPress={() => handleToggleStatus(u)}
                                                >
                                                    {u.is_active ? '🔴 Выкл' : '🟢 Вкл'}
                                                </Button>
                                            </div>
                                        </td>
                                    </tr>
                                );
                            })}
                            </tbody>
                        </table>
                    )}
                </div>
            </Card>

            {/* Modal: Create User */}
            {isCreateOpen && (
                <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/70 backdrop-blur-sm">
                    <Card
                        className="w-full max-w-md bg-slate-900 border-slate-800 text-slate-100 shadow-2xl p-6 flex flex-col gap-4">
                        <div className="flex justify-between items-center border-b border-slate-800 pb-3">
                            <h2 className="text-lg font-bold">Добавить пользователя</h2>
                            <Button size="sm" variant="ghost" onPress={() => setIsCreateOpen(false)}>
                                ✕
                            </Button>
                        </div>

                        <div className="flex flex-col gap-4">
                            {formError && (
                                <Alert status="danger">
                                    <Alert.Indicator/>
                                    <Alert.Content>
                                        <Alert.Title>Ошибка</Alert.Title>
                                        <Alert.Description>{formError}</Alert.Description>
                                    </Alert.Content>
                                </Alert>
                            )}

                            <form onSubmit={handleCreateUser} className="flex flex-col gap-4">
                                <div className="flex flex-col gap-1.5">
                                    <Label className="text-xs font-semibold text-slate-400">ФИО / Имя</Label>
                                    <Input
                                        placeholder="Алексей Смирнов"
                                        value={newFullName}
                                        onChange={(e) => setNewFullName(e.target.value)}
                                    />
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <Label className="text-xs font-semibold text-slate-400">Email *</Label>
                                    <Input
                                        type="email"
                                        required
                                        placeholder="user@company.com"
                                        value={newEmail}
                                        onChange={(e) => setNewEmail(e.target.value)}
                                    />
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <Label className="text-xs font-semibold text-slate-400">Пароль *</Label>
                                    <Input
                                        type="password"
                                        required
                                        placeholder="Минимум 6 символов"
                                        value={newPassword}
                                        onChange={(e) => setNewPassword(e.target.value)}
                                    />
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <Label className="text-xs font-semibold text-slate-400">Роль доступа *</Label>
                                    <select
                                        value={newRole}
                                        onChange={(e) => setNewRole(e.target.value as RoleName)}
                                        className="px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-xl text-sm text-slate-100 focus:outline-none focus:ring-2 focus:ring-primary"
                                    >
                                        <option value="viewer">Viewer (Наблюдатель)</option>
                                        <option value="analyst">Analyst (Аналитик)</option>
                                        <option value="manager">Manager (Менеджер)</option>
                                        <option value="admin">Admin (Администратор)</option>
                                    </select>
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
                                        {formLoading ? <Spinner size="sm" color="current"/> : 'Создать'}
                                    </Button>
                                </div>
                            </form>
                        </div>
                    </Card>
                </div>
            )}

            {/* Modal: Change User Role */}
            {isRoleModalOpen && selectedUser && (
                <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/70 backdrop-blur-sm">
                    <Card
                        className="w-full max-w-md bg-slate-900 border-slate-800 text-slate-100 shadow-2xl p-6 flex flex-col gap-4">
                        <div className="flex justify-between items-center border-b border-slate-800 pb-3">
                            <h2 className="text-lg font-bold">Изменить роль пользователя</h2>
                            <Button size="sm" variant="ghost" onPress={() => setIsRoleModalOpen(false)}>
                                ✕
                            </Button>
                        </div>

                        <div className="flex flex-col gap-4">
                            {roleError && (
                                <Alert status="danger">
                                    <Alert.Indicator/>
                                    <Alert.Content>
                                        <Alert.Title>Ошибка</Alert.Title>
                                        <Alert.Description>{roleError}</Alert.Description>
                                    </Alert.Content>
                                </Alert>
                            )}

                            <div
                                className="p-3 bg-slate-800/50 rounded-xl border border-slate-800 text-xs text-slate-300">
                                Пользователь: <span className="font-semibold text-white">{selectedUser.email}</span>
                                {selectedUser.full_name && ` (${selectedUser.full_name})`}
                            </div>

                            <form onSubmit={handleUpdateRole} className="flex flex-col gap-4">
                                <div className="flex flex-col gap-1.5">
                                    <Label className="text-xs font-semibold text-slate-400">Выберите новую роль</Label>
                                    <select
                                        value={editRole}
                                        onChange={(e) => setEditRole(e.target.value as RoleName)}
                                        className="px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-xl text-sm text-slate-100 focus:outline-none focus:ring-2 focus:ring-primary"
                                    >
                                        <option value="viewer">Viewer (Наблюдатель - только чтение)</option>
                                        <option value="analyst">Analyst (Аналитик - отчеты и статистика)</option>
                                        <option value="manager">Manager (Менеджер - управление приложениями)</option>
                                        <option value="admin">Admin (Администратор - полный доступ)</option>
                                    </select>
                                </div>

                                <div className="flex justify-end gap-2 pt-2">
                                    <Button variant="ghost" onPress={() => setIsRoleModalOpen(false)}>
                                        Отмена
                                    </Button>
                                    <Button
                                        type="submit"
                                        variant="primary"
                                        isDisabled={roleLoading}
                                    >
                                        {roleLoading ? <Spinner size="sm" color="current"/> : 'Сохранить роль'}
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
