package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/tu-org/fleet-alerts/services/email-notifier/internal/email"
	mylog "github.com/tu-org/fleet-alerts/services/email-notifier/internal/log"
)

type Alert struct {
	ID         string                 `json:"id"`
	VehicleID  string                 `json:"vehicleId"`
	EventAt    string                 `json:"eventAt"`
	DetectedAt string                 `json:"detectedAt"`
	Reason     string                 `json:"reason"`
	Lat        float64                `json:"lat"`
	Lng        float64                `json:"lng"`
	Status     map[string]interface{} `json:"status"`
}

func awsString(s string) *string { return &s }

func createEmergencyEmailHTML(alert Alert) string {
	// Extraer datos del status
	speed := "N/A"
	fuel := "N/A"
	emergencyReason := "Emergencia detectada"
	engineTemp := "N/A"
	battery := "N/A"
	driverName := "N/A"
	driverPhone := "N/A"
	
	if alert.Status != nil {
		if s, ok := alert.Status["speed"].(float64); ok {
			speed = fmt.Sprintf("%.0f km/h", s)
		}
		if f, ok := alert.Status["fuel"].(float64); ok {
			fuel = fmt.Sprintf("%.1f%%", f*100)
		}
		if r, ok := alert.Status["reason"].(string); ok {
			emergencyReason = r
		}
		if et, ok := alert.Status["engineTemp"].(float64); ok {
			engineTemp = fmt.Sprintf("%.0f°C", et)
		}
		if b, ok := alert.Status["battery"].(float64); ok {
			battery = fmt.Sprintf("%.1fV", b)
		}
		if driver, ok := alert.Status["driver"].(map[string]interface{}); ok {
			if name, ok := driver["name"].(string); ok {
				driverName = name
			}
			if phone, ok := driver["phone"].(string); ok {
				driverPhone = phone
			}
		}
	}
	
	// Formatear coordenadas
	location := fmt.Sprintf("%.4f, %.4f", alert.Lat, alert.Lng)
	
	// Crear enlace de Google Maps
	mapsURL := fmt.Sprintf("https://www.google.com/maps?q=%.6f,%.6f", alert.Lat, alert.Lng)
	
	return fmt.Sprintf(`
<!DOCTYPE html>
<html lang="es">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Alerta de Emergencia</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            margin: 0;
            padding: 0;
            background-color: #f5f5f5;
            line-height: 1.6;
        }
        .container {
            max-width: 650px;
            margin: 20px auto;
            background: white;
            border-radius: 10px;
            box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
            overflow: hidden;
        }
        .header {
            background: linear-gradient(135deg, #ff4757, #ff3838);
            color: white;
            padding: 30px 20px;
            text-align: center;
        }
        .header h1 {
            margin: 0;
            font-size: 28px;
            font-weight: bold;
        }
        .header .icon {
            font-size: 48px;
            margin-bottom: 10px;
        }
        .content {
            padding: 30px 20px;
        }
        .alert-box {
            background: #fff5f5;
            border-left: 5px solid #ff4757;
            padding: 20px;
            margin: 20px 0;
            border-radius: 5px;
        }
        .section-title {
            font-size: 18px;
            font-weight: bold;
            color: #2c3e50;
            margin: 25px 0 15px 0;
            padding-bottom: 5px;
            border-bottom: 2px solid #ecf0f1;
        }
        .info-grid {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 15px;
            margin: 15px 0;
        }
        .info-item {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 8px;
            border: 1px solid #e9ecef;
        }
        .info-label {
            font-weight: bold;
            color: #495057;
            font-size: 11px;
            text-transform: uppercase;
            letter-spacing: 0.5px;
            margin-bottom: 5px;
        }
        .info-value {
            font-size: 16px;
            color: #212529;
            font-weight: 600;
        }
        .status-grid {
            display: grid;
            grid-template-columns: 1fr 1fr 1fr;
            gap: 15px;
            margin: 15px 0;
        }
        .status-item {
            background: #e8f5e8;
            padding: 15px;
            border-radius: 8px;
            border: 1px solid #c3e6c3;
            text-align: center;
        }
        .status-value {
            font-size: 20px;
            font-weight: bold;
            color: #2e7d32;
        }
        .location-box {
            background: #e3f2fd;
            padding: 20px;
            border-radius: 8px;
            border: 1px solid #bbdefb;
            text-align: center;
            margin: 15px 0;
        }
        .location-link {
            color: #1976d2;
            text-decoration: none;
            font-weight: bold;
        }
        .location-link:hover {
            text-decoration: underline;
        }
        .trace-id {
            background: #f3e5f5;
            padding: 15px;
            border-radius: 5px;
            font-family: 'Courier New', monospace;
            font-size: 12px;
            color: #7b1fa2;
            text-align: center;
            margin: 20px 0;
        }
        .action-buttons {
            display: flex;
            gap: 15px;
            justify-content: center;
            margin: 25px 0;
            flex-wrap: wrap;
        }
        .action-button {
            display: inline-block;
            background: #ff4757;
            color: white;
            padding: 12px 25px;
            text-decoration: none;
            border-radius: 25px;
            font-weight: bold;
            text-align: center;
            transition: background 0.3s;
            font-size: 14px;
        }
        .action-button:hover {
            background: #ff3838;
        }
        .action-button.secondary {
            background: #3498db;
        }
        .action-button.secondary:hover {
            background: #2980b9;
        }
        .footer {
            background: #f8f9fa;
            padding: 20px;
            text-align: center;
            color: #6c757d;
            font-size: 12px;
            border-top: 1px solid #e9ecef;
        }
        .timestamp {
            color: #6c757d;
            font-size: 14px;
            text-align: center;
            margin: 10px 0;
        }
        @media (max-width: 600px) {
            .info-grid, .status-grid {
                grid-template-columns: 1fr;
            }
            .action-buttons {
                flex-direction: column;
                align-items: center;
            }
            .container {
                margin: 10px;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="icon">🚨</div>
            <h1>ALERTA DE EMERGENCIA</h1>
            <p>Sistema de Monitoreo de Flota</p>
        </div>
        
        <div class="content">
            <div class="alert-box">
                <h2 style="color: #ff4757; margin-top: 0;">¡ATENCIÓN REQUERIDA!</h2>
                <p><strong>Razón:</strong> %s</p>
                <p>Se ha detectado una situación de emergencia en uno de los vehículos de la flota. Se requiere acción inmediata.</p>
            </div>
            
            <div class="section-title">📋 Información del Vehículo</div>
            <div class="info-grid">
                <div class="info-item">
                    <div class="info-label">ID del Vehículo</div>
                    <div class="info-value">%s</div>
                </div>
                <div class="info-item">
                    <div class="info-label">Tipo de Evento</div>
                    <div class="info-value">🚨 EMERGENCIA</div>
                </div>
                <div class="info-item">
                    <div class="info-label">Hora del Evento</div>
                    <div class="info-value">%s</div>
                </div>
                <div class="info-item">
                    <div class="info-label">Detectado por Sistema</div>
                    <div class="info-value">%s</div>
                </div>
            </div>
            
            <div class="section-title">🚗 Estado del Vehículo</div>
            <div class="status-grid">
                <div class="status-item">
                    <div class="info-label">Velocidad</div>
                    <div class="status-value">%s</div>
                </div>
                <div class="status-item">
                    <div class="info-label">Combustible</div>
                    <div class="status-value">%s</div>
                </div>
                <div class="status-item">
                    <div class="info-label">Temperatura Motor</div>
                    <div class="status-value">%s</div>
                </div>
                <div class="status-item">
                    <div class="info-label">Batería</div>
                    <div class="status-value">%s</div>
                </div>
                <div class="status-item">
                    <div class="info-label">Estado</div>
                    <div class="status-value">🚨 EMERGENCIA</div>
                </div>
            </div>
            
            <div class="section-title">👤 Información del Conductor</div>
            <div class="info-grid">
                <div class="info-item">
                    <div class="info-label">Nombre del Conductor</div>
                    <div class="info-value">%s</div>
                </div>
                <div class="info-item">
                    <div class="info-label">Teléfono de Contacto</div>
                    <div class="info-value">%s</div>
                </div>
            </div>
            
            <div class="section-title">📍 Ubicación GPS</div>
            <div class="location-box">
                <div class="info-label">Coordenadas</div>
                <div class="info-value">%s</div>
                <br>
                <a href="%s" class="location-link" target="_blank">
                    🗺️ Ver en Google Maps
                </a>
            </div>
            
            <div class="trace-id">
                <strong>Trace ID para Seguimiento:</strong><br>
                %s
            </div>
            
            <div class="action-buttons">
                <a href="tel:%s" class="action-button">
                    📞 CONTACTAR CONDUCTOR
                </a>
                <a href="%s" class="action-button secondary" target="_blank">
                    🗺️ VER UBICACIÓN
                </a>
            </div>
            
            <div class="timestamp">
                Alerta generada automáticamente por el Sistema Fleet Alerts
            </div>
        </div>
        
        <div class="footer">
            <p>Este es un mensaje automático del sistema de monitoreo.</p>
            <p>Si necesita asistencia, contacte al equipo de soporte técnico.</p>
        </div>
    </div>
</body>
</html>`, emergencyReason, alert.VehicleID, alert.EventAt, alert.DetectedAt, speed, fuel, engineTemp, battery, driverName, driverPhone, location, mapsURL, alert.ID, driverPhone, mapsURL)
}

