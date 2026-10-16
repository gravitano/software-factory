<script lang="ts">
  import AppShell from "$lib/components/app-shell.svelte"

  let { data, children } = $props()
</script>

{#if data.session}
  <AppShell user={data.session.user}>
    {@render children()}
  </AppShell>
{/if}
