<script lang="ts">
  import { page } from "$app/state"
  import { ThemeToggle } from "@workspace/ui/components/theme-toggle"
  import { cn } from "@workspace/ui/utils"

  // Add top-level pages here, e.g. { href: "/widgets", label: "Widgets" }.
  const links: { href: string; label: string }[] = []
</script>

<header class="bg-background/80 sticky top-0 z-40 border-b backdrop-blur">
  <div class="container mx-auto flex h-14 items-center gap-6 px-4">
    <a href="/" class="font-semibold tracking-tight">Atlas</a>
    {#if links.length}
      <nav aria-label="Main" class="flex items-center gap-4 text-sm">
        {#each links as link (link.href)}
          <a
            href={link.href}
            aria-current={page.url.pathname.startsWith(link.href) ? "page" : undefined}
            class={cn(
              "text-muted-foreground hover:text-foreground rounded-sm transition-colors",
              page.url.pathname.startsWith(link.href) && "text-foreground font-medium",
            )}
          >
            {link.label}
          </a>
        {/each}
      </nav>
    {/if}
    <div class="ml-auto">
      <ThemeToggle />
    </div>
  </div>
</header>
