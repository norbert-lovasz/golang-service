import http from "k6/http";
import { check, sleep } from "k6";

export let options = { vus: 50, duration: "30s" };

export default function () {
  const payload = JSON.stringify({ SKU: "TSH-RED-M", Qty: 1, TTLSeconds: 30 });
  const res = http.post("http://localhost:8080/v1/reservations", payload, {
    headers: { "Content-Type": "application/json" },
  });
  check(res, { "2xx": (r) => r.status >= 200 && r.status < 300 });
  sleep(0.2);
}
