import { defineConfig } from "blume";
import { orama } from "blume/search";

export default defineConfig({
  title: "mygobind",
  description: "Build desktop apps in Perl, JavaScript, TypeScript, Python, Ruby and PHP with MyGo.",
  logo: { text: "mygobind · Experimental", href: "/" },
  content: { root: "content" },
  theme: { accent: "teal", radius: "md", mode: "system" },
  navigation: { repo: "https://github.com/syumai/mygobind", sidebar: { display: "flat" } },
  search: orama(),
  agents: { llmsTxt: true },
  feedback: false,
  deployment: { site: "https://mygobind.syumai.dev" },
});
