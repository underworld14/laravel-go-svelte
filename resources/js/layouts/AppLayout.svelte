<script lang="ts">
    import { Link, page, router } from '@inertiajs/svelte';
    import {
        Check,
        ChevronDown,
        ChevronsUpDown,
        KeyRound,
        LogOut,
        Menu,
        Moon,
        PanelLeftClose,
        PanelLeftOpen,
        ShieldCheck,
        Sun,
        X,
    } from '@lucide/svelte';
    import { ModeWatcher, mode, setMode } from 'mode-watcher';
    import type { Snippet } from 'svelte';

    import * as DropdownMenu from '@/components/ui/dropdown-menu';
    import { Toaster } from '@/components/ui/sonner';
    import { useFlashToast } from '@/lib/flash-toast.svelte';
    import { getSidebarIcon } from '@/lib/sidebar-icons';
    import { cn } from '@/lib/utils';
    import type { SharedProps } from '@/types/shared';
    import type { SidebarMenu } from '@/types/sidebar-menu';

    let { title, children }: { title: string; children: Snippet } = $props();

    const fallbackNavItems: SidebarMenu[] = [
        {
            id: 1,
            parent_id: null,
            label: 'Dashboard',
            href: '/dashboard',
            icon: 'layout-dashboard',
            active_prefix: '/dashboard',
            sort_order: 1,
            is_active: true,
            created_at: '',
            updated_at: '',
        },
        {
            id: 2,
            parent_id: null,
            label: 'Users',
            href: '/users',
            icon: 'users',
            active_prefix: '/users',
            sort_order: 2,
            is_active: true,
            created_at: '',
            updated_at: '',
        },
        {
            id: 3,
            parent_id: null,
            label: 'Sidebar Menus',
            href: '/sidebar-menus',
            icon: 'menu',
            active_prefix: '/sidebar-menus',
            sort_order: 3,
            is_active: true,
            created_at: '',
            updated_at: '',
        },
    ];

    const shared = $derived(page.props as SharedProps);
    const appName = $derived(shared.name || 'Admin Panel');
    const currentUser = $derived(shared.auth?.user ?? null);
    const navItems = $derived(shared.sidebarMenus?.length ? shared.sidebarMenus : fallbackNavItems);
    const displayUser = $derived(currentUser ?? { name: 'Workspace Admin', email: 'admin@example.com' });

    let sidebarOpen = $state(false);
    let sidebarCollapsed = $state(false);
    let openSubmenus = $state<Record<number, boolean>>({});

    useFlashToast();

    function getInitials(name: string): string {
        return name
            .trim()
            .split(/\s+/)
            .slice(0, 2)
            .map((part) => part[0]?.toUpperCase() ?? '')
            .join('');
    }

    function isActivePrefix(prefix: string): boolean {
        return prefix !== '#' && prefix !== '' && page.url.startsWith(prefix);
    }

    const itemClass = (active: boolean) =>
        cn(
            'group relative flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-sm font-medium transition-all duration-200',
            sidebarCollapsed && 'lg:justify-center lg:px-0',
            active
                ? 'bg-gradient-to-r from-primary/18 via-primary/10 to-primary/5 font-semibold text-primary ring-1 ring-primary/20 dark:from-primary/25 dark:via-primary/15 dark:to-primary/5 dark:text-sidebar-primary dark:ring-primary/30'
                : 'text-sidebar-foreground/80 hover:bg-sidebar-accent/90 hover:text-sidebar-accent-foreground dark:text-sidebar-foreground/85',
        );
</script>

<svelte:head>
    <title>{title}</title>
</svelte:head>

<ModeWatcher />

