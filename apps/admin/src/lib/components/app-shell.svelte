<script lang="ts">
  import type { Snippet } from "svelte"

  import { goto, invalidateAll } from "$app/navigation"
  import { base } from "$app/paths"
  import { page } from "$app/state"
  import LayoutDashboardIcon from "@lucide/svelte/icons/layout-dashboard"
  import LogOutIcon from "@lucide/svelte/icons/log-out"
  import MenuIcon from "@lucide/svelte/icons/menu"
  import XIcon from "@lucide/svelte/icons/x"
  import type { User } from "@workspace/api-client"
  import { Button } from "@workspace/ui/components/button"
  import { toast } from "@workspace/ui/components/sonner"
  import { ThemeToggle } from "@workspace/ui/components/theme-toggle"
  import { cn } from "@workspace/ui/utils"

  import { api, loginPath } from "$lib/api"

  let { user, children }: { user: User; children: Snippet } = $props()

  const nav = [{ href: `${base}/`, label: "Dashboard", icon: LayoutDashboardIcon, exact: true }]

  let mobileOpen = $state(false)

  function isActive(href: string, exact: boolean) {
    const path = page.url.pathname
    if (exact) return path === href || path === href.replace(/\/$/, "")
    return path === href || path.startsWith(`${href}/`)
  }

  async function signOut() {
    try {
      await api().auth.signOut()
    } catch {
      toast.error("Sign-out failed")
      return
    }
    await goto(loginPath, { replaceState: true })
    await invalidateAll()
  }

  // Close the mobile drawer after navigating.
  $effect(() => {
    void page.url.pathname
    mobileOpen = false
  })
</script>

{#snippet sidebar()}
  <div class="flex h-14 items-center px-4 font-semibold tracking-tight">Atlas Admin</div>
  <nav aria-label="Admin" class="grid gap-1 px-2">
    {#each nav as item (item.href)}
      {@const active = isActive(item.href, item.exact)}
      <a
        href={item.href}
        aria-current={active ? "page" : undefined}
        class={cn(
          "text-sidebar-foreground/80 hover:bg-sidebar-accent hover:text-sidebar-accent-foreground focus-visible:ring-ring/50 flex items-center gap-2 rounded-md px-3 py-2 text-sm outline-none focus-visible:ring-[3px]",
          active && "bg-sidebar-accent text-sidebar-accent-foreground font-medium",
        )}
      >
        <item.icon class="size-4" />
        {item.label}
      </a>
    {/each}
  </nav>
{/snippet}

<div class="flex min-h-svh">
  <aside class="bg-sidebar border-sidebar-border hidden w-60 shrink-0 border-r md:block">
    {@render sidebar()}
  </aside>

  {#if mobileOpen}
    <div class="fixed inset-0 z-50 md:hidden">
      <button
        type="button"
        class="absolute inset-0 bg-black/50"
        aria-label="Close menu"
        onclick={() => (mobileOpen = false)}
      ></button>
      <aside class="bg-sidebar relative h-full w-64 border-r shadow-lg">
        <Button
          variant="ghost"
          size="icon"
          class="absolute top-2.5 right-2"
          aria-label="Close menu"
          onclick={() => (mobileOpen = false)}
        >
          <XIcon />
        </Button>
        {@render sidebar()}
      </aside>
    </div>
  {/if}

  <div class="flex min-w-0 flex-1 flex-col">
    <header
      class="bg-background/80 sticky top-0 z-40 flex h-14 items-center gap-2 border-b px-4 backdrop-blur"
    >
      <Button
        variant="ghost"
        size="icon"
        class="md:hidden"
        aria-label="Open menu"
        aria-expanded={mobileOpen}
        onclick={() => (mobileOpen = true)}
      >
        <MenuIcon />
      </Button>
      <div class="ml-auto flex items-center gap-2">
        <span class="text-muted-foreground hidden text-sm sm:inline">{user.name}</span>
        <ThemeToggle />
        <Button variant="ghost" size="icon" aria-label="Sign out" onclick={signOut}>
          <LogOutIcon />
        </Button>
      </div>
    </header>
    <main class="flex-1 p-4 md:p-6">
      {@render children()}
    </main>
  </div>
</div>
