<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { cn, type WithElementRef } from "../../utils"

  let {
    ref = $bindable(null),
    class: className,
    orientation = "horizontal",
    decorative = true,
    ...restProps
  }: WithElementRef<HTMLAttributes<HTMLDivElement>> & {
    orientation?: "horizontal" | "vertical"
    decorative?: boolean
  } = $props()
</script>

<div
  bind:this={ref}
  data-slot="separator"
  data-orientation={orientation}
  role={decorative ? "none" : "separator"}
  aria-orientation={decorative ? undefined : orientation}
  class={cn(
    "bg-border shrink-0",
    orientation === "horizontal" ? "h-px w-full" : "h-full w-px self-stretch",
    className,
  )}
  {...restProps}
></div>