<div class="flex min-h-screen bg-muted/40 text-foreground">
    {#if sidebarOpen}
        <button
            type="button"
            class="fixed inset-0 z-40 bg-black/45 backdrop-blur-xs lg:hidden"
            aria-label="Close navigation menu"
            onclick={() => (sidebarOpen = false)}
        ></button>
    {/if}

    <div
        class={cn(
            'fixed inset-y-0 left-0 z-50 flex transition-all duration-300 ease-out lg:sticky lg:top-0 lg:h-screen lg:p-3 lg:pr-0',
            sidebarOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0',
        )}
    >
        <aside
            class={cn(
                'flex h-full w-68 flex-col border-r border-sidebar-border/80 bg-sidebar/95 text-sidebar-foreground backdrop-blur-md transition-all duration-300 ease-out',
                'lg:rounded-2xl lg:border lg:shadow-xl lg:shadow-black/[0.05] dark:lg:shadow-black/30',
                sidebarCollapsed ? 'lg:w-[76px]' : 'lg:w-64',
            )}
        >
            <div
                class={cn(
                    'flex h-16 items-center border-b border-sidebar-border/70 px-4',
                    sidebarCollapsed ? 'lg:justify-center lg:px-2' : 'justify-between',
                )}
            >
                <Link
                    href="/dashboard"
                    class={cn(
                        'flex items-center gap-3 font-semibold tracking-tight',
                        sidebarCollapsed && 'lg:justify-center',
                    )}
                    title={appName}
                >
                    <span
                        class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-primary to-primary/80 text-primary-foreground shadow-md shadow-primary/25 ring-1 ring-primary-foreground/15"
                    >
                        <ShieldCheck class="size-4.5" />
                    </span>
                    <div class={cn('flex flex-col leading-none', sidebarCollapsed && 'lg:hidden')}>
                        <span class="text-sm font-bold tracking-tight">{appName}</span>
                        <span class="mt-1 text-[11px] font-medium text-muted-foreground">Workspace</span>
                    </div>
                </Link>

                {#if !sidebarCollapsed}
                    <button
                        type="button"
                        onclick={() => (sidebarCollapsed = true)}
                        class="hidden rounded-lg p-1.5 text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground lg:inline-flex"
                        title="Collapse sidebar"
                        aria-label="Collapse sidebar"
                    >
                        <PanelLeftClose class="size-4" />
                    </button>
                {/if}

                <button
                    type="button"
                    onclick={() => (sidebarOpen = false)}
                    class="rounded-lg p-1.5 text-muted-foreground hover:bg-sidebar-accent hover:text-sidebar-accent-foreground lg:hidden"
                    aria-label="Close navigation menu"
                >
                    <X class="size-5" />
                </button>
            </div>

            {#if sidebarCollapsed}
                <div class="hidden justify-center border-b border-sidebar-border/60 py-2 lg:flex">
                    <button
                        type="button"
                        onclick={() => (sidebarCollapsed = false)}
                        class="rounded-lg p-1.5 text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
                        title="Expand sidebar"
                        aria-label="Expand sidebar"
                    >
                        <PanelLeftOpen class="size-4" />
                    </button>
                </div>
            {/if}

            <nav class="flex flex-1 flex-col gap-1.5 p-3" aria-label="Main Navigation">
                <p
                    class={cn(
                        'px-3 py-1 text-[11px] font-semibold tracking-wider text-muted-foreground/80 uppercase',
                        sidebarCollapsed && 'lg:hidden',
                    )}
                >
                    Menu
                </p>
                {#each navItems as item (item.id)}
                    {@const hasChildren = Boolean(item.children?.length)}
                    {@const childActive =
                        item.children?.some((child: SidebarMenu) =>
                            page.url.startsWith(child.active_prefix || child.href),
                        ) ?? false}
                    {@const active = childActive || isActivePrefix(item.active_prefix || item.href)}
                    {@const isOpen = openSubmenus[item.id] ?? childActive}
                    {@const Icon = getSidebarIcon(item.icon)}

                    <div class="flex flex-col gap-1">
                        {#if hasChildren}
                            <button
                                type="button"
                                onclick={() => {
                                    if (sidebarCollapsed) {
                                        sidebarCollapsed = false;
                                        openSubmenus[item.id] = true;
                                        return;
                                    }
                                    openSubmenus[item.id] = !isOpen;
                                }}
                                title={sidebarCollapsed ? item.label : undefined}
                                aria-expanded={isOpen}
                                class={itemClass(active)}
                            >
                                <Icon
                                    class={cn(
                                        'size-4.5 shrink-0 transition-transform duration-200',
                                        !active && 'group-hover:scale-105',
                                    )}
                                />
                                <span class={cn('flex-1 truncate', sidebarCollapsed && 'lg:hidden')}>{item.label}</span>
                                <ChevronDown
                                    class={cn(
                                        'size-4 shrink-0 text-muted-foreground transition-transform duration-200',
                                        sidebarCollapsed && 'lg:hidden',
                                        !isOpen && '-rotate-90',
                                    )}
                                />
                            </button>
                        {:else}
                            <Link
                                href={item.href}
                                onclick={() => (sidebarOpen = false)}
                                title={sidebarCollapsed ? item.label : undefined}
                                aria-current={active ? 'page' : undefined}
                                class={itemClass(active)}
                            >
                                <Icon
                                    class={cn(
                                        'size-4.5 shrink-0 transition-transform duration-200',
                                        !active && 'group-hover:scale-105',
                                    )}
                                />
                                <span class={cn('flex-1 truncate', sidebarCollapsed && 'lg:hidden')}>{item.label}</span>
                            </Link>
                        {/if}

                        {#if !sidebarCollapsed && hasChildren && isOpen}
                            <div class="ml-4 flex flex-col gap-1 border-l border-sidebar-border/70 pl-3">
                                {#each item.children ?? [] as child (child.id)}
                                    {@const isChildActive = isActivePrefix(child.active_prefix || child.href)}
                                    {@const ChildIcon = getSidebarIcon(child.icon)}
                                    <Link
                                        href={child.href}
                                        onclick={() => (sidebarOpen = false)}
                                        aria-current={isChildActive ? 'page' : undefined}
                                        class={cn(
                                            'flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-xs font-medium transition-colors',
                                            isChildActive
                                                ? 'bg-primary/12 font-semibold text-primary dark:bg-primary/20 dark:text-sidebar-primary'
                                                : 'text-sidebar-foreground/75 hover:bg-sidebar-accent/80 hover:text-sidebar-accent-foreground',
                                        )}
                                    >
                                        <ChildIcon class="size-3.5 shrink-0" />
                                        <span class="truncate">{child.label}</span>
                                    </Link>
                                {/each}
                            </div>
                        {/if}
                    </div>
                {/each}
            </nav>

            <div class="border-t border-sidebar-border/70 p-3">
                <DropdownMenu.Root>
                    <DropdownMenu.Trigger
                        class={cn(
                            'flex w-full items-center gap-2.5 rounded-xl border border-sidebar-border/60 bg-muted/50 p-2 text-left transition-all hover:bg-sidebar-accent hover:text-sidebar-accent-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none',
                            sidebarCollapsed ? 'lg:justify-center lg:p-2' : 'justify-between',
                        )}
                        aria-label="User menu"
                    >
                        <div class={cn('flex min-w-0 items-center gap-2.5', sidebarCollapsed && 'lg:justify-center')}>
                            <div
                                class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-gradient-to-br from-primary/20 to-primary/10 text-xs font-bold text-primary ring-1 ring-primary/25"
                            >
                                {getInitials(displayUser.name)}
                            </div>
                            <div class={cn('min-w-0', sidebarCollapsed && 'lg:hidden')}>
                                <p class="truncate text-sm font-semibold text-foreground">{displayUser.name}</p>
                                <p class="truncate text-xs text-muted-foreground">{displayUser.email}</p>
                            </div>
                        </div>
                        <ChevronsUpDown
                            class={cn('size-4 shrink-0 text-muted-foreground', sidebarCollapsed && 'lg:hidden')}
                        />
                    </DropdownMenu.Trigger>

                    <DropdownMenu.Content
                        side={sidebarCollapsed ? 'right' : 'top'}
                        align={sidebarCollapsed ? 'end' : 'start'}
                        sideOffset={8}
                        class="w-60 rounded-xl p-1.5"
                    >
                        <div class="px-2.5 py-2">
                            <p class="truncate text-sm font-semibold">{displayUser.name}</p>
                            <p class="truncate text-xs text-muted-foreground">{displayUser.email}</p>
                        </div>

                        <DropdownMenu.Separator />
                        <DropdownMenu.Label class="text-[11px] font-semibold tracking-wider uppercase">
                            Appearance
                        </DropdownMenu.Label>
                        <DropdownMenu.Item onSelect={() => setMode('light')} class="justify-between">
                            <span class="flex items-center gap-2.5">
                                <Sun class="size-4 text-muted-foreground" />
                                Light mode
                            </span>
                            {#if mode.current === 'light'}<Check class="size-4 text-primary" />{/if}
                        </DropdownMenu.Item>
                        <DropdownMenu.Item onSelect={() => setMode('dark')} class="justify-between">
                            <span class="flex items-center gap-2.5">
                                <Moon class="size-4 text-muted-foreground" />
                                Dark mode
                            </span>
                            {#if mode.current === 'dark'}<Check class="size-4 text-primary" />{/if}
                        </DropdownMenu.Item>

                        {#if currentUser}
                            <DropdownMenu.Separator />
                            <DropdownMenu.Item
                                onSelect={() => {
                                    sidebarOpen = false;
                                    router.visit('/change-password');
                                }}
                            >
                                <KeyRound class="size-4 text-muted-foreground" />
                                Change password
                            </DropdownMenu.Item>
                            <DropdownMenu.Separator />
                            <DropdownMenu.Item variant="destructive" onSelect={() => router.post('/logout')}>
                                <LogOut class="size-4" />
                                Sign out
                            </DropdownMenu.Item>
                        {/if}
                    </DropdownMenu.Content>
                </DropdownMenu.Root>
            </div>
        </aside>
    </div>

    <main class="min-w-0 flex-1 p-4 sm:p-6 lg:p-8">
        <div class="mb-4 flex items-center lg:hidden">
            <button
                type="button"
                onclick={() => (sidebarOpen = true)}
                class="inline-flex items-center gap-2 rounded-xl border border-border bg-background/90 px-3 py-2 text-sm font-medium text-muted-foreground shadow-xs backdrop-blur-xs hover:bg-muted hover:text-foreground"
                aria-label="Open navigation menu"
            >
                <Menu class="size-4.5" />
                <span>Menu</span>
            </button>
        </div>
        <div class="mx-auto max-w-6xl">{@render children()}</div>
    </main>
</div>

<Toaster richColors position="bottom-right" />
