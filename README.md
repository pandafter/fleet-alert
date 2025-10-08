# Fleet Alerts System 🚨

## Descripción del Proyecto

**Fleet Alerts** es un sistema distribuido de monitoreo y alertas en tiempo real para flotas de vehículos, diseñado con arquitectura de microservicios y patrones de Event-Driven Architecture. El sistema procesa eventos de telemetría vehicular, detecta situaciones de emergencia y notifica automáticamente a los operadores mediante correo electrónico.

### Contexto del Negocio

En el sector de transporte y logística, la capacidad de detectar y responder rápidamente a situaciones de emergencia es crítica para:
- **Seguridad operacional**: Proteger la vida de conductores y pasajeros
- **Eficiencia operativa**: Minimizar tiempos de respuesta y costos de mantenimiento
- **Cumplimiento regulatorio**: Mantener registros de eventos críticos para auditorías
- **Experiencia del cliente**: Proporcionar transparencia y comunicación proactiva

## Arquitectura del Sistema

### Patrón Arquitectónico Principal: Event-Driven Architecture (EDA)

El sistema implementa una arquitectura orientada a eventos que permite:

1. **Desacoplamiento temporal**: Los servicios pueden procesar eventos de forma asíncrona
2. **Escalabilidad horizontal**: Cada microservicio puede escalarse independientemente
3. **Resiliencia**: Fallos en un servicio no afectan directamente a otros
4. **Trazabilidad**: Cada evento mantiene un ID único para seguimiento end-to-end

### Microservicios

#### 1. API Ingestor (`api-ingestor`)
**Responsabilidad**: Punto de entrada para eventos vehiculares
- **Tecnología**: Go + Fiber framework
- **Patrón**: API Gateway + Message Publisher
- **Atributos de Calidad**:
  - **Disponibilidad**: Health checks y graceful shutdown
  - **Rendimiento**: Timeouts configurables (5s read/write)
  - **Seguridad**: Validación de entrada con struct tags

#### 2. Emergency Detector (`emergency-detector`)
**Responsabilidad**: Procesamiento de eventos y detección de emergencias
- **Tecnología**: Go + AWS SDK
- **Patrón**: Event Processor + Message Router
- **Atributos de Calidad**:
  - **Confiabilidad**: Procesamiento atómico con SQS FIFO
  - **Observabilidad**: Logging estructurado con contexto
  - **Escalabilidad**: Polling configurable (10 mensajes por batch)

#### 3. Email Notifier (`email-notifier`)
**Responsabilidad**: Envío de notificaciones por correo electrónico
- **Tecnología**: Go + AWS SES
- **Patrón**: Message Consumer + Notification Service
- **Atributos de Calidad**:
  - **Flexibilidad**: Modo de desarrollo (stdout) y producción (SES)
  - **Observabilidad**: Tracking de message IDs para auditoría
  - **Resiliencia**: Manejo de errores con retry implícito de SQS

### Infraestructura y Comunicación

#### AWS SQS (Simple Queue Service)
- **Cola de Eventos**: FIFO queue para garantizar orden de procesamiento
- **Cola de Alertas**: FIFO queue para notificaciones
- **Atributos de Calidad**:
  - **Confiabilidad**: Durabilidad garantizada por AWS
  - **Escalabilidad**: Auto-scaling basado en carga
  - **Seguridad**: IAM roles y políticas granulares

#### AWS SES (Simple Email Service)
- **Entrega de correos**: Servicio gestionado para notificaciones
- **Atributos de Calidad**:
  - **Confiabilidad**: 99.9% SLA de entrega
  - **Seguridad**: Autenticación y autorización AWS
  - **Observabilidad**: Métricas de entrega y bounces

## Atributos de Calidad Implementados

### 1. Disponibilidad (Availability)
**Objetivo**: 99.9% uptime
**Tácticas Implementadas**:
- Health checks en API Ingestor
- Restart policies en Docker Compose (`restart: unless-stopped`)
- Graceful shutdown con context cancellation
- Dependencias declarativas entre servicios

### 2. Rendimiento (Performance)
**Objetivo**: Procesar 1000 eventos en 30 segundos
**Tácticas Implementadas**:
- Timeouts configurables (5s read/write)
- Batch processing en SQS (10 mensajes por batch)
- Polling optimizado con `WaitTimeSeconds: 10`
- Pre-allocated VUs en K6 (50 VUs, max 100)

### 3. Escalabilidad (Scalability)
**Objetivo**: Escalamiento horizontal independiente
**Tácticas Implementadas**:
- Microservicios desacoplados
- Message queues como buffer de carga
- Configuración por variables de entorno
- Docker containers stateless

### 4. Confiabilidad (Reliability)
**Objetivo**: Procesamiento atómico y sin pérdida de datos
**Tácticas Implementadas**:
- SQS FIFO queues con deduplication
- Message visibility timeout (30s)
- Error handling con logging estructurado
- Transactional message processing

### 5. Observabilidad (Observability)
**Objetivo**: Visibilidad completa del sistema
**Tácticas Implementadas**:
- Logging estructurado con contexto
- Trace IDs para seguimiento end-to-end
- Métricas de timing (receivedAt, detectedAt, sendAt)
- Health endpoints para monitoreo

