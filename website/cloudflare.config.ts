import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "mygobind",
    compatibilityDate: "2026-05-15",
    workersDev: false,
    assets: { htmlHandling: "drop-trailing-slash" },
    domains: ["mygobind.syumai.dev"],
  },
});
