import { Hono } from "hono";
const app = new Hono();
app.get("/hello/:name", c => c.html(`<h1>Hello, ${c.req.param("name").replace(/[^a-z]/gi, "")}!</h1><button onclick="this.textContent='Done'">Click</button>`));
export default app;
