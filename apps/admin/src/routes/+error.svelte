<script lang="ts">
  import { base } from "$app/paths"
  import { page } from "$app/state"
  import { Button } from "@workspace/ui/components/button"
</script>

<svelte:head>
  <title>{page.status} | Admin</title>
</svelte:head>

<div class="flex min-h-svh flex-col items-center justify-center gap-4 p-6 text-center">
  <p class="text-muted-foreground font-mono text-sm">{page.status}</p>
  <h1 class="text-2xl font-bold tracking-tight">
    {page.status === 404 ? "Not found" : "Something went wrong"}
  </h1>
  {#if page.error?.message}
    <p class="text-muted-foreground max-w-md">{page.error.message}</p>
  {/if}
  <div class="flex gap-2">
    <Button variant="outline" onclick={() => location.reload()}>Retry</Button>
    <Button href="{base}/">Dashboard</Button>
  </div>
</div>
