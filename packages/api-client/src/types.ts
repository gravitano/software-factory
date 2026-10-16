// API contract types, generated from the API's OpenAPI spec.
// Regenerate with `pnpm gen:api` after changing the API.
import type { components } from "./schema"

type Schemas = components["schemas"]

export type User = Schemas["User"]
export type Session = Schemas["Session"]
export type ErrorResponse = Schemas["ErrorResponse"]
export type SignInRequest = Schemas["SignInRequest"]
export type SignUpRequest = Schemas["SignUpRequest"]
