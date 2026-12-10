import { page } from '@inertiajs/svelte';
import { toast } from 'svelte-sonner';

// Shows the server's flash "toast" message once per visit that carries it.
export function useFlashToast() {
    $effect(() => {
        const message = page.flash?.toast;
        if (typeof message === 'string' && message !== '') {
            toast.success(message);
        }
    });
}
