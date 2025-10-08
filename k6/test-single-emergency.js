import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  scenarios: {
    multiple_emergencies: {
      executor: 'shared-iterations',
      iterations: 5,  // Enviar 5 emergencias para probar velocidad
      vus: 1,
    },
  },
};

function createEmergencyEvent() {
  return {
    vehicleId: `VH-TEST-${Date.now()}`,
    timestamp: new Date().toISOString(),
    type: "Emergency",
    lat: 6.2442,
    lng: -75.5812,
    status: {
      speed: 0,
      fuel: 0.15,
      emergency: true,
      reason: "Accidente de tránsito - Vehículo detenido",
      engineTemp: 95,
      battery: 12.4,
      tirePressure: {
        frontLeft: 2.1,
        frontRight: 2.0,
        rearLeft: 2.2,
        rearRight: 2.1
      },
      driver: {
        id: "DRV-001",
        name: "Carlos Mendoza",
        phone: "+57-300-123-4567"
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
  
  console.log(`🚨 Enviando emergencia #${__ITER + 1}...`);
  
  const res = http.post(url, payload, params);
  
  const success = check(res, { 
    'status is 202 or 200': r => r.status === 202 || r.status === 200,
    'response time < 500ms': r => r.timings.duration < 500
  });
  
  if (success) {
    console.log(`✅ Emergencia #${__ITER + 1} enviada - ${res.timings.duration}ms`);
    console.log('📧 Email debería llegar en < 2 segundos...');
  } else {
    console.log(`❌ Error en emergencia #${__ITER + 1}`);
  }
  
  // Pausa de 1 segundo entre emergencias para medir velocidad
  sleep(1);
}
