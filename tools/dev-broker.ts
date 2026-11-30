import net from "node:net";
import { Aedes } from "aedes";

const port = Number(process.env.PORT ?? 1883);
const host = process.env.HOST ?? "0.0.0.0";
const broker = await Aedes.createBroker();

broker.on("client", (client) => console.log(`client connected: ${client?.id}`));
broker.on("clientDisconnect", (client) => console.log(`client disconnected: ${client?.id}`));
broker.on("publish", (packet) => {
  console.log(`[${packet.topic}] ${packet.payload.toString()}`);
});

const server = net.createServer((socket) => broker.handle(socket));
server.listen(port, host, () => {
  console.log(`MQTT broker listening on mqtt://${host}:${port}`);
});
