<script lang="ts">
  import { AlertDialog as AlertDialogPrimitive } from "bits-ui"
  import { cn } from "../../utils"
  import { buttonVariants, type ButtonVariant } from "../button/button.svelte"

  let {
    ref = $bindable(null),
    class: className,
    variant = "default",
    ...restProps
  }: AlertDialogPrimitive.ActionProps & { variant?: ButtonVariant } = $props()
</script>

<AlertDialogPrimitive.Action
  bind:ref
  data-slot="alert-dialog-action"
  class={cn(buttonVariants({ variant }), className)}
  {...restProps}
/>