func main() {
	ctx := context.Background()
	region := os.Getenv("AWS_REGION")
	alertsURL := os.Getenv("ALERTS_QUEUE_URL")
	sesFrom := os.Getenv("SES_FROM")
	to := os.Getenv("ALERT_EMAIL_TO")
	if region == "" || alertsURL == "" || sesFrom == "" || to == "" {
		log.Fatal("missing env: AWS_REGION/ALERTS_QUEUE_URL/SES_FROM/ALERT_EMAIL_TO")
	}

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		log.Fatal(err)
	}
	cSQS := sqs.NewFromConfig(cfg)
	cSES := ses.NewFromConfig(cfg)
	sender := email.NewSESSender(cSES, sesFrom)

	for {
		out, err := cSQS.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl:            &alertsURL,
			MaxNumberOfMessages: 1,  // Procesar 1 mensaje a la vez para máxima velocidad
			WaitTimeSeconds:     1,   // Polling más frecuente
			VisibilityTimeout:   10,  // Timeout más corto para procesamiento rápido
		})
		if err != nil {
			mylog.Error("email-notifier", "RECEIVE_ERROR", err, map[string]any{})
			continue
		}

		for _, m := range out.Messages {
			var a Alert
			if err := json.Unmarshal([]byte(*m.Body), &a); err != nil {
				_, _ = cSQS.DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: &alertsURL, ReceiptHandle: m.ReceiptHandle})
				continue
			}

			subject := fmt.Sprintf("🚨 ALERTA DE EMERGENCIA - Vehículo %s", a.VehicleID)
			
			// Crear email HTML atractivo
			htmlBody := createEmergencyEmailHTML(a)
			textBody := fmt.Sprintf("ALERTA DE EMERGENCIA\n\nVehículo: %s\nEvento: %s\nDetectado: %s\nTrace ID: %s\n\nPor favor, contacte inmediatamente al conductor.",
				a.VehicleID, a.EventAt, a.DetectedAt, a.ID)

			messageID, err := sender.SendHTML(ctx, to, subject, htmlBody, textBody)
			if err != nil {
				mylog.Error("email-notifier", "SEND_EMAIL_ERROR", err, map[string]any{"traceId": a.ID})
			} else {
				mylog.Info("email-notifier", "ALERT_EMAIL_SENT", map[string]any{
					"vehicleId": a.VehicleID,
					"sendAt":    time.Now().UTC().Format(time.RFC3339Nano),
					"messageId": messageID,
					"to":        to,
					"traceId":   a.ID,
				})
			}
			_, _ = cSQS.DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: &alertsURL, ReceiptHandle: m.ReceiptHandle})
		}
	}
}
