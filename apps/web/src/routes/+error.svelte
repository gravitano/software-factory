<script lang="ts">
  import { page } from "$app/state"
  import { Button } from "@workspace/ui/components/button"
</script>

<svelte:head>
  <title>{page.status} | Atlas</title>
</svelte:head>

<section class="container mx-auto flex flex-col items-center gap-4 px-4 py-24 text-center">
  <p class="text-muted-foreground font-mono text-sm">{page.status}</p>
  <h1 class="text-3xl font-bold tracking-tight">
    {page.status === 404 ? "Page not found" : "Something went wrong"}
  </h1>
  {#if page.error?.message}
    <p class="text-muted-foreground">{page.error.message}</p>
  {/if}
  <Button href="/" variant="outline">Back home</Button>
</section>
