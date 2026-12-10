<script lang="ts">
    import { Link, page } from '@inertiajs/svelte';
    import { ShieldCheck } from '@lucide/svelte';
    import { ModeWatcher } from 'mode-watcher';
    import type { Snippet } from 'svelte';

    import { Toaster } from '@/components/ui/sonner';
    import { useFlashToast } from '@/lib/flash-toast.svelte';
    import type { SharedProps } from '@/types/shared';

    let {
        title,
        heading,
        description,
        children,
        footer,
    }: {
        title: string;
        heading: string;
        description: string;
        children: Snippet;
        footer?: Snippet;
    } = $props();

    const shared = $derived(page.props as SharedProps);
    const appName = $derived(shared.name || 'Admin Panel');
    const flashStatus = $derived(
        typeof page.flash?.status === 'string'
            ? page.flash.status
            : typeof shared.status === 'string'
              ? shared.status
              : null,
    );

    useFlashToast();
</script>

<svelte:head>
    <title>{title}</title>
</svelte:head>

<ModeWatcher />

<div class="flex min-h-screen flex-col items-center justify-center bg-muted/40 px-4 py-10 text-foreground">
    <div class="w-full max-w-md">
        <div class="mb-8 flex flex-col items-center text-center">
            <Link
                href="/"
                class="mb-4 inline-flex items-center gap-3 font-semibold tracking-tight"
                aria-label={appName}
            >
                <span
                    class="flex size-11 items-center justify-center rounded-2xl bg-gradient-to-br from-primary to-primary/80 text-primary-foreground shadow-lg shadow-primary/25 ring-1 ring-primary-foreground/15"
                >
                    <ShieldCheck class="size-5.5" />
                </span>
            </Link>
            <h1 class="text-2xl font-bold tracking-tight">{heading}</h1>
            <p class="mt-1.5 text-sm text-muted-foreground">{description}</p>
            <p class="mt-1 text-xs font-medium text-muted-foreground/80">{appName}</p>
        </div>

        {#if flashStatus}
            <div
                role="status"
                class="mb-4 rounded-xl border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm font-medium text-emerald-700 dark:text-emerald-300"
            >
                {flashStatus}
            </div>
        {/if}

        <div class="rounded-2xl border border-border bg-card p-6 shadow-sm">{@render children()}</div>

        {#if footer}
            <div class="mt-6 text-center text-sm text-muted-foreground">{@render footer()}</div>
        {/if}
    </div>
</div>

<Toaster richColors position="bottom-right" />
