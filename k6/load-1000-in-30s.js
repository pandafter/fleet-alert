import http from 'k6/http';
import { check } from 'k6';

export const options = {
  scenarios: {
    burst_30s: {
      executor: 'constant-arrival-rate',
      rate: 1000,
      timeUnit: '30s',
      duration: '30s',
      preAllocatedVUs: 50,
      maxVUs: 100,
    },
  },
};

function randomEvent() {
  const isEmergency = Math.random() < 0.2;
  return {
    vehicleId: `VH-${Math.floor(Math.random()*100000)}`,
    timestamp: new Date().toISOString(),
    type: isEmergency ? "Emergency" : "Telemetry",
    lat: 6.25, lng: -75.56,
    status: { speed: Math.floor(Math.random()*120), fuel: Math.random() }
  };
}

export default function () {
  const url = __ENV.API_URL || 'http://172.28.138.50:8090/events';
  const payload = JSON.stringify(randomEvent());
  const params = { headers: { 'Content-Type': 'application/json' } };
  const res = http.post(url, payload, params);
  check(res, { 'accepted': r => r.status === 202 || r.status === 200 });
}