### 6. Seguridad (Security)
**Objetivo**: Protección de datos y comunicación segura
**Tácticas Implementadas**:
- Validación de entrada con struct tags
- AWS IAM roles y policies
- Variables de entorno para configuración sensible
- Content-Type validation en mensajes

## Flujo de Datos

```mermaid
graph TD
    A[Vehículo] -->|Eventos Telemetría| B[API Ingestor]
    B -->|Validación| C[Eventos SQS Queue]
    C -->|Polling| D[Emergency Detector]
    D -->|Detección Emergency| E[Alertas SQS Queue]
    E -->|Polling| F[Email Notifier]
    F -->|SES| G[Correo Electrónico]
    
    H[K6 Load Test] -->|1000 eventos/30s| B
    I[Docker Compose] -->|Orquestación| B
    I -->|Orquestación| D
    I -->|Orquestación| F
```

## Patrones de Diseño Implementados

### 1. Publisher-Subscriber Pattern
- **API Ingestor** actúa como publisher
- **Emergency Detector** y **Email Notifier** como subscribers
- Desacoplamiento mediante message queues

### 2. Message Queue Pattern
- SQS como intermediario entre servicios
- Buffering de mensajes para manejo de picos de carga
- Retry automático en caso de fallos

### 3. Circuit Breaker Pattern (Implícito)
- SQS maneja automáticamente fallos de servicios
- Visibility timeout previene procesamiento duplicado
- Dead letter queues para mensajes problemáticos

### 4. Repository Pattern
- Abstracción de AWS SQS mediante interfaces
- Abstracción de AWS SES mediante interfaces
- Facilita testing y cambios de implementación

## Configuración y Despliegue

### Variables de Entorno Requeridas

```bash
# AWS Configuration
AWS_REGION=us-east-1
AWS_ACCESS_KEY_ID=your_access_key
AWS_SECRET_ACCESS_KEY=your_secret_key
AWS_SESSION_TOKEN=your_session_token

# Queue URLs
EVENTS_QUEUE_URL=https://sqs.region.amazonaws.com/account/events.fifo
ALERTS_QUEUE_URL=https://sqs.region.amazonaws.com/account/alerts.fifo

# Email Configuration
SES_FROM=noreply@yourdomain.com
ALERT_EMAIL_TO=alerts@yourdomain.com
EMAIL_TRANSPORT=ses  # o 'stdout' para desarrollo

# Service Configuration
PORT=8080
```

### Comandos de Despliegue

```bash
# Desarrollo local
make run-api      # Ejecutar API Ingestor
make run-det      # Ejecutar Emergency Detector
make run-mail     # Ejecutar Email Notifier

# Docker Compose (WSL)
make docker       # Build imágenes
docker-compose up # Desplegar servicios en puerto 8090

# Pruebas (desde WSL o Windows)
make k6-test      # Enviar 1 alerta de emergencia
make k6           # Ejecutar pruebas de carga (1000 eventos)

# Con IP específica de WSL
API_URL=http://172.28.138.50:8090/events make k6-test
```

## Pruebas y Validación

### Pruebas de Carga (K6)
- **Escenario**: 1000 eventos en 30 segundos
- **Distribución**: 20% emergencias, 80% telemetría
- **Métricas**: Response time, throughput, error rate

### Pruebas Funcionales
- **Script de prueba simple**: `k6/test-single-emergency.js`
- **Validación end-to-end**: Desde API hasta email
- **Monitoreo**: Logs estructurados para debugging
- **Configuración WSL**: IP `172.28.138.50:8090`

## Métricas y Monitoreo

### Métricas de Negocio
- **Eventos procesados por minuto**
- **Tiempo de detección de emergencias**
- **Tasa de entrega de emails**
- **Disponibilidad del sistema**

### Métricas Técnicas
- **Latencia de API** (p95, p99)
- **Throughput de colas SQS**
- **Error rate por servicio**
- **Uso de recursos (CPU, memoria)**

## Consideraciones de Producción

### Escalabilidad Futura
1. **Auto-scaling**: Implementar HPA en Kubernetes
2. **Multi-región**: Replicación de colas SQS
3. **Caching**: Redis para datos frecuentemente accedidos
4. **CDN**: CloudFront para APIs públicas

### Seguridad Avanzada
1. **WAF**: Web Application Firewall
2. **VPC**: Redes privadas para servicios internos
3. **Secrets Manager**: Rotación automática de credenciales
4. **Audit Logs**: CloudTrail para auditoría

### Observabilidad Completa
1. **APM**: Application Performance Monitoring
2. **Distributed Tracing**: Jaeger o X-Ray
3. **Alerting**: CloudWatch alarms
4. **Dashboards**: Grafana para visualización

## Conclusiones Arquitectónicas

El sistema Fleet Alerts demuestra la aplicación exitosa de principios de arquitectura de software modernos:

- **Event-Driven Architecture** para desacoplamiento y escalabilidad
- **Microservicios** para mantenibilidad y despliegue independiente
- **Cloud-Native** para resiliencia y gestión de infraestructura
- **Observabilidad** para operabilidad y debugging efectivo

La implementación balancea correctamente los atributos de calidad críticos para un sistema de alertas en tiempo real, priorizando la confiabilidad y disponibilidad mientras mantiene la flexibilidad para futuras extensiones.

---

*Este sistema está diseñado para ser un ejemplo de mejores prácticas en arquitectura de microservicios, implementando patrones probados y tecnologías modernas para crear una solución robusta y escalable.*
