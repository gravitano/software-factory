<script lang="ts">
  import * as Card from "@workspace/ui/components/card"

  let { data } = $props()
</script>

<svelte:head>
  <title>Dashboard | Admin</title>
</svelte:head>

<div class="flex flex-col gap-6">
  <h1 class="text-2xl font-bold tracking-tight">Dashboard</h1>

  <Card.Root>
    <Card.Header>
      <Card.Title>Welcome, {data.session?.user.name}</Card.Title>
      <Card.Description>
        Nothing here yet. Add admin pages under <code class="font-mono">src/routes/(app)/</code>
        and link them from the sidebar in <code class="font-mono">app-shell.svelte</code>.
      </Card.Description>
    </Card.Header>
  </Card.Root>
</div>
