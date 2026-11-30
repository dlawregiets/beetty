import mqtt from "mqtt";
import fs from "node:fs";

const url = process.env.MQTT_URL ?? "mqtt://127.0.0.1:1883";
const topic = process.argv[2] ?? "opencode/finished";
const fileOrPayload = process.argv[3];
const payload = fileOrPayload && fs.existsSync(fileOrPayload)
  ? fs.readFileSync(fileOrPayload, "utf8")
  : (process.argv[4] ?? fileOrPayload ?? "{}");

const client = mqtt.connect(url);
client.on("connect", () => {
  client.publish(topic, payload, { qos: 1 }, (error) => {
    if (error) {
      console.error(error);
      process.exitCode = 1;
    } else {
      console.log(`published ${payload.length} bytes to ${topic}`);
    }
    client.end(false, () => process.exit());
  });
});
client.on("error", (error) => {
  console.error(error);
  process.exit(1);
});
