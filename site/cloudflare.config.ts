import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "homeward-site",
    compatibilityDate: "2026-12-08",
    domains: ["homeward.photos"],
  },
});
