<script lang="ts">
  import "../app.css"

  import { Toaster } from "@workspace/ui/components/sonner"

  let { children } = $props()
</script>

{@render children()}
<Toaster richColors closeButton position="top-right" />
