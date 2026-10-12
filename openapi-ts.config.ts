import { defineConfig } from "@hey-api/openapi-ts";

export default defineConfig({
  input: "./apps/api/openapi/openapi.yaml",
  output: {
    path: "./packages/core/src/api/generated",
    clean: false,
  },
  plugins: ["@hey-api/typescript", "@hey-api/client-fetch", "@hey-api/sdk"],
});
