import http from 'k6/http';
import { check, sleep } from 'k6';

// Script para probar velocidad de envío de emails
export const options = {
  scenarios: {
    rapid_emergencies: {
      executor: 'constant-arrival-rate',
      rate: 2,        // 2 emergencias por segundo
      timeUnit: '1s',
      duration: '10s', // Durante 10 segundos
      preAllocatedVUs: 2,
      maxVUs: 5,
    },
  },
};

function createEmergencyEvent() {
  return {
    vehicleId: `VH-SPEED-${Date.now()}-${Math.random().toString(36).substr(2, 5)}`,
    timestamp: new Date().toISOString(),
    type: "Emergency",
    lat: 6.2442 + (Math.random() - 0.5) * 0.01, // Pequeña variación en ubicación
    lng: -75.5812 + (Math.random() - 0.5) * 0.01,
    status: {
      speed: Math.floor(Math.random() * 120),
      fuel: Math.random() * 0.8 + 0.1, // Entre 10% y 90%
      emergency: true,
      reason: `Emergencia de prueba #${Date.now()}`,
      engineTemp: 80 + Math.random() * 40,
      battery: 12 + Math.random() * 2,
      driver: {
        id: `DRV-${Math.floor(Math.random() * 1000)}`,
        name: `Conductor ${Math.floor(Math.random() * 100)}`,
        phone: `+57-300-${Math.floor(Math.random() * 10000000)}`
      }
    }
  };
}

export default function () {
  const url = __ENV.API_URL || 'http://172.28.138.50:8090/events';
  const payload = JSON.stringify(createEmergencyEvent());
  const params = { 
    headers: { 'Content-Type': 'application/json' } 
  };
  
  const startTime = Date.now();
  const res = http.post(url, payload, params);
  const endTime = Date.now();
  
  const success = check(res, { 
    'status is 202': r => r.status === 202,
    'response time < 200ms': r => r.timings.duration < 200,
    'total time < 300ms': r => (endTime - startTime) < 300
  });
  
  if (success) {
    console.log(`⚡ EMERGENCIA RÁPIDA - API: ${res.timings.duration}ms - Total: ${endTime - startTime}ms`);
  } else {
    console.log(`❌ ERROR - Status: ${res.status} - Time: ${res.timings.duration}ms`);
  }
}

export function handleSummary(data) {
  return {
    'speed-test-results.json': JSON.stringify(data, null, 2),
  };
}
