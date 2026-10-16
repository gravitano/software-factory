<script lang="ts">
  import MoonIcon from "@lucide/svelte/icons/moon"
  import SunIcon from "@lucide/svelte/icons/sun"
  import { Button } from "../button"
</script>

<!--
  Click handling lives in the inline script of each app's `app.html`
  (delegated on [data-theme-toggle]), so the toggle also works on pages
  rendered without client-side JavaScript (`csr = false`).
-->
<Button variant="ghost" size="icon" class="relative" data-theme-toggle aria-label="Toggle theme">
  <SunIcon class="scale-100 rotate-0 transition-all dark:scale-0 dark:-rotate-90" />
  <MoonIcon class="absolute scale-0 rotate-90 transition-all dark:scale-100 dark:rotate-0" />
</Button>
