<script lang="ts">
  // Notifications éphémères.
  import { toasts } from '../state.svelte'
</script>

<div class="pointer-events-none fixed right-5 bottom-5 z-50 flex w-96 flex-col gap-2">
  {#each toasts as t (t.id)}
    <div class="alert pointer-events-auto shadow-pop {t.kind === 'error' ? 'alert-danger' : t.kind === 'info' ? 'alert-info' : 'alert-success'} text-[13px]">
      {t.text}
    </div>
  {/each}
</div>
