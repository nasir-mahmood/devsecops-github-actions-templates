import { createServer } from "node:http";
import { greet } from "./greet.ts";

createServer((_request, response) => {
  response.end(greet("DevOps"));
}).listen(8080);
