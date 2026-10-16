import { AlertDialog as AlertDialogPrimitive } from "bits-ui"
import Action from "./alert-dialog-action.svelte"
import Cancel from "./alert-dialog-cancel.svelte"
import Content from "./alert-dialog-content.svelte"
import Description from "./alert-dialog-description.svelte"
import Footer from "./alert-dialog-footer.svelte"
import Header from "./alert-dialog-header.svelte"
import Overlay from "./alert-dialog-overlay.svelte"
import Title from "./alert-dialog-title.svelte"

const Root = AlertDialogPrimitive.Root
const Trigger = AlertDialogPrimitive.Trigger
const Portal = AlertDialogPrimitive.Portal

export {
  Root,
  Trigger,
  Portal,
  Action,
  Cancel,
  Content,
  Description,
  Footer,
  Header,
  Overlay,
  Title,
  Root as AlertDialog,
  Trigger as AlertDialogTrigger,
  Action as AlertDialogAction,
  Cancel as AlertDialogCancel,
  Content as AlertDialogContent,
  Description as AlertDialogDescription,
  Footer as AlertDialogFooter,
  Header as AlertDialogHeader,
  Title as AlertDialogTitle,
}
