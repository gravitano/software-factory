<script lang="ts">
  import { goto, invalidateAll } from "$app/navigation"
  import { page } from "$app/state"
  import { isApiError } from "@workspace/api-client"
  import { Button } from "@workspace/ui/components/button"
  import * as Card from "@workspace/ui/components/card"
  import { Input } from "@workspace/ui/components/input"
  import { Label } from "@workspace/ui/components/label"

  import { api, safeRedirectTarget } from "$lib/api"

  let email = $state("")
  let password = $state("")
  let submitting = $state(false)
  let errorMessage = $state<string | null>(null)

  async function onsubmit(event: SubmitEvent) {
    event.preventDefault()
    submitting = true
    errorMessage = null
    try {
      await api().auth.signIn({ email: email.trim(), password })
      await invalidateAll()
      await goto(safeRedirectTarget(page.url.searchParams.get("redirectTo")), {
        replaceState: true,
      })
    } catch (err) {
      errorMessage =
        isApiError(err) && err.status === 401
          ? "Invalid email or password."
          : isApiError(err) && err.status === 429
            ? "Too many attempts. Please wait a moment and try again."
            : "Sign-in failed. Please try again."
    } finally {
      submitting = false
    }
  }
</script>

<svelte:head>
  <title>Sign in | Admin</title>
</svelte:head>

<div class="bg-muted/40 flex min-h-svh items-center justify-center p-6">
  <Card.Root class="w-full max-w-sm">
    <Card.Header>
      <Card.Title class="text-xl">Sign in</Card.Title>
      <Card.Description>Use your admin account to continue.</Card.Description>
    </Card.Header>
    <Card.Content>
      <form {onsubmit} class="grid gap-4" novalidate>
        <div class="grid gap-2">
          <Label for="email">Email</Label>
          <Input
            id="email"
            type="email"
            autocomplete="email"
            required
            bind:value={email}
            aria-invalid={errorMessage ? true : undefined}
          />
        </div>
        <div class="grid gap-2">
          <Label for="password">Password</Label>
          <Input
            id="password"
            type="password"
            autocomplete="current-password"
            required
            bind:value={password}
            aria-invalid={errorMessage ? true : undefined}
          />
        </div>
        {#if errorMessage}
          <p class="text-destructive text-sm" role="alert">{errorMessage}</p>
        {/if}
        <Button type="submit" class="w-full" disabled={submitting || !email || !password}>
          {submitting ? "Signing in…" : "Sign in"}
        </Button>
      </form>
    </Card.Content>
  </Card.Root>
</div>
