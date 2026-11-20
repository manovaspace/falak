import { resolveWebVersionIdentity } from "@manovaspace/versioning/server";

export const dynamic = "force-dynamic";
export const revalidate = 0;

/** The web build running on this deployment. The browser compares it with the build id baked into its own bundle to know a newer deploy exists. */
export function GET() {
  return Response.json(resolveWebVersionIdentity(), {
    headers: { "Cache-Control": "no-store, max-age=0, must-revalidate" },
  });
}
