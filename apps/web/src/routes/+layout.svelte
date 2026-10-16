<script lang="ts">
  import "../app.css"

  import SiteHeader from "$lib/components/site-header.svelte"

  let { children } = $props()
</script>

<div class="flex min-h-svh flex-col">
  <SiteHeader />
  <main class="flex-1">
    {@render children()}
  </main>
  <footer class="text-muted-foreground border-t py-6 text-center text-sm">
    Built with Atlas — Go + SvelteKit
  </footer>
</div>
